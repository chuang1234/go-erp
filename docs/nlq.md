# 智能问数（NLQ）

用中文问业务数据，后端把问题变成一条**只读** SQL，执行后交给模型汇总成自然语言。整个过程租户隔离、表列白名单、行数封顶，模型碰不到它不该碰的东西。

```
POST /api/v1/nlq  { "question": "这个月卖得最好的五个商品是什么？" }
        ↓
   模板路由（可选）──命中──▶ 执行模板 SQL（自带 tenant_id = ?）──▶ 模型汇总 ──▶ 答复
        │
        └─未命中──▶ 模型生成 SELECT（tenant_id 用 __TID__ 占位）
                        ↓
                   ValidateFreeSQL      ① 只读 ② 表列白名单 ③ 多语句 ④ 租户
                        ↓
                   selfCheckSQL         日期/状态条件是不是用户没要求的
                        ↓
                   执行（派生表包一层 + LIMIT 200）
                        ↓
                   emptySelfCheck       0 行是不是条件太严
                        ↓
                   模型汇总 ──▶ 答复
                        │
                  失败/超范围 ──▶ 通用对话兜底（可选联网）
```

---

## 四道闸门

自然语言查库真正的风险不是查错，是**查穿**——问到别的租户，或者被 `DROP` 一下。

### ① 只读

- 模板全部是 `SELECT`。
- 自由 SQL 经 `IsReadOnlySQL` 校验：禁写、禁 DDL、禁多语句、禁 `?` 占位符。
- 额外拦一类残缺写法：`) SELECT` / `) WITH`——那是拆开写的多语句或 CTE，合法子查询不会被误判。
- **强烈建议另建一个只读数据库账号**接这一层。代码层校验总有漏网的可能，权限层没有。

### ② 表 / 列白名单

自由 SQL 只能查这些表：

```
products            customers          suppliers         warehouses
categories          inventories        inventory_histories
orders              order_items        order_histories
purchase_orders     purchase_order_items
product_warehouses  users（受限）
```

- `tenants` 表**永久禁止**。
- `users` 是例外之一：它属于身份数据，但模型层带了 `tenant_id`，所以在租户隔离前提下开放**有限**查询——只能取 `id / name / username / email / phone / role / status`，禁止 `SELECT *`，禁止 `password / token / secret` 一类列。
- 任何自由 SQL 必须至少关联一张带 `tenant_id` 的表。

### ③ 租户

模型写 SQL 时用哨兵 `__TID__` 占位：

```sql
-- 模型生成的
SELECT ... FROM orders WHERE __TID__ AND status = 'paid'

-- 服务端替换后执行
SELECT ... FROM orders WHERE tenant_id = 42 AND status = 'paid'
```

模型**既拿不到、也改不了**这个值。替换完还会再扫一遍，拒绝任何硬编码的其他租户条件。

### ④ 结果封顶

自由 SQL 被派生表包一层并 `LIMIT ?`，上限 `nlq.maxRows`（默认 200）。否则一句「列出所有订单」就能把服务打满。

---

## MySQL 5.7 的硬约束

这套东西默认跑在 5.7 上，所以在 SQL 生成这一层有三条死规则：

| 禁 | 因为 | 替代 |
|---|---|---|
| CTE（`WITH`） | 5.7 不支持 | 子查询 / JOIN |
| `->` `->>` 运算符 | 5.7 不支持，报 1064 | `JSON_UNQUOTE(JSON_EXTRACT(...))` |
| 派生表 `FROM (SELECT ...) x` | prompt 层禁用，避免模型拼坏 | JOIN |

还有一个真实踩过的坑：

```sql
-- 错：col 是空串时抛 Invalid JSON text ... The document is empty（错误 3141）
JSON_UNQUOTE(JSON_EXTRACT(before, '$.status'))

-- 对：NULLIF 那层不能省
JSON_UNQUOTE(JSON_EXTRACT(NULLIF(before, ''), '$.status'))
```

数据写入侧也已经把空的 JSON 快照规整成 `"{}"`，从源头减少空串。校验层现在会预拒绝 `-->` 这类写法并触发重写。

另外：**没有 `sales` 表**。销售数据一律 `orders JOIN order_items JOIN products` 统计。prompt 里明确写了这一条，因为模型特别爱编这张表。

---

## 自我修正循环

`askFreeSQL` 最多跑 4 轮，任何一环失败都能触发一次重写：

1. **安全校验** `ValidateFreeSQL` —— 失败就把错误信息回喂给模型
2. **合理性自检** `selfCheckSQL` —— 当 SQL 含日期/时间过滤时，让模型复核是不是多加了用户没要求的条件（比如问「库存多少」却自己加了「本月」）
3. **执行**
4. **无数据自检** `emptySelfCheck` —— 返回 0 行时，让模型判断是不是条件过严，是就放宽重试，不是就如实说「暂无相关数据」

4 轮还不行，转通用对话兜底，不报错。

---

## 通用对话兜底

模板和自由 SQL 都用不了时（被安全规则拒绝、执行失败、模型判为超出范围），问题转交普通对话，直接基于模型知识回答。

**可选联网检索。** 配了 `nlq.tavilyApiKey` 且 `nlq.webSearch: true` 之后，走「工具轮 → 总结轮」两阶段：

