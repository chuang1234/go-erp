package nlq

import (
	"strings"
	"testing"
)

func TestFormatTavily(t *testing.T) {
	out := tavilyResponse{
		Query:  "今日美元汇率",
		Answer: "1 美元约等于 7.2 人民币",
		Results: []struct {
			Title   string  `json:"title"`
			URL     string  `json:"url"`
			Content string  `json:"content"`
			Score   float64 `json:"score"`
		}{
			{Title: "汇率网", URL: "https://example.com/rate", Content: "今日美元兑人民币..."},
		},
	}
	s := formatTavily(out)
	if !strings.Contains(s, "1 美元约等于 7.2 人民币") {
		t.Fatalf("应包含摘要: %q", s)
	}
	if !strings.Contains(s, "汇率网") || !strings.Contains(s, "https://example.com/rate") {
		t.Fatalf("应包含标题与来源链接: %q", s)
	}
	if !strings.Contains(s, "联网检索（Tavily）") {
		t.Fatalf("应标注检索来源: %q", s)
	}
}

func TestFormatTavilyEmpty(t *testing.T) {
	s := formatTavily(tavilyResponse{Query: "x"})
	if !strings.Contains(s, "未检索到相关结果") {
		t.Fatalf("空结果应提示未检索到: %q", s)
	}
}

func TestWebSearchTool(t *testing.T) {
	tool := webSearchTool()
	if tool.Type != "function" {
		t.Fatalf("工具类型应为 function, got %q", tool.Type)
	}
	if tool.Function.Name != "web_search" {
		t.Fatalf("工具名应为 web_search, got %q", tool.Function.Name)
	}
	props, ok := tool.Function.Parameters["properties"].(map[string]interface{})
	if !ok {
		t.Fatalf("缺少 properties")
	}
	if _, ok := props["query"]; !ok {
		t.Fatalf("缺少 query 参数")
	}
	req, ok := tool.Function.Parameters["required"].([]string)
	if !ok || len(req) != 1 || req[0] != "query" {
		t.Fatalf("required 应仅为 [query], got %v", tool.Function.Parameters["required"])
	}
}
