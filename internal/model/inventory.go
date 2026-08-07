package model

import (
	"time"

	"gorm.io/gorm"
)

// 库存变动类型
const (
	InvChangeIn       = "stock_in"  // 入库（采购/手动/退货回补）
	InvChangeOut      = "stock_out" // 出库（销售发货）
	InvChangeAdjust   = "adjust"    // 调整（盘盈/盘亏）
	InvChangeTransfer = "transfer"  // 调拨
	InvChangeReserve  = "reserve"   // 预留（订单确认，可用→锁定）
	InvChangeRelease  = "release"   // 释放预留（订单取消未发货，锁定→可用）
	InvChangeReturn   = "return"    // 退货回补（实物退回，可用增加）
)

// 库存变动关联单据类型
const (
	InvRefOrder    = "order"    // 关联销售订单（出库）
	InvRefManual   = "manual"   // 手动入库/调整
	InvRefAdjust   = "adjust"   // 盘点调整
	InvRefPurchase = "purchase" // 关联采购单（入库）
	InvRefTransfer = "transfer" // 关联调拨单（跨仓库）
)

// Inventory 库存（按「仓库 + SKU」记录，一个 SKU 可分布在多个仓库）。
// ProductID 为冗余字段，便于按 SPU 维度聚合查询；唯一约束在 (tenant, warehouse, sku)。
type Inventory struct {
	ID             int64          `json:"id" gorm:"primaryKey;autoIncrement;comment:主键"`
	TenantID       int64          `json:"tenantId" gorm:"uniqueIndex:idx_inv_tws;not null;comment:租户ID(多租户隔离)"`
	WarehouseID    int64          `json:"warehouseId" gorm:"uniqueIndex:idx_inv_tws;not null;comment:仓库ID"`
	SkuID          int64          `json:"skuId" gorm:"uniqueIndex:idx_inv_tws;not null;comment:SKU ID"`
	ProductID      int64          `json:"productId" gorm:"index;not null;comment:商品(SPU)ID(冗余,便于聚合)"`
	Quantity       int64          `json:"quantity" gorm:"default:0;comment:当前可用库存"`
	LockedQuantity int64          `json:"lockedQuantity" gorm:"default:0;comment:锁定(在途)库存"`
	CreatedAt      time.Time      `json:"createdAt"`
	UpdatedAt      time.Time      `json:"updatedAt"`
	DeletedAt      gorm.DeletedAt `json:"-" gorm:"index;comment:软删除时间"`
}

// InventoryHistory 库存变动流水（每次库存变化都留痕）
type InventoryHistory struct {
	ID           int64     `json:"id" gorm:"primaryKey;autoIncrement;comment:主键"`
	TenantID     int64     `json:"tenantId" gorm:"index;not null;comment:租户ID(多租户隔离)"`
	WarehouseID  int64     `json:"warehouseId" gorm:"index;comment:仓库ID"`
	ProductID    int64     `json:"productId" gorm:"index;comment:商品(SPU)ID"`
	SkuID        int64     `json:"skuId" gorm:"index;comment:SKU ID"`
	ChangeType   string    `json:"changeType"`   // 见 InvChange* 常量
	ChangeQty    int64     `json:"changeQty"`    // 可用库存变动数量（正=增加，负=减少）
	BeforeQty    int64     `json:"beforeQty"`    // 变动前可用库存
	AfterQty     int64     `json:"afterQty"`     // 变动后可用库存
	BeforeLocked int64     `json:"beforeLocked"` // 变动前锁定库存
	AfterLocked  int64     `json:"afterLocked"`  // 变动后锁定库存
	RefType      string    `json:"refType"`      // 关联单据类型：order/manual/adjust/purchase
	RefID        int64     `json:"refId"`        // 关联单据 ID（如订单 ID）
	Remark       string    `json:"remark" gorm:"size:200;comment:备注"`
	OperatorID   int64     `json:"operatorId"` // 操作人
	CreatedAt    time.Time `json:"createdAt"`
}

