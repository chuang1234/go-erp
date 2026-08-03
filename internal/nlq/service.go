package nlq

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"whalecloud/go-webapp/internal/config"

	"gorm.io/gorm"
)

// Service 智能问数编排服务。
type Service struct {
	ollama        *OllamaClient
	db            *gorm.DB
	cfg           config.NLQConfig
	ollamaEnabled bool
}

// NewService 构造 Service。ollama 为 nil 或 ollamaEnabled=false 时，Ask 会返回友好错误。
func NewService(ollama *OllamaClient, db *gorm.DB, cfg config.NLQConfig, ollamaEnabled bool) *Service {
	return &Service{ollama: ollama, db: db, cfg: cfg, ollamaEnabled: ollamaEnabled}
}

// AskRequest 问数请求。
type AskRequest struct {
	Question string     `json:"question" binding:"required"`
	History  []ChatTurn `json:"history,omitempty"` // 历史对话（用于多轮上下文），不含当前问题
}

// ChatTurn 单轮对话（角色须为 user / assistant），用于把历史记录作为上下文传给模型。
type ChatTurn struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// maxContextTurns 送入模型的上下文轮数上限（超出只保留最近的部分）。
const maxContextTurns = 20

// turnsToMessages 把历史对话转成 Ollama 消息格式并截断到最近 maxContextTurns 轮。
func turnsToMessages(history []ChatTurn) []ollamaMessage {
	if len(history) > maxContextTurns {
		history = history[len(history)-maxContextTurns:]
	}
	msgs := make([]ollamaMessage, 0, len(history))
	for _, h := range history {
		role := h.Role
		if role != "user" && role != "assistant" {
			role = "user"
		}
		msgs = append(msgs, ollamaMessage{Role: role, Content: strings.TrimSpace(h.Content)})
	}
	return msgs
}

// AskResult 问数结果。
type AskResult struct {
	Question   string                   `json:"question"`
	TemplateID string                   `json:"templateId"`
	SQL        string                   `json:"sql"`
	Columns    []string                 `json:"columns"`
	Rows       []map[string]interface{} `json:"rows"`
	Answer     string                   `json:"answer"`
	Note       string                   `json:"note,omitempty"`
}

// Ask 执行一次自然语言问数：路由选模板 → 只读执行 → 模型汇总。
// history 为历史对话（多轮上下文），即使来自持久化记录也会一并交给模型。
func (s *Service) Ask(ctx context.Context, tenantID int64, question string, history []ChatTurn) (*AskResult, error) {
	if s.db == nil {
		return nil, fmt.Errorf("当前为内存模式，不支持智能问数（需配置真实数据库）")
	}
	if !s.ollamaEnabled || s.ollama == nil {
		return nil, fmt.Errorf("Ollama 未启用（请在配置中开启 ollama.enabled 并启动 Ollama 服务）")
	}

	// 路由：根据开关决定是「先模板后自由 SQL」还是「直接自由 SQL」
	if s.cfg.TemplatesEnabled() {
		// 1) 让模型选择模板并填参数
		choice, err := s.chooseTemplate(ctx, question)
		if err != nil {
			return nil, err
		}

		// 2) 校验模板是否存在；命中则执行模板
		tpl, ok := GetTemplate(choice.Template)
		if ok {
			return s.runTemplate(ctx, tenantID, question, tpl, choice.Params, history)
		}

		// 3) 模板未命中：看是否允许自由 SQL 兜底（阶段2）
		if !s.cfg.AllowFreeSQL {
			return s.fallbackToGeneric(ctx, question,
				"暂未匹配到可执行的查询模板，且当前未开启自由 SQL 生成。请换个问法（如：本月销售额、库存预警、销量 Top10、各仓库库存），或询问其它与 ERP 相关的问题。", history), nil
		}
		return s.askFreeSQL(ctx, tenantID, question, history)
	}

	// 不使用查询模板：直接走自由 SQL（阶段2）；若自由 SQL 也关闭则转通用对话
	if !s.cfg.AllowFreeSQL {
		return s.fallbackToGeneric(ctx, question,
			"当前未启用查询模板，也未开启自由 SQL 生成，无法回答该问题。请开启 nlq.useTemplates 或 nlq.allowFreeSQL 后重试。", history), nil
	}
	return s.askFreeSQL(ctx, tenantID, question, history)
}

