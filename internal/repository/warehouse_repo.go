package repository

import (
	"errors"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"whalecloud/go-webapp/internal/context"
	"whalecloud/go-webapp/internal/model"
)

// WarehouseRepository 仓库仓储（按租户隔离）
type WarehouseRepository interface {
	Create(c *gin.Context, w *model.Warehouse) error
	GetByID(c *gin.Context, id int64) (*model.Warehouse, error)
	Update(c *gin.Context, w *model.Warehouse) error
	Delete(c *gin.Context, id int64) error
	List(c *gin.Context, page, size int) ([]model.Warehouse, int64, error)
	// ListByIDs 取租户内、且 id 在给定集合中的仓库（用于批量校验与名称映射）。
	ListByIDs(c *gin.Context, ids []int64) ([]model.Warehouse, error)
}

type warehouseRepositoryDB struct {
	db *gorm.DB
}

func NewWarehouseRepositoryDB(db *gorm.DB) WarehouseRepository {
	return &warehouseRepositoryDB{db: db}
}

func (r *warehouseRepositoryDB) Create(c *gin.Context, w *model.Warehouse) error {
	return r.db.WithContext(c).Create(w).Error
}

func (r *warehouseRepositoryDB) GetByID(c *gin.Context, id int64) (*model.Warehouse, error) {
	var w model.Warehouse
	if err := r.db.WithContext(c).Where("tenant_id = ?", context.TenantID(c)).First(&w, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &w, nil
}

func (r *warehouseRepositoryDB) Update(c *gin.Context, w *model.Warehouse) error {
	return r.db.WithContext(c).Model(w).Updates(w).Error
}

func (r *warehouseRepositoryDB) Delete(c *gin.Context, id int64) error {
	return r.db.WithContext(c).Where("tenant_id = ?", context.TenantID(c)).Delete(&model.Warehouse{}, id).Error
}

func (r *warehouseRepositoryDB) List(c *gin.Context, page, size int) ([]model.Warehouse, int64, error) {
	var (
		list  []model.Warehouse
		total int64
	)
	if err := r.db.WithContext(c).Model(&model.Warehouse{}).Where("tenant_id = ?", context.TenantID(c)).Count(&total).Error; err != nil {
		return nil, 0, err
	}
	if err := r.db.WithContext(c).Where("tenant_id = ?", context.TenantID(c)).
		Order("id DESC").Offset((page - 1) * size).Limit(size).Find(&list).Error; err != nil {
		return nil, 0, err
	}
	return list, total, nil
}

// ListByIDs 取租户内、且 id 在给定集合中的仓库。
func (r *warehouseRepositoryDB) ListByIDs(c *gin.Context, ids []int64) ([]model.Warehouse, error) {
	if len(ids) == 0 {
		return []model.Warehouse{}, nil
	}
	var list []model.Warehouse
	if err := r.db.WithContext(c).
		Where("tenant_id = ? AND id IN ?", context.TenantID(c), ids).
		Find(&list).Error; err != nil {
		return nil, err
	}
	return list, nil
}
