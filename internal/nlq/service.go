package nlq

import (
	"context"
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
	"sync"

	"whalecloud/go-webapp/internal/config"
	"whalecloud/go-webapp/pkg/logger"

	"gorm.io/gorm"
)

// Service 智能问数编排服务。
type Service struct {
	llm           LLM           // 统一大模型客户端（本地 Ollama 或云端 OpenAI 兼容）；为 nil 时 Ask 返回友好错误
	tavily        *TavilyClient // 联网搜索客户端（未配置 Tavily key 时为 nil）
	db            *gorm.DB
	cfg           config.NLQConfig
	mysqlVersion  string    // 探测缓存的底层 MySQL 版本串
	modernSQLFlag bool      // 是否 >= 8.0（支持 CTE 与 JSON 箭头）
	detectOnce    sync.Once // 保证只探测一次 VERSION()
}

// NewService 构造 Service。llm 为 nil 时，Ask 会返回友好错误。
// 当配置同时开启 webSearch 且配置了 tavilyApiKey 时，启用联网搜索（通用对话可联网检索）。
func NewService(llm LLM, db *gorm.DB, cfg config.NLQConfig) *Service {
	var tav *TavilyClient
	if cfg.WebSearch && cfg.TavilyAPIKey != "" {
		tav = NewTavilyClient(cfg.TavilyAPIKey)
	}
	return &Service{llm: llm, tavily: tav, db: db, cfg: cfg}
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

// unknownColRe 匹配 MySQL 执行报错 "Unknown column 'x.y'"（x 为表/别名，y 为列名）。
var unknownColRe = regexp.MustCompile(`Unknown column '([a-zA-Z_][a-zA-Z0-9_]*)\.([a-zA-Z_][a-zA-Z0-9_]*)'`)

// aliasTableMap 从 SQL 中解析出「别名 → 基表」映射，用于把执行报错里提到的别名反查到真实表。
// 形如 "FROM inventory_histories ih" / "JOIN products p ON ..." 都会记录 ih→inventory_histories、p→products；
// 无别名的 "FROM inventory_histories" 则记为 inventory_histories→inventory_histories。
// 注意：CTE（WITH ... AS）与派生表别名不在本映射内（它们没有真实的 INFORMATION_SCHEMA 列）。
func aliasTableMap(sql string) map[string]string {
	m := map[string]string{}
	re := regexp.MustCompile(`(?i)(?:FROM|JOIN)\s+` + "`" + `?([a-zA-Z_][a-zA-Z0-9_]*)` + "`" + `?(?:\s+(?:AS\s+)?([a-zA-Z_][a-zA-Z0-9_]*))?`)
	for _, mm := range re.FindAllStringSubmatch(sql, -1) {
		table := strings.ToLower(mm[1])
		if mm[2] != "" {
			m[strings.ToLower(mm[2])] = table
		}
		m[table] = table
	}
	return m
}

// realColumnsOf 查询某张真实表的列名（来自 INFORMATION_SCHEMA），用于在执行报错时把真实列清单
// 喂给模型修正，避免模型「猜列名」（这是高频幻觉点：如把 change_qty 写成 quantity_change / quantity）。
func (s *Service) realColumnsOf(ctx context.Context, table string) ([]string, error) {
	if s.db == nil {
		return nil, fmt.Errorf("无数据库连接，无法查询列信息")
	}
	type colRow struct {
		ColumnName string `gorm:"column:COLUMN_NAME"`
	}
	var rows []colRow
	// TABLE_SCHEMA = DATABASE() 限定为当前连接库，避免同名表跨库误匹配。
	if err := s.db.WithContext(ctx).Raw(
		"SELECT COLUMN_NAME FROM INFORMATION_SCHEMA.COLUMNS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = ? ORDER BY ORDINAL_POSITION",
		table).Scan(&rows).Error; err != nil {
		return nil, err
	}
	cols := make([]string, 0, len(rows))
	for _, r := range rows {
		cols = append(cols, r.ColumnName)
	}
	return cols, nil
}

// enrichExecError 在执行失败时，尝试把「Unknown column 'x.y'」反查为「表 x 的真实列清单」并补充到错误信息，
// 让 correctSQL 拿到精确线索（列名到底该怎么写），从而在重试时修正而非继续猜错。其它错误原样返回。
func (s *Service) enrichExecError(ctx context.Context, sql string, derr error) error {
	msg := derr.Error()
	if m := unknownColRe.FindStringSubmatch(msg); m != nil {
		alias, col := m[1], m[2]
		if table, ok := aliasTableMap(sql)[strings.ToLower(alias)]; ok && table != "" {
			if cols, e := s.realColumnsOf(ctx, table); e == nil && len(cols) > 0 {
				return fmt.Errorf("SQL 执行失败（%s）；列 %s.%s 不存在；表 %s 的真实列包括：%s；请改用其中真实存在的列名（不要臆造列名）",
					msg, alias, col, table, strings.Join(cols, ", "))
			}
		}
	}
	return fmt.Errorf("SQL 执行失败（%s）；请检查：是否引用了未 JOIN 的表别名（如写出 u.name 却没 JOIN users）、列名是否拼写正确、JSON 列提取语法是否正确，然后重新生成一条可执行的 SQL", derr)
}

// turnsToMessages 把历史对话转成 Ollama 消息格式并截断到最近 maxContextTurns 轮。
func turnsToMessages(history []ChatTurn) []Message {
	if len(history) > maxContextTurns {
		history = history[len(history)-maxContextTurns:]
	}
	msgs := make([]Message, 0, len(history))
	for _, h := range history {
		role := h.Role
		if role != "user" && role != "assistant" {
			role = "user"
		}
		msgs = append(msgs, Message{Role: role, Content: strings.TrimSpace(h.Content)})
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
	if s.llm == nil {
		return nil, fmt.Errorf("大模型未启用（请在配置中开启 llm 或 ollama，并启动对应服务）")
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
		// 快速兜底：模型返回 -- CANNOT 即明确判定「问题无法用单条只读 SQL 表达」（通常是非业务数据问题），
		// 重试无法改变结论，直接转通用 AI 对话兜底，避免浪费 3 次无效重试（尤其首轮模型冷启动可能耗时很久）。
		if cannotRe.MatchString(genSQL) {
			logger.Info("[AI] 自由SQL 返回 -- CANNOT（问题非可查询数据范围），直接转通用对话兜底")
			return s.fallbackToGeneric(ctx, question,
				"该问题不属于可查询的业务数据范围，已转由智能助手回答。", history), nil
		}
		finalSQL, args, verr := ValidateFreeSQL(genSQL, tenantID, s.cfg.MaxRows, s.modernSQL())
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
			// 执行失败通常是字段名/表别名未正确 JOIN 等语法问题，而非「问题不可查」；
			// 把错误反馈给模型修正后重试（correctSQL 会拿到此错误），最多 freeSQLMaxAttempts 次，
			// 避免一次执行错误就退化到通用对话兜底（那样只会返回无意义的话术）。
			// Unknown column 'x.y' 类错误会附带「表 x 的真实列清单」，帮助模型精确修正而非继续猜错列名。
			lastErr = s.enrichExecError(ctx, genSQL, derr)
			continue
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
	raw, err := s.llm.Chat(ctx, "selfCheck", "", turnsToMessages(history), prompt, 0)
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
	raw, err := s.llm.Chat(ctx, "emptyCheck", "", turnsToMessages(history), prompt, 0)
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
	raw, err := s.llm.Chat(ctx, "chooseTemplate", system, nil, question, 0.1)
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
	answer, err := s.llm.Chat(ctx, "summarize", "", turnsToMessages(history), prompt, 0.3)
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
	answer, err := s.chatGenericWithSearch(ctx, question, history)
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

// chatGenericWithSearch 通用 AI 对话（不生成 SQL，直接基于模型知识回答任意问题）。
// 若已配置 Tavily 联网搜索，则通过 web_search 工具实现「模型决定联网 → 检索 → 回填 → 最后强制总结」的循环：
//   - 「工具轮」（最多 maxToolRounds 次）传 tools，允许模型多次调用 web_search 拿到更全的资料；
//   - 「总结轮」（紧跟工具轮之后，强制一轮）不传 tools，确保模型基于已收集到的资料【直接、简洁】地给出最终答案，
//     避免模型在多轮工具循环中反复描述工具返回的原始数据。
//     history 提供多轮上下文。
func (s *Service) chatGenericWithSearch(ctx context.Context, question string, history []ChatTurn) (string, error) {
	if s.tavily == nil {
		return s.chatGeneric(ctx, question, history)
	}

	tool := webSearchTool()
	running := turnsToMessages(history)
	running = append(running, Message{Role: "user", Content: question})

	// toolResultsText 累积工具检索结果的纯文本，用于总结轮构造干净上下文（不含模型自生成的描述、不含历史长文）。
	var toolResultsText strings.Builder

	const maxToolRounds = 2
	searched := false
	for round := 0; round < maxToolRounds; round++ {
		logger.Info("[AI] 联网对话(工具轮) 第 %d/%d 轮", round+1, maxToolRounds)
		assistantMsg, err := s.llm.ChatWithTools(ctx, "genericSearch", genericSystemPrompt, running, 0.7, []Tool{tool}, 0)
		if err != nil {
			logger.Error("[AI] 联网对话(工具轮)调用失败: %v", err)
			return s.chatGeneric(ctx, question, history)
		}

		calls := assistantMsg.ToolCalls
		if len(calls) == 0 {
			if !searched && round == 0 {
				// 联网兜底路径下，即便模型首轮"决定不联网"，也必须至少检索一次实时资料：
				// 否则当 history 较多时，模型会直接复述对话历史里的旧答案（如前面几轮已回答过同类问题），
				// 导致天气等强时效性问题用了过期/编造数据。故强制以用户问题为 query 发起一次检索，再进总结轮。
				logger.Info("[AI] 联网对话首轮模型未主动调工具，强制发起一次实时检索（避免复述历史/凭空作答）")
				snippet, serr := s.tavily.Search(ctx, strings.TrimSpace(question), 5)
				if serr != nil {
					snippet = fmt.Sprintf("[联网检索失败: %v]", serr)
					logger.Warn("[AI] Tavily 强制检索失败: %v", serr)
				}
				if toolResultsText.Len() > 0 {
					toolResultsText.WriteString("\n")
				}
				toolResultsText.WriteString(snippet)
				searched = true
				// 直接结束工具轮进入总结轮，不浪费一轮让模型再生成长文
				break
			}
			// 已经拿到工具资料、且本轮不再调工具：跳出循环，交给「总结轮」收敛成最终答案
			logger.Info("[AI] 联网对话第 %d 轮模型不再调工具，转入总结轮", round+1)
			break
		}

		// 回显 assistant 的工具调用，并追加工具检索结果（assistant(tool_calls) 必须位于 tool 结果之前）
		echo := make([]ToolCall, 0, len(calls))
		toolResults := make([]Message, 0, len(calls))
		for i, tc := range calls {
			id := tc.ID
			if id == "" {
				id = fmt.Sprintf("call_%d", i)
			}
			echo = append(echo, ToolCall{
				ID:       id,
				Type:     "function",
				Function: ToolCallFunction{Name: tc.Function.Name, Arguments: tc.Function.Arguments},
			})
			if tc.Function.Name == "web_search" {
				q, _ := tc.Function.Arguments["query"].(string)
				snippet, serr := s.tavily.Search(ctx, strings.TrimSpace(q), 5)
				if serr != nil {
					snippet = fmt.Sprintf("[联网检索失败: %v]", serr)
					logger.Warn("[AI] Tavily 检索失败: %v", serr)
				}
				// Name 供 OpenAI 兼容协议使用（部分实现要求 tool 消息带函数名）；Ollama 会忽略该字段。
				toolResults = append(toolResults, Message{Role: "tool", ToolCallID: id, Name: tc.Function.Name, Content: snippet})
				if toolResultsText.Len() > 0 {
					toolResultsText.WriteString("\n")
				}
				toolResultsText.WriteString(snippet)
			}
		}
		running = append(running, Message{Role: "assistant", Content: assistantMsg.Content, ToolCalls: echo})
		running = append(running, toolResults...)
		searched = true
		// 关键优化：执行完工具后【不再让模型在工具轮里生成冗长描述】，直接进入总结轮，
		// 省去原本 40+ 秒的「模型拿到结果后又写一大段长文（toolCalls=0）」的浪费。
		break
	}

	if searched {
		// 总结轮：用「干净上下文 = 当前问题 + 工具检索结果」构造，不携带历史长文与模型自生成的描述，
		// 并【不传 tools】+【限长输出(num_predict)】+【输出模板】，三重约束强制模型只输出最终结论
		// （如"今天是否适合洗车"），避免复述资料原文、列来源链接或生成表格跑偏。
		summaryUser := fmt.Sprintf(
			"以下是联网检索（Tavily）获取的资料，仅作事实依据：\n\n%s\n\n用户问题：%s\n\n请严格按下面格式输出（不要多写任何字，严禁标题/列表/表格/分点/来源链接，不要展开多日预报）：\n结论：<一句话明确结论，例如「今天南京不适合洗车」>\n依据：<紧跟 1~2 句含具体数值的关键事实，至少给出两项（气温 / 降水 / 风力）>",
			toolResultsText.String(), question)
		// 总结轮不传工具，必须走 Chat 纯文本路径（与 genSQL/selfCheck/summarize 一致，已验证对 DeepSeek 稳定返回 content）。
		// 此前用 ChatWithTools(..., nil, 300) 在空工具下对 DeepSeek V4-Flash 偶发空返回（无 tool_choice 仍走另一条序列化路径 + 带 max_tokens），故此处改用 Chat。
		logger.Info("[AI] 联网对话(总结轮) 走 Chat 纯文本路径，强制直接作答（不传 tools）")
		finalAnswer, err := s.llm.Chat(ctx, "genericAnswer", genericSystemSummary, nil, summaryUser, 0.0)
		if err != nil {
			logger.Error("[AI] 联网对话(总结轮)调用失败: %v", err)
			// 降级：用纯本地知识回答（不带联网）
			return s.chatGeneric(ctx, question, history)
		}
		if strings.TrimSpace(finalAnswer) == "" {
			logger.Warn("[AI] 联网对话(总结轮)模型返回空内容，降级为纯本地知识回答")
			return s.chatGeneric(ctx, question, history)
		}
		return finalAnswer, nil
	}

	// searched=false 且首轮未返回（理论上不会到达，仅作兜底）
	return s.chatGeneric(ctx, question, history)
}

// chatGeneric 通用 AI 对话（纯本地知识，不联网）。history 提供多轮上下文。
func (s *Service) chatGeneric(ctx context.Context, question string, history []ChatTurn) (string, error) {
	answer, err := s.llm.Chat(ctx, "generic", genericSystemPrompt, turnsToMessages(history), question, 0.7)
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

你拥有一个 web_search 工具，可以联网检索最新/外部信息（如当天汇率、最新新闻、天气、官方文档、你不确定的外部知识等）。当用户的问题涉及实时数据、最新资讯，或你不确定/不了解的外部信息时，请优先调用 web_search 获取资料后再回答；若资料已足够，直接基于资料回答并尽量注明信息来源（标题或链接）。若问题与系统内部数据无关且你已有把握，也可以直接作答。
调用 web_search 时，请传入简洁明确的搜索词；查实时信息（如天气）时务必带上"今日/实时/当前"等限定，避免搜到过时页面，例如："南京今日天气 实时"。

注意：对话消息里已包含此前若干轮的历史记录。请结合上下文连贯作答——当用户用「它」「这个」「上面那个」等代词指代前文提到的商品、数据或结论时，要正确理解并延续之前的对话。

【拿工具资料后必须直接作答】
当你本轮（或前几轮）已经调用过 web_search 工具并收到了工具返回的资料时，请在回复中【直接给出最终答案】并紧扣用户的原始问题：
- 用户问"今天是否适合洗车"，请直接回答"今天适合 / 不适合洗车"，再给出 1-2 句关键事实（温度、降水、风力等）。不要复述工具资料的原文、不要列出搜索结果清单。
- 用户问"美元多少人民币"，请直接报出当前汇率，必要时标注来源。
- 用户问其他事实类问题，请给出一句明确答案 + 必要时 1-2 句依据。
如果工具资料存在多个相互冲突或过时的页面，请以最近日期/最权威来源为准；资料完全缺失时请明确说明，不要瞎猜。`

// genericSystemSummary 联网对话「总结轮」专用系统提示：在已收集到 web_search 工具结果后，
// 强制模型【只输出最终答案】，且极度简洁——不复述资料原文、不列搜索来源、不展开多日预报、不生成表格。
// 与 genericSystemPrompt 的区别：本提示不提供 tools，并配合「限长输出(num_predict) + 输出模板(见调用处)」三重约束，
// 确保即便指令跟随能力较弱的模型也能收敛到用户原始问题的直接结论。
const genericSystemSummary = `你是一名严谨的「最终回答生成器」，只能依据用户在消息里提供的检索资料作答，且必须极度简洁。

硬性规则（违反任一条都不允许）：
1. 只输出 2~3 句中文，总字数不超过 120 字。
2. 第一句必须是针对用户问题的明确结论（例如"今天南京不适合洗车"）。
3. 紧接着用 1~2 句给出支撑结论的【关键事实且必须含具体数值】：气温（如 34°C）、是否有降水/积水、风力风向，至少给出其中两项；严禁只笼统说"路面积水/天气不好"而省略温度等具体数值。
4. 严禁使用 markdown 标题（###）、列表（-/1.）、分点、表格；严禁以"根据资料""以下是"开头；严禁罗列搜索来源链接。
5. 不要复述资料原文段落，不要展开多日/历史预报，不要回答用户问题以外的任何内容。
6. 若资料不足或相互冲突，直接说明无法确定，不要编造。

用户会在消息里给出资料、问题和输出格式，请严格遵循其格式输出最终答案（不要任何前缀或解释）。`
