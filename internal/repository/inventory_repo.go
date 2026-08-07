package repository

import (
	"errors"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"whalecloud/go-webapp/internal/context"
	"whalecloud/go-webapp/internal/model"
)

// InventoryRepository 库存与库存流水仓储（按租户隔离）
type InventoryRepository interface {
	// Get 获取某仓库某 SKU 的库存（不存在返回 nil, nil）
	Get(c *gin.Context, warehouseID, skuID, productID int64) (*model.Inventory, error)
	// GetTx 在调用方事务中读取某仓库某 SKU 的库存（不存在返回 nil, nil）。
	GetTx(tx *gorm.DB, c *gin.Context, warehouseID, skuID, productID int64) (*model.Inventory, error)
	// ListByWarehouse 取某仓库下全部库存行（不分页），用于盘点建单时生成账面快照。
	ListByWarehouse(c *gin.Context, warehouseID int64) ([]model.Inventory, error)
	// Adjust 在一个事务中调整可用库存并写入流水（自动处理不存在时的创建）。
	Adjust(c *gin.Context, warehouseID, skuID, productID, delta int64, changeType, refType string, refID int64, remark string) error
	// AdjustTx 在调用方提供的 *gorm.DB 事务中调整可用库存并写入流水（不重复开启事务）。
	AdjustTx(tx *gorm.DB, c *gin.Context, warehouseID, skuID, productID, delta int64, changeType, refType string, refID int64, remark string) error
	// Transact 开启一个事务，把 fn 内的多个库存变动与业务状态变更放进同一事务（原子提交/回滚）。
	Transact(c *gin.Context, fn func(tx *gorm.DB) error) error
	// Reserve 订单确认时预留库存：可用减少、锁定增加（校验可用充足）。
	Reserve(c *gin.Context, warehouseID, skuID, productID, qty, refID int64, remark string) error
	// Release 订单取消未发货时释放预留：锁定减少、可用增加。
	Release(c *gin.Context, warehouseID, skuID, productID, qty, refID int64, remark string) error
	// ShipOut 订单发货时出库：锁定减少（实物离库，可用不变）。
	ShipOut(c *gin.Context, warehouseID, skuID, productID, qty, refID int64, remark string) error
	// Restock 订单退货时回补：可用增加（实物退回）。
	Restock(c *gin.Context, warehouseID, skuID, productID, qty, refID int64, remark string) error
	// 以下 Tx 变体在调用方提供的 *gorm.DB 事务中执行，用于把库存变动与订单状态变更放进同一事务。
	ReserveTx(tx *gorm.DB, c *gin.Context, warehouseID, skuID, productID, qty, refID int64, remark string) error
	ReleaseTx(tx *gorm.DB, c *gin.Context, warehouseID, skuID, productID, qty, refID int64, remark string) error
	ShipOutTx(tx *gorm.DB, c *gin.Context, warehouseID, skuID, productID, qty, refID int64, remark string) error
	RestockTx(tx *gorm.DB, c *gin.Context, warehouseID, skuID, productID, qty, refID int64, remark string) error
	// List 库存列表（可按仓库/商品/SKU过滤，createdAt/updatedAt 区间）
	List(c *gin.Context, q *model.ListInventoryQuery) ([]model.Inventory, int64, error)
	// SumByProducts 汇总每个商品(SPU)在全租户仓库中的在库总量（可用+锁定，用于商品列表展示）
	SumByProducts(c *gin.Context, productIDs []int64) (map[int64]int64, error)
	// SumAvailableByProducts 汇总每个商品(SPU)在全租户仓库中的可用库存（仅 quantity，不含锁定，用于库存预警）
	SumAvailableByProducts(c *gin.Context, productIDs []int64) (map[int64]int64, error)
	// SumAvailableBySkus 汇总每个 SKU 在全租户仓库中的可用库存（仅 quantity，不含锁定，用于库存预警）
	SumAvailableBySkus(c *gin.Context, skuIDs []int64) (map[int64]int64, error)
	// ListHistory 库存流水列表（可按仓库/商品/SKU过滤，createdAt 区间）
	ListHistory(c *gin.Context, q *model.ListHistoryQuery) ([]model.InventoryHistory, int64, error)
	// CreateTransferTx 在调用方提供的事务中写入一条调拨单（拿到自增 ID 后可作为流水 RefID 关联追溯）。
	CreateTransferTx(tx *gorm.DB, c *gin.Context, t *model.InventoryTransfer) error
	// ListTransfers 调拨历史列表（可按源仓/目标仓/商品/SKU过滤）
	ListTransfers(c *gin.Context, q *model.ListTransferQuery) ([]model.InventoryTransfer, int64, error)
}