// InventoryTransfer 库存调拨单（一次调拨一条记录，便于查询历史与追溯）
// 与库存流水 InventoryHistory 互补：流水记录每笔可用库存变动（转出/转入两笔），
// 本表是一条业务维度的调拨记录（源仓→目标仓、SKU、数量、备注、操作人）。
type InventoryTransfer struct {
	ID              int64          `json:"id" gorm:"primaryKey;autoIncrement;comment:主键"`
	TenantID        int64          `json:"tenantId" gorm:"index;not null;comment:租户ID(多租户隔离)"`
	FromWarehouseID int64          `json:"fromWarehouseId" gorm:"index;not null;comment:源仓库ID"`
	ToWarehouseID   int64          `json:"toWarehouseId" gorm:"index;not null;comment:目标仓库ID"`
	ProductID       int64          `json:"productId" gorm:"index;not null;comment:商品(SPU)ID"`
	SkuID           int64          `json:"skuId" gorm:"index;not null;comment:SKU ID"`
	Quantity        int64          `json:"quantity" gorm:"not null;comment:调拨数量"`
	Remark          string         `json:"remark" gorm:"size:200;comment:备注"`
	OperatorID      int64          `json:"operatorId" gorm:"comment:操作人"`
	OperatorName    string         `json:"operatorName" gorm:"size:64;comment:操作人姓名(快照)"`
	CreatedAt       time.Time      `json:"createdAt"`
}

// CreateInventoryRequest 入库/调整请求
type CreateInventoryRequest struct {
	WarehouseID int64  `json:"warehouseId" binding:"required"`
	ProductID   int64  `json:"productId" binding:"required"`
	SkuID       int64  `json:"skuId" binding:"required"`
	Quantity    int64  `json:"quantity" binding:"required"` // 变动数量（正=增加，负=减少）
	ChangeType  string `json:"changeType"`                  // stock_in / adjust
	Remark      string `json:"remark"`
}

// TransferRequest 库存调拨请求（跨仓库转移，原子操作）
type TransferRequest struct {
	FromWarehouseID int64  `json:"fromWarehouseId" binding:"required"` // 源仓库
	ToWarehouseID   int64  `json:"toWarehouseId" binding:"required"`  // 目标仓库
	ProductID       int64  `json:"productId" binding:"required"`
	SkuID           int64  `json:"skuId" binding:"required"`
	Quantity        int64  `json:"quantity" binding:"required"` // 转移数量（必须 > 0）
	Remark          string `json:"remark"`
}

// ListInventoryQuery 库存列表查询（可按仓库/商品/SKU过滤，createdAt/updatedAt 区间）
type ListInventoryQuery struct {
	ListQuery
	WarehouseID    int64  `json:"warehouseId" form:"warehouseId"`
	ProductID      int64  `json:"productId" form:"productId"`
	SkuID          int64  `json:"skuId" form:"skuId"`
	CreatedAtStart string `form:"createdAtStart"`
	CreatedAtEnd   string `form:"createdAtEnd"`
	UpdatedAtStart string `form:"updatedAtStart"`
	UpdatedAtEnd   string `form:"updatedAtEnd"`
}

// ListHistoryQuery 库存流水查询（createdAt 区间）
type ListHistoryQuery struct {
	ListQuery
	WarehouseID    int64  `json:"warehouseId" form:"warehouseId"`
	ProductID      int64  `json:"productId" form:"productId"`
	SkuID          int64  `json:"skuId" form:"skuId"`
	CreatedAtStart string `form:"createdAtStart"`
	CreatedAtEnd   string `form:"createdAtEnd"`
}

// ListTransferQuery 调拨历史查询（可按源仓/目标仓/商品/SKU过滤，createdAt 区间）
type ListTransferQuery struct {
	ListQuery
	FromWarehouseID int64  `json:"fromWarehouseId" form:"fromWarehouseId"`
	ToWarehouseID   int64  `json:"toWarehouseId" form:"toWarehouseId"`
	ProductID       int64  `json:"productId" form:"productId"`
	SkuID           int64  `json:"skuId" form:"skuId"`
	CreatedAtStart  string `json:"createdAtStart" form:"createdAtStart"`
	CreatedAtEnd    string `json:"createdAtEnd" form:"createdAtEnd"`
}
