package repository

import (
	"errors"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"whalecloud/go-webapp/internal/context"
	"whalecloud/go-webapp/internal/model"
)

// ProductSkuRepository SKU 仓储（按租户隔离）
type ProductSkuRepository interface {
	Create(c *gin.Context, sku *model.ProductSku) error
	CreateTx(tx *gorm.DB, c *gin.Context, sku *model.ProductSku) error
	GetByID(c *gin.Context, id int64) (*model.ProductSku, error)
	GetByCode(c *gin.Context, code string) (*model.ProductSku, error)
	ListByProduct(c *gin.Context, productID int64) ([]model.ProductSku, error)
	// CountByProducts 批量统计每个 SPU 的 SKU 数量，返回 map[productID]count。
	CountByProducts(c *gin.Context, productIDs []int64) (map[int64]int64, error)
	Update(c *gin.Context, sku *model.ProductSku) error
	Delete(c *gin.Context, id int64) error
	// ExistsCode 判断租户内是否已有相同 SKU 编码（excludeID 用于更新时排除自身）
	ExistsCode(c *gin.Context, code string, excludeID int64) (bool, error)
	// DeleteByProduct 级联删除某 SPU 下全部 SKU（商品删除时调用）
	DeleteByProduct(c *gin.Context, productID int64) error
	// DeleteByProductTx 事务版：必须在外层事务的 tx 句柄内调用，避免事务内另开连接死锁
	DeleteByProductTx(tx *gorm.DB, c *gin.Context, productID int64) error
}

type productSkuRepositoryDB struct {
	db *gorm.DB
}

func NewProductSkuRepositoryDB(db *gorm.DB) ProductSkuRepository {
	return &productSkuRepositoryDB{db: db}
}

func (r *productSkuRepositoryDB) Create(c *gin.Context, sku *model.ProductSku) error {
	return r.db.WithContext(c).Create(sku).Error
}

func (r *productSkuRepositoryDB) CreateTx(tx *gorm.DB, c *gin.Context, sku *model.ProductSku) error {
	if tx == nil {
		tx = r.db
	}
	return tx.WithContext(c).Create(sku).Error
}

func (r *productSkuRepositoryDB) GetByID(c *gin.Context, id int64) (*model.ProductSku, error) {
	var sku model.ProductSku
	if err := r.db.WithContext(c).Where("tenant_id = ?", context.TenantID(c)).First(&sku, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &sku, nil
}

func (r *productSkuRepositoryDB) GetByCode(c *gin.Context, code string) (*model.ProductSku, error) {
	var sku model.ProductSku
	if err := r.db.WithContext(c).Where("tenant_id = ? AND sku_code = ?", context.TenantID(c), code).First(&sku).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &sku, nil
}

func (r *productSkuRepositoryDB) ListByProduct(c *gin.Context, productID int64) ([]model.ProductSku, error) {
	var list []model.ProductSku
	err := r.db.WithContext(c).
		Where("tenant_id = ? AND product_id = ?", context.TenantID(c), productID).
		Order("id ASC").Find(&list).Error
	return list, err
}

func (r *productSkuRepositoryDB) Update(c *gin.Context, sku *model.ProductSku) error {
	return r.db.WithContext(c).Model(sku).Select("*").Updates(sku).Error
}

func (r *productSkuRepositoryDB) CountByProducts(c *gin.Context, productIDs []int64) (map[int64]int64, error) {
	result := make(map[int64]int64, len(productIDs))
	if len(productIDs) == 0 {
		return result, nil
	}
	type row struct {
		ProductID int64
		Cnt       int64
	}
	var rows []row
	if err := r.db.WithContext(c).
		Model(&model.ProductSku{}).
		Select("product_id, COUNT(*) AS cnt").
		Where("tenant_id = ? AND product_id IN ?", context.TenantID(c), productIDs).
		Group("product_id").
		Scan(&rows).Error; err != nil {
		return nil, err
	}
	for _, rw := range rows {
		result[rw.ProductID] = rw.Cnt
	}
	return result, nil
}

func (r *productSkuRepositoryDB) Delete(c *gin.Context, id int64) error {
	return r.db.WithContext(c).Where("tenant_id = ?", context.TenantID(c)).Delete(&model.ProductSku{}, id).Error
}

func (r *productSkuRepositoryDB) ExistsCode(c *gin.Context, code string, excludeID int64) (bool, error) {
	var cnt int64
	err := r.db.WithContext(c).Model(&model.ProductSku{}).
		Where("tenant_id = ? AND sku_code = ? AND id <> ?", context.TenantID(c), code, excludeID).
		Count(&cnt).Error
	return cnt > 0, err
}

func (r *productSkuRepositoryDB) DeleteByProduct(c *gin.Context, productID int64) error {
	return r.db.WithContext(c).Where("tenant_id = ? AND product_id = ?", context.TenantID(c), productID).
		Delete(&model.ProductSku{}).Error
}

func (r *productSkuRepositoryDB) DeleteByProductTx(tx *gorm.DB, c *gin.Context, productID int64) error {
	if tx == nil {
		tx = r.db
	}
	return tx.WithContext(c).Where("tenant_id = ? AND product_id = ?", context.TenantID(c), productID).
		Delete(&model.ProductSku{}).Error
}

// ProductSpecRepository 规格维度 + 规格值仓储（按租户隔离）
type ProductSpecRepository interface {
	UpsertSpec(c *gin.Context, tenantID, productID int64, name string) (*model.ProductSpec, error)
	UpsertValue(c *gin.Context, tenantID, specID int64, value string) (*model.ProductSpecValue, error)
	ListSpecs(c *gin.Context, productID int64) ([]model.ProductSpec, error)
	ListValues(c *gin.Context, specID int64) ([]model.ProductSpecValue, error)
	DeleteSpec(c *gin.Context, productID, specID int64) error
	DeleteByProduct(c *gin.Context, productID int64) error
	// DeleteByProductTx 事务版：必须在外层事务的 tx 句柄内调用，避免事务内另开连接死锁
	DeleteByProductTx(tx *gorm.DB, c *gin.Context, productID int64) error
}

type productSpecRepositoryDB struct {
	db *gorm.DB
}

func NewProductSpecRepositoryDB(db *gorm.DB) ProductSpecRepository {
	return &productSpecRepositoryDB{db: db}
}

func (r *productSpecRepositoryDB) UpsertSpec(c *gin.Context, tenantID, productID int64, name string) (*model.ProductSpec, error) {
	var spec model.ProductSpec
	err := r.db.WithContext(c).
		Where("tenant_id = ? AND product_id = ? AND name = ?", tenantID, productID, name).
		First(&spec).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		spec = model.ProductSpec{TenantID: tenantID, ProductID: productID, Name: name, Sort: 0}
		if e := r.db.WithContext(c).Create(&spec).Error; e != nil {
			return nil, e
		}
		return &spec, nil
	}
	if err != nil {
		return nil, err
	}
	return &spec, nil
}

