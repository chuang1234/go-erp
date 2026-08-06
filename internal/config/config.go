package config

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"

	"gopkg.in/yaml.v3"
)

// Config 全局配置
type Config struct {
	Server   ServerConfig   `yaml:"server"`
	Database DatabaseConfig `yaml:"database"`
	JWT      JWTConfig      `yaml:"jwt"`
	Log      LogConfig      `yaml:"log"`
	Ollama   OllamaConfig   `yaml:"ollama"` // 本地大模型（Ollama）配置（向后兼容；当配置了 llm 段时以 llm 为准）
	LLM      LLMConfig      `yaml:"llm"`    // 统一大模型客户端配置：本地 Ollama 或云端 OpenAI 兼容（DeepSeek / 通义千问 / 等）
	NLQ      NLQConfig      `yaml:"nlq"`    // 自然语言问数（智能问数）配置
}

// OllamaConfig 本地大模型配置（用于智能问数 / NLQ）
type OllamaConfig struct {
	Enabled    bool   `yaml:"enabled"`    // 是否启用 Ollama 调用
	BaseURL    string `yaml:"baseURL"`    // Ollama HTTP API 地址，默认 http://localhost:11434
	Model      string `yaml:"model"`      // 模型名，如 qwen2.5:7b / qwen2.5-coder:14b
	TimeoutSec int    `yaml:"timeoutSec"` // 单次请求超时（秒）
}

// LLMConfig 统一大模型客户端配置：可走本地 Ollama，或云端 OpenAI 兼容（DeepSeek / 通义千问 / 等主流模型）。
//
//   - provider: "ollama" 使用 Ollama 原生 /api/chat 接口；baseURL 默认 http://localhost:11434
//   - provider: "openai" 使用 OpenAI 兼容 /v1/chat/completions 接口；baseURL 填完整前缀，例如：
//     DeepSeek   -> https://api.deepseek.com/v1
//     通义千问   -> https://dashscope.aliyuncs.com/compatible-mode/v1
//     本地Ollama -> http://localhost:11434/v1（Ollama 的 OpenAI 兼容模式）
//
// 配置 llm 段后优先于 ollama 段。Fallback 可选：主模型不可达（网络/超时）时自动降级到兜底模型，
// 例如云端 DeepSeek 为主、本地 Ollama 兜底，实现「云端优先、本地保底」。
type LLMConfig struct {
	Provider   string     `yaml:"provider"`   // ollama | openai
	Model      string     `yaml:"model"`      // 模型名（ollama: qwen2.5-coder:14b；openai: deepseek-v4-flash / qwen-plus 等）
	BaseURL    string     `yaml:"baseURL"`    // openai provider 需填；ollama 可省略（默认 localhost:11434）
	APIKey     string     `yaml:"apiKey"`     // 云端模型必填；本地 Ollama 可留空
	TimeoutSec int        `yaml:"timeoutSec"` // 单次请求超时（秒），默认 120
	Enabled    bool       `yaml:"enabled"`    // 是否启用该大模型客户端
	Fallback   *LLMConfig `yaml:"fallback"`   // 可选兜底模型（主模型不可达时降级）
}

// NLQConfig 智能问数（自然语言 → SQL → 分析）配置
type NLQConfig struct {
	Enabled      bool   `yaml:"enabled"`      // 是否开放 /api/v1/nlq 端点
	MaxRows      int    `yaml:"maxRows"`      // 单次查询结果截断行数（防大结果集拖垮库）
	AllowFreeSQL bool   `yaml:"allowFreeSQL"` // 模板未命中时，是否允许模型自由生成 SQL 并执行（阶段2，默认 true）
	UseTemplates *bool  `yaml:"useTemplates"` // 是否启用查询模板路由（默认 true；关掉则直接走自由 SQL）
	TavilyAPIKey string `yaml:"tavilyApiKey"` // Tavily 联网搜索 API Key；配置后通用对话可联网检索最新/外部信息
	WebSearch    bool   `yaml:"webSearch"`    // 是否启用联网搜索（需同时配置 tavilyApiKey 才生效）
}