1. **工具轮**（最多 2 轮，带 tools）：模型判断需要最新信息（汇率、新闻、天气）时调 `web_search`。即使首轮没主动调，也会用用户问题强制兜底检索一次——防止它拿历史对话里的旧答案糊弄。
2. **总结轮**（必走一轮，不带 tools、限长、`temperature=0`）：给出「结论 + 含具体数值的依据」的短答，不罗列链接、不生成表格。

没配 Tavily 或检索异常时，自动降级为纯本地知识对话。

---

## 前端 AI 助手

侧边栏 `/ai` 就是对话式问数界面。

- 回答按 Markdown 渲染（标题 / 列表 / 表格 / 代码块 / 引用，GFM），**默认不渲染原始 HTML**，挡 XSS。
- 对话按租户存在 `localStorage`（key：`ai_chat_history_<tenantId>`），再次打开自动恢复最近 20 条，可一键清空。
- 每次提问带最近 20 轮上下文，所以「上面那个商品的库存呢」这种指代能接上。
- 可折叠查看命中的 SQL 和查询到的数据表。
- 后端没开 `nlq.enabled` 时，界面给开启引导，不抛红。

---

## 配置

```yaml
llm:
  provider: "openai"                       # ollama | openai
  model: "deepseek-v4-flash"
  baseURL: "https://api.deepseek.com/v1"
  apiKey: ""                               # 建议走 LLM_API_KEY 环境变量
  timeoutSec: 120
  enabled: true
  fallback:                                # 主模型不可达/超时自动降级
    provider: "ollama"
    model: "qwen2.5:14b"
    baseURL: "http://localhost:11434"
    timeoutSec: 120

nlq:
  enabled: true
  maxRows: 200
  allowFreeSQL: true
  useTemplates: false
  tavilyApiKey: ""
  webSearch: false
```

| provider | 场景 | baseURL | 模型例子 |
|---|---|---|---|
| `ollama` | 本地，数据不出机、零成本 | `http://localhost:11434` | `qwen2.5-coder:14b` |
| `openai` | DeepSeek | `https://api.deepseek.com/v1` | `deepseek-v4-flash` / `deepseek-v4-pro` |
| `openai` | 通义千问 | `https://dashscope.aliyuncs.com/compatible-mode/v1` | `qwen-plus` / `qwen-max` |
| `openai` | 本机 Ollama 兼容模式 | `http://localhost:11434/v1` | 任意已拉取模型 |

**选型建议：** 自由 SQL 对模型能力很敏感，本地 14B 非代码模型容易编列名和别名。要准确率就用云端（DeepSeek V4-Flash 单价约 $0.14 / $0.28 每百万 token，轻度使用月成本个位数）；必须本地就换 `qwen2.5-coder:14b`。

`fallback` 只在**基础设施故障**（不可达、超时）时触发。模型正常返回但内容错了不会降级——那属于逻辑层，交给 `correctSQL` 重试。

向后兼容：`llm.provider` 留空时自动回退到旧的 `ollama` 段；一旦填了 `provider`，`ollama` 段被忽略。

---

## 试一下

```bash
curl -X POST http://localhost:8080/api/v1/nlq \
  -H "Authorization: Bearer <token>" \
  -H "Content-Type: application/json" \
  -d '{"question":"本月销售额是多少？哪些商品库存预警？"}'
```

返回：

```json
{
  "question": "...",
  "templateId": null,
  "sql": "SELECT ...",
  "columns": ["..."],
  "rows": [],
  "answer": "本月销售额 12.4 万元，其中 ...",
  "note": null
}
```

走模板或自由 SQL 时 `sql / columns / rows` 有值；转通用对话时这几个为空，只有 `answer`，`note` 标成 `generic`。

---

## 内置模板

`useTemplates: true` 时模型先从这些里挑，SQL 由我们控制，最安全：

`sales_this_month` · `purchase_this_month` · `sales_trend` · `low_stock` · `inventory_by_warehouse` · `top_products` · `order_status_summary` · `recent_orders` · `stock_in_out_trend` · `overview`

新增模板：在 `internal/nlq/templates.go` 的 `templates` 里追加，**SQL 必须带 `tenant_id = ?`**。

---

## 边界

被问到的表碰不了（比如「一共有多少租户」），或者一句话没法用单条 `SELECT` 表达时，模型输出 `-- CANNOT`，系统返回友好提示**而不是报错**。这是刻意的：`users` / `tenants` 这类表不该经 NLQ 出去。

业务问题（销售 / 库存 / 采购 / 商品 / 客户 / 供应商 / 仓库）应该正常生成 SQL。如果频繁误判为 `CANNOT`，去调 `sqlSystemPrompt` 里的 few-shot。

---

## 排查

每次调用大模型都会打两条日志：

```
[AI:genSQL] 请求大模型 model=... temp=... history=3 user=... system=...
[AI:genSQL] 大模型返回 耗时=1.2s content=...
```

`tag` 标明环节：`genSQL`（生成）· `correctSQL`（修正）· `chooseTemplate`（选模板）· `summarize`（汇总）· `selfCheck`（合理性自检）· `emptyCheck`（无数据自检）· `generic`（通用对话）· `genericSearch`（联网工具轮）· `genericAnswer`（联网总结轮）。

流程节点（handler 进出、路由决策、模板命中、每次尝试与校验结果、各次自检结论、转兜底）都有 `Info / Warn / Error` 日志。SQL 出问题先看 `genSQL` 和 `correctSQL` 两条。
