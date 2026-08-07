package model

// DashboardStats 仪表盘聚合指标（全部按租户隔离，实时从库计算）
type DashboardStats struct {
	// 基础档案
	ProductTotal   int64 `json:"productTotal"`   // 商品总数
	ProductOnSale  int64 `json:"productOnSale"`  // 在售商品数
	CustomerTotal  int64 `json:"customerTotal"`  // 客户数
	SupplierTotal  int64 `json:"supplierTotal"`  // 供应商数
	WarehouseTotal int64 `json:"warehouseTotal"` // 仓库数

	// 订单
	OrderTotal      int64 `json:"orderTotal"`      // 订单总数
	OrderProcessing int64 `json:"orderProcessing"` // 进行中订单（待确认/已确认/已发货）
	OrderThisMonth  int64 `json:"orderThisMonth"`  // 本月订单数

	// 金额（人民币）
	SalesThisMonth    float64 `json:"salesThisMonth"`    // 本月销售额（已确认/已发货/已完成）
	PurchaseTotal     float64 `json:"purchaseTotal"`     // 采购总额（已入库）
	PurchaseThisMonth float64 `json:"purchaseThisMonth"` // 本月采购额（已入库）

	// 库存预警
	LowStockCount int64          `json:"lowStockCount"` // 预警商品数
	LowStockItems []LowStockItem `json:"lowStockItems"` // 预警明细（缺货优先，最多 50 条）

	// 图表聚合（按租户隔离）
	OrderStatusStats []StatusCount `json:"orderStatusStats"` // 订单状态分布
	CategoryStats    []NameCount   `json:"categoryStats"`    // 各分类商品数量
	CustomerTrend    []MonthCount  `json:"customerTrend"`    // 近 6 个月新增客户数

	MonthLabel string `json:"monthLabel"` // 形如 "2026年07月"
}

// LowStockItem 库存预警明细（按 SKU 维度，安全库存已下沉到 SKU）
type LowStockItem struct {
	ProductID        int64  `json:"productId"`
	SkuID            int64  `json:"skuId"`
	Name             string `json:"name"`     // 商品(SPU)名称
	SkuCode          string `json:"skuCode"`  // SKU 编码
	AvailableStock   int64  `json:"availableStock"`   // 可用库存（不含锁定）
	WarningThreshold int64  `json:"warningThreshold"` // 安全库存阈值（0 表示未设置）
	Level            string `json:"level"`            // "out" 缺货 | "low" 低于安全库存
}

// 图表聚合基础结构

// NameCount 名称-计数（用于分类分布等）
type NameCount struct {
	Name  string `json:"name"`
	Count int64  `json:"count"`
}

// StatusCount 状态-计数（用于订单状态分布）
type StatusCount struct {
	Status string `json:"status"`
	Count  int64  `json:"count"`
}

// MonthCount 月份-计数（用于趋势图）
type MonthCount struct {
	Month string `json:"month"` // 形如 "2026-02"
	Count int64  `json:"count"`
}