// runTemplate 执行匹配到的查询模板（只读、租户隔离、模型汇总）。
func (s *Service) runTemplate(ctx context.Context, tenantID int64, question string, tpl QueryTemplate, rawParams map[string]interface{}, history []ChatTurn) (*AskResult, error) {
	// 参数 coercion
	params, err := CoerceParams(tpl, rawParams)
	if err != nil {
		return nil, fmt.Errorf("参数解析失败: %w", err)
	}

	// 只读执行（tenant_id 由系统注入，绝不依赖模型）
	args := BuildArgs(tpl, tenantID, params)
	var rows []map[string]interface{}
	if err := s.db.Raw(tpl.SQL, args...).Scan(&rows).Error; err != nil {
		return nil, fmt.Errorf("查询执行失败: %w", err)
	}
	rows = normalizeRows(rows)
	// 防御性截断
	if len(rows) > s.cfg.MaxRows {
		rows = rows[:s.cfg.MaxRows]
	}

	// 模型汇总（带多轮上下文）
	answer, err := s.summarize(ctx, question, tpl, rows, history)
	if err != nil {
		return nil, err
	}

	cols := columnsOf(rows)
	return &AskResult{
		Question:   question,
		TemplateID: tpl.ID,
		SQL:        tpl.SQL,
		Columns:    cols,
		Rows:       rows,
		Answer:     answer,
	}, nil
}

// freeSQLMaxAttempts 自由 SQL 生成的最大尝试次数（首次生成 + 1 次自我修正）。
const freeSQLMaxAttempts = 2

// askFreeSQL 阶段2：模板未命中时，把表模型交给模型生成只读 SQL，经安全校验后执行并汇总。
// 若生成的 SQL 未通过安全校验，会把错误原因与错误 SQL 反馈给模型做一次自我修正（最多 freeSQLMaxAttempts 次）；
// 仍失败时再转交通用 AI 对话，避免直接把「多语句/CTE/幻觉表」这类问题暴露给用户或静默兜底。
func (s *Service) askFreeSQL(ctx context.Context, tenantID int64, question string, history []ChatTurn) (*AskResult, error) {
	var lastErr error
	var lastSQL string
	for attempt := 0; attempt < freeSQLMaxAttempts; attempt++ {
		var genSQL string
		var gerr error
		if attempt == 0 {
			genSQL, gerr = s.GenerateSQL(ctx, question, history)
		} else {
			genSQL, gerr = s.correctSQL(ctx, question, lastSQL, lastErr.Error(), history)
		}
		if gerr != nil {
			return nil, fmt.Errorf("AI 生成 SQL 失败: %w", gerr)
		}
		lastSQL = genSQL
		finalSQL, args, verr := ValidateFreeSQL(genSQL, tenantID, s.cfg.MaxRows)
		if verr == nil {
			return s.runFreeSQL(ctx, tenantID, question, finalSQL, args, history)
		}
		lastErr = verr
	}
	// 多次尝试仍无法安全生成 → 转交通用 AI 对话
	return s.fallbackToGeneric(ctx, question,
		"无法安全地生成查询："+lastErr.Error()+"。请换种问法，或询问其它与 ERP 相关的问题。", history), nil
}

// runFreeSQL 执行已通过校验的自由 SQL 并让模型汇总，返回结果（执行失败时转通用对话兜底）。
func (s *Service) runFreeSQL(ctx context.Context, tenantID int64, question, finalSQL string, args []interface{}, history []ChatTurn) (*AskResult, error) {
	var rows []map[string]interface{}
	if derr := s.db.Raw(finalSQL, args...).Scan(&rows).Error; derr != nil {
		// 查询执行失败（字段名/语法问题等）→ 转交通用 AI 对话
		return s.fallbackToGeneric(ctx, question,
			"查询执行失败（可能是字段名或语法问题），请换种问法，或直接询问我其它问题。", history), nil
	}
	rows = normalizeRows(rows)
	if len(rows) > s.cfg.MaxRows {
		rows = rows[:s.cfg.MaxRows]
	}
	answer, aerr := s.summarize(ctx, question, QueryTemplate{ID: "free_sql", SQL: finalSQL}, rows, history)
	if aerr != nil {
		return nil, aerr
	}
	return &AskResult{
		Question:   question,
		TemplateID: "free_sql",
		SQL:        finalSQL,
		Columns:    columnsOf(rows),
		Rows:       rows,
		Answer:     answer,
		Note:       "free_sql",
	}, nil
}

// templateChoice 模型返回的路由选择。
type templateChoice struct {
	Template string                 `json:"template"`
	Params   map[string]interface{} `json:"params"`
}

func (s *Service) chooseTemplate(ctx context.Context, question string) (*templateChoice, error) {
	system := fmt.Sprintf(chooseSystemPrompt, catalogText())
	raw, err := s.ollama.Chat(ctx, system, nil, question, 0.1)
	if err != nil {
		return nil, err
	}
	choice, err := extractChoice(raw)
	if err != nil {
		return nil, fmt.Errorf("模型未返回有效模板选择: %w", err)
	}
	return choice, nil
}

func (s *Service) summarize(ctx context.Context, question string, tpl QueryTemplate, rows []map[string]interface{}, history []ChatTurn) (string, error) {
	table := buildResultTable(rows, 50)
	prompt := fmt.Sprintf(summarizeSystemPrompt, question, table)
	answer, err := s.ollama.Chat(ctx, "", turnsToMessages(history), prompt, 0.3)
	if err != nil {
		return "", err
	}
	answer = strings.TrimSpace(answer)
	if answer == "" {
		answer = "暂无相关数据。"
	}
	return answer, nil
}

