package repository

import (
	"errors"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"whalecloud/go-webapp/internal/context"
	"whalecloud/go-webapp/internal/model"
)

// OrderRepository 订单仓储（按租户隔离，主表+明细事务写入）
type OrderRepository interface {
	Create(c *gin.Context, order *model.Order, items []model.OrderItem) error
	GetByID(c *gin.Context, id int64) (*model.Order, error)
	GetByOrderNo(c *gin.Context, orderNo string) (*model.Order, error)
	Update(c *gin.Context, order *model.Order) error
	UpdateStatus(c *gin.Context, id int64, status string) error
	UpdateStatusTx(c *gin.Context, tx *gorm.DB, id int64, status string) error
	Delete(c *gin.Context, id int64) error
	List(c *gin.Context, page, size int) ([]model.Order, int64, error)
}

type orderRepositoryDB struct {
	db *gorm.DB
}

func NewOrderRepositoryDB(db *gorm.DB) OrderRepository {
	return &orderRepositoryDB{db: db}
}

// Create 在一个事务中写入订单主表与明细
func (r *orderRepositoryDB) Create(c *gin.Context, order *model.Order, items []model.OrderItem) error {
	return r.db.WithContext(c).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(order).Error; err != nil {
			return err
		}
		for i := range items {
			items[i].OrderID = order.ID
			items[i].TenantID = order.TenantID
		}
		if len(items) > 0 {
			if err := tx.Create(&items).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

func (r *orderRepositoryDB) GetByID(c *gin.Context, id int64) (*model.Order, error) {
	var o model.Order
	if err := r.db.WithContext(c).Where("tenant_id = ?", context.TenantID(c)).
		Preload("Items").First(&o, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &o, nil
}

func (r *orderRepositoryDB) GetByOrderNo(c *gin.Context, orderNo string) (*model.Order, error) {
	var o model.Order
	if err := r.db.WithContext(c).Where("tenant_id = ? AND order_no = ?", context.TenantID(c), orderNo).
		Preload("Items").First(&o).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &o, nil
}

func (r *orderRepositoryDB) Update(c *gin.Context, order *model.Order) error {
	return r.db.WithContext(c).Model(order).Updates(order).Error
}

func (r *orderRepositoryDB) UpdateStatus(c *gin.Context, id int64, status string) error {
	return r.UpdateStatusTx(c, r.db, id, status)
}

// UpdateStatusTx 在调用方提供的事务中更新订单状态（便于与库存变动纳入同一事务）。
func (r *orderRepositoryDB) UpdateStatusTx(c *gin.Context, tx *gorm.DB, id int64, status string) error {
	return tx.WithContext(c).Model(&model.Order{}).
		Where("tenant_id = ? AND id = ?", context.TenantID(c), id).Update("status", status).Error
}

func (r *orderRepositoryDB) Delete(c *gin.Context, id int64) error {
	return r.db.WithContext(c).Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("tenant_id = ? AND id = ?", context.TenantID(c), id).
			Delete(&model.Order{}, id).Error; err != nil {
			return err
		}
		// 订单软删后，明细一并清理（OrderItem 无软删字段，硬删）
		return tx.Where("order_id = ?", id).Delete(&model.OrderItem{}).Error
	})
}

func (r *orderRepositoryDB) List(c *gin.Context, page, size int) ([]model.Order, int64, error) {
	var (
		list  []model.Order
		total int64
	)
	if err := r.db.WithContext(c).Model(&model.Order{}).Where("tenant_id = ?", context.TenantID(c)).Count(&total).Error; err != nil {
		return nil, 0, err
	}
	if err := r.db.WithContext(c).Where("tenant_id = ?", context.TenantID(c)).
		Preload("Items").Order("id DESC").Offset((page - 1) * size).Limit(size).Find(&list).Error; err != nil {
		return nil, 0, err
	}
	return list, total, nil
}
