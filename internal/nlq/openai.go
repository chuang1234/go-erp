package nlq

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"whalecloud/go-webapp/internal/config"
	"whalecloud/go-webapp/pkg/logger"
)

// OpenAIClient 封装 OpenAI 兼容的 /v1/chat/completions 接口。
// 支持所有提供 OpenAI 兼容协议的云端/本地模型：DeepSeek、通义千问（DashScope 兼容模式）、
// 以及 Ollama 的 OpenAI 模式（baseURL 填 http://localhost:11434/v1）。
type OpenAIClient struct {
	baseURL string
	model   string
	apiKey  string
	http    *http.Client
}

// NewOpenAIClient 构造 OpenAI 兼容客户端。baseURL 应含 /v1 前缀（如 https://api.deepseek.com/v1）。
func NewOpenAIClient(cfg config.LLMConfig) *OpenAIClient {
	timeout := time.Duration(cfg.TimeoutSec) * time.Second
	if timeout <= 0 {
		timeout = 120 * time.Second
	}
	return &OpenAIClient{
		baseURL: strings.TrimRight(cfg.BaseURL, "/"),
		model:   cfg.Model,
		apiKey:  cfg.APIKey,
		http:    &http.Client{Timeout: timeout},
	}
}

// ---- OpenAI 协议结构体 ----

type openAIMessage struct {
	Role       string           `json:"role"`
	Content    string           `json:"content,omitempty"`
	ToolCalls  []openAIToolCall `json:"tool_calls,omitempty"`
	ToolCallID string           `json:"tool_call_id,omitempty"`
	Name       string           `json:"name,omitempty"`
}

type openAITool struct {
	Type     string             `json:"type"`
	Function openAIToolFunction `json:"function"`
}

type openAIToolFunction struct {
	Name        string                 `json:"name"`
	Description string                 `json:"description"`
	Parameters  map[string]interface{} `json:"parameters"`
}

type openAIToolCall struct {
	ID       string                 `json:"id"`
	Type     string                 `json:"type"`
	Function openAIToolCallFunction `json:"function"`
}

type openAIToolCallFunction struct {
	Name      string `json:"name"`
	Arguments string `json:"arguments"` // OpenAI 的 arguments 是 JSON 字符串（与 Ollama 直接给 map 不同）
}

type openAIChatReq struct {
	Model       string          `json:"model"`
	Messages    []openAIMessage `json:"messages"`
	Temperature float64         `json:"temperature,omitempty"`
	MaxTokens   int             `json:"max_tokens,omitempty"`
	Stream      bool            `json:"stream"`
	Tools       []openAITool    `json:"tools,omitempty"`
	ToolChoice  string          `json:"tool_choice,omitempty"` // "auto"
}

type openAIChatResp struct {
	Choices []struct {
		Message      openAIMessage `json:"message"`
		FinishReason string        `json:"finish_reason"`
	} `json:"choices"`
	Error *struct {
		Message string `json:"message"`
	} `json:"error,omitempty"`
}

// ---- 消息格式转换（通用 Message <-> OpenAI） ----

func toOpenAIMessages(msgs []Message) []openAIMessage {
	out := make([]openAIMessage, 0, len(msgs))
	for _, m := range msgs {
		oam := openAIMessage{Role: m.Role, Content: m.Content, ToolCallID: m.ToolCallID, Name: m.Name}
		for _, tc := range m.ToolCalls {
			typ := tc.Type
			if typ == "" {
				typ = "function"
			}
			args := "{}"
			if tc.Function.Arguments != nil {
				if b, err := json.Marshal(tc.Function.Arguments); err == nil {
					args = string(b)
				}
			}
			oam.ToolCalls = append(oam.ToolCalls, openAIToolCall{
				ID:       tc.ID,
				Type:     typ,
				Function: openAIToolCallFunction{Name: tc.Function.Name, Arguments: args},
			})
		}
		out = append(out, oam)
	}
	return out
}

func toGenericMessage(oam openAIMessage) Message {
	msg := Message{Role: oam.Role, Content: oam.Content, ToolCallID: oam.ToolCallID, Name: oam.Name}
	for _, tc := range oam.ToolCalls {
		args := map[string]interface{}{}
		if tc.Function.Arguments != "" {
			_ = json.Unmarshal([]byte(tc.Function.Arguments), &args)
		}
		typ := tc.Type
		if typ == "" {
			typ = "function"
		}
		msg.ToolCalls = append(msg.ToolCalls, ToolCall{
			ID:       tc.ID,
			Type:     typ,
			Function: ToolCallFunction{Name: tc.Function.Name, Arguments: args},
		})
	}
	return msg
}

func toOpenAITools(tools []Tool) []openAITool {
	if len(tools) == 0 {
		return nil
	}
	out := make([]openAITool, 0, len(tools))
	for _, t := range tools {
		typ := t.Type
		if typ == "" {
			typ = "function"
		}
		out = append(out, openAITool{
			Type: typ,
			Function: openAIToolFunction{
				Name:        t.Function.Name,
				Description: t.Function.Description,
				Parameters:  t.Function.Parameters,
			},
		})
	}
	return out
}

