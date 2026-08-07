package nlq

import "testing"

func TestValidateFreeSQL(t *testing.T) {
	const tid int64 = 42

	cases := []struct {
		name    string
		sql     string
		wantErr bool
		modern  bool
		check   func(t *testing.T, final string, args []interface{})
	}{
		{
			name: "合法：单表带租户哨兵",
			sql:  "SELECT name FROM products WHERE tenant_id = __TID__ AND status = 'on_sale'",
			check: func(t *testing.T, final string, args []interface{}) {
				if want := "SELECT * FROM (SELECT name FROM products WHERE tenant_id = 42 AND status = 'on_sale') __nlq_sub__ LIMIT ?"; final != want {
					t.Fatalf("wrapped SQL 不符: %q", final)
				}
				if len(args) != 1 || args[0] != 200 {
					t.Fatalf("LIMIT 参数不符: %v", args)
				}
			},
		},
		{
			name: "合法：JOIN 并各自带租户",
			sql:  "SELECT p.name, SUM(i.quantity) FROM products p JOIN inventories i ON i.product_id = p.id AND i.tenant_id = __TID__ WHERE p.tenant_id = __TID__ GROUP BY p.name",
			check: func(t *testing.T, final string, args []interface{}) {
				if !contains(final, "p.tenant_id = 42") || !contains(final, "i.tenant_id = 42") {
					t.Fatalf("租户未注入: %q", final)
				}
			},
		},
		{name: "拒绝 SELECT *", sql: "SELECT * FROM products WHERE tenant_id = __TID__", wantErr: true},
		{name: "拒绝未知表", sql: "SELECT id FROM audit_logs WHERE tenant_id = __TID__", wantErr: true},
		{name: "合法：users 租户隔离独立查询", sql: "SELECT id, name FROM users WHERE tenant_id = __TID__",
			check: func(t *testing.T, final string, args []interface{}) {
				if !contains(final, "FROM users") || !contains(final, "tenant_id = 42") {
					t.Fatalf("users 租户未注入: %q", final)
				}
			}},
		{name: "合法：单查订单历史(order_histories)", sql: "SELECT oh.order_no, oh.op_type, oh.op_by_name, oh.created_at FROM order_histories oh WHERE oh.tenant_id = __TID__ AND oh.op_type = 'cancel' ORDER BY oh.created_at DESC LIMIT 20",
			check: func(t *testing.T, final string, args []interface{}) {
				if !contains(final, "FROM order_histories oh") || !contains(final, "oh.tenant_id = 42") {
					t.Fatalf("订单历史租户未注入: %q", final)
				}
				if !contains(final, "op_type = 'cancel'") {
					t.Fatalf("过滤条件未保留: %q", final)
				}
			}},
		{name: "合法：订单历史JOIN订单取客户", sql: "SELECT oh.order_no, oh.op_type, o.customer_name, oh.op_by_name FROM order_histories oh JOIN orders o ON o.id = oh.order_id AND o.tenant_id = __TID__ WHERE oh.tenant_id = __TID__ ORDER BY oh.created_at DESC",
			check: func(t *testing.T, final string, args []interface{}) {
				if !contains(final, "oh.tenant_id = 42") || !contains(final, "o.tenant_id = 42") {
					t.Fatalf("订单历史/订单租户未注入: %q", final)
				}
			}},
		{name: "合法：JOIN users 取操作员姓名", sql: "SELECT ih.change_type, p.id, p.name, u.name AS operator_name, ih.created_at FROM inventory_histories ih JOIN products p ON p.id = ih.product_id LEFT JOIN users u ON u.id = ih.operator_id WHERE p.tenant_id = __TID__ AND p.name = '笔记本' ORDER BY ih.created_at ASC",
			check: func(t *testing.T, final string, args []interface{}) {
				if !contains(final, "p.tenant_id = 42") {
					t.Fatalf("租户未注入: %q", final)
				}
				if !contains(final, "LEFT JOIN users u") {
					t.Fatalf("users 关联未保留: %q", final)
				}
			}},
		{name: "合法：用户原样SQL(inventory变动+操作员)", sql: "SELECT ih.change_type, p.id, i.quantity AS before_qty, i.quantity + ih.change_qty AS after_qty, ih.ref_id, u.name AS operator_name, ih.created_at FROM inventory_histories ih JOIN products p ON p.id = ih.product_id JOIN inventories i ON i.product_id = p.id AND i.warehouse_id = ih.warehouse_id LEFT JOIN users u ON u.id = ih.operator_id WHERE p.tenant_id = __TID__ AND p.name = '笔记本' ORDER BY ih.created_at ASC",
			check: func(t *testing.T, final string, args []interface{}) {
				if !contains(final, "p.tenant_id = 42") {
					t.Fatalf("租户未注入: %q", final)
				}
				if !contains(final, "LEFT JOIN users u") || !contains(final, "JOIN inventories i") {
					t.Fatalf("关联表未保留: %q", final)
				}
			}},
		{name: "合法：Top10销量(单JOIN,无sales表)", sql: "SELECT p.category_id, p.name, SUM(oi.quantity) AS total_sales_quantity FROM orders o JOIN order_items oi ON o.id = oi.order_id JOIN products p ON p.id = oi.product_id WHERE o.tenant_id = __TID__ AND p.tenant_id = __TID__ AND o.status IN ('paid','shipped','completed') AND o.created_at >= DATE_FORMAT(CURDATE(),'%Y-%m-01') GROUP BY p.id, p.category_id, p.name ORDER BY total_sales_quantity DESC LIMIT 10",
			check: func(t *testing.T, final string, args []interface{}) {
				if !contains(final, "o.tenant_id = 42") || !contains(final, "p.tenant_id = 42") {
					t.Fatalf("租户未注入: %q", final)
				}
				if !contains(final, "JOIN order_items oi") || !contains(final, "JOIN products p") {
					t.Fatalf("关联表未保留: %q", final)
				}
			}},
		{name: "拒绝多语句/CTE残缺写法", sql: "SELECT o.id, oi.product_id, SUM(oi.quantity) AS total_quantity FROM orders o JOIN order_items oi ON o.id = oi.order_id WHERE o.tenant_id = __TID__ GROUP BY o.id, oi.product_id ) SELECT p.name FROM sales s JOIN products p ON p.id = s.product_id WHERE p.tenant_id = __TID__", wantErr: true},
		{name: "拒绝CTE(MySQL5.7不支持WITH)", sql: "WITH sales AS (SELECT oi.product_id, SUM(oi.quantity) q FROM orders o JOIN order_items oi ON o.id = oi.order_id WHERE o.tenant_id = __TID__ GROUP BY oi.product_id) SELECT p.name FROM sales JOIN products p ON p.id = sales.product_id WHERE p.tenant_id = __TID__", wantErr: true},
		{name: "拒绝 JSON 箭头 ->> (MySQL5.7不支持)", sql: "SELECT oh.created_at, CONCAT(before->>'$.status',' -> ',after->>'$.status') AS chg FROM order_histories oh WHERE oh.tenant_id = __TID__ AND oh.order_no = 'NO1' ORDER BY oh.created_at ASC", wantErr: true},
		{name: "拒绝 JSON 箭头 -> (MySQL5.7不支持)", sql: "SELECT oh.created_at, before->'$.status' FROM order_histories oh WHERE oh.tenant_id = __TID__ AND oh.order_no = 'NO1'", wantErr: true},
		{name: "合法：JSON_EXTRACT 提取 JSON 成员(兼容5.7)", sql: "SELECT oh.created_at AS 时间, CONCAT(JSON_UNQUOTE(JSON_EXTRACT(before,'$.status')), ' -> ', JSON_UNQUOTE(JSON_EXTRACT(after,'$.status'))) AS 状态变更, u.name AS 操作者 FROM order_histories oh LEFT JOIN users u ON u.id = oh.op_by WHERE oh.tenant_id = __TID__ AND oh.order_no = 'NO1' ORDER BY oh.created_at ASC",
			check: func(t *testing.T, final string, args []interface{}) {
				if !contains(final, "FROM order_histories oh") || !contains(final, "oh.tenant_id = 42") {
					t.Fatalf("订单历史租户未注入: %q", final)
				}
				if contains(final, "->>") {
					t.Fatalf("不应残留 JSON 箭头运算符 ->>: %q", final)
				}
			}},
		{name: "合法：NULLIF 包裹避免空串 Invalid JSON(兼容5.7)", sql: "SELECT oh.created_at AS 时间, CONCAT(JSON_UNQUOTE(JSON_EXTRACT(NULLIF(before, ''), '$.status')), ' -> ', JSON_UNQUOTE(JSON_EXTRACT(NULLIF(after, ''), '$.status'))) AS 状态变更, u.name AS 操作者 FROM order_histories oh LEFT JOIN users u ON u.id = oh.op_by WHERE oh.tenant_id = __TID__ AND oh.order_no = 'NO1' ORDER BY oh.created_at ASC",
			check: func(t *testing.T, final string, args []interface{}) {
				if !contains(final, "FROM order_histories oh") || !contains(final, "oh.tenant_id = 42") {
					t.Fatalf("订单历史租户未注入: %q", final)
				}
				if contains(final, "->>") || contains(final, "->'") {
					t.Fatalf("不应残留 JSON 箭头运算符: %q", final)
				}
			}},
		{name: "现代模式：允许 CTE (MySQL8.0)", modern: true,
			sql: "WITH sales AS (SELECT oi.product_id, SUM(oi.quantity) q FROM orders o JOIN order_items oi ON o.id = oi.order_id WHERE o.tenant_id = __TID__ GROUP BY oi.product_id) SELECT p.name FROM sales JOIN products p ON p.id = sales.product_id WHERE p.tenant_id = __TID__",
			check: func(t *testing.T, final string, args []interface{}) {
				if !contains(final, "WITH sales AS") {
					t.Fatalf("CTE 未被保留: %q", final)
				}
				if !contains(final, "p.tenant_id = 42") {
					t.Fatalf("租户未注入: %q", final)
				}
			}},
		{name: "现代模式：允许 JSON 箭头 ->> (MySQL8.0)", modern: true,
			sql: "SELECT oh.created_at, CONCAT(before->>'$.status',' -> ',after->>'$.status') AS chg FROM order_histories oh WHERE oh.tenant_id = __TID__ AND oh.order_no = 'NO1' ORDER BY oh.created_at ASC",
			check: func(t *testing.T, final string, args []interface{}) {
				if !contains(final, "->>") {
					t.Fatalf("JSON 箭头运算符 ->> 未被保留: %q", final)
				}
				if !contains(final, "oh.tenant_id = 42") {
					t.Fatalf("租户未注入: %q", final)
				}
			}},
		{name: "拒绝幻觉表sales", sql: "SELECT p.name, SUM(s.q) FROM sales s JOIN products p ON p.id = s.product_id WHERE p.tenant_id = __TID__", wantErr: true},
		{name: "拒绝 users 敏感列", sql: "SELECT id, password FROM users WHERE tenant_id = __TID__", wantErr: true},
		{name: "拒绝敏感列", sql: "SELECT password FROM products WHERE tenant_id = __TID__", wantErr: true},
		{name: "拒绝缺少哨兵", sql: "SELECT name FROM products WHERE status = 'on_sale'", wantErr: true},
		{name: "拒绝硬编码其他租户", sql: "SELECT name FROM products WHERE tenant_id = 999", wantErr: true},
		{name: "拒绝写操作", sql: "UPDATE products SET name = 'x' WHERE tenant_id = __TID__", wantErr: true},
		{name: "拒绝无租户表(仅关联表)", sql: "SELECT * FROM product_warehouses", wantErr: true},
		{name: "拒绝 ? 占位符", sql: "SELECT name FROM products WHERE tenant_id = __TID__ AND id = ?", wantErr: true},
		{name: "拒绝 CANNOT 标记", sql: "-- CANNOT", wantErr: true},
		{name: "现代模式：允许递归CTE做多级分类追溯(MySQL8.0)", modern: true,
			sql: `WITH RECURSIVE book_cats AS (
    SELECT id FROM categories
    WHERE tenant_id = __TID__ AND (name LIKE '%书籍%' OR name LIKE '%book%')
    UNION ALL
    SELECT c.id FROM categories c JOIN book_cats bc ON c.parent_id = bc.id
    WHERE c.tenant_id = __TID__
)
SELECT p.id, p.name, c.name AS category
FROM products p
JOIN categories c ON c.id = p.category_id AND c.tenant_id = __TID__
WHERE p.tenant_id = __TID__ AND p.category_id IN (SELECT id FROM book_cats)`,
			check: func(t *testing.T, final string, args []interface{}) {
				if !contains(final, "WITH RECURSIVE book_cats AS") {
					t.Fatalf("递归 CTE 未被保留: %q", final)
				}
				if !contains(final, "p.tenant_id = 42") {
					t.Fatalf("租户未注入: %q", final)
				}
			}},
		{name: "拒绝引用未声明别名 u（写出 u.name 却没 JOIN users）", sql: "SELECT o.order_no, u.name FROM orders o WHERE o.tenant_id = __TID__", wantErr: true},
		{name: "拒绝引用未声明别名（多CTE但漏 JOIN users）", modern: true,
			sql: `WITH RECURSIVE book_cats AS (
    SELECT id FROM categories WHERE tenant_id = __TID__ AND (name LIKE '%书籍%')
    UNION ALL
    SELECT c.id FROM categories c JOIN book_cats bc ON c.parent_id = bc.id WHERE c.tenant_id = __TID__
),
book_products AS (
    SELECT p.id FROM products p JOIN book_cats bc ON p.category_id = bc.id WHERE p.tenant_id = __TID__
)
SELECT DISTINCT o.order_no, o.created_at, u.name AS operator_name
FROM orders o
JOIN order_items oi ON o.id = oi.order_id
LEFT JOIN book_products bp ON oi.product_id = bp.id
WHERE o.tenant_id = __TID__ AND bp.id IS NULL
ORDER BY o.created_at DESC`, wantErr: true},
		{name: "合法：多CTE排除书籍类订单(改用 customer_name 快照列)", modern: true,
			sql: `WITH RECURSIVE book_cats AS (
    SELECT id FROM categories WHERE tenant_id = __TID__ AND (name LIKE '%书籍%')
    UNION ALL
    SELECT c.id FROM categories c JOIN book_cats bc ON c.parent_id = bc.id WHERE c.tenant_id = __TID__
),
book_products AS (
    SELECT p.id FROM products p JOIN book_cats bc ON p.category_id = bc.id WHERE p.tenant_id = __TID__
)
SELECT DISTINCT o.order_no, o.created_at, o.customer_name
FROM orders o
JOIN order_items oi ON o.id = oi.order_id
LEFT JOIN book_products bp ON oi.product_id = bp.id
WHERE o.tenant_id = __TID__ AND bp.id IS NULL
ORDER BY o.created_at DESC`,
			check: func(t *testing.T, final string, args []interface{}) {
				if !contains(final, "WITH RECURSIVE book_cats AS") {
					t.Fatalf("递归 CTE 未被保留: %q", final)
				}
				if !contains(final, "book_products bp") {
					t.Fatalf("book_products 关联未保留: %q", final)
				}
				if !contains(final, "o.tenant_id = 42") {
					t.Fatalf("租户未注入: %q", final)
				}
			}},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			final, args, err := ValidateFreeSQL(c.sql, tid, 200, c.modern)
			if c.wantErr {
				if err == nil {
					t.Fatalf("期望报错但未报；final=%q", final)
				}
				return
			}
			if err != nil {
				t.Fatalf("意外报错: %v", err)
			}
			if c.check != nil {
				c.check(t, final, args)
			}
		})
	}
}

