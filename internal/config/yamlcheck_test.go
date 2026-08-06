package config

import "testing"

// TestLoadRealConfigYAML 校验仓库中的 configs/config.yaml 能被正确解析，
// 防止手工编辑 llm 段时写出非法 YAML 或字段名笔误导致启动才发现。
func TestLoadRealConfigYAML(t *testing.T) {
	cfg, err := Load("../../configs/config.yaml")
	if err != nil {
		t.Fatalf("解析 configs/config.yaml 失败: %v", err)
	}
	if cfg.LLM.Provider == "" {
		t.Fatal("llm.provider 未解析到，检查 yaml 缩进或字段名")
	}
	if cfg.LLM.Model == "" {
		t.Error("llm.model 为空")
	}
	t.Logf("llm: provider=%s model=%s baseURL=%s enabled=%v timeout=%d fallback=%v",
		cfg.LLM.Provider, cfg.LLM.Model, cfg.LLM.BaseURL, cfg.LLM.Enabled, cfg.LLM.TimeoutSec, cfg.LLM.Fallback != nil)
}
