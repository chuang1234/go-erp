package nlq

import (
	"context"
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// 阶段2（自由 SQL）：当预置模板无法匹配用户问题时，把表模型交给本地大模型，
// 让它生成一条只读 SQL，再经过严格安全校验（只读 / 表列白名单 / 强制租户隔离 /
// 行数封顶）后执行。所有安全闸门都在服务端，模型既不能越权看其他租户、也不能写库。

// tidSentinel 租户占位哨兵。模型在每条涉及租户的表上都写 `tenant_id = __TID__`，
// 系统随后把它替换为当前登录租户的整数 ID（由服务端注入，模型拿不到也改不了）。
const tidSentinel = "__TID__"

// allowedTables 自由 SQL 允许的表（均为业务分析表，不含 tenants 等纯管理表）。
// users 表（用户/员工）虽属身份数据，但模型层已带 tenant_id（多租户隔离），
// 故允许在租户隔离前提下做「有限查询」（仅非敏感列），用于关联 operator_id 取操作员姓名等。
var allowedTables = map[string]bool{
	"products":             true,
	"customers":            true,
	"suppliers":            true,
	"warehouses":           true,
	"categories":           true,
	"inventories":          true,
	"inventory_histories":  true,
	"orders":               true,
	"order_items":          true,
	"purchase_orders":      true,
	"purchase_order_items": true,
	"product_warehouses":   true,
	"product_skus":         true,
	"order_histories":      true,
	"inventory_transfers":  true,
	"users":                true,
}

// tenantTables 带 tenant_id 的表（product_warehouses 是多对多关联表，无 tenant_id，
// 必须借助关联到的租户表来保证隔离）。users 同样带 tenant_id，因此纳入租户隔离约束。
// 自由 SQL 必须至少引用一张 tenantTables 里的表。
var tenantTables = map[string]bool{
	"products":             true,
	"customers":            true,
	"suppliers":            true,
	"warehouses":           true,
	"categories":           true,
	"inventories":          true,
	"inventory_histories":  true,
	"orders":               true,
	"order_items":          true,
	"purchase_orders":      true,
	"purchase_order_items": true,
	"order_histories":      true,
	"inventory_transfers":  true,
	"product_skus":         true,
	"users":                true,
}

var (
	tableRe      = regexp.MustCompile("(?i)(?:FROM|JOIN)\\s+" + "`" + "?([a-zA-Z_][a-zA-Z0-9_]*)" + "`" + "?")
	tenantEqRe   = regexp.MustCompile("(?i)tenant_id\\s*=\\s*(\\d+)")
	selectStarRe = regexp.MustCompile("(?i)SELECT\\s+\\*|,\\s*\\*")
	sensitiveRe  = regexp.MustCompile("(?i)\\b(password|token|secret|access_token|refresh_token)\\b")
	fenceRe      = regexp.MustCompile("(?s)```(?:sql)?\\s*([\\s\\S]*?)```")
	cannotRe     = regexp.MustCompile("(?i)--\\s*CANNOT")
	// multiStmtRe 捕获「) 后紧跟新的 SELECT/WITH」——即多条语句或派生表/CTE 的残缺写法。
	// 合法子查询（如 WHERE x IN (SELECT ...) 或 SELECT (SELECT ...) AS c）中 ) 后不是 SELECT，故不会误判。
	multiStmtRe = regexp.MustCompile("(?i)\\)\\s*(SELECT|WITH)\\b")
	// dateFilterRe 检测 SQL 是否含日期/时间过滤（此类过滤最容易被模型「多加」导致无结果），用于触发合理性自检。
	dateFilterRe = regexp.MustCompile("(?i)(DATE_FORMAT|CURDATE|NOW\\s*\\(|INTERVAL|DATE_SUB|DATE_ADD|BETWEEN)")
	// jsonArrowRe 检测 MySQL 5.7 不支持的 JSON 箭头运算符：->>（内联提取去引号）与 ->（后接 '$.path' 的路径提取）。
	// 关键：真正的箭头运算符后面是「单引号 + $」(即 '$.path')；普通字符串里的 ' -> ' 分隔符（如 CONCAT 的 ' -> '）后面是空格而非 $，不会误判。
	// MySQL 5.7 普遍部署版本不支持 ->>，部分 5.7.x 也不支持 ->；统一拦截，强制改用 JSON_EXTRACT / JSON_UNQUOTE(JSON_EXTRACT)。
	jsonArrowRe = regexp.MustCompile("(?i)->>|->\\s*'\\$\\.")
	// verMajorRe 从 VERSION() 结果提取主版本号，用于判断是否 >= 8.0（支持 CTE 与 JSON 箭头）。
	verMajorRe = regexp.MustCompile("^(\\d+)\\.")
	// cteNameRe 捕获 CTE 定义中的名称（"name AS ("），用于在 modern 模式下把这些名称临时加入表白名单，
	// 避免 CTE 的引用名被误判为未知表。注意普通派生表别名是 ") AS x"（AS 后无括号），故不会误匹配。
	cteNameRe = regexp.MustCompile("(?i)([a-zA-Z_][a-zA-Z0-9_]*)\\s+AS\\s*\\(")
	// subAliasRe 捕获派生表/子查询（即 ")" 之后）的别名，用于别名一致性校验。
	subAliasRe = regexp.MustCompile("(?i)\\)\\s+(?:AS\\s+)?([a-zA-Z_][a-zA-Z0-9_]*)")
	// colRefRe 捕获所有 "别名." 形式的列引用前缀，用于校验该别名是否都已声明。
	colRefRe = regexp.MustCompile("([a-zA-Z_][a-zA-Z0-9_]*)\\.")
)

// sqlKeywords 子查询别名扫描时需跳过的 SQL 关键字（避免把 WHERE/ORDER 等当成派生表别名）。
var sqlKeywords = map[string]bool{
	"SELECT": true, "FROM": true, "WHERE": true, "JOIN": true, "INNER": true, "LEFT": true,
	"RIGHT": true, "OUTER": true, "CROSS": true, "ON": true, "AND": true, "OR": true,
	"UNION": true, "ORDER": true, "GROUP": true, "HAVING": true, "LIMIT": true, "BY": true,
	"AS": true, "IN": true, "NOT": true, "IS": true, "NULL": true, "DISTINCT": true,
	"SET": true, "VALUES": true, "INTERVAL": true, "USING": true, "NATURAL": true,
	"WHEN": true, "THEN": true, "ELSE": true, "END": true, "CASE": true, "ASC": true, "DESC": true,
}

// parseSelfCheck 解析「复核员」回复：OK→""（通过）；REMOVE: ...→多余条件说明；其它→""（保守视为通过，不阻断）。
func parseSelfCheck(raw string) string {
	raw = strings.TrimSpace(raw)
	if strings.HasPrefix(strings.ToUpper(raw), "OK") {
		return ""
	}
	if idx := strings.Index(raw, "REMOVE:"); idx >= 0 {
		return strings.TrimSpace(raw[idx+len("REMOVE:"):])
	}
	return ""
}

// parseEmptyCheck 解析「无数据自检」回复：LOOSEN: ...→(true, 说明)；其它→(false,"")。
func parseEmptyCheck(raw string) (bool, string) {
	raw = strings.TrimSpace(raw)
	if strings.HasPrefix(strings.ToUpper(raw), "LOOSEN:") {
		return true, strings.TrimSpace(raw[len("LOOSEN:"):])
	}
	return false, ""
}

// modernSQL 探测并缓存底层 MySQL 大版本：>=8.0 视为支持 CTE 与 JSON 箭头运算符（-> / ->>）。
// 探测失败（如无 DB、查询异常）时保守返回 false，沿用 MySQL 5.7 的严格限制。
func (s *Service) modernSQL() bool {
	s.detectOnce.Do(func() {
		var v string
		if s.db != nil && s.db.Raw("SELECT VERSION()").Scan(&v).Error == nil {
			s.mysqlVersion = v
			if m := verMajorRe.FindStringSubmatch(v); m != nil {
				if n, err := strconv.Atoi(m[1]); err == nil && n >= 8 {
					s.modernSQLFlag = true
				}
			}
		}
	})
	return s.modernSQLFlag
}

// sqlSystemPrompt 给模型生成 SQL 的系统提示，内含完整中文 schema 与硬性安全规则。
const sqlSystemPromptBase = `你是一个 ERP 数据分析助手，负责把用户的中文问题转换为一条安全的 MySQL 只读查询 SQL。

数据库表与字段说明（均已按租户隔离）：
` + SchemaDescription + `

硬性要求（违反任一条都视为无效）：
1. 只输出【一条】普通 SELECT 语句。__VER_CLAUSE_1__ 禁止 INSERT/UPDATE/DELETE/DDL，禁止在语句中使用 ? 占位符。
2. 只能查询以下真实存在的表：products, product_skus, customers, suppliers, warehouses, categories, inventories, inventory_histories, inventory_transfers, orders, order_items, order_histories, purchase_orders, purchase_order_items, product_warehouses, users。其中 users（用户/员工）只允许在租户隔离前提下做「有限查询」：只能选取非敏感列（如 id, name, username, email, phone, role, status），禁止选取 password 等敏感列；禁止查询 tenants 表。特别注意：本系统【没有 sales 表】；销售/订单数据来自 orders（订单主表，含 status/created_at/total_amount）与 order_items（订单明细，含 order_id/product_id/quantity），要统计销量请 orders JOIN order_items JOIN products，不要凭空造表。inventory_transfers（库存调拨单）带 tenant_id，可按 from_warehouse_id / to_warehouse_id / product_id 过滤，关联 warehouses / products / users 取名称。
3. 禁止 SELECT *，必须显式列出需要的列；禁止查询 password、token、secret 等敏感列（users 表尤其禁止 password）。
4. 多租户隔离：每张带 tenant_id 的表都必须写 'tenant_id = __TID__'（哨兵标记，不要写具体数字、不要加引号、不要写成其他列）。查询至少关联一张带 tenant_id 的表（可经 product_warehouses 关联到 products/warehouses）。
5. 不要在 tenant_id 上写任何具体数字或变量。
6. 不要添加用户问题中【并未要求】的过滤条件：如果用户没指定时间，就不要加 created_at / 日期范围（DATE_FORMAT / CURDATE / INTERVAL 等）；如果用户没限制状态，就不要加 status 过滤；不要自行限定地区 / 客户 / 仓库等。只保留问题明确或隐含要求的过滤（例如问"销售额"时，通常隐含只计 paid/shipped/completed 这类已成交状态——这属于合理隐含，可保留）。
7. 输出只能是 SQL 本身（可放在 sql 代码块中，可选），不要任何解释文字。
8. __VER_CLAUSE_8__
9. 提取 JSON 文本列成员时，【必须先用 NULLIF(col, '') 包裹该列】，否则当该列为空字符串时会报 "Invalid JSON text ... The document is empty."。正确写法示例：JSON_UNQUOTE(JSON_EXTRACT(NULLIF(before, ''), '$.status'))。NULLIF 会把空串与 NULL 都转成 NULL，JSON_EXTRACT(NULL, ...) 安全返回 NULL，不会报错。对 before/after/changes 任一可能为空的 JSON 列都请如此包裹。
10. 表别名一致性（高频易错点）：SELECT / WHERE / ON / JOIN 中出现的每一个「别名.列」（如 o.id、u.name）都必须对应一个在 FROM 或 JOIN 中【真正声明】的表或别名；禁止引用未 JOIN 的表。特别注意：orders（订单主表）【本身没有 operator_name / 操作员 字段】——若要取订单相关的人名，应使用 orders 自带的快照列 customer_name（下单客户名），或显式 LEFT JOIN users u ON u.id = ... 后再用 u.name；绝不要写出 u.name 却不 JOIN users。CTE（如 book_cats）也算已声明，可在主查询中直接按名称引用。

以下是可以回答的示例（请模仿这种写法）：
用户：本月销售额是多少？
SELECT SUM(o.total_amount) AS sales FROM orders o WHERE o.tenant_id = __TID__ AND o.status IN ('paid','shipped','completed') AND o.created_at >= DATE_FORMAT(CURDATE(),'%Y-%m-01')

用户：库存有哪些预警？
SELECT sk.sku_code AS sku, p.name, w.name AS warehouse, i.quantity, sk.warning_threshold FROM inventories i JOIN product_skus sk ON sk.id = i.sku_id JOIN products p ON p.id = sk.product_id JOIN warehouses w ON w.id = i.warehouse_id WHERE p.tenant_id = __TID__ AND sk.tenant_id = __TID__ AND w.tenant_id = __TID__ AND i.tenant_id = __TID__ AND sk.warning_threshold > 0 AND i.quantity <= sk.warning_threshold

用户：各仓库库存总量是多少？
SELECT w.name AS warehouse, SUM(i.quantity) AS total_qty FROM inventories i JOIN warehouses w ON w.id = i.warehouse_id WHERE w.tenant_id = __TID__ GROUP BY w.id, w.name

用户：当前有多少 SKU？
SELECT COUNT(*) AS sku_count FROM product_skus WHERE tenant_id = __TID__

用户：笔记本的库存变动是谁操作的？
SELECT ih.change_type, sk.sku_code AS sku, p.name, u.name AS operator_name, ih.created_at FROM inventory_histories ih JOIN product_skus sk ON sk.id = ih.sku_id JOIN products p ON p.id = sk.product_id LEFT JOIN users u ON u.id = ih.operator_id WHERE p.tenant_id = __TID__ AND p.name = '笔记本' ORDER BY ih.created_at ASC

用户：某订单（订单号如 SO2024XXXX）的修改记录有哪些？
SELECT oh.order_no, oh.op_type, oh.op_by_name, oh.remark, oh.created_at FROM order_histories oh WHERE oh.tenant_id = __TID__ AND oh.order_no = 'SO2024XXXX' ORDER BY oh.created_at DESC

用户：最近被取消的订单是谁操作的？
SELECT oh.order_no, oh.op_by_name, oh.remark, oh.created_at FROM order_histories oh WHERE oh.tenant_id = __TID__ AND oh.op_type = 'cancel' ORDER BY oh.created_at DESC LIMIT 20

用户：订单 NO2026XXXX 的状态是怎么一步步变化的？
SELECT oh.created_at AS 时间, CONCAT(JSON_UNQUOTE(JSON_EXTRACT(NULLIF(before, ''), '$.status')), ' -> ', JSON_UNQUOTE(JSON_EXTRACT(NULLIF(after, ''), '$.status'))) AS 状态变更, u.name AS 操作者 FROM order_histories oh LEFT JOIN users u ON u.id = oh.op_by WHERE oh.tenant_id = __TID__ AND oh.order_no = 'NO2026XXXX' ORDER BY oh.created_at ASC

用户：Top 10 销量最高的商品（本月）
SELECT p.name, SUM(oi.quantity) AS total_sales_quantity FROM orders o JOIN order_items oi ON o.id = oi.order_id JOIN products p ON p.id = oi.product_id WHERE o.tenant_id = __TID__ AND p.tenant_id = __TID__ AND o.status IN ('paid','shipped','completed') AND o.created_at >= DATE_FORMAT(CURDATE(),'%Y-%m-01') GROUP BY p.id, p.name ORDER BY total_sales_quantity DESC LIMIT 10

__VER_CLAUSE_CATEX__

用户：最近的库存调拨记录有哪些？（商品 / 仓库名需关联）
SELECT it.id AS 调拨单号, p.name AS 商品, fw.name AS 源仓库, tw.name AS 目标仓库, it.quantity, it.operator_name, it.created_at FROM inventory_transfers it JOIN products p ON p.id = it.product_id JOIN warehouses fw ON fw.id = it.from_warehouse_id JOIN warehouses tw ON tw.id = it.to_warehouse_id WHERE it.tenant_id = __TID__ ORDER BY it.created_at DESC LIMIT 20

用户：某商品（如 笔记本）的调拨历史
SELECT it.id AS 调拨单号, fw.name AS 源仓库, tw.name AS 目标仓库, it.quantity, it.remark, it.operator_name, it.created_at FROM inventory_transfers it JOIN products p ON p.id = it.product_id JOIN warehouses fw ON fw.id = it.from_warehouse_id JOIN warehouses tw ON tw.id = it.to_warehouse_id WHERE it.tenant_id = __TID__ AND p.name LIKE '%笔记本%' ORDER BY it.created_at DESC

用户：各商品的单价与货币单位是多少？
SELECT sk.sku_code AS sku, p.name, sk.price, sk.currency FROM products p JOIN product_skus sk ON sk.product_id = p.id AND sk.tenant_id = __TID__ WHERE p.tenant_id = __TID__

用户：不同货币单位的商品分别有多少？（按 currency 枚举 code 分组）
SELECT sk.currency, COUNT(*) AS product_count FROM product_skus sk WHERE sk.tenant_id = __TID__ GROUP BY sk.currency

术语说明：SPU 是「同款商品」聚合（名称/分类/品牌/单位等共性），SKU 是「具体可卖单元」，货号 sku_code、价格 price、货币 currency、安全库存 warning_threshold 都落在 product_skus 表；库存 inventories 现在按（仓库+sku）记录。询问"有多少 SKU"、"SKU 数量"等价于统计 product_skus 表；询问"有多少商品"统计 products 表。
__VER_CLAUSE_CATTERM__

重要：普通的业务分析问题（销售、库存、采购、商品/SKU、客户、供应商、仓库、目录、以及关联 users 取操作员姓名等）都应尽量生成 SQL 来回答，不要输出 CANNOT。只有当问题明确需要查询 tenants 等被禁止的表，或确实无法用单条 SELECT 表达时，才输出一行：-- CANNOT`

// buildSQLSystemPrompt 按底层 MySQL 版本渲染系统提示：8.0+ 放开 CTE 与 JSON 箭头运算符，
// 5.7 则保持严格限制（不支持 CTE / 派生表 / ->>）。分类查询示例也按版本渲染：
// 8.0 用递归 CTE（任意层级都能命中），5.7 把 LEFT JOIN 扩展到 5 级（更深需继续加层）。
func (s *Service) sqlSystemPrompt() string {
	modern := s.modernSQL()
	clause1 := "本系统使用 MySQL 5.7，【不支持 CTE（WITH 子句）】，也禁止派生表（FROM (SELECT ...) 别名）、禁止多条语句（用分号分隔或连续出现多个 SELECT）。所有多表统计必须用 JOIN 在【同一条】SELECT 内完成。"
	clause8 := "本系统使用 MySQL 5.7，【不支持 -> / ->> JSON 箭头运算符】（很多 5.7 部署版本会直接报 SQL 语法错误）。若需从 JSON 类型列（如 order_histories 的 before/after/changes，以及任何 JSON 文本列）中提取某个成员，必须使用 JSON_EXTRACT(col, '$.path')（返回带引号的 JSON 字符串）或 JSON_UNQUOTE(JSON_EXTRACT(col, '$.path'))（返回去引号纯文本）。禁止写 col->>'$.x' 或 col->'$.x' 这种箭头语法。"
	catEx := `用户：查询书籍类商品（分类可能有多级父子，需向上追溯父级目录；MySQL 5.7 不支持递归 CTE，显式 LEFT JOIN 逐层向上，本示例覆盖到 5 级，更深请继续 LEFT JOIN c_p5 并加入 OR）
SELECT p.name, c.name AS category,
       COALESCE(c_p1.name, '') AS parent_category,
       COALESCE(c_p2.name, '') AS grandparent_category,
       COALESCE(c_p3.name, '') AS level3_category,
       COALESCE(c_p4.name, '') AS level4_category
FROM products p
JOIN categories c ON c.id = p.category_id AND c.tenant_id = __TID__
LEFT JOIN categories c_p1 ON c_p1.id = c.parent_id AND c_p1.tenant_id = __TID__
LEFT JOIN categories c_p2 ON c_p2.id = c_p1.parent_id AND c_p2.tenant_id = __TID__
LEFT JOIN categories c_p3 ON c_p3.id = c_p2.parent_id AND c_p3.tenant_id = __TID__
LEFT JOIN categories c_p4 ON c_p4.id = c_p3.parent_id AND c_p4.tenant_id = __TID__
WHERE (c.name LIKE '%书籍%' OR c.name LIKE '%book%' OR c.name LIKE '%图书%'
       OR c_p1.name LIKE '%书籍%' OR c_p1.name LIKE '%book%' OR c_p1.name LIKE '%图书%'
       OR c_p2.name LIKE '%书籍%' OR c_p2.name LIKE '%book%' OR c_p2.name LIKE '%图书%'
       OR c_p3.name LIKE '%书籍%' OR c_p3.name LIKE '%book%' OR c_p3.name LIKE '%图书%'
       OR c_p4.name LIKE '%书籍%' OR c_p4.name LIKE '%book%' OR c_p4.name LIKE '%图书%')

用户：查询非书籍类商品（即排除书籍及其子分类下的商品；注意顶级分类的父级 name 为 NULL，且层级可能很深）
SELECT p.name, c.name AS category
FROM products p
JOIN categories c ON c.id = p.category_id AND c.tenant_id = __TID__
LEFT JOIN categories c_p1 ON c_p1.id = c.parent_id AND c_p1.tenant_id = __TID__
LEFT JOIN categories c_p2 ON c_p2.id = c_p1.parent_id AND c_p2.tenant_id = __TID__
LEFT JOIN categories c_p3 ON c_p3.id = c_p2.parent_id AND c_p3.tenant_id = __TID__
LEFT JOIN categories c_p4 ON c_p4.id = c_p3.parent_id AND c_p4.tenant_id = __TID__
WHERE COALESCE(c.name,'') NOT LIKE '%书籍%' AND COALESCE(c.name,'') NOT LIKE '%book%' AND COALESCE(c.name,'') NOT LIKE '%图书%'
  AND COALESCE(c_p1.name,'') NOT LIKE '%书籍%' AND COALESCE(c_p1.name,'') NOT LIKE '%book%' AND COALESCE(c_p1.name,'') NOT LIKE '%图书%'
  AND COALESCE(c_p2.name,'') NOT LIKE '%书籍%' AND COALESCE(c_p2.name,'') NOT LIKE '%book%' AND COALESCE(c_p2.name,'') NOT LIKE '%图书%'
  AND COALESCE(c_p3.name,'') NOT LIKE '%书籍%' AND COALESCE(c_p3.name,'') NOT LIKE '%book%' AND COALESCE(c_p3.name,'') NOT LIKE '%图书%'
  AND COALESCE(c_p4.name,'') NOT LIKE '%书籍%' AND COALESCE(c_p4.name,'') NOT LIKE '%book%' AND COALESCE(c_p4.name,'') NOT LIKE '%图书%'`
	catTerm := `分类查询（多级父子结构）：当用户问"X类商品 / X类目 / X分类"时，是指按【商品目录 categories】筛选，不是按商品名称 name 匹配。分类是多级父子结构（parent_id 指向父级，0=顶级），商品通常挂在最末级分类上。由于 MySQL 5.7【不支持递归 CTE】，必须显式【自连接 categories 向上逐层查询】：将 products p JOIN categories c（商品所属分类），再 LEFT JOIN categories c_p1 ON c_p1.id = c.parent_id、c_p2 ON c_p2.id = c_p1.parent_id、c_p3 ON c_p3.id = c_p2.parent_id、c_p4 ON c_p4.id = c_p3.parent_id（依次向上，本示例覆盖到 5 级，更深请继续 LEFT JOIN c_p5 并加入 OR）。过滤条件用 OR 同时匹配 c / c_p1 / c_p2 / c_p3 / c_p4 的 name。注意分类名称可能中英双语：请在【每一层】的 name 上都用 LIKE 同时匹配两种语言，避免漏匹配误报"无数据"。

【反向/排除类目（如"非X类""排除X类""除X以外的商品"）的写法红线】：必须排除该分类及其所有祖先/后代。由于顶级分类的父级 name 为 NULL，【严禁】写成 NOT (c.name LIKE ... OR c_p1.name LIKE ... OR c_p2.name LIKE ...) —— 对顶级分类商品，父级 name 是 NULL，整个 OR 链算成 NULL，NOT(NULL) 仍是 NULL，WHERE 当作 FALSE 会把【所有顶级分类商品】全部误删（导致"非书籍类"明明有数据却返回空）。正确写法：把每一层的 name 用 COALESCE(name,'') 包住后再 NOT LIKE，并用 AND 连接（中英双语每层各自匹配），例如：COALESCE(c.name,'') NOT LIKE '%book%' AND COALESCE(c_p1.name,'') NOT LIKE '%book%' AND ... AND COALESCE(c_p4.name,'') NOT LIKE '%book%'。如层级可能超过 5 级，继续 LEFT JOIN c_p5... 并补对应 AND COALESCE NOT LIKE。`
	if modern {
		clause1 = "本系统使用 MySQL 8.0，【支持 CTE（WITH 子句）】与 JSON 箭头运算符（-> / ->>），也允许派生表；但仍禁止多条语句（用分号分隔或连续出现多个 SELECT）。多表统计可用 JOIN，或在【同一条】SELECT 内用 CTE 完成。"
		clause8 = "本系统使用 MySQL 8.0，【支持 -> / ->> JSON 箭头运算符】，你可以直接写 col->>'$.x' 或 col->'$.x' 提取 JSON 成员；使用 JSON_UNQUOTE(JSON_EXTRACT(col, '$.path')) 也完全可行。注意从可能为空的 JSON 文本列提取时仍建议用 NULLIF(col, '') 包裹（见下）。"
		catEx = `用户：查询书籍类商品（分类是多级父子结构，可能很深；MySQL 8.0 支持递归 CTE，用 WITH RECURSIVE 向下收集目标分类及其所有后代，再按商品 category_id 匹配，任意层级都能命中）
WITH RECURSIVE book_cats AS (
    SELECT id FROM categories
    WHERE tenant_id = __TID__ AND (name LIKE '%书籍%' OR name LIKE '%book%' OR name LIKE '%图书%')
    UNION ALL
    SELECT c.id FROM categories c JOIN book_cats bc ON c.parent_id = bc.id
    WHERE c.tenant_id = __TID__
)
SELECT p.name, c.name AS category
FROM products p
JOIN categories c ON c.id = p.category_id AND c.tenant_id = __TID__
WHERE p.tenant_id = __TID__ AND p.category_id IN (SELECT id FROM book_cats)

用户：查询非书籍类商品（排除书籍及其所有后代分类下的商品；用递归 CTE 收集书籍类全部 id 后用 NOT IN 排除，避免顶级分类父级 name 为 NULL 的 NOT 误删陷阱，任意层级都正确）
WITH RECURSIVE book_cats AS (
    SELECT id FROM categories
    WHERE tenant_id = __TID__ AND (name LIKE '%书籍%' OR name LIKE '%book%' OR name LIKE '%图书%')
    UNION ALL
    SELECT c.id FROM categories c JOIN book_cats bc ON c.parent_id = bc.id
    WHERE c.tenant_id = __TID__
)
SELECT p.name, c.name AS category
FROM products p
JOIN categories c ON c.id = p.category_id AND c.tenant_id = __TID__
WHERE p.tenant_id = __TID__ AND p.category_id NOT IN (SELECT id FROM book_cats)`
		catTerm = `分类查询（多级父子结构）：当用户问"X类商品 / X类目 / X分类"时，是指按【商品目录 categories】筛选，不是按商品名称 name 匹配。分类是多级父子结构（parent_id 指向父级，0=顶级），商品通常挂在最末级分类上。MySQL 8.0【支持递归 CTE】，推荐用 WITH RECURSIVE 向下收集目标分类及其所有后代 id，再按 products.category_id 匹配（任意层级都能命中，无需关心分类有多深）。锚点匹配目标名（中英双语用 LIKE 同时匹配），递归把后代 id 也收集进来；最终 products JOIN categories 后用 category_id IN (SELECT id FROM cte) 过滤。

【反向/排除类目（如"非X类""排除X类""除X以外的商品"）的写法红线】：优先用递归 CTE 收集目标分类全部 id 后，用 category_id NOT IN (SELECT id FROM cte) 排除——完全绕开 NULL 陷阱，任意层级都正确。若仍用 LEFT JOIN 自连接方式做反向排除，则【严禁】写成 NOT (c.name LIKE ... OR c_p1.name LIKE ... OR ...) —— 顶级分类父级 name 为 NULL 时 NOT(NULL) 仍是 NULL，会被 WHERE 当 FALSE 把【所有顶级分类商品】误删（"非书籍类"明明有数据却返回空）；正确写法是 COALESCE(name,'') NOT LIKE ... AND 连接每层。`
	}
	p := sqlSystemPromptBase
	p = strings.ReplaceAll(p, "__VER_CLAUSE_1__", clause1)
	p = strings.ReplaceAll(p, "__VER_CLAUSE_8__", clause8)
	p = strings.ReplaceAll(p, "__VER_CLAUSE_CATEX__", catEx)
	p = strings.ReplaceAll(p, "__VER_CLAUSE_CATTERM__", catTerm)
	return p
}

// GenerateSQL 让模型根据表模型生成 SQL（温度 0 以求稳定）。history 提供多轮上下文。
func (s *Service) GenerateSQL(ctx context.Context, question string, history []ChatTurn) (string, error) {
	raw, err := s.llm.Chat(ctx, "genSQL", s.sqlSystemPrompt(), turnsToMessages(history), question, 0)
	if err != nil {
		return "", err
	}
	return extractSQL(raw), nil
}

// correctSQL 当生成的 SQL 未通过安全校验时，把原始问题、错误原因与错误 SQL 反馈给模型，
// 请其修正后重新输出一条合规 SQL（温度 0 以求稳定）。history 提供多轮上下文。
func (s *Service) correctSQL(ctx context.Context, question, badSQL, errMsg string, history []ChatTurn) (string, error) {
	modern := s.modernSQL()
	cteHint := "禁止 CTE/派生表/多条语句"
	jsonHint := "MySQL 5.7 不支持 -> / ->> JSON 箭头运算符，JSON 列提取一律用 JSON_EXTRACT / JSON_UNQUOTE(JSON_EXTRACT(col,'$.path'))"
	if modern {
		cteHint = "禁止多条语句（允许 CTE 与派生表）"
		jsonHint = "JSON 列提取可用 ->> / -> 箭头运算符，也可用 JSON_EXTRACT / JSON_UNQUOTE(JSON_EXTRACT(col,'$.path'))"
	}
	correction := fmt.Sprintf("原始问题：%s\n\n你刚才生成的 SQL 未通过安全校验或执行失败，原因：%s\n你生成的 SQL：\n%s\n\n请修正后重新只输出【一条】普通 SELECT（%s；%s；只能使用真实表 products, product_skus, customers, suppliers, warehouses, categories, inventories, inventory_histories, inventory_transfers, orders, order_items, order_histories, purchase_orders, purchase_order_items, product_warehouses, users；没有 sales 表，销售数据用 orders JOIN order_items JOIN products 统计）。\n常见错误自查：若报错包含 Unknown column 'x.y' 或 Unknown table，说明 x 这个别名/表没有被声明——请补上对应的 JOIN（如要取操作员姓名须 LEFT JOIN users u ... 再用 u.name），或改用已声明的别名/快照列（如 orders 用 customer_name，不要用 operator_name）；检查所有「别名.列」都已在 FROM/JOIN 中声明。",
		question, errMsg, badSQL, cteHint, jsonHint)
	msgs := append(turnsToMessages(history), Message{Role: "assistant", Content: badSQL})
	raw, err := s.llm.Chat(ctx, "correctSQL", s.sqlSystemPrompt(), msgs, correction, 0)
	if err != nil {
		return "", err
	}
	return extractSQL(raw), nil
}

// extractSQL 从模型回复中抽取纯 SQL：去代码围栏、取首个 SELECT/WITH、截到分号。
// 注意：CTE（WITH ... AS (...)）的锚点内部就含有 SELECT，若只按第一个 SELECT 截断，
// 会把 "WITH ... AS (" 前缀整段吞掉，导致 CTE 名称被当成未知表。因此当 WITH 出现在
// 第一个 SELECT 之前时，必须锚定到 WITH（CTE 的 WITH 必然位于主查询 SELECT 之前）。
func extractSQL(raw string) string {
	if m := fenceRe.FindStringSubmatch(raw); m != nil {
		raw = m[1]
	}
	raw = strings.TrimSpace(raw)
	upper := strings.ToUpper(raw)
	withIdx := strings.Index(upper, "WITH")
	selIdx := strings.Index(upper, "SELECT")
	var idx int
	if withIdx >= 0 && (selIdx < 0 || withIdx < selIdx) {
		idx = withIdx
	} else {
		idx = selIdx
	}
	if idx >= 0 {
		raw = raw[idx:]
	}
	if i := strings.Index(raw, ";"); i >= 0 {
		raw = raw[:i]
	}
	return strings.TrimSpace(raw)
}

// stripSQLNoise 去掉注释与字符串字面量，避免其中的 "."（如 JSON 路径 '$.x'、字符串里的 'a.b'）
// 被误判为「别名.列」引用。
func stripSQLNoise(sql string) string {
	re := regexp.MustCompile(`--[^\n]*`)
	s := re.ReplaceAllString(sql, " ")
	re = regexp.MustCompile(`(?s)/\*.*?\*/`)
	s = re.ReplaceAllString(s, " ")
	re = regexp.MustCompile(`'[^']*'`)
	s = re.ReplaceAllString(s, "''")
	re = regexp.MustCompile(`"[^"]*"`)
	s = re.ReplaceAllString(s, `""`)
	return s
}

// checkAliases 校验 SQL 中所有「别名.列」的前缀都已在 FROM/JOIN 中声明（含 CTE 名称与派生表别名）。
// 这是一道服务端防线：模型常会写出 u.name 却忘记 JOIN users，或引用未声明的别名，
// 这类 SQL 能过语法/表名校验，但执行时会报 Unknown column/table，应尽早拦截并触发修正重试。
func checkAliases(sql string) error {
	s := stripSQLNoise(sql)
	declared := map[string]bool{}
	// CTE 名称（如 book_cats）视作已声明，可在主查询按名称直接引用。
	for _, m := range cteNameRe.FindAllStringSubmatch(sql, -1) {
		declared[strings.ToLower(m[1])] = true
	}
	// FROM/JOIN 之后的表名与（可选）别名。RE2 无前瞻，不用「表名+别名」单正则（会把
	// "FROM a JOIN b c" 里的 JOIN 误当别名、并吞掉后续表）；改为：取 FROM/JOIN 后第 1 个标识符为表名、
	// 第 2 个标识符若不是 SQL 关键字则视为别名。明确不使用逗号（旧式逗号连接），因为 "a, u.name"
	// 会把 u 误判为连接表——模型一律用 JOIN，无需处理逗号连接。
	fromJoinRe := regexp.MustCompile(`(?i)\b(FROM|JOIN)\b`)
	for _, loc := range fromJoinRe.FindAllStringIndex(s, -1) {
		toks := identTokens(s[loc[1]:])
		if len(toks) >= 1 {
			declared[strings.ToLower(toks[0])] = true
		}
		if len(toks) >= 2 && !sqlKeywords[strings.ToUpper(toks[1])] {
			declared[strings.ToLower(toks[1])] = true
		}
	}
	// 派生表/子查询别名：") 之后的词"，跳过 SQL 关键字（如 ") WHERE"/") ORDER"）。
	for _, m := range subAliasRe.FindAllStringSubmatch(s, -1) {
		if sqlKeywords[strings.ToUpper(m[1])] {
			continue
		}
		declared[strings.ToLower(m[1])] = true
	}
	var missing []string
	seen := map[string]bool{}
	for _, m := range colRefRe.FindAllStringSubmatch(s, -1) {
		p := strings.ToLower(m[1])
		if declared[p] || seen[p] {
			continue
		}
		seen[p] = true
		missing = append(missing, p)
	}
	if len(missing) > 0 {
		return fmt.Errorf("查询引用了未声明的表/子查询别名: %s（请在 FROM/JOIN 中正确声明这些别名，或删除对其列的引用；orders 表没有 operator_name 字段，要取人名请用快照列 customer_name 或显式 JOIN users）", strings.Join(missing, ", "))
	}
	return nil
}

// identTokens 提取字符串中的标识符序列（[A-Za-z_][A-Za-z0-9_]*），忽略标点与空白。
func identTokens(s string) []string {
	re := regexp.MustCompile(`[A-Za-z_][A-Za-z0-9_]*`)
	return re.FindAllString(s, -1)
}

// ValidateFreeSQL 校验模型生成的 SQL 并注入租户、封顶行数。
// 返回最终可执行 SQL（已包裹外层 LIMIT）与绑定参数（仅 LIMIT 一个 ?）。
// 任何安全/语法不合规都返回 error，调用方应据此给出友好提示而非执行。
func ValidateFreeSQL(sql string, tenantID int64, maxRows int, modern bool) (string, []interface{}, error) {
	if cannotRe.MatchString(sql) {
		return "", nil, fmt.Errorf("问题超出可查询范围")
	}
	if err := IsReadOnlySQL(sql); err != nil {
		return "", nil, err
	}
	// CTE / 派生表：仅 MySQL 5.7（modern=false）严格禁止；8.0 放开（multiStmtRe 会误伤 CTE 的 ") SELECT" 写法）。
	if !modern && multiStmtRe.MatchString(sql) {
		return "", nil, fmt.Errorf("检测到多条语句或派生表/CTE 写法，请改写为单条 SELECT + JOIN 查询（MySQL 5.7 不支持 WITH/CTE）")
	}
	// JSON 箭头运算符 ->> / -> 仅 5.7 不支持；8.0 放开。
	if !modern && jsonArrowRe.MatchString(sql) {
		return "", nil, fmt.Errorf("MySQL 5.7 不支持 -> / ->> JSON 箭头运算符，请改用 JSON_EXTRACT(col, '$.path') 或 JSON_UNQUOTE(JSON_EXTRACT(col, '$.path')) 提取 JSON 字段")
	}
	if strings.Contains(sql, "?") {
		return "", nil, fmt.Errorf("不允许使用 ? 占位符")
	}
	if selectStarRe.MatchString(sql) {
		return "", nil, fmt.Errorf("禁止 SELECT *，请显式列出列")
	}
	if sensitiveRe.MatchString(sql) {
		return "", nil, fmt.Errorf("禁止查询敏感列")
	}
	// 别名一致性：SELECT/WHERE/JOIN 中引用的每个「别名.列」前缀都必须在 FROM/JOIN 中声明，
	// 否则执行时会报 Unknown column（如写出 u.name 却没 JOIN users）。尽早拦截以便触发修正重试。
	if err := checkAliases(sql); err != nil {
		return "", nil, err
	}

	// 表白名单
	rawTables := tableRe.FindAllStringSubmatch(sql, -1)
	if len(rawTables) == 0 {
		return "", nil, fmt.Errorf("未识别到查询表")
	}
	allowed := allowedTables
	if modern {
		// 8.0 允许 CTE：把 WITH 定义的 CTE 名称也视为合法表，避免 CTE 引用名被误判为未知表。
		if names := cteNameRe.FindAllStringSubmatch(sql, -1); len(names) > 0 {
			allowed = make(map[string]bool, len(allowedTables)+len(names))
			for k, v := range allowedTables {
				allowed[k] = v
			}
			for _, m := range names {
				allowed[strings.ToLower(m[1])] = true
			}
		}
	}
	tables := make([]string, 0, len(rawTables))
	for _, m := range rawTables {
		t := strings.ToLower(m[1])
		if !allowed[t] {
			return "", nil, fmt.Errorf("不允许查询表: %s", t)
		}
		tables = append(tables, t)
	}
	hasTenantTable := false
	for _, t := range tables {
		if tenantTables[t] {
			hasTenantTable = true
			break
		}
	}
	if !hasTenantTable {
		return "", nil, fmt.Errorf("查询必须关联至少一张带 tenant_id 的表")
	}
	if !strings.Contains(sql, tidSentinel) {
		return "", nil, fmt.Errorf("必须在每张租户表上写 %s", tidSentinel)
	}

	// 服务端注入租户（模型拿不到也不能改 tenant 的值）
	final := strings.ReplaceAll(sql, tidSentinel, strconv.FormatInt(tenantID, 10))

	// 注入后不得残留任何「硬编码的非当前租户」条件
	tid := strconv.FormatInt(tenantID, 10)
	for _, m := range tenantEqRe.FindAllStringSubmatch(final, -1) {
		if m[1] != tid {
			return "", nil, fmt.Errorf("检测到硬编码的非当前租户条件，已拒绝")
		}
	}

	// 行数封顶：用派生表包裹，避免破坏原查询结构（GROUP BY/UNION/子查询均安全）
	wrapped := fmt.Sprintf("SELECT * FROM (%s) __nlq_sub__ LIMIT ?", final)
	return wrapped, []interface{}{maxRows}, nil
}
