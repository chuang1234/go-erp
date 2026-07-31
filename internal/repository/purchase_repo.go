package repository

import (
	"errors"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"whalecloud/go-webapp/internal/context"
	"whalecloud/go-webapp/internal/model"
)

// PurchaseRepository 采购单仓储（按租户隔离，主表+明细事务写入）
type PurchaseRepository interface {
	Create(c *gin.Context, po *model.PurchaseOrder, items []model.PurchaseOrderItem) error
	GetByID(c *gin.Context, id int64) (*model.PurchaseOrder, error)
	UpdateStatus(c *gin.Context, id int64, status string) error
	Delete(c *gin.Context, id int64) error
	List(c *gin.Context, page, size int) ([]model.PurchaseOrder, int64, error)
}

type purchaseRepositoryDB struct {
	db *gorm.DB
}

func NewPurchaseRepositoryDB(db *gorm.DB) PurchaseRepository {
	return &purchaseRepositoryDB{db: db}
}

// Create 在一个事务中写入采购单主表与明细
func (r *purchaseRepositoryDB) Create(c *gin.Context, po *model.PurchaseOrder, items []model.PurchaseOrderItem) error {
	return r.db.WithContext(c).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(po).Error; err != nil {
			return err
		}
		for i := range items {
			items[i].PurchaseOrderID = po.ID
			items[i].TenantID = po.TenantID
		}
		if len(items) > 0 {
			if err := tx.Create(&items).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

func (r *purchaseRepositoryDB) GetByID(c *gin.Context, id int64) (*model.PurchaseOrder, error) {
	var po model.PurchaseOrder
	if err := r.db.WithContext(c).Where("tenant_id = ?", context.TenantID(c)).
		Preload("Items").First(&po, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &po, nil
}

func (r *purchaseRepositoryDB) UpdateStatus(c *gin.Context, id int64, status string) error {
	return r.db.WithContext(c).Model(&model.PurchaseOrder{}).
		Where("tenant_id = ? AND id = ?", context.TenantID(c), id).Update("status", status).Error
}

func (r *purchaseRepositoryDB) Delete(c *gin.Context, id int64) error {
	return r.db.WithContext(c).Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("tenant_id = ? AND id = ?", context.TenantID(c), id).
			Delete(&model.PurchaseOrder{}, id).Error; err != nil {
			return err
		}
		// 采购单软删后，明细一并清理（PurchaseOrderItem 无软删字段，硬删）
		return tx.Where("purchase_order_id = ?", id).Delete(&model.PurchaseOrderItem{}).Error
	})
}

func (r *purchaseRepositoryDB) List(c *gin.Context, page, size int) ([]model.PurchaseOrder, int64, error) {
	var (
		list  []model.PurchaseOrder
		total int64
	)
	if err := r.db.WithContext(c).Model(&model.PurchaseOrder{}).Where("tenant_id = ?", context.TenantID(c)).Count(&total).Error; err != nil {
		return nil, 0, err
	}
	if err := r.db.WithContext(c).Where("tenant_id = ?", context.TenantID(c)).
		Preload("Items").Order("id DESC").Offset((page - 1) * size).Limit(size).Find(&list).Error; err != nil {
		return nil, 0, err
	}
	return list, total, nil
}
