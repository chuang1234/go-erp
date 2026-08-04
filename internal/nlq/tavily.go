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

	"whalecloud/go-webapp/pkg/logger"
)

// TavilyClient 封装 Tavily 联网搜索 API（https://api.tavily.com/search）。
// 用于让本地部署的 Qwen 在通用对话时检索最新/外部信息。
type TavilyClient struct {
	apiKey string
	http   *http.Client
}

// NewTavilyClient 构造 Tavily 客户端。
func NewTavilyClient(apiKey string) *TavilyClient {
	return &TavilyClient{
		apiKey: apiKey,
		http:   &http.Client{Timeout: 15 * time.Second},
	}
}

type tavilyRequest struct {
	ApiKey      string `json:"api_key"`
	Query       string `json:"query"`
	Topic       string `json:"topic,omitempty"`
	SearchDepth string `json:"search_depth,omitempty"`
	MaxResults  int    `json:"max_results,omitempty"`
	IncludeAnswer bool `json:"include_answer,omitempty"`
}

type tavilyResponse struct {
	Query   string `json:"query"`
	Answer  string `json:"answer,omitempty"`
	Results []struct {
		Title   string  `json:"title"`
		URL     string  `json:"url"`
		Content string  `json:"content"`
		Score   float64 `json:"score"`
	} `json:"results"`
}

// Search 执行一次联网检索，返回可直接喂给模型的「资料文本」（含来源链接提示）。
func (t *TavilyClient) Search(ctx context.Context, query string, maxResults int) (string, error) {
	query = strings.TrimSpace(query)
	if query == "" {
		return "", fmt.Errorf("搜索词为空")
	}
	if maxResults <= 0 {
		maxResults = 5
	}

	reqBody := tavilyRequest{
		ApiKey:       t.apiKey,
		Query:        query,
		Topic:        "general",
		SearchDepth:  "advanced",
		MaxResults:   maxResults,
		IncludeAnswer: true,
	}
	payload, err := json.Marshal(reqBody)
	if err != nil {
		return "", fmt.Errorf("序列化搜索请求失败: %w", err)
	}

	url := "https://api.tavily.com/search"
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(payload))
	if err != nil {
		return "", fmt.Errorf("构造搜索请求失败: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")

	start := time.Now()
	resp, err := t.http.Do(httpReq)
	if err != nil {
		logger.Error("[AI] Tavily 检索请求失败 (耗时 %s): %v", time.Since(start), err)
		return "", err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("读取搜索响应失败: %w", err)
	}
	if resp.StatusCode != http.StatusOK {
		logger.Error("[AI] Tavily 返回非 200 (耗时 %s) status=%d body=%s", time.Since(start), resp.StatusCode, string(body))
		return "", fmt.Errorf("Tavily 返回 %d: %s", resp.StatusCode, string(body))
	}

	var out tavilyResponse
	if err := json.Unmarshal(body, &out); err != nil {
		return "", fmt.Errorf("解析搜索响应失败: %w", err)
	}
	logger.Info("[AI] Tavily 检索完成 (耗时 %s) query=%s results=%d", time.Since(start), query, len(out.Results))
	return formatTavily(out), nil
}

// formatTavily 把检索结果渲染为模型可读的「资料文本」。
func formatTavily(out tavilyResponse) string {
	var b strings.Builder
	b.WriteString("以下为联网检索（Tavily）返回的资料，仅作事实依据（回答中无需罗列来源链接）：\n\n")
	if out.Answer != "" {
		b.WriteString("摘要：" + out.Answer + "\n\n")
	}
	if len(out.Results) == 0 {
		b.WriteString("(未检索到相关结果)\n")
		return b.String()
	}
	for i, r := range out.Results {
		b.WriteString(fmt.Sprintf("%d. %s\n   来源: %s\n   %s\n\n", i+1, r.Title, r.URL, r.Content))
	}
	return b.String()
}

// webSearchTool 定义暴露给 Ollama 的 web_search 工具（function calling）。
func webSearchTool() ollamaTool {
	return ollamaTool{
		Type: "function",
		Function: ollamaFunction{
			Name:        "web_search",
			Description: "使用互联网搜索引擎（Tavily）检索实时或外部信息（如最新新闻、汇率、天气、官方文档等）。当用户的问题需要最新/实时数据，或涉及你不确定的外部信息时调用。每次传入一个简洁明确的搜索关键词；查询实时类信息（例如天气、行情、赛事）时务必加上「今日 / 实时 / 当前 / latest」等限定词，避免搜到过时页面。",
			Parameters: map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"query": map[string]interface{}{
						"type":        "string",
						"description": "搜索关键词，简洁明确（中文或英文均可）。查实时数据请带「今日 / 实时」等限定，例如「南京今日天气 实时」。",
					},
				},
				"required": []string{"query"},
			},
		},
	}
}