type inventoryRepositoryDB struct {
	db *gorm.DB
}

func NewInventoryRepositoryDB(db *gorm.DB) InventoryRepository {
	return &inventoryRepositoryDB{db: db}
}

func (r *inventoryRepositoryDB) Get(c *gin.Context, warehouseID, skuID, productID int64) (*model.Inventory, error) {
	var inv model.Inventory
	if err := r.db.WithContext(c).
		Where("tenant_id = ? AND warehouse_id = ? AND sku_id = ? AND product_id = ?", context.TenantID(c), warehouseID, skuID, productID).
		First(&inv).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &inv, nil
}

// GetTx 在调用方事务中读取库存（不存在返回 nil, nil）。
func (r *inventoryRepositoryDB) GetTx(tx *gorm.DB, c *gin.Context, warehouseID, skuID, productID int64) (*model.Inventory, error) {
	if tx == nil {
		tx = r.db
	}
	var inv model.Inventory
	if err := tx.WithContext(c).
		Where("tenant_id = ? AND warehouse_id = ? AND sku_id = ? AND product_id = ?", context.TenantID(c), warehouseID, skuID, productID).
		First(&inv).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &inv, nil
}

// ListByWarehouse 取某仓库下全部库存行（不分页，按 SKU ID 升序），用于盘点建单快照。
func (r *inventoryRepositoryDB) ListByWarehouse(c *gin.Context, warehouseID int64) ([]model.Inventory, error) {
	var list []model.Inventory
	err := r.db.WithContext(c).
		Where("tenant_id = ? AND warehouse_id = ?", context.TenantID(c), warehouseID).
		Order("sku_id ASC").Find(&list).Error
	return list, err
}

// changeCore 核心库存变动：在给定 *gorm.DB（可以已经是调用方开启的事务）中，
// 读当前库存 -> 计算可用/锁定 -> 写库存 -> 写流水。本方法不开启事务，事务边界由调用方控制。
// dQty 为可用库存变动量，dLocked 为锁定库存变动量。
// 约束：变动后可用不可为负、变动后锁定不可为负。
func (r *inventoryRepositoryDB) changeCore(
	db *gorm.DB, c *gin.Context, warehouseID, skuID, productID int64,
	dQty, dLocked int64, changeType, refType string, refID int64, remark string,
) error {
	tenantID := context.TenantID(c)
	operatorID := int64(0)
	if cur, ok := context.GetCurrentUser(c); ok {
		operatorID = cur.UserID
	}
	now := time.Now()

	var inv model.Inventory
	err := db.WithContext(c).Where("tenant_id = ? AND warehouse_id = ? AND sku_id = ? AND product_id = ?", tenantID, warehouseID, skuID, productID).
		First(&inv).Error
	var beforeQ, beforeL int64
	if errors.Is(err, gorm.ErrRecordNotFound) {
		inv = model.Inventory{
			TenantID:       tenantID,
			WarehouseID:    warehouseID,
			SkuID:          skuID,
			ProductID:      productID,
			Quantity:       0,
			LockedQuantity: 0,
			CreatedAt:      now,
			UpdatedAt:      now,
		}
	} else if err != nil {
		return err
	} else {
		beforeQ = inv.Quantity
		beforeL = inv.LockedQuantity
	}

	afterQ := beforeQ + dQty
	afterL := beforeL + dLocked
	if afterQ < 0 {
		return errors.New("可用库存不足，无法扣减")
	}
	if afterL < 0 {
		return errors.New("锁定库存异常（预留不足，无法操作）")
	}

	inv.Quantity = afterQ
	inv.LockedQuantity = afterL
	inv.UpdatedAt = now
	if inv.ID == 0 {
		if e := db.Create(&inv).Error; e != nil {
			return e
		}
	} else {
		if e := db.Model(&model.Inventory{}).Where("id = ?", inv.ID).
			Updates(map[string]interface{}{
				"quantity":        afterQ,
				"locked_quantity": afterL,
				"updated_at":      now,
			}).Error; e != nil {
			return e
		}
	}

	history := model.InventoryHistory{
		TenantID:     tenantID,
		WarehouseID:  warehouseID,
		ProductID:    productID,
		SkuID:        skuID,
		ChangeType:   changeType,
		ChangeQty:    dQty,
		BeforeQty:    beforeQ,
		AfterQty:     afterQ,
		BeforeLocked: beforeL,
		AfterLocked:  afterL,
		RefType:      refType,
		RefID:        refID,
		Remark:       remark,
		OperatorID:   operatorID,
		CreatedAt:    now,
	}
	return db.Create(&history).Error
}

