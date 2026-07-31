package repository

import (
	"errors"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"whalecloud/go-webapp/internal/model"
)

// TenantRepository 租户仓储（租户是顶层资源，不做租户内隔离）
type TenantRepository interface {
	Create(c *gin.Context, t *model.Tenant) error
	GetByID(c *gin.Context, id int64) (*model.Tenant, error)
	GetByCode(c *gin.Context, code string) (*model.Tenant, error)
	List(c *gin.Context, page, size int) ([]model.Tenant, int64, error)
	Update(c *gin.Context, t *model.Tenant) error
	Delete(c *gin.Context, id int64) error
}

type tenantRepositoryDB struct {
	db *gorm.DB
}

func NewTenantRepositoryDB(db *gorm.DB) TenantRepository {
	return &tenantRepositoryDB{db: db}
}

func (r *tenantRepositoryDB) Create(c *gin.Context, t *model.Tenant) error {
	return r.db.WithContext(c).Create(t).Error
}

func (r *tenantRepositoryDB) GetByID(c *gin.Context, id int64) (*model.Tenant, error) {
	var t model.Tenant
	if err := r.db.WithContext(c).First(&t, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &t, nil
}

func (r *tenantRepositoryDB) GetByCode(c *gin.Context, code string) (*model.Tenant, error) {
	var t model.Tenant
	if err := r.db.WithContext(c).Where("code = ?", code).First(&t).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &t, nil
}

func (r *tenantRepositoryDB) List(c *gin.Context, page, size int) ([]model.Tenant, int64, error) {
	var (
		list  []model.Tenant
		total int64
	)
	if err := r.db.WithContext(c).Model(&model.Tenant{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}
	if err := r.db.WithContext(c).Order("id DESC").
		Offset((page - 1) * size).Limit(size).Find(&list).Error; err != nil {
		return nil, 0, err
	}
	return list, total, nil
}

func (r *tenantRepositoryDB) Update(c *gin.Context, t *model.Tenant) error {
	return r.db.WithContext(c).Model(t).Updates(t).Error
}

func (r *tenantRepositoryDB) Delete(c *gin.Context, id int64) error {
	return r.db.WithContext(c).Delete(&model.Tenant{}, id).Error
}
