package model

import (
	"time"

	"gorm.io/gorm"
)

// ProductSpec 商品规格维度（如「颜色」「尺寸」），隶属于某个 SPU。
type ProductSpec struct {
	ID        int64          `json:"id" gorm:"primaryKey;autoIncrement;comment:主键"`
	TenantID  int64          `json:"tenantId" gorm:"index;not null;comment:租户ID(多租户隔离)"`
	ProductID int64          `json:"productId" gorm:"index;not null;comment:所属商品(SPU)ID"`
	Name      string         `json:"name" gorm:"size:50;not null;comment:规格维度名,如 颜色"`
	Values    []string       `json:"values" gorm:"-"` // 展示用：该维度下的取值列表（不落库，由 service 组装）
	Sort      int            `json:"sort" gorm:"default:0;comment:排序"`
	CreatedAt time.Time      `json:"createdAt"`
	UpdatedAt time.Time      `json:"updatedAt"`
	DeletedAt gorm.DeletedAt `json:"-" gorm:"index;comment:软删除时间"`
}

// ProductSpecValue 规格维度下的具体取值（如「红」「蓝」）。
type ProductSpecValue struct {
	ID        int64          `json:"id" gorm:"primaryKey;autoIncrement;comment:主键"`
	TenantID  int64          `json:"tenantId" gorm:"index;not null;comment:租户ID(多租户隔离)"`
	SpecID    int64          `json:"specId" gorm:"index;not null;comment:所属规格维度ID"`
	Value     string         `json:"value" gorm:"size:100;not null;comment:规格值,如 红"`
	Sort      int            `json:"sort" gorm:"default:0;comment:排序"`
	CreatedAt time.Time      `json:"createdAt"`
	UpdatedAt time.Time      `json:"updatedAt"`
	DeletedAt gorm.DeletedAt `json:"-" gorm:"index;comment:软删除时间"`
}

// ProductSku 商品具体可卖单元（SKU）。库存、价格、条码均挂在 SKU 维度。
// SpecSnapshot 冗余存储该 SKU 的规格组合 JSON，读列表时无需 join 规格表。
type ProductSku struct {
	ID               int64          `json:"id" gorm:"primaryKey;autoIncrement;comment:主键"`
	TenantID         int64          `json:"tenantId" gorm:"index;not null;comment:租户ID(多租户隔离)"`
	ProductID        int64          `json:"productId" gorm:"index;not null;comment:所属商品(SPU)ID"`
	ProductName      string         `json:"productName" gorm:"size:100;comment:商品名快照(SPU)"`
	SkuCode          string         `json:"skuCode" gorm:"size:50;not null;comment:SKU编码(租户内唯一)"`
	SpecSnapshot     string         `json:"specSnapshot" gorm:"size:1000;comment:规格组合JSON冗余,如 [{\"name\":\"颜色\",\"value\":\"黑\"}]"`
	Price            float64        `json:"price" gorm:"type:decimal(12,2);default:0;comment:销售价"`
	CostPrice        float64        `json:"costPrice" gorm:"type:decimal(12,2);default:0;comment:成本价"`
	Currency         string         `json:"currency" gorm:"size:8;default:CNY;comment:货币(枚举code)"`
	WarningThreshold int64          `json:"warningThreshold" gorm:"default:0;comment:安全库存阈值(<=0不预警)"`
	Barcode          string         `json:"barcode" gorm:"size:50;comment:条码"`
	Status           string         `json:"status" gorm:"size:20;not null;default:'on_sale';comment:状态:draft/on_sale/off_shelf"`
	CreatedAt        time.Time      `json:"createdAt"`
	UpdatedAt        time.Time      `json:"updatedAt"`
	DeletedAt        gorm.DeletedAt `json:"-" gorm:"index;comment:软删除时间"`
}

// ProductDetail SPU 详情（表头 + 规格维度 + SKU 列表），供详情接口返回。
type ProductDetail struct {
	Product
	Specs []ProductSpec       `json:"specs"`
	Skus  []ProductSku        `json:"skus"`
}

// ---------- SKU 管理请求 ----------

// AddSkuInput 给已有 SPU 追加一个 SKU。
type AddSkuInput struct {
	SkuCode          string  `json:"skuCode" binding:"required"`
	Specs            []SpecKV `json:"specs"`
	Price            float64 `json:"price"`
	CostPrice        float64 `json:"costPrice"`
	Currency         string  `json:"currency"`
	Barcode          string  `json:"barcode"`
	WarningThreshold int64   `json:"warningThreshold"`
	Status           string  `json:"status"`
}

// UpdateSkuInput 更新 SKU（价格/条码/状态/规格组合等）。
type UpdateSkuInput struct {
	SkuCode          *string  `json:"skuCode"`
	Price            *float64 `json:"price"`
	CostPrice        *float64 `json:"costPrice"`
	Currency         *string  `json:"currency"`
	Barcode          *string  `json:"barcode"`
	WarningThreshold *int64   `json:"warningThreshold"`
	Status           *string  `json:"status"`
	Specs            []SpecKV `json:"specs"` // 规格组合（传则重建 SpecSnapshot）
}

// AddSpecInput 给已有 SPU 新增一个规格维度（含若干取值）。
type AddSpecInput struct {
	Name   string   `json:"name" binding:"required"`
	Values []string `json:"values" binding:"required,min=1"`
	Sort   int      `json:"sort"`
}
