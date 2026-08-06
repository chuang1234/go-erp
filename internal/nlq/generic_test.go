package nlq

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
)

// summaryStub 按 tag 返回可控内容的桩客户端，用于驱动 chatGenericWithSearch 的分支。
// 关键：记录 genericAnswer 是否走了 ChatWithTools（修复后总结轮必须走 Chat，绝不应走 ChatWithTools）。
type summaryStub struct {
	answerReply            string // 传给 genericAnswer(Chat) 的回复；空串模拟 DeepSeek 总结轮空返回
	usedChatToolsForAnswer bool   // 若 genericAnswer 走了 ChatWithTools 则置位（不应发生）
}

func (s *summaryStub) Chat(ctx context.Context, tag, system string, history []Message, user string, temperature float64) (string, error) {
	switch tag {
	case "genericAnswer":
		return s.answerReply, nil
	case "generic":
		return "本地知识兜底：" + user, nil
	default:
		return "默认回答", nil
	}
}

func (s *summaryStub) ChatWithTools(ctx context.Context, tag, system string, msgs []Message, temperature float64, tools []Tool, maxTokens int) (Message, error) {
	if tag == "genericAnswer" {
		s.usedChatToolsForAnswer = true
		return Message{Role: "assistant", Content: "WRONG_TOOL_PATH"}, nil
	}
	if tag == "genericSearch" {
		// 首轮决定不联网（返回纯文本、不调工具）→ 触发强制检索分支
		return Message{Role: "assistant", Content: "我先不联网搜索"}, nil
	}
	return Message{Role: "assistant", Content: "ok"}, nil
}

// fakeTavilyTransport 拦截任何 HTTP 请求，返回一条非空检索结果，使 Tavily.Search 产出资料文本。
type fakeTavilyTransport struct{}

func (fakeTavilyTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	resp := tavilyResponse{
		Query:  "q",
		Answer: "晴，31℃，微风，无降水。",
		Results: []struct {
			Title   string  `json:"title"`
			URL     string  `json:"url"`
			Content string  `json:"content"`
			Score   float64 `json:"score"`
		}{
			{Title: "南京天气", URL: "https://example.com", Content: "南京今日晴，气温31℃，微风，无降水。"},
		},
	}
	body, _ := json.Marshal(resp)
	return &http.Response{
		StatusCode: 200,
		Body:       io.NopCloser(bytes.NewReader(body)),
		Header:     http.Header{"Content-Type": []string{"application/json"}},
	}, nil
}

func newFakeTavily() *TavilyClient {
	c := &TavilyClient{apiKey: "x", http: &http.Client{}}
	c.http.Transport = fakeTavilyTransport{}
	return c
}

// TestChatGenericWithSearch_SummaryUsesChatPath 回归测试：
// 总结轮本就不传工具，必须走 Chat 纯文本路径（与 genSQL/selfCheck/summarize 一致，已验证对 DeepSeek 稳定返回 content）。
// 此前用 ChatWithTools(..., nil, 300) 在空工具下对 DeepSeek V4-Flash 偶发空返回。
func TestChatGenericWithSearch_SummaryUsesChatPath(t *testing.T) {
	stub := &summaryStub{answerReply: "李白最长的是《经乱离后天恩流夜郎忆旧游书怀赠江夏韦太守良宰》，约 830 字。"}
	svc := &Service{llm: stub, tavily: newFakeTavily()}
	ans, err := svc.chatGenericWithSearch(context.Background(), "李白最长的诗是什么", nil)
	if err != nil {
		t.Fatalf("不应报错: %v", err)
	}
	if stub.usedChatToolsForAnswer {
		t.Error("总结轮不应走 ChatWithTools，应走 Chat 纯文本路径")
	}
	if !strings.Contains(ans, "李白最长") {
		t.Errorf("总结轮未拿到 Chat 返回的 content，answer=%q", ans)
	}
}

// TestChatGenericWithSearch_SummaryEmptyFallsBack 回归测试：
// 即便总结轮模型返回空 content（旧路径的 bug 复现），也必须降级到 chatGeneric 给出非空答案，
// 绝不能把空串透传给用户。
func TestChatGenericWithSearch_SummaryEmptyFallsBack(t *testing.T) {
	stub := &summaryStub{answerReply: ""} // 模拟 DeepSeek 总结轮空返回
	svc := &Service{llm: stub, tavily: newFakeTavily()}
	ans, err := svc.chatGenericWithSearch(context.Background(), "南京今天适合洗车吗", nil)
	if err != nil {
		t.Fatalf("不应报错: %v", err)
	}
	if strings.TrimSpace(ans) == "" {
		t.Fatal("总结轮空返回时应降级到 chatGeneric 给出非空答案，实际为空")
	}
	if !strings.Contains(ans, "本地知识兜底") {
		t.Errorf("未走到 chatGeneric 兜底，answer=%q", ans)
	}
}
