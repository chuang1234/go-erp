package nlq

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"whalecloud/go-webapp/internal/config"
	"whalecloud/go-webapp/pkg/logger"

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
	logger.Info("[AI] Ask 入口 tenant=%d history=%d question=%q", tenantID, len(history), question)
	if s.db == nil {
		return nil, fmt.Errorf("当前为内存模式，不支持智能问数（需配置真实数据库）")
	}
	if !s.ollamaEnabled || s.ollama == nil {
		return nil, fmt.Errorf("Ollama 未启用（请在配置中开启 ollama.enabled 并启动 Ollama 服务）")
	}

	// 路由：根据开关决定是「先模板后自由 SQL」还是「直接自由 SQL」
	if s.cfg.TemplatesEnabled() {
		logger.Info("[AI] 路由：使用模板优先模式 (useTemplates=true, allowFreeSQL=%v)", s.cfg.AllowFreeSQL)
		// 1) 让模型选择模板并填参数
		choice, err := s.chooseTemplate(ctx, question)
		if err != nil {
			return nil, err
		}

		// 2) 校验模板是否存在；命中则执行模板
		tpl, ok := GetTemplate(choice.Template)
		if ok {
			logger.Info("[AI] 路由：命中模板 %s，进入模板执行", tpl.ID)
			return s.runTemplate(ctx, tenantID, question, tpl, choice.Params, history)
		}
		logger.Info("[AI] 路由：未命中模板 (模型选择=%s)", choice.Template)

		// 3) 模板未命中：看是否允许自由 SQL 兜底（阶段2）
		if !s.cfg.AllowFreeSQL {
			logger.Info("[AI] 路由：未命中模板且未开启自由 SQL，转通用对话")
			return s.fallbackToGeneric(ctx, question,
				"暂未匹配到可执行的查询模板，且当前未开启自由 SQL 生成。请换个问法（如：本月销售额、库存预警、销量 Top10、各仓库库存），或询问其它与 ERP 相关的问题。", history), nil
		}
		logger.Info("[AI] 路由：未命中模板，启用自由 SQL（阶段2）")
		return s.askFreeSQL(ctx, tenantID, question, history)
	}

	// 不使用查询模板：直接走自由 SQL（阶段2）；若自由 SQL 也关闭则转通用对话
	logger.Info("[AI] 路由：直接使用自由 SQL (useTemplates=false, allowFreeSQL=%v)", s.cfg.AllowFreeSQL)
	if !s.cfg.AllowFreeSQL {
		logger.Info("[AI] 路由：模板与自由 SQL 均未启用，转通用对话")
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
	logger.Info("[AI] 模板 %s 参数: %v", tpl.ID, params)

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
	logger.Info("[AI] 模板 %s 执行完成，命中行数=%d (上限 %d)", tpl.ID, len(rows), s.cfg.MaxRows)

	// 模型汇总（带多轮上下文）
	answer, err := s.summarize(ctx, question, tpl, rows, history)
	if err != nil {
		return nil, err
	}

	cols := columnsOf(rows)
	logger.Info("[AI] 模板 %s 汇总完成，answer=%s", tpl.ID, answer)
	return &AskResult{
		Question:   question,
		TemplateID: tpl.ID,
		SQL:        tpl.SQL,
		Columns:    cols,
		Rows:       rows,
		Answer:     answer,
	}, nil
}

// freeSQLMaxAttempts 自由 SQL 生成的最大尝试次数（首次生成 + 至多 3 次修正/自检修正）。
const freeSQLMaxAttempts = 4

