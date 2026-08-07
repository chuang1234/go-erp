package model

import (
	"time"

	"gorm.io/gorm"
)

// 盘点单状态机：
//
//	draft(草稿) --开始盘点--> counting(盘点中) --完成--> completed(已完成，库存已校正)
//	draft/counting --取消--> cancelled(已取消)
//
// 只有 completed 时才会按差异写库存与流水；cancelled 不影响任何库存。
const (
	StocktakeStatusDraft     = "draft"     // 草稿：已建单并生成账面快照，未录实盘
	StocktakeStatusCounting  = "counting"  // 盘点中：已录入至少一条实盘数
	StocktakeStatusCompleted = "completed" // 已完成：差异已回写库存
	StocktakeStatusCancelled = "cancelled" // 已取消：不产生库存变动
)

// StocktakeEditable 判断盘点单当前是否还可编辑（录实盘/加明细/删除）。
func StocktakeEditable(status string) bool {
	return status == StocktakeStatusDraft || status == StocktakeStatusCounting
}

// Stocktake 盘点单（表头，一个仓库一次盘点）
type Stocktake struct {
	ID            int64          `json:"id" gorm:"primaryKey;autoIncrement;comment:主键"`
	TenantID      int64          `json:"tenantId" gorm:"index;not null;comment:租户ID(多租户隔离)"`
	Code          string         `json:"code" gorm:"size:32;index;comment:盘点单号"`
	WarehouseID   int64          `json:"warehouseId" gorm:"index;not null;comment:盘点仓库ID"`
	WarehouseName string         `json:"warehouseName" gorm:"size:100;comment:仓库名快照"`
	Status        string         `json:"status" gorm:"size:20;not null;default:'draft';comment:状态:draft/counting/completed/cancelled"`
	TotalItems    int64          `json:"totalItems" gorm:"default:0;comment:明细条数"`
	CountedItems  int64          `json:"countedItems" gorm:"default:0;comment:已录入实盘条数"`
	ProfitQty     int64          `json:"profitQty" gorm:"default:0;comment:盘盈合计数量"`
	LossQty       int64          `json:"lossQty" gorm:"default:0;comment:盘亏合计数量(正数)"`
	Remark        string         `json:"remark" gorm:"size:500;comment:备注"`
	OperatorID    int64          `json:"operatorId" gorm:"comment:创建人ID"`
	OperatorName  string         `json:"operatorName" gorm:"size:64;comment:创建人姓名(快照)"`
	CompletedAt   *time.Time     `json:"completedAt" gorm:"comment:完成时间"`
	CreatedAt     time.Time      `json:"createdAt"`
	UpdatedAt     time.Time      `json:"updatedAt"`
	DeletedAt     gorm.DeletedAt `json:"-" gorm:"index;comment:软删除时间"`
}

// StocktakeItem 盘点明细（一行一个 SKU：账面数 vs 实盘数）
type StocktakeItem struct {
	ID          int64          `json:"id" gorm:"primaryKey;autoIncrement;comment:主键"`
	TenantID    int64          `json:"tenantId" gorm:"index;not null;comment:租户ID(多租户隔离)"`
	StocktakeID int64          `json:"stocktakeId" gorm:"index;not null;comment:盘点单ID"`
	ProductID   int64          `json:"productId" gorm:"index;not null;comment:商品(SPU)ID"`
	SkuID       int64          `json:"skuId" gorm:"index;not null;comment:SKU ID"`
	ProductName string         `json:"productName" gorm:"size:100;comment:商品名(SPU)快照"`
	SkuCode     string         `json:"skuCode" gorm:"size:50;comment:SKU编码快照"`
	Specs       string         `json:"specs" gorm:"size:500;comment:规格组合快照JSON"`
	Unit        string         `json:"unit" gorm:"size:10;comment:单位快照"`
	BookQty     int64          `json:"bookQty" gorm:"default:0;comment:账面数量(建单时在库快照=可用+锁定)"`
	PhysicalQty int64          `json:"physicalQty" gorm:"default:0;comment:实盘数量"`
	DiffQty     int64          `json:"diffQty" gorm:"default:0;comment:差异=实盘-账面(正盘盈,负盘亏)"`
	Counted     bool           `json:"counted" gorm:"default:false;comment:是否已录入实盘"`
	Remark      string         `json:"remark" gorm:"size:200;comment:备注"`
	CreatedAt   time.Time      `json:"createdAt"`
	UpdatedAt   time.Time      `json:"updatedAt"`
	DeletedAt   gorm.DeletedAt `json:"-" gorm:"index;comment:软删除时间"`
}

// StocktakeDetail 盘点单详情（表头 + 明细），供详情接口返回
type StocktakeDetail struct {
	Stocktake
	Items []StocktakeItem `json:"items"`
}

// ---------- 请求 ----------

// CreateStocktakeRequest 创建盘点单。
// SkuIDs 为空表示「全仓盘点」：按当前 SKU 库存快照自动生成全部明细；
// 非空表示「抽盘」：只针对指定 SKU 生成明细（不在库存表中的 SKU 账面数按 0 处理）。
type CreateStocktakeRequest struct {
	WarehouseID int64   `json:"warehouseId" binding:"required"`
	SkuIDs      []int64 `json:"skuIds"`
	Remark      string  `json:"remark"`
}

// AddStocktakeItemRequest 手动补一条盘点明细（漏盘 SKU）
type AddStocktakeItemRequest struct {
	SkuID  int64  `json:"skuId" binding:"required"`
	Remark string `json:"remark"`
}

// RecordStocktakeItemRequest 录入某条明细的实盘数量
type RecordStocktakeItemRequest struct {
	PhysicalQty int64  `json:"physicalQty" binding:"min=0"`
	Remark      string `json:"remark"`
}

// BatchRecordStocktakeRequest 批量录入实盘数量
type BatchRecordStocktakeRequest struct {
	Items []BatchRecordStocktakeItem `json:"items" binding:"required,min=1,dive"`
}

// BatchRecordStocktakeItem 批量录入的单条实盘数据
type BatchRecordStocktakeItem struct {
	ItemID      int64  `json:"itemId" binding:"required"`
	PhysicalQty int64  `json:"physicalQty" binding:"min=0"`
	Remark      string `json:"remark"`
}

// ---------- 查询 ----------

// StocktakeListQuery 盘点单列表查询
type StocktakeListQuery struct {
	ListQuery
	Code           string `form:"code"`
	WarehouseID    int64  `form:"warehouseId"`
	Status         string `form:"status"`
	CreatedAtStart string `form:"createdAtStart"`
	CreatedAtEnd   string `form:"createdAtEnd"`
}

// StocktakeItemListQuery 盘点明细列表查询
type StocktakeItemListQuery struct {
	ListQuery
	StocktakeID int64  `form:"stocktakeId"`
	ProductName string `form:"productName"`
	Counted     *bool  `form:"counted"`
	OnlyDiff    bool   `form:"onlyDiff"` // 仅看有差异的行
}

// StocktakeSummary 盘点概览（按状态统计单据数与差异量）
type StocktakeSummary struct {
	DraftCount     int64 `json:"draftCount"`
	CountingCount  int64 `json:"countingCount"`
	CompletedCount int64 `json:"completedCount"`
	CancelledCount int64 `json:"cancelledCount"`
	TotalProfitQty int64 `json:"totalProfitQty"` // 已完成单据的盘盈合计
	TotalLossQty   int64 `json:"totalLossQty"`   // 已完成单据的盘亏合计
}
