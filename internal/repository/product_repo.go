package repository

import (
	"errors"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"whalecloud/go-webapp/internal/context"
	"whalecloud/go-webapp/internal/model"
)

// ProductRepository 商品仓储（按租户隔离）
type ProductRepository interface {
	Create(c *gin.Context, p *model.Product) error
	GetByID(c *gin.Context, id int64) (*model.Product, error)
	Update(c *gin.Context, p *model.Product) error
	Delete(c *gin.Context, id int64) error
	List(c *gin.Context, q *model.ProductListQuery) ([]model.Product, int64, error)
	// ListByIDs 取租户内、且 id 在给定集合中的商品（批量取名称/SKU 快照，避免 N+1 查询）。
	ListByIDs(c *gin.Context, ids []int64) ([]model.Product, error)
}

type productRepositoryDB struct {
	db *gorm.DB
}

func NewProductRepositoryDB(db *gorm.DB) ProductRepository {
	return &productRepositoryDB{db: db}
}

func (r *productRepositoryDB) Create(c *gin.Context, p *model.Product) error {
	return r.db.WithContext(c).Create(p).Error
}

func (r *productRepositoryDB) GetByID(c *gin.Context, id int64) (*model.Product, error) {
	var p model.Product
	if err := r.db.WithContext(c).Where("tenant_id = ?", context.TenantID(c)).First(&p, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &p, nil
}

func (r *productRepositoryDB) ListByIDs(c *gin.Context, ids []int64) ([]model.Product, error) {
	if len(ids) == 0 {
		return []model.Product{}, nil
	}
	var list []model.Product
	err := r.db.WithContext(c).
		Where("tenant_id = ? AND id IN ?", context.TenantID(c), ids).
		Find(&list).Error
	return list, err
}

func (r *productRepositoryDB) Update(c *gin.Context, p *model.Product) error {
	return r.db.WithContext(c).Model(p).Updates(p).Error
}

func (r *productRepositoryDB) Delete(c *gin.Context, id int64) error {
	return r.db.WithContext(c).Where("tenant_id = ?", context.TenantID(c)).Delete(&model.Product{}, id).Error
}

func (r *productRepositoryDB) List(c *gin.Context, q *model.ProductListQuery) ([]model.Product, int64, error) {
	page, size := q.Paginate()
	var (
		list  []model.Product
		total int64
	)
	db := r.db.WithContext(c).Model(&model.Product{}).Where("tenant_id = ?", context.TenantID(c))
	if q.Name != "" {
		db = db.Where("name LIKE ?", "%"+q.Name+"%")
	}
	if q.SKU != "" {
		db = db.Where("sku LIKE ?", "%"+q.SKU+"%")
	}
	if q.CategoryID != nil {
		db = db.Where("category_id = ?", *q.CategoryID)
	}
	if q.Status != nil {
		db = db.Where("status = ?", *q.Status)
	}
	if q.WarehouseID != nil && *q.WarehouseID > 0 {
		db = db.Joins("JOIN product_warehouses pw ON pw.product_id = products.id AND pw.warehouse_id = ? AND pw.tenant_id = ?",
			*q.WarehouseID, context.TenantID(c))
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
