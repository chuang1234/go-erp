package repository

import (
	"errors"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"whalecloud/go-webapp/internal/context"
	"whalecloud/go-webapp/internal/model"
)

// CustomerRepository 客户仓储（按租户隔离）
type CustomerRepository interface {
	Create(c *gin.Context, cu *model.Customer) error
	GetByID(c *gin.Context, id int64) (*model.Customer, error)
	Update(c *gin.Context, cu *model.Customer) error
	Delete(c *gin.Context, id int64) error
	List(c *gin.Context, q *model.CustomerListQuery) ([]model.Customer, int64, error)
}

type customerRepositoryDB struct {
	db *gorm.DB
}

func NewCustomerRepositoryDB(db *gorm.DB) CustomerRepository {
	return &customerRepositoryDB{db: db}
}

func (r *customerRepositoryDB) Create(c *gin.Context, cu *model.Customer) error {
	return r.db.WithContext(c).Create(cu).Error
}

func (r *customerRepositoryDB) GetByID(c *gin.Context, id int64) (*model.Customer, error) {
	var cu model.Customer
	if err := r.db.WithContext(c).Where("tenant_id = ?", context.TenantID(c)).First(&cu, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &cu, nil
}

func (r *customerRepositoryDB) Update(c *gin.Context, cu *model.Customer) error {
	return r.db.WithContext(c).Model(cu).Updates(cu).Error
}

func (r *customerRepositoryDB) Delete(c *gin.Context, id int64) error {
	return r.db.WithContext(c).Where("tenant_id = ?", context.TenantID(c)).Delete(&model.Customer{}, id).Error
}

func (r *customerRepositoryDB) List(c *gin.Context, q *model.CustomerListQuery) ([]model.Customer, int64, error) {
	page, size := q.Paginate()
	var (
		list  []model.Customer
		total int64
	)
	db := r.db.WithContext(c).Model(&model.Customer{}).Where("tenant_id = ?", context.TenantID(c))
	if q.Name != "" {
		db = db.Where("name LIKE ?", "%"+q.Name+"%")
	}
	if q.Code != "" {
		db = db.Where("code LIKE ?", "%"+q.Code+"%")
	}
	if q.Region != "" {
		db = db.Where("region = ?", q.Region)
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
	allowed := map[string]string{"id": "id", "created_at": "created_at", "updated_at": "updated_at"}
	if err := db.Order(q.OrderBy(allowed, "id DESC")).Offset((page - 1) * size).Limit(size).Find(&list).Error; err != nil {
		return nil, 0, err
	}
	return list, total, nil
}