func (r *productSpecRepositoryDB) UpsertValue(c *gin.Context, tenantID, specID int64, value string) (*model.ProductSpecValue, error) {
	var v model.ProductSpecValue
	err := r.db.WithContext(c).
		Where("tenant_id = ? AND spec_id = ? AND value = ?", tenantID, specID, value).
		First(&v).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		v = model.ProductSpecValue{TenantID: tenantID, SpecID: specID, Value: value, Sort: 0}
		if e := r.db.WithContext(c).Create(&v).Error; e != nil {
			return nil, e
		}
		return &v, nil
	}
	if err != nil {
		return nil, err
	}
	return &v, nil
}

func (r *productSpecRepositoryDB) ListSpecs(c *gin.Context, productID int64) ([]model.ProductSpec, error) {
	var list []model.ProductSpec
	err := r.db.WithContext(c).
		Where("tenant_id = ? AND product_id = ?", context.TenantID(c), productID).
		Order("sort ASC, id ASC").Find(&list).Error
	return list, err
}

func (r *productSpecRepositoryDB) ListValues(c *gin.Context, specID int64) ([]model.ProductSpecValue, error) {
	var list []model.ProductSpecValue
	err := r.db.WithContext(c).
		Where("tenant_id = ? AND spec_id = ?", context.TenantID(c), specID).
		Order("sort ASC, id ASC").Find(&list).Error
	return list, err
}

func (r *productSpecRepositoryDB) DeleteSpec(c *gin.Context, productID, specID int64) error {
	// 先删规格值（子），再删规格维度（父）；均按租户 + 商品隔离，避免越权删除
	if err := r.db.WithContext(c).
		Where("tenant_id = ? AND spec_id = ?", context.TenantID(c), specID).
		Delete(&model.ProductSpecValue{}).Error; err != nil {
		return err
	}
	return r.db.WithContext(c).
		Where("tenant_id = ? AND product_id = ? AND id = ?", context.TenantID(c), productID, specID).
		Delete(&model.ProductSpec{}).Error
}

func (r *productSpecRepositoryDB) DeleteByProduct(c *gin.Context, productID int64) error {
	// 先删规格值（子），再删规格维度（父）
	if err := r.db.WithContext(c).
		Where("tenant_id = ? AND spec_id IN (SELECT id FROM product_specs WHERE tenant_id = ? AND product_id = ?)",
			context.TenantID(c), context.TenantID(c), productID).
		Delete(&model.ProductSpecValue{}).Error; err != nil {
		return err
	}
	return r.db.WithContext(c).Where("tenant_id = ? AND product_id = ?", context.TenantID(c), productID).
		Delete(&model.ProductSpec{}).Error
}

func (r *productSpecRepositoryDB) DeleteByProductTx(tx *gorm.DB, c *gin.Context, productID int64) error {
	if tx == nil {
		tx = r.db
	}
	// 先删规格值（子），再删规格维度（父）
	if err := tx.WithContext(c).
		Where("tenant_id = ? AND spec_id IN (SELECT id FROM product_specs WHERE tenant_id = ? AND product_id = ?)",
			context.TenantID(c), context.TenantID(c), productID).
		Delete(&model.ProductSpecValue{}).Error; err != nil {
		return err
	}
	return tx.WithContext(c).Where("tenant_id = ? AND product_id = ?", context.TenantID(c), productID).
		Delete(&model.ProductSpec{}).Error
}
