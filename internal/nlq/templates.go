package nlq

import (
	"strings"
)

// ParamType 参数类型（模型在 JSON 中填写的值类型）
type ParamType string

const (
	ParamInt    ParamType = "int"
	ParamString ParamType = "string"
	ParamMonth  ParamType = "month" // YYYY-MM
)

// ParamSpec 模板参数说明（供模型填写）
type ParamSpec struct {
	Name     string    // 参数名（模型在 JSON 中使用的 key）
	Type     ParamType // 值类型
	Required bool      // 是否必填
	Default  interface{}
	Prompt   string // 给模型的填写指引
}

// QueryTemplate 一个只读分析查询模板。
// SQL 中的 ? 占位符：前 TenantParams 个固定为 tenant_id（由系统注入），其余依次对应 Params。
// 所有模板均自带 tenant_id 过滤，确保多租户隔离。
type QueryTemplate struct {
	ID           string
	Description  string
	SQL          string
	TenantParams int // SQL 中 tenant_id 占位符数量，默认 1
	Params       []ParamSpec
}

// templates 预置的只读分析查询模板（覆盖销售/采购/库存/订单/档案等常见问法）。
var templates = []QueryTemplate{
	{
		ID:          "sales_this_month",
		Description: "本月销售额与订单数（已确认/已发货/已完成订单）",
		SQL: `SELECT COALESCE(SUM(total_amount),0) AS sales_amount, COUNT(*) AS order_count
		      FROM orders WHERE tenant_id = ? AND status IN ('paid','shipped','completed')
		      AND DATE_FORMAT(created_at,'%Y-%m') = DATE_FORMAT(NOW(),'%Y-%m')`,
	},
	{
		ID:          "purchase_this_month",
		Description: "本月采购额与采购单数（已入库采购单）",
		SQL: `SELECT COALESCE(SUM(total_amount),0) AS purchase_amount, COUNT(*) AS po_count
		      FROM purchase_orders WHERE tenant_id = ? AND status = 'completed'
		      AND DATE_FORMAT(created_at,'%Y-%m') = DATE_FORMAT(NOW(),'%Y-%m')`,
	},
	{
		ID:          "sales_trend",
		Description: "近 N 个月销售趋势（按月汇总销售额与订单数）",
		SQL: `SELECT DATE_FORMAT(created_at,'%Y-%m') AS month, COALESCE(SUM(total_amount),0) AS sales_amount, COUNT(*) AS order_count
		      FROM orders WHERE tenant_id = ? AND status IN ('paid','shipped','completed')
		      AND created_at >= DATE_SUB(NOW(), INTERVAL ? MONTH)
		      GROUP BY month ORDER BY month`,
		Params: []ParamSpec{{Name: "months", Type: ParamInt, Required: false, Default: 6, Prompt: "统计最近几个月，默认 6"}},
	},
	{
		ID:          "low_stock",
		Description: "低于安全库存的在售商品（可用库存 < 阈值）",
		SQL: `SELECT p.name AS product, sk.sku_code AS sku, COALESCE(SUM(i.quantity),0) AS available, sk.warning_threshold AS threshold
		      FROM products p JOIN product_skus sk ON sk.product_id = p.id AND sk.tenant_id = p.tenant_id
		      JOIN inventories i ON i.sku_id = sk.id AND i.tenant_id = p.tenant_id
		      WHERE p.tenant_id = ? AND p.status = 'on_sale' AND sk.status = 'on_sale' AND sk.warning_threshold > 0
		      GROUP BY p.id, p.name, sk.sku_code, sk.warning_threshold
		      HAVING COALESCE(SUM(i.quantity),0) < sk.warning_threshold
		      ORDER BY available ASC LIMIT 50`,
	},
	{
		ID:          "inventory_by_warehouse",
		Description: "各仓库库存概况（可用/锁定/在库总量）",
		SQL: `SELECT w.name AS warehouse, COALESCE(SUM(i.quantity),0) AS available,
		             COALESCE(SUM(i.locked_quantity),0) AS locked,
		             COALESCE(SUM(i.quantity + i.locked_quantity),0) AS total
		      FROM warehouses w LEFT JOIN inventories i ON i.warehouse_id = w.id AND i.tenant_id = w.tenant_id
		      WHERE w.tenant_id = ? GROUP BY w.id, w.name ORDER BY total DESC`,
	},
	{
		ID:          "top_products",
		Description: "销量 Top N 商品（按已确认订单明细数量）",
		SQL: `SELECT oi.product_name AS product, SUM(oi.quantity) AS qty, COALESCE(SUM(oi.amount),0) AS amount
		      FROM order_items oi JOIN orders o ON o.id = oi.order_id AND o.tenant_id = oi.tenant_id
		      WHERE oi.tenant_id = ? AND o.status IN ('paid','shipped','completed')
		      GROUP BY oi.product_id, oi.product_name ORDER BY qty DESC LIMIT ?`,
		Params: []ParamSpec{{Name: "limit", Type: ParamInt, Required: false, Default: 10, Prompt: "取前几名，默认 10"}},
	},
	{
		ID:          "order_status_summary",
		Description: "订单各状态数量分布",
		SQL:         `SELECT status, COUNT(*) AS count FROM orders WHERE tenant_id = ? GROUP BY status`,
	},
	{
		ID:          "recent_orders",
		Description: "最近 N 笔订单（订单号/客户/状态/金额/时间）",
		SQL: `SELECT order_no, customer_name, status, total_amount, created_at
		      FROM orders WHERE tenant_id = ? ORDER BY created_at DESC LIMIT ?`,
		Params: []ParamSpec{{Name: "limit", Type: ParamInt, Required: false, Default: 10, Prompt: "取最近几笔，默认 10"}},
	},
	{
		ID:          "stock_in_out_trend",
		Description: "近 N 月入库/出库流水汇总（按变动类型）",
		SQL: `SELECT DATE_FORMAT(created_at,'%Y-%m') AS month, change_type, COALESCE(SUM(change_qty),0) AS qty
		      FROM inventory_histories WHERE tenant_id = ? AND change_type IN ('stock_in','stock_out')
		      AND created_at >= DATE_SUB(NOW(), INTERVAL ? MONTH)
		      GROUP BY month, change_type ORDER BY month`,
		Params: []ParamSpec{{Name: "months", Type: ParamInt, Required: false, Default: 6, Prompt: "统计最近几个月，默认 6"}},
	},
	{
		ID:          "transfer_recent",
		Description: "最近的库存调拨记录（源仓→目标仓、商品、数量、备注、操作人）",
		SQL: `SELECT it.id AS transfer_id, p.name AS product, fw.name AS from_warehouse, tw.name AS to_warehouse,
		             it.quantity, it.remark, it.operator_name, it.created_at
		      FROM inventory_transfers it
		      JOIN products p ON p.id = it.product_id
		      JOIN warehouses fw ON fw.id = it.from_warehouse_id
		      JOIN warehouses tw ON tw.id = it.to_warehouse_id
		      WHERE it.tenant_id = ? ORDER BY it.created_at DESC LIMIT ?`,
		Params: []ParamSpec{{Name: "limit", Type: ParamInt, Required: false, Default: 20, Prompt: "取最近几条，默认 20"}},
	},
	{
		ID:          "product_price_currency",
		Description: "各商品的单价与货币单位（price 配 currency 货币枚举 code）",
		SQL: `SELECT sk.sku_code AS sku, p.name AS product, sk.price, sk.currency, p.unit
		      FROM products p JOIN product_skus sk ON sk.product_id = p.id AND sk.tenant_id = p.tenant_id
		      WHERE p.tenant_id = ? ORDER BY p.id, sk.id LIMIT ?`,
		Params: []ParamSpec{{Name: "limit", Type: ParamInt, Required: false, Default: 50, Prompt: "取前几条，默认 50"}},
	},
	{
		ID:          "currency_distribution",
		Description: "不同货币单位的商品数量分布（按 currency 枚举 code 分组）",
		SQL:         `SELECT sk.currency, COUNT(*) AS product_count FROM product_skus sk WHERE sk.tenant_id = ? GROUP BY sk.currency`,
	},
	{
		ID:          "overview",
		Description: "档案数量概览（商品/客户/供应商/仓库/订单/采购单）",
		SQL: `SELECT 'products' AS name, COUNT(*) AS value FROM products WHERE tenant_id = ?
		      UNION ALL SELECT 'customers', COUNT(*) FROM customers WHERE tenant_id = ?
		      UNION ALL SELECT 'suppliers', COUNT(*) FROM suppliers WHERE tenant_id = ?
		      UNION ALL SELECT 'warehouses', COUNT(*) FROM warehouses WHERE tenant_id = ?
		      UNION ALL SELECT 'orders', COUNT(*) FROM orders WHERE tenant_id = ?
		      UNION ALL SELECT 'purchase_orders', COUNT(*) FROM purchase_orders WHERE tenant_id = ?`,
		TenantParams: 6,
	},
}

// GetTemplate 按 ID 查找模板。
func GetTemplate(id string) (QueryTemplate, bool) {
	for _, t := range templates {
		if t.ID == id {
			return t, true
		}
	}
	return QueryTemplate{}, false
}

// catalogText 生成给模型看的模板清单文本。
func catalogText() string {
	var b strings.Builder
	for _, t := range templates {
		b.WriteString("- ")
		b.WriteString(t.ID)
		b.WriteString(": ")
		b.WriteString(t.Description)
		if len(t.Params) > 0 {
			b.WriteString("（参数：")
			parts := make([]string, 0, len(t.Params))
			for _, p := range t.Params {
				parts = append(parts, p.Name)
			}
			b.WriteString(strings.Join(parts, "、"))
			b.WriteString("）")
		}
		b.WriteString("\n")
	}
	return b.String()
}