func TestExtractSQL(t *testing.T) {
	cases := []struct {
		name string
		raw  string
		want string // 期望抽取出的纯 SQL（已去围栏、截到分号、trim）
	}{
		{
			name: "递归CTE带解释前缀与代码围栏：不得截断 WITH 前缀",
			raw: `为了查询非书籍类商品，并确保排除所有书籍及其后代分类下的商品，我们可以使用递归CTE来收集所有书籍类及其子类的ID，然后在主查询中通过NOT IN条件进行过滤。以下是具体的SQL语句：

` + "```sql" + `
WITH RECURSIVE book_cats AS (
    SELECT id FROM categories WHERE tenant_id = __TID__ AND (name LIKE '%书籍%' OR name LIKE '%book%')
    UNION ALL
    SELECT c.id FROM categories c JOIN book_cats bc ON c.parent_id = bc.id WHERE c.tenant_id = __TID__
)
SELECT p.id, p.name, c.name AS category
FROM products p
JOIN categories c ON c.id = p.category_id AND c.tenant_id = __TID__
WHERE p.tenant_id = __TID__ AND p.category_id NOT IN (SELECT id FROM book_cats);
` + "```",
			want: "WITH RECURSIVE book_cats AS (\n    SELECT id FROM categories WHERE tenant_id = __TID__ AND (name LIKE '%书籍%' OR name LIKE '%book%')\n    UNION ALL\n    SELECT c.id FROM categories c JOIN book_cats bc ON c.parent_id = bc.id WHERE c.tenant_id = __TID__\n)\nSELECT p.id, p.name, c.name AS category\nFROM products p\nJOIN categories c ON c.id = p.category_id AND c.tenant_id = __TID__\nWHERE p.tenant_id = __TID__ AND p.category_id NOT IN (SELECT id FROM book_cats)",
		},
		{
			name: "普通SELECT：锚定到第一个 SELECT",
			raw:  "以下是SQL：\n```sql\nSELECT id, name FROM products WHERE tenant_id = __TID__;\n```",
			want: "SELECT id, name FROM products WHERE tenant_id = __TID__",
		},
		{
			name: "无围栏的裸CTE：锚定到 WITH",
			raw:  "WITH t AS (SELECT id FROM products WHERE tenant_id = __TID__) SELECT * FROM t",
			want: "WITH t AS (SELECT id FROM products WHERE tenant_id = __TID__) SELECT * FROM t",
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := extractSQL(c.raw)
			if got != c.want {
				t.Fatalf("extractSQL 不符:\n got=%q\nwant=%q", got, c.want)
			}
		})
	}
}

