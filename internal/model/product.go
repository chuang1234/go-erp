package model

import (
	"time"

	"gorm.io/gorm"
)

// Product 商品
type Product struct {
	ID          int64     `json:"id" gorm:"primaryKey;autoIncrement"`
	TenantID    int64     `json:"tenantId" gorm:"index;not null"`
	SKU         string    `json:"sku" gorm:"size:50"`
	Name        string    `json:"name" gorm:"size:100;not null"`
	CategoryID  int64     `json:"categoryId" gorm:"index;default:0"` // 关联 categories.id
	CategoryName string   `json:"categoryName" gorm:"-"`             // 展示用，不落库
	Unit        string    `json:"unit" gorm:"size:10"`              // 单位：个/箱/kg
	Price       float64   `json:"price" gorm:"type:decimal(12,2);default:0"` // 单价
	WarningThreshold int64 `json:"warningThreshold" gorm:"default:0"` // 安全库存阈值（<=0 表示不预警）
	TotalStock     int64    `json:"totalStock" gorm:"-"`              // 全仓库总库存（聚合，不落库）
	WarehouseIDs   []int64  `json:"warehouseIds" gorm:"-"`   // 归属仓库（显式关联，不落库）
	WarehouseNames []string `json:"warehouseNames" gorm:"-"` // 展示用仓库名（不落库）
	Description    string   `json:"description" gorm:"size:500"`
	Status      int            `json:"status" gorm:"default:1"` // 1:在售 0:下架
	CreatedAt   time.Time      `json:"createdAt"`
	UpdatedAt   time.Time      `json:"updatedAt"`
	DeletedAt   gorm.DeletedAt `json:"-" gorm:"index"`
}

// CreateProductRequest 创建商品请求
type CreateProductRequest struct {
	SKU          string  `json:"sku"`
	Name         string  `json:"name" binding:"required"`
	CategoryID   *int64  `json:"categoryId"`
	WarehouseIDs []int64 `json:"warehouseIds"` // 归属仓库（显式关联），选填
	Unit         string  `json:"unit"`
	Price        float64 `json:"price"`
	WarningThreshold int64 `json:"warningThreshold"` // 安全库存阈值（<=0 表示不预警）
	Description  string  `json:"description"`
	Status       int     `json:"status"`
}

// UpdateProductRequest 更新商品请求
type UpdateProductRequest struct {
	SKU          *string  `json:"sku"`
	Name         *string  `json:"name"`
	CategoryID   *int64   `json:"categoryId"`
	WarehouseIDs *[]int64 `json:"warehouseIds"` // 归属仓库（显式关联），传则整体替换
	Unit         *string  `json:"unit"`
	Price        *float64 `json:"price"`
	WarningThreshold *int64 `json:"warningThreshold"` // 安全库存阈值（<=0 表示不预警）
	Description  *string  `json:"description"`
	Status       *int     `json:"status"`
}
