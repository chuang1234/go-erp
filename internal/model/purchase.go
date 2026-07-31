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
	ID            int64          `json:"id" gorm:"primaryKey;autoIncrement"`
	TenantID      int64          `json:"tenantId" gorm:"index;not null"`
	OrderNo       string         `json:"orderNo" gorm:"size:50;not null;uniqueIndex:idx_tenant_pono"` // 租户内唯一
	SupplierID    int64          `json:"supplierId" gorm:"index;not null;default:0"`                  // 关联供应商
	SupplierName  string         `json:"supplierName" gorm:"size:128"`                               // 建单时供应商名快照
	WarehouseID   int64          `json:"warehouseId" gorm:"index;not null;default:0"`                 // 收货仓库
	Status        string         `json:"status" gorm:"size:20;not null;default:'pending'"`
	TotalAmount   float64        `json:"totalAmount" gorm:"type:decimal(12,2);default:0"`
	Remark        string         `json:"remark" gorm:"size:500"`
	CreatedBy     int64          `json:"createdBy"`
	CreatedAt     time.Time      `json:"createdAt"`
	UpdatedAt     time.Time      `json:"updatedAt"`
	DeletedAt     gorm.DeletedAt `json:"-" gorm:"index"`
	Items         []PurchaseOrderItem `json:"items" gorm:"foreignKey:PurchaseOrderID;constraint:OnDelete:CASCADE"`
}

// PurchaseOrderItem 采购单明细
type PurchaseOrderItem struct {
	ID              int64     `json:"id" gorm:"primaryKey;autoIncrement"`
	TenantID        int64     `json:"tenantId" gorm:"index"`
	PurchaseOrderID int64     `json:"purchaseOrderId" gorm:"index"`
	ProductID       int64     `json:"productId" gorm:"index"`
	ProductName     string    `json:"productName" gorm:"size:100"` // 建单时商品名快照
	Quantity        int64     `json:"quantity"`
	UnitPrice       float64   `json:"unitPrice" gorm:"type:decimal(12,2);default:0"` // 采购单价
	Amount          float64   `json:"amount" gorm:"type:decimal(12,2);default:0"`
	CreatedAt       time.Time `json:"createdAt"`
}

// PurchaseOrderItemInput 创建采购单时的明细输入
type PurchaseOrderItemInput struct {
	ProductID int64   `json:"productId" binding:"required"`
	Quantity  int64   `json:"quantity" binding:"required,min=1"`
	UnitPrice float64 `json:"unitPrice" binding:"required,min=0"` // 采购单价（用于金额计算，不参与库存扣减）
}

// CreatePurchaseOrderRequest 创建采购单请求
type CreatePurchaseOrderRequest struct {
	SupplierID int64                     `json:"supplierId" binding:"required"` // 供应商（必须）
	WarehouseID int64                    `json:"warehouseId" binding:"required"` // 收货仓库（必须）
	Remark     string                   `json:"remark"`
	Items      []PurchaseOrderItemInput `json:"items" binding:"required,min=1"`
}

// UpdatePurchaseStatusRequest 更新采购单状态
type UpdatePurchaseStatusRequest struct {
	Status string `json:"status" binding:"required,oneof=pending completed cancelled"`
}