// Adjust 调整可用库存（不影响锁定），用于采购入库、手动入库、盘点调整。自带事务。
func (r *inventoryRepositoryDB) Adjust(
	c *gin.Context, warehouseID, skuID, productID, delta int64,
	changeType, refType string, refID int64, remark string,
) error {
	return r.db.WithContext(c).Transaction(func(tx *gorm.DB) error {
		return r.changeCore(tx, c, warehouseID, skuID, productID, delta, 0, changeType, refType, refID, remark)
	})
}

// AdjustTx 在调用方提供的事务中调整可用库存（不重复开启事务），用于把入库与状态变更放进同一事务。
func (r *inventoryRepositoryDB) AdjustTx(tx *gorm.DB, c *gin.Context, warehouseID, skuID, productID, delta int64, changeType, refType string, refID int64, remark string) error {
	return r.changeCore(tx, c, warehouseID, skuID, productID, delta, 0, changeType, refType, refID, remark)
}

// Transact 开启一个事务，把 fn 内的多个库存变动与业务状态变更放进同一事务，原子提交或整体回滚。
func (r *inventoryRepositoryDB) Transact(c *gin.Context, fn func(tx *gorm.DB) error) error {
	return r.db.WithContext(c).Transaction(fn)
}

// Reserve 订单确认预留：可用 -qty，锁定 +qty。自带事务。
func (r *inventoryRepositoryDB) Reserve(c *gin.Context, warehouseID, skuID, productID, qty, refID int64, remark string) error {
	return r.db.WithContext(c).Transaction(func(tx *gorm.DB) error {
		return r.changeCore(tx, c, warehouseID, skuID, productID, -qty, qty, model.InvChangeReserve, model.InvRefOrder, refID, remark)
	})
}

// Release 订单取消（未发货）释放预留：可用 +qty，锁定 -qty。自带事务。
func (r *inventoryRepositoryDB) Release(c *gin.Context, warehouseID, skuID, productID, qty, refID int64, remark string) error {
	return r.db.WithContext(c).Transaction(func(tx *gorm.DB) error {
		return r.changeCore(tx, c, warehouseID, skuID, productID, qty, -qty, model.InvChangeRelease, model.InvRefOrder, refID, remark)
	})
}

// ShipOut 订单发货出库：锁定 -qty（实物离库，可用不变；可用已在预留时扣除）。自带事务。
func (r *inventoryRepositoryDB) ShipOut(c *gin.Context, warehouseID, skuID, productID, qty, refID int64, remark string) error {
	return r.db.WithContext(c).Transaction(func(tx *gorm.DB) error {
		return r.changeCore(tx, c, warehouseID, skuID, productID, 0, -qty, model.InvChangeOut, model.InvRefOrder, refID, remark)
	})
}

// Restock 订单退货回补：可用 +qty（实物退回）。自带事务。
func (r *inventoryRepositoryDB) Restock(c *gin.Context, warehouseID, skuID, productID, qty, refID int64, remark string) error {
	return r.db.WithContext(c).Transaction(func(tx *gorm.DB) error {
		return r.changeCore(tx, c, warehouseID, skuID, productID, qty, 0, model.InvChangeReturn, model.InvRefOrder, refID, remark)
	})
}