// ---- 接口实现 ----

// Chat 发送一次纯文本对话。
func (c *OpenAIClient) Chat(ctx context.Context, tag, system string, history []Message, user string, temperature float64) (string, error) {
	logger.Info("[AI:%s] 请求大模型(openai) model=%s temp=%.2f history=%d user=%s", tag, c.model, temperature, len(history), user)
	full := assembleMessages(system, history, user)
	body := openAIChatReq{Model: c.model, Messages: toOpenAIMessages(full), Temperature: temperature, Stream: false}
	m, err := c.doRequest(ctx, tag, body)
	if err != nil {
		return "", err
	}
	logger.Info("[AI:%s] 大模型返回 (openai) content=%s", tag, m.Content)
	return m.Content, nil
}

// ChatWithTools 发送支持 function calling 的对话。
func (c *OpenAIClient) ChatWithTools(ctx context.Context, tag, system string, msgs []Message, temperature float64, tools []Tool, maxTokens int) (Message, error) {
	full := msgs
	if system != "" {
		full = append([]Message{{Role: "system", Content: system}}, full...)
	}
	body := openAIChatReq{
		Model:       c.model,
		Messages:    toOpenAIMessages(full),
		Temperature: temperature,
		Stream:      false,
	}
	// 仅当真正带工具时才下发 tools + tool_choice="auto"。
	// 注意：tools 为空却仍带 tool_choice="auto" 时，DeepSeek 等兼容实现会软失败
	// （HTTP 200 但 content 为空、无报错），导致总结轮返回空答案，故此处必须条件化。
	if len(tools) > 0 {
		body.Tools = toOpenAITools(tools)
		body.ToolChoice = "auto"
	}
	if maxTokens > 0 {
		body.MaxTokens = maxTokens
	}
	logger.Info("[AI:%s] 请求大模型(工具,openai) model=%s temp=%.2f messages=%d tools=%d", tag, c.model, temperature, len(full), len(tools))
	m, err := c.doRequest(ctx, tag, body)
	if err != nil {
		return Message{}, err
	}
	logger.Info("[AI:%s] 大模型返回(工具,openai) content=%s toolCalls=%d", tag, m.Content, len(m.ToolCalls))
	return toGenericMessage(m), nil
}

// doRequest 发送请求并解析首条 choice 的 message（通用层，供 Chat/ChatWithTools 共用）。
func (c *OpenAIClient) doRequest(ctx context.Context, tag string, body openAIChatReq) (openAIMessage, error) {
	payload, err := json.Marshal(body)
	if err != nil {
		return openAIMessage{}, fmt.Errorf("序列化请求失败: %w", err)
	}
	url := c.baseURL + "/chat/completions"
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(payload))
	if err != nil {
		return openAIMessage{}, fmt.Errorf("构造请求失败: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	if c.apiKey != "" {
		req.Header.Set("Authorization", "Bearer "+c.apiKey)
	}

	start := time.Now()
	resp, err := c.http.Do(req)
	if err != nil {
		logger.Error("[AI:%s] 大模型调用失败 (openai, 耗时 %s): %v", tag, time.Since(start), err)
		return openAIMessage{}, fmt.Errorf("调用 OpenAI 兼容接口失败（请确认 baseURL 可达且模型 %s 可用）: %w", c.model, err)
	}
	defer resp.Body.Close()

	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return openAIMessage{}, fmt.Errorf("读取响应失败: %w", err)
	}
	if resp.StatusCode != http.StatusOK {
		logger.Error("[AI:%s] 大模型返回非 200 (openai, 耗时 %s) status=%d body=%s", tag, time.Since(start), resp.StatusCode, string(raw))
		return openAIMessage{}, fmt.Errorf("OpenAI 兼容接口返回 %d: %s", resp.StatusCode, string(raw))
	}

	var out openAIChatResp
	if err := json.Unmarshal(raw, &out); err != nil {
		logger.Error("[AI:%s] 解析大模型响应失败 (openai, 耗时 %s): %v", tag, time.Since(start), err)
		return openAIMessage{}, fmt.Errorf("解析响应失败: %w", err)
	}
	if out.Error != nil && out.Error.Message != "" {
		logger.Error("[AI:%s] 大模型返回业务错误 (openai): %s", tag, out.Error.Message)
		return openAIMessage{}, fmt.Errorf("模型错误: %s", out.Error.Message)
	}
	if len(out.Choices) == 0 {
		return openAIMessage{}, fmt.Errorf("模型返回空结果")
	}
	return out.Choices[0].Message, nil
}

// assembleMessages 把 system / history / user 拼成完整消息序列。
func assembleMessages(system string, history []Message, user string) []Message {
	full := make([]Message, 0, len(history)+2)
	if system != "" {
		full = append(full, Message{Role: "system", Content: system})
	}
	full = append(full, history...)
	full = append(full, Message{Role: "user", Content: user})
	return full
}
