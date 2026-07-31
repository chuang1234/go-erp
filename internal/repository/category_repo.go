package repository

import (
	"errors"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"whalecloud/go-webapp/internal/context"
	"whalecloud/go-webapp/internal/model"
)

// CategoryRepository 商品目录仓储（按租户隔离）
type CategoryRepository interface {
	Create(c *gin.Context, cat *model.Category) error
	GetByID(c *gin.Context, id int64) (*model.Category, error)
	Update(c *gin.Context, cat *model.Category) error
	Delete(c *gin.Context, id int64) error
	List(c *gin.Context, page, size int) ([]model.Category, int64, error)
}

type categoryRepositoryDB struct {
	db *gorm.DB
}

func NewCategoryRepositoryDB(db *gorm.DB) CategoryRepository {
	return &categoryRepositoryDB{db: db}
}

func (r *categoryRepositoryDB) Create(c *gin.Context, cat *model.Category) error {
	return r.db.WithContext(c).Create(cat).Error
}

func (r *categoryRepositoryDB) GetByID(c *gin.Context, id int64) (*model.Category, error) {
	var cat model.Category
	if err := r.db.WithContext(c).Where("tenant_id = ?", context.TenantID(c)).First(&cat, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &cat, nil
}

func (r *categoryRepositoryDB) Update(c *gin.Context, cat *model.Category) error {
	return r.db.WithContext(c).Model(cat).Updates(cat).Error
}

func (r *categoryRepositoryDB) Delete(c *gin.Context, id int64) error {
	return r.db.WithContext(c).Where("tenant_id = ?", context.TenantID(c)).Delete(&model.Category{}, id).Error
}

func (r *categoryRepositoryDB) List(c *gin.Context, page, size int) ([]model.Category, int64, error) {
	var (
		list  []model.Category
		total int64
	)
	if err := r.db.WithContext(c).Model(&model.Category{}).Where("tenant_id = ?", context.TenantID(c)).Count(&total).Error; err != nil {
		return nil, 0, err
	}
	if err := r.db.WithContext(c).Where("tenant_id = ?", context.TenantID(c)).
		Order("sort DESC, id DESC").Offset((page - 1) * size).Limit(size).Find(&list).Error; err != nil {
		return nil, 0, err
	}
	return list, total, nil
}
