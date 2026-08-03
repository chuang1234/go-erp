package model

import "time"

// ProductWarehouse 商品与仓库的「显式关联」（多对多）。
// 一个商品可归属多个仓库；建商品时即选择归属仓库，关系在此表留痕。
// 与 inventory 表区分：本表表示「该商品在哪些仓库经营」，inventory 表示「各仓实际库存数量」。
// 注意：本表不使用软删除（无 DeletedAt），替换关联时直接硬删旧行，避免唯一索引被软删行占用。
type ProductWarehouse struct {
	ID          int64     `json:"id" gorm:"primaryKey;autoIncrement;comment:主键"`
	TenantID    int64     `json:"tenantId" gorm:"uniqueIndex:idx_pw_tenant;not null;comment:租户ID(多租户隔离)"`
	ProductID   int64     `json:"productId" gorm:"uniqueIndex:idx_pw_tenant;not null;comment:商品ID"`
	WarehouseID int64     `json:"warehouseId" gorm:"uniqueIndex:idx_pw_tenant;not null;comment:仓库ID"`
	CreatedAt   time.Time `json:"createdAt"`
}
