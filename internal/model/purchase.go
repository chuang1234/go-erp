package model

import (
	"time"

	"gorm.io/gorm"
)

// 采购单状态
const (
	PurchaseStatusPending   = "pending"   // 待入库（已建单，未入库）
	PurchaseStatusCompleted = "completed" // 已入库（已确认收货并增加库存）
	PurchaseStatusCancelled = "cancelled" // 已取消
)

// PurchaseOrder 采购单（主表）
type PurchaseOrder struct {
	ID           int64               `json:"id" gorm:"primaryKey;autoIncrement;comment:主键"`
	TenantID     int64               `json:"tenantId" gorm:"index;not null;comment:租户ID(多租户隔离)"`
	OrderNo      string              `json:"orderNo" gorm:"size:50;not null;uniqueIndex:idx_tenant_pono;comment:采购单号(租户内唯一)"`
	SupplierID   int64               `json:"supplierId" gorm:"index;not null;default:0;comment:关联供应商ID"`
	SupplierName string              `json:"supplierName" gorm:"size:128;comment:建单时供应商名快照"`
	WarehouseID  int64               `json:"warehouseId" gorm:"index;not null;default:0;comment:收货仓库ID"`
	Status       string              `json:"status" gorm:"size:20;not null;default:'pending';comment:采购单状态:pending/completed/cancelled"`
	TotalAmount  float64             `json:"totalAmount" gorm:"type:decimal(12,2);default:0;comment:采购总金额"`
	Remark       string              `json:"remark" gorm:"size:500;comment:备注"`
	CreatedBy    int64               `json:"createdBy"`
	CreatedAt    time.Time           `json:"createdAt"`
	UpdatedAt    time.Time           `json:"updatedAt"`
	DeletedAt    gorm.DeletedAt      `json:"-" gorm:"index;comment:软删除时间"`
	Items        []PurchaseOrderItem `json:"items" gorm:"foreignKey:PurchaseOrderID;constraint:OnDelete:CASCADE"`
}

// PurchaseListQuery 采购单列表查询条件（orderNo/supplierName 模糊，status/warehouseId/supplierId 精确，createdAt/updatedAt 区间）
type PurchaseListQuery struct {
	ListQuery
	OrderNo        string `form:"orderNo"`
	Status         string `form:"status"`
	SupplierName   string `form:"supplierName"`
	WarehouseID    int64  `form:"warehouseId"`
	SupplierID     int64  `form:"supplierId"`
	CreatedAtStart string `form:"createdAtStart"`
	CreatedAtEnd   string `form:"createdAtEnd"`
	UpdatedAtStart string `form:"updatedAtStart"`
	UpdatedAtEnd   string `form:"updatedAtEnd"`
}

// PurchaseOrderItem 采购单明细
type PurchaseOrderItem struct {
	ID              int64     `json:"id" gorm:"primaryKey;autoIncrement;comment:主键"`
	TenantID        int64     `json:"tenantId" gorm:"index;comment:租户ID(多租户隔离)"`
	PurchaseOrderID int64     `json:"purchaseOrderId" gorm:"index;comment:采购单ID"`
	ProductID       int64     `json:"productId" gorm:"index;comment:商品(SPU)ID"`
	SkuID           int64     `json:"skuId" gorm:"index;comment:SKU ID"`
	SkuCode         string    `json:"skuCode" gorm:"size:50;comment:SKU编码快照"`
	Specs           string    `json:"specs" gorm:"size:500;comment:规格组合快照JSON"`
	ProductName     string    `json:"productName" gorm:"size:100;comment:建单时商品名(SPU)快照"`
	Quantity        int64     `json:"quantity"`
	UnitPrice       float64   `json:"unitPrice" gorm:"type:decimal(12,2);default:0;comment:采购单价"`
	Amount          float64   `json:"amount" gorm:"type:decimal(12,2);default:0;comment:明细金额"`
	CreatedAt       time.Time `json:"createdAt"`
}

// PurchaseOrderItemInput 创建采购单时的明细输入
type PurchaseOrderItemInput struct {
	ProductID int64   `json:"productId" binding:"required"`
	SkuID     int64   `json:"skuId" binding:"required"`
	Quantity  int64   `json:"quantity" binding:"required,min=1"`
	UnitPrice float64 `json:"unitPrice" binding:"required,min=0"` // 采购单价（用于金额计算，不参与库存扣减）
}

// CreatePurchaseOrderRequest 创建采购单请求
type CreatePurchaseOrderRequest struct {
	SupplierID  int64                    `json:"supplierId" binding:"required"`  // 供应商（必须）
	WarehouseID int64                    `json:"warehouseId" binding:"required"` // 收货仓库（必须）
	Remark      string                   `json:"remark"`
	Items       []PurchaseOrderItemInput `json:"items" binding:"required,min=1"`
}

// UpdatePurchaseStatusRequest 更新采购单状态
type UpdatePurchaseStatusRequest struct {
	Status string `json:"status" binding:"required,oneof=pending completed cancelled"`
}
