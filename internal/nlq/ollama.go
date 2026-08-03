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
// history 为历史对话（不含本次 user 消息），用于维护多轮上下文；可为空。
func (c *OllamaClient) Chat(ctx context.Context, system string, history []ollamaMessage, user string, temperature float64) (string, error) {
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

	resp, err := c.http.Do(req)
	if err != nil {
		return "", fmt.Errorf("调用 Ollama 失败（请确认 Ollama 已启动且模型 %s 已拉取）: %w", c.model, err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("读取响应失败: %w", err)
	}
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("Ollama 返回 %d: %s", resp.StatusCode, string(body))
	}

	var out ollamaChatResp
	if err := json.Unmarshal(body, &out); err != nil {
		return "", fmt.Errorf("解析响应失败: %w", err)
	}
	if out.Error != "" {
		return "", fmt.Errorf("Ollama 错误: %s", out.Error)
	}
	return out.Message.Content, nil
}
