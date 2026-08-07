package model

import (
	"time"

	"gorm.io/gorm"
)

// 商品（SPU）状态——一律使用字符串，避免 int 零值陷阱。
const (
	ProductStatusDraft    = "draft"     // 草稿：已录入但未发布
	ProductStatusOnSale   = "on_sale"   // 在售
	ProductStatusOffShelf = "off_shelf" // 下架
)

// ProductStatusValid 校验状态字符串是否合法。
func ProductStatusValid(s string) bool {
	switch s {
	case ProductStatusDraft, ProductStatusOnSale, ProductStatusOffShelf:
		return true
	}
	return false
}

// Product 商品（SPU：同款聚合，具体可卖单元见 ProductSku）。
// 单价/条码/安全库存等「随变体变化」的字段已下沉到 ProductSku，SPU 只承载共性信息。
type Product struct {
	ID             int64          `json:"id" gorm:"primaryKey;autoIncrement;comment:主键"`
	TenantID       int64          `json:"tenantId" gorm:"index;not null;comment:租户ID(多租户隔离)"`
	Name           string         `json:"name" gorm:"size:100;not null;comment:商品名称(SPU)"`
	CategoryID     int64          `json:"categoryId" gorm:"index;default:0;comment:关联目录ID"`
	CategoryName   string         `json:"categoryName" gorm:"-"` // 展示用，不落库
	Brand          string         `json:"brand" gorm:"size:100;comment:品牌"`
	Unit           string         `json:"unit" gorm:"size:10;comment:单位(枚举code,如 PIECE/BOX/KG)"`
	Image          string         `json:"image" gorm:"size:512;comment:主图URL"`
	Description    string         `json:"description" gorm:"size:500;comment:描述"`
	Status         string         `json:"status" gorm:"size:20;not null;default:'on_sale';comment:状态:draft/on_sale/off_shelf"`
	TotalStock     int64          `json:"totalStock" gorm:"-"`     // 全仓库总库存（聚合，不落库）
	WarehouseIDs   []int64        `json:"warehouseIds" gorm:"-"`   // 归属仓库（显式关联，不落库）
	WarehouseNames []string       `json:"warehouseNames" gorm:"-"` // 展示用仓库名（不落库）
	SkuCount       int64          `json:"skuCount" gorm:"-"`       // SKU 数量（聚合，不落库）
	CreatedAt      time.Time      `json:"createdAt"`
	UpdatedAt      time.Time      `json:"updatedAt"`
	DeletedAt      gorm.DeletedAt `json:"-" gorm:"index;comment:软删除时间"`
}

// ProductListQuery 商品列表查询条件（name 模糊，categoryId/warehouseId/status 精确，createdAt/updatedAt 区间）
type ProductListQuery struct {
	ListQuery
	Name        string  `form:"name"`
	CategoryID  *int64  `form:"categoryId"`
	WarehouseID *int64  `form:"warehouseId"`
	Status      *string `form:"status"`
}

// SpecKV 规格键值对（用于 SKU 快照与建品输入），如 {"name":"颜色","value":"黑"}。
type SpecKV struct {
	Name  string `json:"name"`  // 规格维度名，如 "颜色"
	Value string `json:"value"` // 规格值，如 "黑"
}

// CreateSkuInput 创建商品时某一个 SKU 的输入（前端计算笛卡尔积后逐条填价）。
type CreateSkuInput struct {
	SkuCode          string  `json:"skuCode" binding:"required"` // SKU 编码（租户内唯一）
	Specs            []SpecKV `json:"specs"`                     // 该 SKU 的规格组合（单品可空）
	Price            float64 `json:"price"`                      // 销售价
	CostPrice        float64 `json:"costPrice"`                 // 成本价
	Currency         string  `json:"currency"`                  // 货币（默认 CNY）
	Barcode          string  `json:"barcode"`                   // 条码
	WarningThreshold int64   `json:"warningThreshold"`          // 安全库存阈值
	Status           string  `json:"status"`                    // SKU 状态（默认 on_sale）
}

// CreateProductRequest 创建商品（SPU）请求，至少包含一个 SKU。
type CreateProductRequest struct {
	Name          string           `json:"name" binding:"required"`
	CategoryID    *int64           `json:"categoryId"`
	Brand         string           `json:"brand"`
	Unit          string           `json:"unit"`
	Image         string           `json:"image"`
	Description   string           `json:"description"`
	Status        *string          `json:"status"`
	WarehouseIDs  []int64          `json:"warehouseIds"` // 归属仓库（显式关联），选填
	Skus          []CreateSkuInput `json:"skus" binding:"required,min=1"` // 至少一个 SKU（单品即一个无规格 SKU）
}

// UpdateProductRequest 更新商品（SPU 公共字段）请求；SKU 走独立接口。
type UpdateProductRequest struct {
	Name        *string  `json:"name"`
	CategoryID  *int64   `json:"categoryId"`
	Brand       *string  `json:"brand"`
	Unit        *string  `json:"unit"`
	Image       *string  `json:"image"`
	Description *string  `json:"description"`
	Status      *string  `json:"status"`
	WarehouseIDs *[]int64 `json:"warehouseIds"` // 归属仓库（显式关联），传则整体替换
}
