package nlq

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"whalecloud/go-webapp/internal/config"
	"whalecloud/go-webapp/pkg/logger"
)

// OllamaClient 封装 Ollama 的 /api/chat HTTP 接口。
type OllamaClient struct {
	baseURL string
	model   string
	http    *http.Client
}

// NewOllamaClient 构造 Ollama 客户端。
func NewOllamaClient(cfg config.OllamaConfig) *OllamaClient {
	timeout := time.Duration(cfg.TimeoutSec) * time.Second
	if timeout <= 0 {
		timeout = 60 * time.Second
	}
	return &OllamaClient{
		baseURL: cfg.BaseURL,
		model:   cfg.Model,
		http:    &http.Client{Timeout: timeout},
	}
}

type ollamaChatReq struct {
	Model    string          `json:"model"`
	Messages []ollamaMessage `json:"messages"`
	Stream   bool            `json:"stream"`
	Options  ollamaOptions   `json:"options,omitempty"`
	Tools    []ollamaTool    `json:"tools,omitempty"`
}

type ollamaOptions struct {
	Temperature float64 `json:"temperature,omitempty"`
	NumPredict  int     `json:"num_predict,omitempty"`
}

type ollamaMessage struct {
	Role       string           `json:"role"`
	Content    string           `json:"content"`
	ToolCalls  []ollamaToolCall `json:"tool_calls,omitempty"` // 模型返回的工具调用（assistant 消息）
	ToolCallID string           `json:"tool_call_id,omitempty"` // 工具结果消息对应的调用 ID
}

// ollamaTool / ollamaToolCall 用于把工具（function calling）下发给 Ollama /api/chat。
type ollamaTool struct {
	Type     string         `json:"type"`
	Function ollamaFunction `json:"function"`
}

type ollamaFunction struct {
	Name        string                 `json:"name"`
	Description string                 `json:"description"`
	Parameters  map[string]interface{} `json:"parameters"`
}

type ollamaToolCall struct {
	ID       string                 `json:"id,omitempty"`
	Type     string                 `json:"type,omitempty"`
	Function ollamaToolCallFunction `json:"function"`
}

type ollamaToolCallFunction struct {
	Name      string                 `json:"name"`
	Arguments map[string]interface{} `json:"arguments"`
}

type ollamaChatResp struct {
	Message ollamaMessage `json:"message"`
	Done    bool          `json:"done"`
	Error   string        `json:"error,omitempty"`
}

