package nlq

import (
	"context"
	"fmt"
	"strings"

	"whalecloud/go-webapp/internal/config"
	"whalecloud/go-webapp/pkg/logger"
)

// LLM 统一大模型客户端接口：本地 Ollama 与云端 OpenAI 兼容（DeepSeek / 通义千问 / 等主流模型）均实现。
// 这样 service 层只需依赖该接口，无需关心底层是本地还是云端。
type LLM interface {
	// Chat 发送一次纯文本对话，返回模型回复文本。
	Chat(ctx context.Context, tag, system string, history []Message, user string, temperature float64) (string, error)
	// ChatWithTools 发送支持 function calling 的对话，返回完整 assistant 消息（含可能的 ToolCalls）。
	ChatWithTools(ctx context.Context, tag, system string, msgs []Message, temperature float64, tools []Tool, maxTokens int) (Message, error)
}

// fallbackLLM 把主模型与兜底模型包装成一个 LLM：
// 任一方法在主模型出错（网络不可达 / 超时）时自动改用兜底模型，实现「云端为主、本地兜底」的降级。
// 仅用于基础设施降级；模型正常返回但内容有误（如 SQL 列名幻觉）不会触发——逻辑层重试由 correctSQL 负责。
type fallbackLLM struct {
	primary  LLM
	fallback LLM
}

func (f *fallbackLLM) Chat(ctx context.Context, tag, system string, history []Message, user string, temperature float64) (string, error) {
	out, err := f.primary.Chat(ctx, tag, system, history, user, temperature)
	if err != nil && f.fallback != nil {
		logger.Warn("[AI] 主模型调用失败，降级到兜底模型: %v", err)
		return f.fallback.Chat(ctx, tag, system, history, user, temperature)
	}
	return out, err
}

func (f *fallbackLLM) ChatWithTools(ctx context.Context, tag, system string, msgs []Message, temperature float64, tools []Tool, maxTokens int) (Message, error) {
	out, err := f.primary.ChatWithTools(ctx, tag, system, msgs, temperature, tools, maxTokens)
	if err != nil && f.fallback != nil {
		logger.Warn("[AI] 主模型调用失败，降级到兜底模型: %v", err)
		return f.fallback.ChatWithTools(ctx, tag, system, msgs, temperature, tools, maxTokens)
	}
	return out, err
}

// NewLLMClient 依据配置构造统一 LLM 客户端（已内置兜底包装）。
// 优先级：若配置了 llm 段（provider 非空）则以 llm 段为准；否则回退到 ollama 段（向后兼容旧配置）。
// 返回：(客户端, 是否启用, error)。
func NewLLMClient(cfg *config.Config) (LLM, bool, error) {
	if cfg == nil {
		return nil, false, nil
	}
	if cfg.LLM.Provider != "" {
		primary, err := buildLLM(cfg.LLM)
		if err != nil {
			return nil, false, err
		}
		var fb LLM
		if cfg.LLM.Fallback != nil {
			if f, e := buildLLM(*cfg.LLM.Fallback); e == nil {
				fb = f
			} else {
				logger.Warn("[AI] 兜底模型构造失败，忽略兜底: %v", e)
			}
		}
		if fb != nil {
			return &fallbackLLM{primary: primary, fallback: fb}, cfg.LLM.Enabled, nil
		}
		return primary, cfg.LLM.Enabled, nil
	}
	// 兼容旧配置：仅配置 ollama 段时，按本地 Ollama 构造。
	if cfg.Ollama.Model != "" || cfg.Ollama.Enabled {
		return NewOllamaClient(cfg.Ollama), cfg.Ollama.Enabled, nil
	}
	return nil, false, nil
}

// buildLLM 根据单个 LLMConfig 构造对应的客户端实现。
func buildLLM(c config.LLMConfig) (LLM, error) {
	switch strings.ToLower(strings.TrimSpace(c.Provider)) {
	case "ollama":
		base := c.BaseURL
		if base == "" {
			base = "http://localhost:11434"
		}
		return NewOllamaClient(config.OllamaConfig{
			BaseURL:    base,
			Model:      c.Model,
			TimeoutSec: c.TimeoutSec,
		}), nil
	case "openai":
		if c.BaseURL == "" {
			return nil, fmt.Errorf("openai provider 需要配置 baseURL（如 https://api.deepseek.com/v1 或 http://localhost:11434/v1）")
		}
		return NewOpenAIClient(c), nil
	default:
		return nil, fmt.Errorf("未知 llm.provider: %q（支持 ollama / openai）", c.Provider)
	}
}
