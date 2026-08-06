package nlq

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"whalecloud/go-webapp/internal/config"
)

// --- NewLLMClient / buildLLM：本地与云端 provider 选择 ---

func TestNewLLMClient_ProviderSelection(t *testing.T) {
	cases := []struct {
		name     string
		cfg      *config.Config
		wantType string // "" 表示期望 nil
		wantOn   bool
		wantErr  bool
	}{
		{
			name:     "nil 配置返回空客户端",
			cfg:      nil,
			wantType: "",
		},
		{
			name: "llm 段 provider=ollama 走本地",
			cfg: &config.Config{LLM: config.LLMConfig{
				Provider: "ollama", Model: "qwen2.5-coder:14b", Enabled: true,
			}},
			wantType: "*nlq.OllamaClient",
			wantOn:   true,
		},
		{
			name: "llm 段 provider=openai 走云端(DeepSeek)",
			cfg: &config.Config{LLM: config.LLMConfig{
				Provider: "openai", Model: "deepseek-v4-flash",
				BaseURL: "https://api.deepseek.com/v1", APIKey: "sk-x", Enabled: true,
			}},
			wantType: "*nlq.OpenAIClient",
			wantOn:   true,
		},
		{
			name: "provider 大小写与空格不敏感",
			cfg: &config.Config{LLM: config.LLMConfig{
				Provider: "  OpenAI ", Model: "qwen-plus",
				BaseURL: "https://dashscope.aliyuncs.com/compatible-mode/v1", Enabled: true,
			}},
			wantType: "*nlq.OpenAIClient",
			wantOn:   true,
		},
		{
			name: "openai 缺少 baseURL 报错",
			cfg: &config.Config{LLM: config.LLMConfig{
				Provider: "openai", Model: "deepseek-v4-flash", Enabled: true,
			}},
			wantErr: true,
		},
		{
			name: "未知 provider 报错",
			cfg: &config.Config{LLM: config.LLMConfig{
				Provider: "claude", Model: "x", Enabled: true,
			}},
			wantErr: true,
		},
		{
			name: "llm 段为空时回退旧 ollama 段（向后兼容）",
			cfg: &config.Config{Ollama: config.OllamaConfig{
				Enabled: true, BaseURL: "http://localhost:11434", Model: "qwen2.5:14b",
			}},
			wantType: "*nlq.OllamaClient",
			wantOn:   true,
		},
		{
			name:     "两段都未配置则不启用",
			cfg:      &config.Config{},
			wantType: "",
		},
		{
			name: "enabled=false 时客户端仍构造但不启用",
			cfg: &config.Config{LLM: config.LLMConfig{
				Provider: "ollama", Model: "qwen2.5:14b", Enabled: false,
			}},
			wantType: "*nlq.OllamaClient",
			wantOn:   false,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			cli, on, err := NewLLMClient(tc.cfg)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("期望报错，实际成功: client=%T", cli)
				}
				return
			}
			if err != nil {
				t.Fatalf("不应报错: %v", err)
			}
			if tc.wantType == "" {
				if cli != nil {
					t.Fatalf("期望 nil 客户端，实际 %T", cli)
				}
				return
			}
			if got := typeName(cli); got != tc.wantType {
				t.Fatalf("客户端类型 = %s, 期望 %s", got, tc.wantType)
			}
			if on != tc.wantOn {
				t.Fatalf("enabled = %v, 期望 %v", on, tc.wantOn)
			}
		})
	}
}