// TemplatesEnabled 是否启用查询模板路由。未配置（nil）时默认 true。
func (n NLQConfig) TemplatesEnabled() bool {
	return n.UseTemplates == nil || *n.UseTemplates
}

// JWTConfig 令牌配置
// 字段可在环境变量覆盖（JWT_SECRET 优先级最高）。
type JWTConfig struct {
	Secret     string `yaml:"secret"`     // 签名密钥（生产务必修改）
	AccessExp  int    `yaml:"accessExp"`  // 访问令牌有效期（小时），默认 2
	RefreshExp int    `yaml:"refreshExp"` // 刷新令牌有效期（小时），默认 168（7 天）
}

type ServerConfig struct {
	Port int    `yaml:"port"`
	Mode string `yaml:"mode"`
}

// DatabaseConfig 数据库配置
// 字段说明（均可在环境变量中覆盖，环境变量优先级高于 yaml）：
//
//	DB_HOST     主机，默认 localhost
//	DB_PORT     端口，默认 3306（mysql）
//	DB_USER     用户名
//	DB_PASSWORD 密码
//	DB_NAME     数据库名
//
// 也可直接填写 dsn 字段，优先级最高，设置后忽略上面所有结构化字段。
type DatabaseConfig struct {
	Driver   string `yaml:"driver"` // mysql | postgres
	Host     string `yaml:"host"`
	Port     int    `yaml:"port"`
	User     string `yaml:"user"`
	Password string `yaml:"password"`
	Name     string `yaml:"name"`
	DSN      string `yaml:"dsn"` // 直接 DSN（设置后忽略上面字段）
}

type LogConfig struct {
	Level  string `yaml:"level"`
	Format string `yaml:"format"`
	Output string `yaml:"output"`
}

// Load 从指定路径加载配置文件
func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("读取配置文件失败: %w", err)
	}

	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("解析配置文件失败: %w", err)
	}

	// 设置默认值
	if cfg.Server.Port == 0 {
		cfg.Server.Port = 8080
	}
	if cfg.Server.Mode == "" {
		cfg.Server.Mode = "debug"
	}
	if cfg.Database.Driver != "" && cfg.Database.Port == 0 {
		cfg.Database.Port = 3306
	}
	if cfg.JWT.Secret == "" {
		cfg.JWT.Secret = "erp-secret-change-me"
	}
	if cfg.JWT.AccessExp == 0 {
		cfg.JWT.AccessExp = 2
	}
	if cfg.JWT.RefreshExp == 0 {
		cfg.JWT.RefreshExp = 168
	}

	// 智能问数 / Ollama 默认值
	if cfg.Ollama.BaseURL == "" {
		cfg.Ollama.BaseURL = "http://localhost:11434"
	}
	if cfg.Ollama.Model == "" {
		cfg.Ollama.Model = "qwen2.5:7b"
	}
	if cfg.Ollama.TimeoutSec == 0 {
		cfg.Ollama.TimeoutSec = 120
	}
	if cfg.NLQ.MaxRows == 0 {
		cfg.NLQ.MaxRows = 200
	}

	// 环境变量覆盖（优先级高于 yaml）
	cfg.Database.LoadFromEnv()
	cfg.JWT.LoadFromEnv()
	cfg.Ollama.LoadFromEnv()
	cfg.NLQ.LoadFromEnv()
	cfg.LLM.LoadFromEnv()

	return &cfg, nil
}

