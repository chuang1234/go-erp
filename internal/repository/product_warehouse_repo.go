package repository

import (
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"whalecloud/go-webapp/internal/context"
	"whalecloud/go-webapp/internal/model"
)

// ProductWarehouseRepository 商品↔仓库显式关联仓储（按租户隔离）
type ProductWarehouseRepository interface {
	// ReplaceForProduct 整体替换某商品的仓库关联（事务内先删后插，自动去重）。
	ReplaceForProduct(c *gin.Context, productID int64, warehouseIDs []int64) error
	// ListByProduct 取某商品归属的仓库 ID 列表。
	ListByProduct(c *gin.Context, productID int64) ([]int64, error)
	// ListByProducts 批量取多个商品的仓库 ID（map[productID][]warehouseID），用于列表避免 N+1。
	ListByProducts(c *gin.Context, productIDs []int64) (map[int64][]int64, error)
}

type productWarehouseRepositoryDB struct {
	db *gorm.DB
}

func NewProductWarehouseRepositoryDB(db *gorm.DB) ProductWarehouseRepository {
	return &productWarehouseRepositoryDB{db: db}
}

// ReplaceForProduct 在事务中替换关联：先删旧关联，再插入去重后的新关联。
func (r *productWarehouseRepositoryDB) ReplaceForProduct(c *gin.Context, productID int64, warehouseIDs []int64) error {
	tenantID := context.TenantID(c)

	// 去重，保持顺序
	seen := make(map[int64]struct{}, len(warehouseIDs))
	unique := make([]int64, 0, len(warehouseIDs))
	for _, id := range warehouseIDs {
		if id <= 0 {
			continue
		}
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		unique = append(unique, id)
	}

	return r.db.WithContext(c).Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("tenant_id = ? AND product_id = ?", tenantID, productID).
			Delete(&model.ProductWarehouse{}).Error; err != nil {
			return err
		}
		if len(unique) == 0 {
			return nil
		}
		rows := make([]model.ProductWarehouse, 0, len(unique))
		for _, wid := range unique {
			rows = append(rows, model.ProductWarehouse{
				TenantID:    tenantID,
				ProductID:   productID,
				WarehouseID: wid,
			})
		}
		return tx.Create(&rows).Error
	})
}

func (r *productWarehouseRepositoryDB) ListByProduct(c *gin.Context, productID int64) ([]int64, error) {
	var rows []model.ProductWarehouse
	if err := r.db.WithContext(c).
		Where("tenant_id = ? AND product_id = ?", context.TenantID(c), productID).
		Order("id ASC").Find(&rows).Error; err != nil {
		return nil, err
	}
	ids := make([]int64, 0, len(rows))
	for _, row := range rows {
		ids = append(ids, row.WarehouseID)
	}
	return ids, nil
}

func (r *productWarehouseRepositoryDB) ListByProducts(c *gin.Context, productIDs []int64) (map[int64][]int64, error) {
	result := make(map[int64][]int64, len(productIDs))
	if len(productIDs) == 0 {
		return result, nil
	}
	var rows []model.ProductWarehouse
	if err := r.db.WithContext(c).
		Where("tenant_id = ? AND product_id IN ?", context.TenantID(c), productIDs).
		Order("id ASC").Find(&rows).Error; err != nil {
		return nil, err
	}
	for _, row := range rows {
		result[row.ProductID] = append(result[row.ProductID], row.WarehouseID)
	}
	return result, nil
}
