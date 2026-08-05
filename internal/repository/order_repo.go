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
	List(c *gin.Context, q *model.OrderListQuery) ([]model.Order, int64, error)
	// CreateHistory 写入一条订单修改历史
	CreateHistory(c *gin.Context, h *model.OrderHistory) error
	// ListHistory 订单修改历史列表（可按订单/操作类型过滤）
	ListHistory(c *gin.Context, page, size int, orderID int64, orderNo, opType string) ([]model.OrderHistory, int64, error)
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

func (r *orderRepositoryDB) List(c *gin.Context, q *model.OrderListQuery) ([]model.Order, int64, error) {
	page, size := q.Paginate()
	var (
		list  []model.Order
		total int64
	)
	db := r.db.WithContext(c).Model(&model.Order{}).Where("tenant_id = ?", context.TenantID(c))
	if q.OrderNo != "" {
		db = db.Where("order_no LIKE ?", "%"+q.OrderNo+"%")
	}
	if q.Status != "" {
		db = db.Where("status = ?", q.Status)
	}
	if q.CustomerName != "" {
		db = db.Where("customer_name LIKE ?", "%"+q.CustomerName+"%")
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
	if q.WarehouseID > 0 {
		db = db.Where("warehouse_id = ?", q.WarehouseID)
	}
	if q.Region != "" {
		db = db.Where("region = ?", q.Region)
	}
	if q.CustomerID > 0 {
		db = db.Where("customer_id = ?", q.CustomerID)
	}
	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	allowed := map[string]string{"id": "id", "created_at": "created_at", "updated_at": "updated_at"}
	if err := db.Preload("Items").Order(q.OrderBy(allowed, "id DESC")).Offset((page - 1) * size).Limit(size).Find(&list).Error; err != nil {
		return nil, 0, err
	}
	return list, total, nil
}

// CreateHistory 写入一条订单修改历史（独立表，不受订单软删影响）
func (r *orderRepositoryDB) CreateHistory(c *gin.Context, h *model.OrderHistory) error {
	return r.db.WithContext(c).Create(h).Error
}

// ListHistory 订单修改历史列表（按租户隔离，可按订单 ID / 订单号 / 操作类型过滤）
func (r *orderRepositoryDB) ListHistory(c *gin.Context, page, size int, orderID int64, orderNo, opType string) ([]model.OrderHistory, int64, error) {
	var (
		list  []model.OrderHistory
		total int64
	)
	q := r.db.WithContext(c).Model(&model.OrderHistory{}).Where("tenant_id = ?", context.TenantID(c))
	if orderID > 0 {
		q = q.Where("order_id = ?", orderID)
	}
	if orderNo != "" {
		q = q.Where("order_no = ?", orderNo)
	}
	if opType != "" {
		q = q.Where("op_type = ?", opType)
	}
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	if err := q.Order("id DESC").Offset((page - 1) * size).Limit(size).Find(&list).Error; err != nil {
		return nil, 0, err
	}
	return list, total, nil
}