// LoadFromEnv 用环境变量覆盖 JWT 配置
func (j *JWTConfig) LoadFromEnv() {
	if v := os.Getenv("JWT_SECRET"); v != "" {
		j.Secret = v
	}
	if v := os.Getenv("JWT_ACCESS_EXP"); v != "" {
		if h, err := strconv.Atoi(v); err == nil {
			j.AccessExp = h
		}
	}
	if v := os.Getenv("JWT_REFRESH_EXP"); v != "" {
		if h, err := strconv.Atoi(v); err == nil {
			j.RefreshExp = h
		}
	}
}

// LoadFromEnv 用环境变量覆盖数据库配置
func (d *DatabaseConfig) LoadFromEnv() {
	if v := os.Getenv("DB_HOST"); v != "" {
		d.Host = v
	}
	if v := os.Getenv("DB_PORT"); v != "" {
		if p, err := strconv.Atoi(v); err == nil {
			d.Port = p
		}
	}
	if v := os.Getenv("DB_USER"); v != "" {
		d.User = v
	}
	if v := os.Getenv("DB_PASSWORD"); v != "" {
		d.Password = v
	}
	if v := os.Getenv("DB_NAME"); v != "" {
		d.Name = v
	}
}

// LoadFromEnv 用环境变量覆盖 Ollama 配置
func (o *OllamaConfig) LoadFromEnv() {
	if v := os.Getenv("OLLAMA_BASE_URL"); v != "" {
		o.BaseURL = v
	}
	if v := os.Getenv("OLLAMA_MODEL"); v != "" {
		o.Model = v
	}
	if v := os.Getenv("OLLAMA_ENABLED"); v != "" {
		o.Enabled = v == "true" || v == "1"
	}
}

// LoadFromEnv 用环境变量覆盖统一 LLM 配置（仅覆盖主配置，不含 fallback）
func (l *LLMConfig) LoadFromEnv() {
	if v := os.Getenv("LLM_PROVIDER"); v != "" {
		l.Provider = v
	}
	if v := os.Getenv("LLM_MODEL"); v != "" {
		l.Model = v
	}
	if v := os.Getenv("LLM_BASE_URL"); v != "" {
		l.BaseURL = v
	}
	if v := os.Getenv("LLM_API_KEY"); v != "" {
		l.APIKey = v
	}
	if v := os.Getenv("LLM_ENABLED"); v != "" {
		l.Enabled = v == "true" || v == "1"
	}
}

// LoadFromEnv 用环境变量覆盖智能问数配置
func (n *NLQConfig) LoadFromEnv() {
	if v := os.Getenv("NLQ_ALLOW_FREE_SQL"); v != "" {
		n.AllowFreeSQL = v == "true" || v == "1"
	}
	if v := os.Getenv("NLQ_USE_TEMPLATES"); v != "" {
		b := v == "true" || v == "1"
		n.UseTemplates = &b
	}
	if v := os.Getenv("TAVILY_API_KEY"); v != "" {
		n.TavilyAPIKey = v
	}
	if v := os.Getenv("NLQ_WEB_SEARCH"); v != "" {
		n.WebSearch = v == "true" || v == "1"
	}
}

// DSNString 根据驱动拼接连接串
func (d DatabaseConfig) DSNString() string {
	if d.DSN != "" {
		return d.DSN
	}
	switch d.Driver {
	case "mysql":
		// 注意：go-sql-driver 解析 DSN 时密码是原样取用的（不解码），
		// 这里必须传原始密码，绝不要对它做 url.QueryEscape，否则会认证失败。
		// 驱动内部靠“最后一个 / 之前的最后一个 @”来切分 auth 与地址，
		// 因此密码里含 @ 也能正确识别。
		return fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=utf8mb4&parseTime=True&loc=Local",
			d.User, d.Password, d.Host, d.Port, d.Name)
	case "postgres":
		return fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=disable",
			d.Host, d.Port, d.User, d.Password, d.Name)
	default:
		return ""
	}
}

// LoadDefault 加载默认配置（configs/config.yaml）
func LoadDefault() (*Config, error) {
	return Load(filepath.Join("configs", "config.yaml"))
}