// Chat 发送一次对话请求，返回模型回复文本。
// tag 用于日志追踪（标识本次调用处于哪个环节：genSQL/correctSQL/chooseTemplate/summarize/selfCheck/emptyCheck/generic）。
// history 为历史对话（不含本次 user 消息），用于维护多轮上下文；可为空。
// 该函数会在每次调用大模型时打印「入参（模型/温度/历史条数/用户消息/系统提示）」与「出参（耗时/回复/错误）」，方便追踪。
func (c *OllamaClient) Chat(ctx context.Context, tag string, system string, history []ollamaMessage, user string, temperature float64) (string, error) {
	// 入参日志
	logger.Info("[AI:%s] 请求大模型 model=%s temp=%.2f history=%d user=%s system=%s",
		tag, c.model, temperature, len(history), user, system)

	msgs := make([]ollamaMessage, 0, len(history)+2)
	if system != "" {
		msgs = append(msgs, ollamaMessage{Role: "system", Content: system})
	}
	msgs = append(msgs, history...)
	msgs = append(msgs, ollamaMessage{Role: "user", Content: user})

	payload, err := json.Marshal(ollamaChatReq{
		Model:    c.model,
		Stream:   false,
		Options:  ollamaOptions{Temperature: temperature},
		Messages: msgs,
	})
	if err != nil {
		return "", fmt.Errorf("序列化请求失败: %w", err)
	}

	url := c.baseURL + "/api/chat"
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(payload))
	if err != nil {
		return "", fmt.Errorf("构造请求失败: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	start := time.Now()
	resp, err := c.http.Do(req)
	if err != nil {
		logger.Error("[AI:%s] 大模型调用失败 (耗时 %s): %v", tag, time.Since(start), err)
		return "", fmt.Errorf("调用 Ollama 失败（请确认 Ollama 已启动且模型 %s 已拉取）: %w", c.model, err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		logger.Error("[AI:%s] 读取大模型响应失败 (耗时 %s): %v", tag, time.Since(start), err)
		return "", fmt.Errorf("读取响应失败: %w", err)
	}
	if resp.StatusCode != http.StatusOK {
		logger.Error("[AI:%s] 大模型返回非 200 (耗时 %s) status=%d body=%s", tag, time.Since(start), resp.StatusCode, string(body))
		return "", fmt.Errorf("Ollama 返回 %d: %s", resp.StatusCode, string(body))
	}

	var out ollamaChatResp
	if err := json.Unmarshal(body, &out); err != nil {
		logger.Error("[AI:%s] 解析大模型响应失败 (耗时 %s): %v", tag, time.Since(start), err)
		return "", fmt.Errorf("解析响应失败: %w", err)
	}
	if out.Error != "" {
		logger.Error("[AI:%s] 大模型返回业务错误 (耗时 %s): %s", tag, time.Since(start), out.Error)
		return "", fmt.Errorf("Ollama 错误: %s", out.Error)
	}
	// 出参日志
	logger.Info("[AI:%s] 大模型返回 (耗时 %s) content=%s", tag, time.Since(start), out.Message.Content)
	return out.Message.Content, nil
}

// doChat 底层对话（支持工具调用）：返回模型完整的 assistant 消息（含可能的 tool_calls）。
// 与 Chat 的区别：Chat 只返回文本且不支持 tools；doChat 会把 tools 下发给模型并回传 tool_calls，
// 供上层做「调用工具 → 回填结果 → 再问」的多轮工具循环。system 会作为首条消息自动前置。
func (c *OllamaClient) doChat(ctx context.Context, tag, system string, msgs []ollamaMessage, temperature float64, tools []ollamaTool, maxTokens int) (ollamaMessage, error) {
	if system != "" {
		msgs = append([]ollamaMessage{{Role: "system", Content: system}}, msgs...)
	}
	logger.Info("[AI:%s] 请求大模型(工具) model=%s temp=%.2f messages=%d tools=%d", tag, c.model, temperature, len(msgs), len(tools))

	opts := ollamaOptions{Temperature: temperature}
	if maxTokens > 0 {
		opts.NumPredict = maxTokens
	}
	payload, err := json.Marshal(ollamaChatReq{
		Model:    c.model,
		Stream:   false,
		Options:  opts,
		Messages: msgs,
		Tools:    tools,
	})
	if err != nil {
		return ollamaMessage{}, fmt.Errorf("序列化请求失败: %w", err)
	}

	url := c.baseURL + "/api/chat"
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(payload))
	if err != nil {
		return ollamaMessage{}, fmt.Errorf("构造请求失败: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	start := time.Now()
	resp, err := c.http.Do(req)
	if err != nil {
		logger.Error("[AI:%s] 大模型调用失败 (耗时 %s): %v", tag, time.Since(start), err)
		return ollamaMessage{}, fmt.Errorf("调用 Ollama 失败（请确认 Ollama 已启动且模型 %s 已拉取）: %w", c.model, err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		logger.Error("[AI:%s] 读取大模型响应失败 (耗时 %s): %v", tag, time.Since(start), err)
		return ollamaMessage{}, fmt.Errorf("读取响应失败: %w", err)
	}
	if resp.StatusCode != http.StatusOK {
		logger.Error("[AI:%s] 大模型返回非 200 (耗时 %s) status=%d body=%s", tag, time.Since(start), resp.StatusCode, string(body))
		return ollamaMessage{}, fmt.Errorf("Ollama 返回 %d: %s", resp.StatusCode, string(body))
	}

	var out ollamaChatResp
	if err := json.Unmarshal(body, &out); err != nil {
		logger.Error("[AI:%s] 解析大模型响应失败 (耗时 %s): %v", tag, time.Since(start), err)
		return ollamaMessage{}, fmt.Errorf("解析响应失败: %w", err)
	}
	if out.Error != "" {
		logger.Error("[AI:%s] 大模型返回业务错误 (耗时 %s): %s", tag, time.Since(start), out.Error)
		return ollamaMessage{}, fmt.Errorf("Ollama 错误: %s", out.Error)
	}
	logger.Info("[AI:%s] 大模型返回(工具) (耗时 %s) content=%s toolCalls=%d", tag, time.Since(start), out.Message.Content, len(out.Message.ToolCalls))
	return out.Message, nil
}
