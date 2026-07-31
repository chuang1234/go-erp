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
	List(c *gin.Context, page, size int) ([]model.Customer, int64, error)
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

func (r *customerRepositoryDB) List(c *gin.Context, page, size int) ([]model.Customer, int64, error) {
	var (
		list  []model.Customer
		total int64
	)
	if err := r.db.WithContext(c).Model(&model.Customer{}).Where("tenant_id = ?", context.TenantID(c)).Count(&total).Error; err != nil {
		return nil, 0, err
	}
	if err := r.db.WithContext(c).Where("tenant_id = ?", context.TenantID(c)).
		Order("id DESC").Offset((page - 1) * size).Limit(size).Find(&list).Error; err != nil {
		return nil, 0, err
	}
	return list, total, nil
}
