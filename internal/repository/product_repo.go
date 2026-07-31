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
	List(c *gin.Context, page, size int) ([]model.Product, int64, error)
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

func (r *productRepositoryDB) Update(c *gin.Context, p *model.Product) error {
	return r.db.WithContext(c).Model(p).Updates(p).Error
}

func (r *productRepositoryDB) Delete(c *gin.Context, id int64) error {
	return r.db.WithContext(c).Where("tenant_id = ?", context.TenantID(c)).Delete(&model.Product{}, id).Error
}

func (r *productRepositoryDB) List(c *gin.Context, page, size int) ([]model.Product, int64, error) {
	var (
		list  []model.Product
		total int64
	)
	if err := r.db.WithContext(c).Model(&model.Product{}).Where("tenant_id = ?", context.TenantID(c)).Count(&total).Error; err != nil {
		return nil, 0, err
	}
	if err := r.db.WithContext(c).Where("tenant_id = ?", context.TenantID(c)).
		Order("id DESC").Offset((page - 1) * size).Limit(size).Find(&list).Error; err != nil {
		return nil, 0, err
	}
	return list, total, nil
}
