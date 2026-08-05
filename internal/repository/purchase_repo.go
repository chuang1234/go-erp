package repository

import (
	"errors"
	"time"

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
	// ConfirmTx 在调用方事务中将采购单状态由 pending 原子置为 completed；返回受影响行数（0=状态已变更，被并发或其他流程先行处理）
	ConfirmTx(tx *gorm.DB, c *gin.Context, id int64) (int64, error)
	// GetStatusTx 在调用方事务中读取采购单当前状态。事务内必须走 tx 句柄，
	// 否则会另开连接（脱离事务视图，且在单连接场景下直接死锁）。
	GetStatusTx(tx *gorm.DB, c *gin.Context, id int64) (string, error)
	Delete(c *gin.Context, id int64) error
	List(c *gin.Context, q *model.PurchaseListQuery) ([]model.PurchaseOrder, int64, error)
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

// ConfirmTx 在调用方事务中将采购单状态由 pending 原子置为 completed（带行级条件更新）。
// 返回受影响行数：1 表示抢到锁并入库；0 表示当前状态已不是 pending（可能已被其他请求先行处理）。
func (r *purchaseRepositoryDB) ConfirmTx(tx *gorm.DB, c *gin.Context, id int64) (int64, error) {
	now := time.Now()
	res := tx.WithContext(c).Model(&model.PurchaseOrder{}).
		Where("tenant_id = ? AND id = ? AND status = ?", context.TenantID(c), id, model.PurchaseStatusPending).
		Updates(map[string]interface{}{
			"status":     model.PurchaseStatusCompleted,
			"updated_at": now,
		})
	if res.Error != nil {
		return 0, res.Error
	}
	return res.RowsAffected, nil
}

// GetStatusTx 在调用方事务内读取状态；记录不存在时返回空字符串（不报错，由调用方判断）。
func (r *purchaseRepositoryDB) GetStatusTx(tx *gorm.DB, c *gin.Context, id int64) (string, error) {
	var status string
	err := tx.WithContext(c).Model(&model.PurchaseOrder{}).
		Where("tenant_id = ? AND id = ?", context.TenantID(c), id).
		Limit(1).Pluck("status", &status).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return "", nil
		}
		return "", err
	}
	return status, nil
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

func (r *purchaseRepositoryDB) List(c *gin.Context, q *model.PurchaseListQuery) ([]model.PurchaseOrder, int64, error) {
	page, size := q.Paginate()
	var (
		list  []model.PurchaseOrder
		total int64
	)
	db := r.db.WithContext(c).Model(&model.PurchaseOrder{}).Where("tenant_id = ?", context.TenantID(c))
	if q.OrderNo != "" {
		db = db.Where("order_no LIKE ?", "%"+q.OrderNo+"%")
	}
	if q.Status != "" {
		db = db.Where("status = ?", q.Status)
	}
	if q.SupplierName != "" {
		db = db.Where("supplier_name LIKE ?", "%"+q.SupplierName+"%")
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
	if q.SupplierID > 0 {
		db = db.Where("supplier_id = ?", q.SupplierID)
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