// Tx 变体：在调用方传入的事务中执行，便于与订单/采购状态变更纳入同一事务（不重复开启事务）。
func (r *inventoryRepositoryDB) ReserveTx(tx *gorm.DB, c *gin.Context, warehouseID, skuID, productID, qty, refID int64, remark string) error {
	return r.changeCore(tx, c, warehouseID, skuID, productID, -qty, qty, model.InvChangeReserve, model.InvRefOrder, refID, remark)
}
func (r *inventoryRepositoryDB) ReleaseTx(tx *gorm.DB, c *gin.Context, warehouseID, skuID, productID, qty, refID int64, remark string) error {
	return r.changeCore(tx, c, warehouseID, skuID, productID, qty, -qty, model.InvChangeRelease, model.InvRefOrder, refID, remark)
}
func (r *inventoryRepositoryDB) ShipOutTx(tx *gorm.DB, c *gin.Context, warehouseID, skuID, productID, qty, refID int64, remark string) error {
	return r.changeCore(tx, c, warehouseID, skuID, productID, 0, -qty, model.InvChangeOut, model.InvRefOrder, refID, remark)
}
func (r *inventoryRepositoryDB) RestockTx(tx *gorm.DB, c *gin.Context, warehouseID, skuID, productID, qty, refID int64, remark string) error {
	return r.changeCore(tx, c, warehouseID, skuID, productID, qty, 0, model.InvChangeReturn, model.InvRefOrder, refID, remark)
}

func (r *inventoryRepositoryDB) List(c *gin.Context, q *model.ListInventoryQuery) ([]model.Inventory, int64, error) {
	page, size := q.Paginate()
	var (
		list  []model.Inventory
		total int64
	)
	query := r.db.WithContext(c).Model(&model.Inventory{}).Where("tenant_id = ?", context.TenantID(c))
	if q.WarehouseID > 0 {
		query = query.Where("warehouse_id = ?", q.WarehouseID)
	}
	if q.ProductID > 0 {
		query = query.Where("product_id = ?", q.ProductID)
	}
	if q.SkuID > 0 {
		query = query.Where("sku_id = ?", q.SkuID)
	}
	if q.CreatedAtStart != "" {
		query = query.Where("DATE(created_at) >= ?", q.CreatedAtStart)
	}
	if q.CreatedAtEnd != "" {
		query = query.Where("DATE(created_at) <= ?", q.CreatedAtEnd)
	}
	if q.UpdatedAtStart != "" {
		query = query.Where("DATE(updated_at) >= ?", q.UpdatedAtStart)
	}
	if q.UpdatedAtEnd != "" {
		query = query.Where("DATE(updated_at) <= ?", q.UpdatedAtEnd)
	}
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	allowed := map[string]string{"id": "id", "created_at": "created_at", "updated_at": "updated_at"}
	if err := query.Order(q.OrderBy(allowed, "id DESC")).Offset((page - 1) * size).Limit(size).Find(&list).Error; err != nil {
		return nil, 0, err
	}
	return list, total, nil
}

func (r *inventoryRepositoryDB) SumByProducts(c *gin.Context, productIDs []int64) (map[int64]int64, error) {
	result := make(map[int64]int64, len(productIDs))
	if len(productIDs) == 0 {
		return result, nil
	}
	type row struct {
		ProductID int64
		Total     int64
	}
	var rows []row
	if err := r.db.WithContext(c).
		Model(&model.Inventory{}).
		Select("product_id, SUM(quantity + locked_quantity) AS total").
		Where("tenant_id = ? AND product_id IN ?", context.TenantID(c), productIDs).
		Group("product_id").
		Scan(&rows).Error; err != nil {
		return nil, err
	}
	for _, rw := range rows {
		result[rw.ProductID] = rw.Total
	}
	return result, nil
}

func (r *inventoryRepositoryDB) SumAvailableByProducts(c *gin.Context, productIDs []int64) (map[int64]int64, error) {
	result := make(map[int64]int64, len(productIDs))
	if len(productIDs) == 0 {
		return result, nil
	}
	type row struct {
		ProductID int64
		Total     int64
	}
	var rows []row
	if err := r.db.WithContext(c).
		Model(&model.Inventory{}).
		Select("product_id, SUM(quantity) AS total").
		Where("tenant_id = ? AND product_id IN ?", context.TenantID(c), productIDs).
		Group("product_id").
		Scan(&rows).Error; err != nil {
		return nil, err
	}
	for _, rw := range rows {
		result[rw.ProductID] = rw.Total
	}
	return result, nil
}