func TestAliasTableMap(t *testing.T) {
	cases := []struct {
		name string
		sql  string
		want map[string]string // 别名(小写)→表(小写)
	}{
		{
			name: "简单 FROM + JOIN 带别名",
			sql:  "SELECT p.name FROM products p JOIN inventories i ON i.product_id = p.id WHERE p.tenant_id = __TID__",
			want: map[string]string{"p": "products", "products": "products", "i": "inventories", "inventories": "inventories"},
		},
		{
			name: "LEFT JOIN users u 与无别名表",
			sql:  "SELECT ih.change_type, u.name FROM inventory_histories ih LEFT JOIN users u ON u.id = ih.operator_id WHERE ih.tenant_id = __TID__",
			want: map[string]string{"ih": "inventory_histories", "inventory_histories": "inventory_histories", "u": "users", "users": "users"},
		},
		{
			name: "INNER JOIN 与 AS 显式别名",
			sql:  "SELECT o.order_no FROM orders o INNER JOIN customers AS c ON c.id = o.customer_id WHERE o.tenant_id = __TID__",
			want: map[string]string{"o": "orders", "orders": "orders", "c": "customers", "customers": "customers"},
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := aliasTableMap(c.sql)
			for k, v := range c.want {
				if got[k] != v {
					t.Fatalf("aliasTableMap[%q]=%q, want %q (sql=%q)", k, got[k], v, c.sql)
				}
			}
		})
	}
}

