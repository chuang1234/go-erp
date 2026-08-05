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
	List(c *gin.Context, q *model.WarehouseListQuery) ([]model.Warehouse, int64, error)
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

func (r *warehouseRepositoryDB) List(c *gin.Context, q *model.WarehouseListQuery) ([]model.Warehouse, int64, error) {
	page, size := q.Paginate()
	var (
		list  []model.Warehouse
		total int64
	)
	db := r.db.WithContext(c).Model(&model.Warehouse{}).Where("tenant_id = ?", context.TenantID(c))
	if q.Name != "" {
		db = db.Where("name LIKE ?", "%"+q.Name+"%")
	}
	if q.Status != nil {
		db = db.Where("status = ?", *q.Status)
	}
	if q.Region != "" {
		db = db.Where("sales_regions = '' OR CONCAT(',', sales_regions, ',') LIKE ?", "%,"+q.Region+",%")
	}
	if q.CreatedAtStart != "" {
		db = db.Where("DATE(created_at) >= ?", q.CreatedAtStart)
	}
	if q.CreatedAtEnd != "" {
		db = db.Where("DATE(created_at) <= ?", q.CreatedAtEnd)
	}
	if q.UpdatedAtStart != "" {
		db = db.Where("DATE(updated_at) >= ?", q.UpdatedAtStart)
	}
	if q.UpdatedAtEnd != "" {
		db = db.Where("DATE(updated_at) <= ?", q.UpdatedAtEnd)
	}
	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	allowed := map[string]string{"id": "id", "created_at": "created_at", "updated_at": "updated_at"}
	if err := db.Order(q.OrderBy(allowed, "id DESC")).Offset((page - 1) * size).Limit(size).Find(&list).Error; err != nil {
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
