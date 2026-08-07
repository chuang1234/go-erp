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
	List(c *gin.Context, q *model.CategoryListQuery) ([]model.Category, int64, error)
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
	return r.db.WithContext(c).Model(cat).Select("*").Updates(cat).Error
}

func (r *categoryRepositoryDB) Delete(c *gin.Context, id int64) error {
	return r.db.WithContext(c).Where("tenant_id = ?", context.TenantID(c)).Delete(&model.Category{}, id).Error
}

func (r *categoryRepositoryDB) List(c *gin.Context, q *model.CategoryListQuery) ([]model.Category, int64, error) {
	page, size := q.Paginate()
	var (
		list  []model.Category
		total int64
	)
	db := r.db.WithContext(c).Model(&model.Category{}).Where("tenant_id = ?", context.TenantID(c))
	if q.Name != "" {
		db = db.Where("name LIKE ?", "%"+q.Name+"%")
	}
	if q.Status != nil {
		db = db.Where("status = ?", *q.Status)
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
	allowed := map[string]string{"id": "id", "sort": "sort", "created_at": "created_at", "updated_at": "updated_at"}
	if err := db.Order(q.OrderBy(allowed, "sort DESC, id DESC")).Offset((page - 1) * size).Limit(size).Find(&list).Error; err != nil {
		return nil, 0, err
	}
	return list, total, nil
}