func contains(s, sub string) bool {
	return len(s) >= len(sub) && (func() bool {
		for i := 0; i+len(sub) <= len(s); i++ {
			if s[i:i+len(sub)] == sub {
				return true
			}
		}
		return false
	})()
}

func TestParseSelfCheck(t *testing.T) {
	cases := []struct {
		raw  string
		want string
	}{
		{"OK", ""},
		{"ok，条件都是用户要求的", ""},
		{"REMOVE: 多了未经询问的日期范围过滤 o.created_at >= ...", "多了未经询问的日期范围过滤 o.created_at >= ..."},
		{"我认为 REMOVE: 应去掉状态限制", "应去掉状态限制"},
		{"其它无关文字", ""},
	}
	for _, c := range cases {
		if got := parseSelfCheck(c.raw); got != c.want {
			t.Fatalf("parseSelfCheck(%q)=%q, want %q", c.raw, got, c.want)
		}
	}
}

func TestParseEmptyCheck(t *testing.T) {
	if ok, _ := parseEmptyCheck("LOOSEN: 去掉日期窗口限制"); !ok {
		t.Fatalf("期望 LOOSEN=true")
	}
	if ok, _ := parseEmptyCheck("NODATA"); ok {
		t.Fatalf("期望 NODATA→false")
	}
	if ok, _ := parseEmptyCheck("其它文字"); ok {
		t.Fatalf("期望其它→false")
	}
}