// askFreeSQL 阶段2：模板未命中时，把表模型交给模型生成只读 SQL，经安全校验、合理性自检、执行与无数据自检后汇总。
// 流程：生成 → 安全校验（失败则反馈修正）→ 合理性自检（带日期/时间过滤时复核是否多加了用户未要求的条件）→
// 执行 → 无结果自检（是否因条件过严导致）→ 成功汇总。任意环节可触发一次修正，最多 freeSQLMaxAttempts 次；
// 仍失败则转通用 AI 对话兜底。
func (s *Service) askFreeSQL(ctx context.Context, tenantID int64, question string, history []ChatTurn) (*AskResult, error) {
	var lastErr error
	var lastSQL string
	for attempt := 0; attempt < freeSQLMaxAttempts; attempt++ {
		logger.Info("[AI] 自由SQL 第 %d/%d 次尝试", attempt+1, freeSQLMaxAttempts)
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
		logger.Info("[AI] 自由SQL 生成原始 SQL: %s", genSQL)
		lastSQL = genSQL
		finalSQL, args, verr := ValidateFreeSQL(genSQL, tenantID, s.cfg.MaxRows)
		if verr != nil {
			logger.Warn("[AI] 自由SQL 安全校验未通过 (第 %d 次): %v", attempt+1, verr)
			lastErr = verr
			continue
		}
		logger.Info("[AI] 自由SQL 校验通过，最终可执行 SQL: %s args=%v", finalSQL, args)
		// 合理性自检：带日期/时间过滤时，复核是否多加了用户未要求的过滤条件（如未经询问的日期范围），导致查不到数据
		if dateFilterRe.MatchString(finalSQL) {
			if flag, cerr := s.selfCheckSQL(ctx, question, genSQL, history); cerr == nil && flag != "" {
				logger.Warn("[AI] 自由SQL 合理性自检未通过，多余条件: %s", flag)
				lastErr = fmt.Errorf("SQL 包含了问题未要求的过滤条件（%s），请去掉这些多余条件后重新生成", flag)
				continue
			}
		}
		// 执行
		var rows []map[string]interface{}
		if derr := s.db.Raw(finalSQL, args...).Scan(&rows).Error; derr != nil {
			logger.Error("[AI] 自由SQL 执行失败 (第 %d 次): %v", attempt+1, derr)
			return s.fallbackToGeneric(ctx, question,
				"查询执行失败（可能是字段名或语法问题），请换种问法，或直接询问我其它问题。", history), nil
		}
		if len(rows) == 0 {
			// 无数据自检：是否因条件过严（如多余的日期窗口/状态限制）导致无结果
			if loosen, reason, eerr := s.emptySelfCheck(ctx, question, genSQL, history); eerr == nil && loosen {
				logger.Warn("[AI] 自由SQL 无数据自检：疑似条件过严，将放宽重试: %s", reason)
				lastErr = fmt.Errorf("查询无结果，可能因条件过严（%s），请放宽或去掉多余过滤条件后重新生成", reason)
				continue
			}
			logger.Info("[AI] 自由SQL 查询无数据，返回「暂无相关数据」")
			return s.buildEmptyFreeResult(ctx, tenantID, question, finalSQL, history)
		}
		rows = normalizeRows(rows)
		if len(rows) > s.cfg.MaxRows {
			rows = rows[:s.cfg.MaxRows]
		}
		logger.Info("[AI] 自由SQL 执行成功，命中行数=%d", len(rows))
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
	logger.Error("[AI] 自由SQL 多次尝试仍失败，转通用对话兜底: %v", lastErr)
	return s.fallbackToGeneric(ctx, question,
		"无法安全地生成查询："+lastErr.Error()+"。请换种问法，或询问其它与 ERP 相关的问题。", history), nil
}

// buildEmptyFreeResult 构造「查询无数据」的结果（用模型基于问题给出「暂无相关数据」类答复）。
func (s *Service) buildEmptyFreeResult(ctx context.Context, tenantID int64, question, finalSQL string, history []ChatTurn) (*AskResult, error) {
	answer, aerr := s.summarize(ctx, question, QueryTemplate{ID: "free_sql", SQL: finalSQL}, []map[string]interface{}{}, history)
	if aerr != nil || strings.TrimSpace(answer) == "" {
		answer = "暂无相关数据。"
	}
	return &AskResult{
		Question:   question,
		TemplateID: "free_sql",
		SQL:        finalSQL,
		Columns:    nil,
		Rows:       []map[string]interface{}{},
		Answer:     answer,
		Note:       "free_sql",
	}, nil
}

// selfCheckSQL 复核生成的 SQL 是否包含用户未要求的过滤条件（如多余的日期范围/状态）。
// 返回 (flag, err)：flag 非空表示模型指出有多余条件（flag 为中文说明）；err 非空表示复核调用失败（上层忽略，视为通过）。
func (s *Service) selfCheckSQL(ctx context.Context, question, sql string, history []ChatTurn) (string, error) {
	prompt := fmt.Sprintf("你是 SQL 复核员。用户的问题是：%q\n\n准备执行的 SQL：\n%s\n\n请只判断：这条 SQL 是否包含了用户问题中【并没有要求】的过滤条件（例如：未经询问的日期范围、时间段、状态限制、特定客户/地区等）。\n只回复两种情况之一，不要输出 SQL：\n- 若所有条件都是问题明确或隐含要求的，回复：OK\n- 若有多余条件，回复：REMOVE: 一句中文说明哪些条件多余、应去掉", question, sql)
	raw, err := s.ollama.Chat(ctx, "selfCheck", "", turnsToMessages(history), prompt, 0)
	if err != nil {
		return "", err
	}
	flag := parseSelfCheck(raw)
	logger.Info("[AI] 合理性自检结果: %s", func() string {
		if flag == "" {
			return "OK（无多余条件）"
		}
		return "需修正: " + flag
	}())
	return flag, nil
}

// emptySelfCheck 当 SQL 执行返回 0 行时，让模型判断是否是因条件过严导致无结果。
// 返回 (loosen, reason, err)：loosen=true 表示应放宽/去掉多余条件重试；err 非空表示调用失败（上层忽略，视为确实无数据）。
func (s *Service) emptySelfCheck(ctx context.Context, question, sql string, history []ChatTurn) (bool, string, error) {
	prompt := fmt.Sprintf("用户问题是：%q\n\nSQL：\n%s\n\n该 SQL 执行后返回了 0 行（无数据）。请判断：是否因为 SQL 中包含了用户【并未要求】的过严过滤条件（如多余的日期范围、状态限制、时间窗口等）才导致无结果？\n只回复两种情况之一：\n- 若去掉多余条件后很可能查到数据，回复：LOOSEN: 一句中文说明应去掉哪些条件\n- 若条件都是用户要求的、本身就是无数据，回复：NODATA", question, sql)
	raw, err := s.ollama.Chat(ctx, "emptyCheck", "", turnsToMessages(history), prompt, 0)
	if err != nil {
		return false, "", err
	}
	loosen, reason := parseEmptyCheck(raw)
	logger.Info("[AI] 无数据自检结果: %s", func() string {
		if loosen {
			return "LOOSEN（条件过严）: " + reason
		}
		return "NODATA（确属无数据）"
	}())
	return loosen, reason, nil
}

// templateChoice 模型返回的路由选择。
type templateChoice struct {
	Template string                 `json:"template"`
	Params   map[string]interface{} `json:"params"`
}

func (s *Service) chooseTemplate(ctx context.Context, question string) (*templateChoice, error) {
	system := fmt.Sprintf(chooseSystemPrompt, catalogText())
	raw, err := s.ollama.Chat(ctx, "chooseTemplate", system, nil, question, 0.1)
	if err != nil {
		return nil, err
	}
	choice, err := extractChoice(raw)
	if err != nil {
		return nil, fmt.Errorf("模型未返回有效模板选择: %w", err)
	}
	logger.Info("[AI] 模板路由选择: template=%s params=%v", choice.Template, choice.Params)
	return choice, nil
}

func (s *Service) summarize(ctx context.Context, question string, tpl QueryTemplate, rows []map[string]interface{}, history []ChatTurn) (string, error) {
	table := buildResultTable(rows, 50)
	prompt := fmt.Sprintf(summarizeSystemPrompt, question, table)
	answer, err := s.ollama.Chat(ctx, "summarize", "", turnsToMessages(history), prompt, 0.3)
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
	logger.Info("[AI] 转通用对话兜底层，原因: %s", fallbackMsg)
	answer, err := s.chatGeneric(ctx, question, history)
	if err != nil {
		answer = fallbackMsg
		logger.Warn("[AI] 通用对话也失败，使用兜底文案: %s", fallbackMsg)
	}
	return &AskResult{
		Question: question,
		Answer:   answer,
		Note:     "generic",
	}
}

// chatGeneric 通用 AI 对话（不生成 SQL，直接基于模型知识回答任意问题）。history 提供多轮上下文。
func (s *Service) chatGeneric(ctx context.Context, question string, history []ChatTurn) (string, error) {
	answer, err := s.ollama.Chat(ctx, "generic", genericSystemPrompt, turnsToMessages(history), question, 0.7)
	if err != nil {
		logger.Error("[AI] 通用对话调用失败: %v", err)
	}
	return answer, err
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