func TestNewLLMClient_FallbackWrapped(t *testing.T) {
	cfg := &config.Config{LLM: config.LLMConfig{
		Provider: "openai", Model: "deepseek-v4-flash",
		BaseURL: "https://api.deepseek.com/v1", APIKey: "sk-x", Enabled: true,
		Fallback: &config.LLMConfig{Provider: "ollama", Model: "qwen2.5:14b"},
	}}
	cli, on, err := NewLLMClient(cfg)
	if err != nil || !on {
		t.Fatalf("构造失败: err=%v enabled=%v", err, on)
	}
	fb, ok := cli.(*fallbackLLM)
	if !ok {
		t.Fatalf("期望被 fallbackLLM 包装，实际 %T", cli)
	}
	if typeName(fb.primary) != "*nlq.OpenAIClient" {
		t.Errorf("主模型类型 = %s, 期望 *nlq.OpenAIClient", typeName(fb.primary))
	}
	if typeName(fb.fallback) != "*nlq.OllamaClient" {
		t.Errorf("兜底模型类型 = %s, 期望 *nlq.OllamaClient", typeName(fb.fallback))
	}
}

func TestNewLLMClient_BadFallbackIgnored(t *testing.T) {
	// 兜底配置非法（未知 provider）时应忽略兜底，而不是让整个客户端构造失败。
	cfg := &config.Config{LLM: config.LLMConfig{
		Provider: "ollama", Model: "qwen2.5:14b", Enabled: true,
		Fallback: &config.LLMConfig{Provider: "不存在的厂商"},
	}}
	cli, on, err := NewLLMClient(cfg)
	if err != nil || !on {
		t.Fatalf("兜底非法不应导致构造失败: err=%v enabled=%v", err, on)
	}
	if typeName(cli) != "*nlq.OllamaClient" {
		t.Fatalf("期望退化为纯主模型 *nlq.OllamaClient，实际 %s", typeName(cli))
	}
}

// --- fallbackLLM：主模型失败自动降级 ---

// stubLLM 用于测试的假客户端：可控制返回值与错误，并记录调用次数。
type stubLLM struct {
	reply string
	err   error
	calls int
}

func (s *stubLLM) Chat(ctx context.Context, tag, system string, history []Message, user string, temperature float64) (string, error) {
	s.calls++
	return s.reply, s.err
}

func (s *stubLLM) ChatWithTools(ctx context.Context, tag, system string, msgs []Message, temperature float64, tools []Tool, maxTokens int) (Message, error) {
	s.calls++
	return Message{Role: "assistant", Content: s.reply}, s.err
}

func TestFallbackLLM_Degrade(t *testing.T) {
	primary := &stubLLM{err: context.DeadlineExceeded}
	backup := &stubLLM{reply: "兜底回答"}
	f := &fallbackLLM{primary: primary, fallback: backup}

	got, err := f.Chat(context.Background(), "t", "sys", nil, "问题", 0)
	if err != nil {
		t.Fatalf("降级后不应报错: %v", err)
	}
	if got != "兜底回答" {
		t.Errorf("Chat = %q, 期望 %q", got, "兜底回答")
	}
	if primary.calls != 1 || backup.calls != 1 {
		t.Errorf("调用次数 primary=%d backup=%d, 期望各 1 次", primary.calls, backup.calls)
	}

	msg, err := f.ChatWithTools(context.Background(), "t", "sys", nil, 0, nil, 0)
	if err != nil || msg.Content != "兜底回答" {
		t.Errorf("ChatWithTools 降级失败: msg=%+v err=%v", msg, err)
	}
}

func TestFallbackLLM_PrimaryOKNoDegrade(t *testing.T) {
	primary := &stubLLM{reply: "主模型回答"}
	backup := &stubLLM{reply: "兜底回答"}
	f := &fallbackLLM{primary: primary, fallback: backup}

	got, err := f.Chat(context.Background(), "t", "", nil, "问题", 0)
	if err != nil || got != "主模型回答" {
		t.Fatalf("主模型正常时不应降级: got=%q err=%v", got, err)
	}
	if backup.calls != 0 {
		t.Errorf("主模型成功时兜底不应被调用，实际调用 %d 次", backup.calls)
	}
}

// --- 消息格式转换：Ollama 的 arguments(map) <-> OpenAI 的 arguments(JSON 字符串) ---