// extractChoice 从模型回复中抽取第一个 JSON 对象并解析。
func extractChoice(s string) (*templateChoice, error) {
	start := strings.Index(s, "{")
	end := strings.LastIndex(s, "}")
	if start < 0 || end <= start {
		return nil, fmt.Errorf("未找到 JSON")
	}
	jsonStr := s[start : end+1]
	var c templateChoice
	if err := json.Unmarshal([]byte(jsonStr), &c); err != nil {
		return nil, fmt.Errorf("JSON 解析失败: %w", err)
	}
	if c.Params == nil {
		c.Params = map[string]interface{}{}
	}
	return &c, nil
}

// normalizeRows 将扫描结果中的 []byte（decimal 等）转为字符串，避免 JSON 中出现 base64。
func normalizeRows(rows []map[string]interface{}) []map[string]interface{} {
	for _, row := range rows {
		for k, v := range row {
			if b, ok := v.([]byte); ok {
				row[k] = string(b)
			}
		}
	}
	return rows
}

// columnsOf 取结果列名（按首行 key 顺序）。
func columnsOf(rows []map[string]interface{}) []string {
	if len(rows) == 0 {
		return nil
	}
	cols := make([]string, 0, len(rows[0]))
	for k := range rows[0] {
		cols = append(cols, k)
	}
	return cols
}

// buildResultTable 把结果渲染为可读文本（用于喂给模型汇总），最多 maxLines 行。
func buildResultTable(rows []map[string]interface{}, maxLines int) string {
	if len(rows) == 0 {
		return "(无数据)"
	}
	cols := columnsOf(rows)
	var b strings.Builder
	b.WriteString(strings.Join(cols, " | "))
	b.WriteString("\n")
	limit := len(rows)
	if limit > maxLines {
		limit = maxLines
	}
	for i := 0; i < limit; i++ {
		vals := make([]string, 0, len(cols))
		for _, c := range cols {
			vals = append(vals, fmt.Sprintf("%v", rows[i][c]))
		}
		b.WriteString(strings.Join(vals, " | "))
		b.WriteString("\n")
	}
	if len(rows) > limit {
		b.WriteString(fmt.Sprintf("... 其余 %d 行已省略\n", len(rows)-limit))
	}
	return b.String()
}

// fallbackToGeneric 当无法安全生成查询（模板未命中且无自由SQL / 自由SQL校验或执行失败）时，
// 把问题直接交给 AI 做通用对话，返回其回答；若通用对话也失败则回退到 fallbackMsg。
func (s *Service) fallbackToGeneric(ctx context.Context, question, fallbackMsg string, history []ChatTurn) *AskResult {
	answer, err := s.chatGeneric(ctx, question, history)
	if err != nil {
		answer = fallbackMsg
	}
	return &AskResult{
		Question: question,
		Answer:   answer,
		Note:     "generic",
	}
}

// chatGeneric 通用 AI 对话（不生成 SQL，直接基于模型知识回答任意问题）。history 提供多轮上下文。
func (s *Service) chatGeneric(ctx context.Context, question string, history []ChatTurn) (string, error) {
	return s.ollama.Chat(ctx, genericSystemPrompt, turnsToMessages(history), question, 0.7)
}

const chooseSystemPrompt = `你是一个 ERP 数据分析助手的「路由模块」。用户用中文提问，你需要从下面的查询模板中选一个最匹配的，并填写参数。

只输出一段 JSON，不要任何解释或 markdown 代码块，格式严格为：
{"template":"模板ID","params":{"参数名":"值"}}

可选模板：
%s

tenant_id 已由系统自动注入，你无需也不能填写。
如果问题明显不在上述模板范围内，返回 {"template":"unknown","params":{}}。
参数值：int 用数字，month 用 "YYYY-MM" 字符串，string 用原文。`

const summarizeSystemPrompt = `你是一个 ERP 数据分析助手。用户用中文提问，下面是通过安全只读查询得到的、已自动限定当前租户的结果数据。
请用简洁专业的中文回答用户的问题，给出关键数字和简要结论；若结果为空，说明「暂无相关数据」。
严禁编造结果中不存在的数字。注意对话历史已包含在消息中，若用户的问题延续前文的商品/指标，请结合上下文理解。

用户问题：%s

查询结果：
%s

请用中文给出回答：`

// genericSystemPrompt 通用对话系统提示（不绑定数据库/schema，回答任意问题）。
const genericSystemPrompt = `你是一个 ERP 企业管理系统内置的智能助手。你可以回答用户关于业务、系统使用、通用知识等方面的问题，用简洁专业的中文回答；如果与系统数据无关，直接基于你的知识作答即可。

注意：对话消息里已包含此前若干轮的历史记录。请结合上下文连贯作答——当用户用「它」「这个」「上面那个」等代词指代前文提到的商品、数据或结论时，要正确理解并延续之前的对话。`
