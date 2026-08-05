package model

import (
	"time"

	"gorm.io/gorm"
)

// Product 商品
type Product struct {
	ID               int64          `json:"id" gorm:"primaryKey;autoIncrement;comment:主键"`
	TenantID         int64          `json:"tenantId" gorm:"index;not null;comment:租户ID(多租户隔离)"`
	SKU              string         `json:"sku" gorm:"size:50;comment:商品SKU编码"`
	Name             string         `json:"name" gorm:"size:100;not null;comment:商品名称"`
	CategoryID       int64          `json:"categoryId" gorm:"index;default:0;comment:关联目录ID"`
	CategoryName     string         `json:"categoryName" gorm:"-"` // 展示用，不落库
	Unit             string         `json:"unit" gorm:"size:10;comment:单位(枚举code,如 PIECE/BOX/KG)"`
	Price            float64        `json:"price" gorm:"type:decimal(12,2);default:0;comment:单价(商家价格)"`
	Currency         string         `json:"currency" gorm:"size:8;default:CNY;comment:价格货币单位(枚举code,如 CNY/USD/EUR)"`
	WarningThreshold int64          `json:"warningThreshold" gorm:"default:0;comment:安全库存阈值(<=0不预警)"`
	TotalStock       int64          `json:"totalStock" gorm:"-"`     // 全仓库总库存（聚合，不落库）
	WarehouseIDs     []int64        `json:"warehouseIds" gorm:"-"`   // 归属仓库（显式关联，不落库）
	WarehouseNames   []string       `json:"warehouseNames" gorm:"-"` // 展示用仓库名（不落库）
	Description      string         `json:"description" gorm:"size:500;comment:描述"`
	Status           int            `json:"status" gorm:"default:1;comment:状态:1在售0下架"`
	CreatedAt        time.Time      `json:"createdAt"`
	UpdatedAt        time.Time      `json:"updatedAt"`
	DeletedAt        gorm.DeletedAt `json:"-" gorm:"index;comment:软删除时间"`
}

// ProductListQuery 商品列表查询条件（name/sku 模糊，categoryId/warehouseId/status 精确，createdAt/updatedAt 区间）
type ProductListQuery struct {
	ListQuery
	Name           string  `form:"name"`
	SKU            string  `form:"sku"`
	CategoryID     *int64  `form:"categoryId"`
	WarehouseID    *int64  `form:"warehouseId"`
	Status         *int    `form:"status"`
	CreatedAtStart string  `form:"createdAtStart"`
	CreatedAtEnd   string  `form:"createdAtEnd"`
	UpdatedAtStart string  `form:"updatedAtStart"`
	UpdatedAtEnd   string  `form:"updatedAtEnd"`
}

// CreateProductRequest 创建商品请求
type CreateProductRequest struct {
	SKU              string  `json:"sku"`
	Name             string  `json:"name" binding:"required"`
	CategoryID       *int64  `json:"categoryId"`
	WarehouseIDs     []int64 `json:"warehouseIds"` // 归属仓库（显式关联），选填
	Unit             string  `json:"unit"`
	Price            float64 `json:"price"`
	Currency         string  `json:"currency"`
	WarningThreshold int64   `json:"warningThreshold"` // 安全库存阈值（<=0 表示不预警）
	Description      string  `json:"description"`
	Status           int     `json:"status"`
}

// UpdateProductRequest 更新商品请求
type UpdateProductRequest struct {
	SKU              *string  `json:"sku"`
	Name             *string  `json:"name"`
	CategoryID       *int64   `json:"categoryId"`
	WarehouseIDs     *[]int64 `json:"warehouseIds"` // 归属仓库（显式关联），传则整体替换
	Unit             *string  `json:"unit"`
	Price            *float64 `json:"price"`
	Currency         *string  `json:"currency"`
	WarningThreshold *int64   `json:"warningThreshold"` // 安全库存阈值（<=0 表示不预警）
	Description      *string  `json:"description"`
	Status           *int     `json:"status"`
}