func TestToOpenAIMessages_ArgumentsMarshaled(t *testing.T) {
	in := []Message{
		{Role: "system", Content: "sys"},
		{Role: "user", Content: "南京今天天气"},
		{Role: "assistant", ToolCalls: []ToolCall{{
			ID:       "call_0",
			Function: ToolCallFunction{Name: "web_search", Arguments: map[string]interface{}{"query": "南京 今日天气 实时"}},
		}}},
		{Role: "tool", ToolCallID: "call_0", Name: "web_search", Content: "资料..."},
	}
	out := toOpenAIMessages(in)
	if len(out) != 4 {
		t.Fatalf("消息条数 = %d, 期望 4", len(out))
	}

	tc := out[2].ToolCalls
	if len(tc) != 1 {
		t.Fatalf("tool_calls 条数 = %d, 期望 1", len(tc))
	}
	if tc[0].Type != "function" {
		t.Errorf("Type 未补默认值, 实际 %q", tc[0].Type)
	}
	// 关键：OpenAI 协议下 arguments 必须是 JSON 字符串，不能是对象
	var args map[string]string
	if err := json.Unmarshal([]byte(tc[0].Function.Arguments), &args); err != nil {
		t.Fatalf("arguments 不是合法 JSON 字符串: %q, err=%v", tc[0].Function.Arguments, err)
	}
	if args["query"] != "南京 今日天气 实时" {
		t.Errorf("arguments.query = %q", args["query"])
	}
	// tool 消息需保留 tool_call_id 与 name
	if out[3].ToolCallID != "call_0" || out[3].Name != "web_search" {
		t.Errorf("tool 消息字段丢失: %+v", out[3])
	}
}

func TestToOpenAIMessages_NilArguments(t *testing.T) {
	// 模型未给参数时应退化为 "{}"，避免发出非法 JSON 让服务端 400
	out := toOpenAIMessages([]Message{{Role: "assistant", ToolCalls: []ToolCall{{
		ID: "c1", Function: ToolCallFunction{Name: "web_search"},
	}}}})
	if got := out[0].ToolCalls[0].Function.Arguments; got != "{}" {
		t.Errorf("空 arguments = %q, 期望 \"{}\"", got)
	}
}

func TestToGenericMessage_ArgumentsUnmarshaled(t *testing.T) {
	oam := openAIMessage{
		Role: "assistant",
		ToolCalls: []openAIToolCall{{
			ID:       "call_abc",
			Function: openAIToolCallFunction{Name: "web_search", Arguments: `{"query":"上海 汇率 最新"}`},
		}},
	}
	msg := toGenericMessage(oam)
	if len(msg.ToolCalls) != 1 {
		t.Fatalf("tool_calls 条数 = %d, 期望 1", len(msg.ToolCalls))
	}
	call := msg.ToolCalls[0]
	if call.Type != "function" {
		t.Errorf("Type 未补默认值, 实际 %q", call.Type)
	}
	// 关键：反向转换后 service 层要能直接按 map 取参数
	q, _ := call.Function.Arguments["query"].(string)
	if q != "上海 汇率 最新" {
		t.Errorf("arguments[query] = %q, 期望 %q", q, "上海 汇率 最新")
	}
}

func TestToGenericMessage_BadArgumentsNotPanic(t *testing.T) {
	// 模型偶发返回非法 JSON 时应降级为空 map，不能 panic，也不能把 nil 传给下游
	msg := toGenericMessage(openAIMessage{
		Role:      "assistant",
		ToolCalls: []openAIToolCall{{ID: "c", Function: openAIToolCallFunction{Name: "web_search", Arguments: "{不是JSON"}}},
	})
	if msg.ToolCalls[0].Function.Arguments == nil {
		t.Fatal("非法 arguments 应降级为空 map，而非 nil")
	}
}

