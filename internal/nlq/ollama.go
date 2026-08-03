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
}

type ollamaOptions struct {
	Temperature float64 `json:"temperature,omitempty"`
}

type ollamaMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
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