func (r *inventoryRepositoryDB) SumAvailableBySkus(c *gin.Context, skuIDs []int64) (map[int64]int64, error) {
	result := make(map[int64]int64, len(skuIDs))
	if len(skuIDs) == 0 {
		return result, nil
	}
	type row struct {
		SkuID int64
		Total int64
	}
	var rows []row
	if err := r.db.WithContext(c).
		Model(&model.Inventory{}).
		Select("sku_id, SUM(quantity) AS total").
		Where("tenant_id = ? AND sku_id IN ?", context.TenantID(c), skuIDs).
		Group("sku_id").
		Scan(&rows).Error; err != nil {
		return nil, err
	}
	for _, rw := range rows {
		result[rw.SkuID] = rw.Total
	}
	return result, nil
}

func (r *inventoryRepositoryDB) ListHistory(c *gin.Context, q *model.ListHistoryQuery) ([]model.InventoryHistory, int64, error) {
	page, size := q.Paginate()
	var (
		list  []model.InventoryHistory
		total int64
	)
	query := r.db.WithContext(c).Model(&model.InventoryHistory{}).Where("tenant_id = ?", context.TenantID(c))
	if q.WarehouseID > 0 {
		query = query.Where("warehouse_id = ?", q.WarehouseID)
	}
	if q.ProductID > 0 {
		query = query.Where("product_id = ?", q.ProductID)
	}
	if q.SkuID > 0 {
		query = query.Where("sku_id = ?", q.SkuID)
	}
	if q.CreatedAtStart != "" {
		query = query.Where("DATE(created_at) >= ?", q.CreatedAtStart)
	}
	if q.CreatedAtEnd != "" {
		query = query.Where("DATE(created_at) <= ?", q.CreatedAtEnd)
	}
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	allowed := map[string]string{"id": "id", "created_at": "created_at"}
	if err := query.Order(q.OrderBy(allowed, "id DESC")).Offset((page - 1) * size).Limit(size).Find(&list).Error; err != nil {
		return nil, 0, err
	}
	return list, total, nil
}

// CreateTransferTx 在调用方提供的事务中写入一条调拨单（不重复开启事务）。
func (r *inventoryRepositoryDB) CreateTransferTx(tx *gorm.DB, c *gin.Context, t *model.InventoryTransfer) error {
	tenantID := context.TenantID(c)
	operatorID := int64(0)
	if cur, ok := context.GetCurrentUser(c); ok {
		operatorID = cur.UserID
	}
	t.TenantID = tenantID
	t.OperatorID = operatorID
	t.CreatedAt = time.Now()
	return tx.WithContext(c).Create(t).Error
}

// ListTransfers 调拨历史列表（可按源仓/目标仓/商品/SKU过滤，createdAt 区间）
func (r *inventoryRepositoryDB) ListTransfers(c *gin.Context, q *model.ListTransferQuery) ([]model.InventoryTransfer, int64, error) {
	page, size := q.Paginate()
	var (
		list  []model.InventoryTransfer
		total int64
	)
	query := r.db.WithContext(c).Model(&model.InventoryTransfer{}).Where("tenant_id = ?", context.TenantID(c))
	if q.FromWarehouseID > 0 {
		query = query.Where("from_warehouse_id = ?", q.FromWarehouseID)
	}
	if q.ToWarehouseID > 0 {
		query = query.Where("to_warehouse_id = ?", q.ToWarehouseID)
	}
	if q.ProductID > 0 {
		query = query.Where("product_id = ?", q.ProductID)
	}
	if q.SkuID > 0 {
		query = query.Where("sku_id = ?", q.SkuID)
	}
	if q.CreatedAtStart != "" {
		query = query.Where("DATE(created_at) >= ?", q.CreatedAtStart)
	}
	if q.CreatedAtEnd != "" {
		query = query.Where("DATE(created_at) <= ?", q.CreatedAtEnd)
	}
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	allowed := map[string]string{"id": "id", "created_at": "created_at"}
	if err := query.Order(q.OrderBy(allowed, "id DESC")).Offset((page - 1) * size).Limit(size).Find(&list).Error; err != nil {
		return nil, 0, err
	}
	return list, total, nil
}
