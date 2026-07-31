package repository

import (
	"errors"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"whalecloud/go-webapp/internal/context"
	"whalecloud/go-webapp/internal/model"
)

// SupplierRepository 供应商仓储（按租户隔离）
type SupplierRepository interface {
	Create(c *gin.Context, s *model.Supplier) error
	GetByID(c *gin.Context, id int64) (*model.Supplier, error)
	Update(c *gin.Context, s *model.Supplier) error
	Delete(c *gin.Context, id int64) error
	List(c *gin.Context, page, size int) ([]model.Supplier, int64, error)
}

type supplierRepositoryDB struct {
	db *gorm.DB
}

func NewSupplierRepositoryDB(db *gorm.DB) SupplierRepository {
	return &supplierRepositoryDB{db: db}
}

func (r *supplierRepositoryDB) Create(c *gin.Context, s *model.Supplier) error {
	return r.db.WithContext(c).Create(s).Error
}

func (r *supplierRepositoryDB) GetByID(c *gin.Context, id int64) (*model.Supplier, error) {
	var s model.Supplier
	if err := r.db.WithContext(c).Where("tenant_id = ?", context.TenantID(c)).First(&s, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &s, nil
}

func (r *supplierRepositoryDB) Update(c *gin.Context, s *model.Supplier) error {
	return r.db.WithContext(c).Model(s).Updates(s).Error
}

func (r *supplierRepositoryDB) Delete(c *gin.Context, id int64) error {
	return r.db.WithContext(c).Where("tenant_id = ?", context.TenantID(c)).Delete(&model.Supplier{}, id).Error
}

func (r *supplierRepositoryDB) List(c *gin.Context, page, size int) ([]model.Supplier, int64, error) {
	var (
		list  []model.Supplier
		total int64
	)
	if err := r.db.WithContext(c).Model(&model.Supplier{}).Where("tenant_id = ?", context.TenantID(c)).Count(&total).Error; err != nil {
		return nil, 0, err
	}
	if err := r.db.WithContext(c).Where("tenant_id = ?", context.TenantID(c)).
		Order("id DESC").Offset((page - 1) * size).Limit(size).Find(&list).Error; err != nil {
		return nil, 0, err
	}
	return list, total, nil
}