func TestToOpenAITools(t *testing.T) {
	if got := toOpenAITools(nil); got != nil {
		t.Errorf("空工具列表应返回 nil，实际 %+v", got)
	}
	out := toOpenAITools([]Tool{webSearchTool()})
	if len(out) != 1 || out[0].Function.Name != "web_search" {
		t.Fatalf("工具转换结果异常: %+v", out)
	}
	if out[0].Type != "function" {
		t.Errorf("Type = %q, 期望 function", out[0].Type)
	}
	if out[0].Function.Parameters == nil {
		t.Error("Parameters 丢失")
	}
}

// --- OpenAIClient 端到端（httptest 假服务端） ---

func TestOpenAIClient_Chat(t *testing.T) {
	var gotPath, gotAuth string
	var gotBody openAIChatReq

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		gotAuth = r.Header.Get("Authorization")
		raw, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(raw, &gotBody)
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"choices":[{"message":{"role":"assistant","content":"SELECT 1"},"finish_reason":"stop"}]}`)
	}))
	defer srv.Close()

	c := NewOpenAIClient(config.LLMConfig{
		Provider: "openai", BaseURL: srv.URL + "/v1", Model: "deepseek-v4-flash", APIKey: "sk-test", TimeoutSec: 10,
	})
	got, err := c.Chat(context.Background(), "genSQL", "你是SQL专家", []Message{{Role: "user", Content: "上一轮"}}, "查所有订单", 0)
	if err != nil {
		t.Fatalf("Chat 失败: %v", err)
	}
	if got != "SELECT 1" {
		t.Errorf("回复 = %q, 期望 %q", got, "SELECT 1")
	}
	if gotPath != "/v1/chat/completions" {
		t.Errorf("请求路径 = %q, 期望 /v1/chat/completions", gotPath)
	}
	if gotAuth != "Bearer sk-test" {
		t.Errorf("Authorization = %q", gotAuth)
	}
	if gotBody.Model != "deepseek-v4-flash" || gotBody.Stream {
		t.Errorf("请求体异常: model=%q stream=%v", gotBody.Model, gotBody.Stream)
	}
	// system / history / user 三段应按序拼装
	if len(gotBody.Messages) != 3 ||
		gotBody.Messages[0].Role != "system" ||
		gotBody.Messages[1].Content != "上一轮" ||
		gotBody.Messages[2].Content != "查所有订单" {
		t.Errorf("消息拼装顺序异常: %+v", gotBody.Messages)
	}
}

func TestOpenAIClient_ChatWithTools(t *testing.T) {
	var gotBody openAIChatReq
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(raw, &gotBody)
		_, _ = io.WriteString(w, `{"choices":[{"message":{"role":"assistant","content":"",
			"tool_calls":[{"id":"call_1","type":"function","function":{"name":"web_search","arguments":"{\"query\":\"南京天气\"}"}}]}}]}`)
	}))
	defer srv.Close()

	c := NewOpenAIClient(config.LLMConfig{BaseURL: srv.URL + "/v1", Model: "qwen-plus", TimeoutSec: 10})
	msg, err := c.ChatWithTools(context.Background(), "genericSearch", "sys",
		[]Message{{Role: "user", Content: "南京天气"}}, 0.7, []Tool{webSearchTool()}, 300)
	if err != nil {
		t.Fatalf("ChatWithTools 失败: %v", err)
	}
	if len(msg.ToolCalls) != 1 || msg.ToolCalls[0].Function.Name != "web_search" {
		t.Fatalf("未正确解析 tool_calls: %+v", msg.ToolCalls)
	}
	if q, _ := msg.ToolCalls[0].Function.Arguments["query"].(string); q != "南京天气" {
		t.Errorf("arguments 解析异常: %+v", msg.ToolCalls[0].Function.Arguments)
	}
	if gotBody.ToolChoice != "auto" || len(gotBody.Tools) != 1 {
		t.Errorf("tools 未正确下发: choice=%q tools=%d", gotBody.ToolChoice, len(gotBody.Tools))
	}
	if gotBody.MaxTokens != 300 {
		t.Errorf("max_tokens = %d, 期望 300", gotBody.MaxTokens)
	}
}

func TestOpenAIClient_ChatWithTools_NoToolsOmitsToolChoice(t *testing.T) {
	// 回归测试：总结轮以 tools=nil 调用 ChatWithTools 时，绝不能下发 tool_choice="auto"。
	// 否则 DeepSeek 等兼容实现会软失败（HTTP 200 但 content 为空），导致最终答案空白。
	var gotBody openAIChatReq
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(raw, &gotBody)
		_, _ = io.WriteString(w, `{"choices":[{"message":{"role":"assistant","content":"今天南京适合洗车：晴，气温 31℃，微风，无降水。"},"finish_reason":"stop"}]}`)
	}))
	defer srv.Close()

	c := NewOpenAIClient(config.LLMConfig{BaseURL: srv.URL + "/v1", Model: "deepseek-v4-flash", TimeoutSec: 10})
	msg, err := c.ChatWithTools(context.Background(), "genericAnswer", "sys",
		[]Message{{Role: "user", Content: "南京适合洗车吗"}}, 0.0, nil, 300)
	if err != nil {
		t.Fatalf("ChatWithTools(nil tools) 失败: %v", err)
	}
	if strings.TrimSpace(msg.Content) == "" {
		t.Fatal("空工具调用应正常返回 content，实际为空")
	}
	if gotBody.ToolChoice != "" {
		t.Errorf("空工具时不应下发 tool_choice，实际 = %q", gotBody.ToolChoice)
	}
	if gotBody.Tools != nil {
		t.Errorf("空工具时不应下发 tools，实际 = %+v", gotBody.Tools)
	}
	if gotBody.MaxTokens != 300 {
		t.Errorf("max_tokens = %d, 期望 300", gotBody.MaxTokens)
	}
}

func TestOpenAIClient_ErrorPaths(t *testing.T) {
	t.Run("非200返回错误", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = io.WriteString(w, `{"error":{"message":"Invalid API key"}}`)
		}))
		defer srv.Close()
		c := NewOpenAIClient(config.LLMConfig{BaseURL: srv.URL + "/v1", Model: "m", TimeoutSec: 5})
		if _, err := c.Chat(context.Background(), "t", "", nil, "hi", 0); err == nil {
			t.Fatal("401 时应返回错误")
		}
	})

	t.Run("业务error字段", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			_, _ = io.WriteString(w, `{"error":{"message":"insufficient balance"}}`)
		}))
		defer srv.Close()
		c := NewOpenAIClient(config.LLMConfig{BaseURL: srv.URL + "/v1", Model: "m", TimeoutSec: 5})
		_, err := c.Chat(context.Background(), "t", "", nil, "hi", 0)
		if err == nil || !strings.Contains(err.Error(), "insufficient balance") {
			t.Fatalf("应透出业务错误信息, 实际 err=%v", err)
		}
	})

	t.Run("空choices", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			_, _ = io.WriteString(w, `{"choices":[]}`)
		}))
		defer srv.Close()
		c := NewOpenAIClient(config.LLMConfig{BaseURL: srv.URL + "/v1", Model: "m", TimeoutSec: 5})
		if _, err := c.Chat(context.Background(), "t", "", nil, "hi", 0); err == nil {
			t.Fatal("空 choices 时应返回错误")
		}
	})
}

func TestNewOpenAIClient_TrimsTrailingSlash(t *testing.T) {
	c := NewOpenAIClient(config.LLMConfig{BaseURL: "https://api.deepseek.com/v1/", Model: "m"})
	if c.baseURL != "https://api.deepseek.com/v1" {
		t.Errorf("baseURL = %q, 期望去掉尾部斜杠", c.baseURL)
	}
	// 未配置超时应有默认值，避免 http.Client 永不超时
	if c.http.Timeout <= 0 {
		t.Error("未配置 timeoutSec 时应使用默认超时")
	}
}

// typeName 返回接口动态类型名（用于断言构造出的具体客户端实现）。
func typeName(v interface{}) string {
	if v == nil {
		return ""
	}
	return fmt.Sprintf("%T", v)
}
