package repository

import (
	"errors"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"whalecloud/go-webapp/internal/context"
	"whalecloud/go-webapp/internal/model"
)

// ---------- 盘点单（表头） ----------

// StocktakeRepository 盘点单仓储（按租户隔离）。
// 带 Tx 后缀的方法复用调用方事务，不自开事务，用于「建单 + 生成明细」「完成盘点 + 调库存」等原子场景。
type StocktakeRepository interface {
	Create(c *gin.Context, st *model.Stocktake) error
	CreateTx(tx *gorm.DB, c *gin.Context, st *model.Stocktake) error
	// GetByID 未命中返回 nil, nil
	GetByID(c *gin.Context, id int64) (*model.Stocktake, error)
	GetByIDTx(tx *gorm.DB, c *gin.Context, id int64) (*model.Stocktake, error)
	List(c *gin.Context, q *model.StocktakeListQuery) ([]model.Stocktake, int64, error)
	// Update 用 map 更新，避免 GORM 结构体更新跳过零值（如 counted_items=0）
	Update(c *gin.Context, id int64, fields map[string]any) error
	UpdateTx(tx *gorm.DB, c *gin.Context, id int64, fields map[string]any) error
	// UpdateStatusTx 条件更新状态：仅当当前状态在 from 集合内才更新，返回受影响行数（并发幂等用）
	UpdateStatusTx(tx *gorm.DB, c *gin.Context, id int64, from []string, fields map[string]any) (int64, error)
	Delete(c *gin.Context, id int64) error
	Summary(c *gin.Context) (*model.StocktakeSummary, error)
}

type stocktakeRepo struct{ db *gorm.DB }

// NewStocktakeRepositoryDB 构造盘点单仓储。
func NewStocktakeRepositoryDB(db *gorm.DB) StocktakeRepository { return &stocktakeRepo{db: db} }

func (r *stocktakeRepo) Create(c *gin.Context, st *model.Stocktake) error {
	return r.CreateTx(r.db, c, st)
}

func (r *stocktakeRepo) CreateTx(tx *gorm.DB, c *gin.Context, st *model.Stocktake) error {
	if st.TenantID == 0 {
		st.TenantID = context.TenantID(c)
	}
	return tx.WithContext(c).Create(st).Error
}

func (r *stocktakeRepo) GetByID(c *gin.Context, id int64) (*model.Stocktake, error) {
	return r.GetByIDTx(r.db, c, id)
}

func (r *stocktakeRepo) GetByIDTx(tx *gorm.DB, c *gin.Context, id int64) (*model.Stocktake, error) {
	var st model.Stocktake
	err := tx.WithContext(c).Where("tenant_id = ?", context.TenantID(c)).First(&st, id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &st, nil
}

func (r *stocktakeRepo) List(c *gin.Context, q *model.StocktakeListQuery) ([]model.Stocktake, int64, error) {
	page, size := q.Paginate()
	var list []model.Stocktake
	var total int64
	db := r.db.WithContext(c).Model(&model.Stocktake{}).Where("tenant_id = ?", context.TenantID(c))
	if q.Code != "" {
		db = db.Where("code LIKE ?", "%"+q.Code+"%")
	}
	if q.WarehouseID > 0 {
		db = db.Where("warehouse_id = ?", q.WarehouseID)
	}
	if q.Status != "" {
		db = db.Where("status = ?", q.Status)
	}
	if q.CreatedAtStart != "" {
		db = db.Where("DATE(created_at) >= ?", q.CreatedAtStart)
	}
	if q.CreatedAtEnd != "" {
		db = db.Where("DATE(created_at) <= ?", q.CreatedAtEnd)
	}
	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	allowed := map[string]string{
		"id":         "id",
		"code":       "code",
		"status":     "status",
		"created_at": "created_at",
		"updated_at": "updated_at",
	}
	if err := db.Order(q.OrderBy(allowed, "id DESC")).Offset((page - 1) * size).Limit(size).Find(&list).Error; err != nil {
		return nil, 0, err
	}
	return list, total, nil
}

func (r *stocktakeRepo) Update(c *gin.Context, id int64, fields map[string]any) error {
	return r.UpdateTx(r.db, c, id, fields)
}

func (r *stocktakeRepo) UpdateTx(tx *gorm.DB, c *gin.Context, id int64, fields map[string]any) error {
	if len(fields) == 0 {
		return nil
	}
	return tx.WithContext(c).Model(&model.Stocktake{}).
		Where("tenant_id = ? AND id = ?", context.TenantID(c), id).
		Updates(fields).Error
}

func (r *stocktakeRepo) UpdateStatusTx(tx *gorm.DB, c *gin.Context, id int64, from []string, fields map[string]any) (int64, error) {
	db := tx.WithContext(c).Model(&model.Stocktake{}).
		Where("tenant_id = ? AND id = ?", context.TenantID(c), id)
	if len(from) > 0 {
		db = db.Where("status IN ?", from)
	}
	res := db.Updates(fields)
	return res.RowsAffected, res.Error
}

func (r *stocktakeRepo) Delete(c *gin.Context, id int64) error {
	return r.db.WithContext(c).Where("tenant_id = ?", context.TenantID(c)).Delete(&model.Stocktake{}, id).Error
}

func (r *stocktakeRepo) Summary(c *gin.Context) (*model.StocktakeSummary, error) {
	tid := context.TenantID(c)
	s := &model.StocktakeSummary{}

	type statusRow struct {
		Status string
		Cnt    int64
	}
	var rows []statusRow
	if err := r.db.WithContext(c).Model(&model.Stocktake{}).
		Select("status, COUNT(*) AS cnt").
		Where("tenant_id = ?", tid).
		Group("status").Scan(&rows).Error; err != nil {
		return nil, err
	}
	for _, row := range rows {
		switch row.Status {
		case model.StocktakeStatusDraft:
			s.DraftCount = row.Cnt
		case model.StocktakeStatusCounting:
			s.CountingCount = row.Cnt
		case model.StocktakeStatusCompleted:
			s.CompletedCount = row.Cnt
		case model.StocktakeStatusCancelled:
			s.CancelledCount = row.Cnt
		}
	}

	type diffRow struct {
		Profit int64
		Loss   int64
	}
	var d diffRow
	if err := r.db.WithContext(c).Model(&model.Stocktake{}).
		Select("COALESCE(SUM(profit_qty),0) AS profit, COALESCE(SUM(loss_qty),0) AS loss").
		Where("tenant_id = ? AND status = ?", tid, model.StocktakeStatusCompleted).
		Scan(&d).Error; err != nil {
		return nil, err
	}
	s.TotalProfitQty = d.Profit
	s.TotalLossQty = d.Loss
	return s, nil
}

// ---------- 盘点明细 ----------

// StocktakeItemRepository 盘点明细仓储（按租户隔离）
type StocktakeItemRepository interface {
	Create(c *gin.Context, item *model.StocktakeItem) error
	BulkCreateTx(tx *gorm.DB, c *gin.Context, items []model.StocktakeItem) error
	// GetItemByID 未命中返回 nil, nil
	GetItemByID(c *gin.Context, id int64) (*model.StocktakeItem, error)
	GetItemByIDTx(tx *gorm.DB, c *gin.Context, id int64) (*model.StocktakeItem, error)
	ListByStocktake(c *gin.Context, stocktakeID int64) ([]model.StocktakeItem, error)
	ListByStocktakeTx(tx *gorm.DB, c *gin.Context, stocktakeID int64) ([]model.StocktakeItem, error)
	ListItems(c *gin.Context, q *model.StocktakeItemListQuery) ([]model.StocktakeItem, int64, error)
	UpdateTx(tx *gorm.DB, c *gin.Context, id int64, fields map[string]any) error
	// ExistsProduct 判断某盘点单下该商品是否已有明细（避免重复加行）
	ExistsProduct(c *gin.Context, stocktakeID, productID int64) (bool, error)
	// ExistsSku 判断某盘点单下该 SKU 是否已有明细（避免重复加行）
	ExistsSku(c *gin.Context, stocktakeID, skuID int64) (bool, error)
	// Stats 返回某盘点单的明细总数 / 已盘数 / 盘盈量 / 盘亏量（正数）
	Stats(tx *gorm.DB, c *gin.Context, stocktakeID int64) (total, counted, profit, loss int64, err error)
	DeleteByStocktakeTx(tx *gorm.DB, c *gin.Context, stocktakeID int64) error
}

type stocktakeItemRepo struct{ db *gorm.DB }

// NewStocktakeItemRepositoryDB 构造盘点明细仓储。
func NewStocktakeItemRepositoryDB(db *gorm.DB) StocktakeItemRepository {
	return &stocktakeItemRepo{db: db}
}

func (r *stocktakeItemRepo) Create(c *gin.Context, item *model.StocktakeItem) error {
	if item.TenantID == 0 {
		item.TenantID = context.TenantID(c)
	}
	return r.db.WithContext(c).Create(item).Error
}

func (r *stocktakeItemRepo) BulkCreateTx(tx *gorm.DB, c *gin.Context, items []model.StocktakeItem) error {
	if len(items) == 0 {
		return nil
	}
	tid := context.TenantID(c)
	for i := range items {
		if items[i].TenantID == 0 {
			items[i].TenantID = tid
		}
	}
	return tx.WithContext(c).CreateInBatches(items, 200).Error
}

func (r *stocktakeItemRepo) GetItemByID(c *gin.Context, id int64) (*model.StocktakeItem, error) {
	return r.GetItemByIDTx(r.db, c, id)
}

func (r *stocktakeItemRepo) GetItemByIDTx(tx *gorm.DB, c *gin.Context, id int64) (*model.StocktakeItem, error) {
	var item model.StocktakeItem
	err := tx.WithContext(c).Where("tenant_id = ?", context.TenantID(c)).First(&item, id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &item, nil
}

func (r *stocktakeItemRepo) ListByStocktake(c *gin.Context, stocktakeID int64) ([]model.StocktakeItem, error) {
	return r.ListByStocktakeTx(r.db, c, stocktakeID)
}

func (r *stocktakeItemRepo) ListByStocktakeTx(tx *gorm.DB, c *gin.Context, stocktakeID int64) ([]model.StocktakeItem, error) {
	var list []model.StocktakeItem
	err := tx.WithContext(c).
		Where("tenant_id = ? AND stocktake_id = ?", context.TenantID(c), stocktakeID).
		Order("id ASC").Find(&list).Error
	return list, err
}

func (r *stocktakeItemRepo) ListItems(c *gin.Context, q *model.StocktakeItemListQuery) ([]model.StocktakeItem, int64, error) {
	page, size := q.Paginate()
	var list []model.StocktakeItem
	var total int64
	db := r.db.WithContext(c).Model(&model.StocktakeItem{}).Where("tenant_id = ?", context.TenantID(c))
	if q.StocktakeID > 0 {
		db = db.Where("stocktake_id = ?", q.StocktakeID)
	}
	if q.ProductName != "" {
		db = db.Where("product_name LIKE ?", "%"+q.ProductName+"%")
	}
	if q.Counted != nil {
		db = db.Where("counted = ?", *q.Counted)
	}
	if q.OnlyDiff {
		db = db.Where("diff_qty <> 0")
	}
	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	allowed := map[string]string{
		"id":           "id",
		"product_name": "product_name",
		"book_qty":     "book_qty",
		"physical_qty": "physical_qty",
		"diff_qty":     "diff_qty",
		"created_at":   "created_at",
	}
	if err := db.Order(q.OrderBy(allowed, "id ASC")).Offset((page - 1) * size).Limit(size).Find(&list).Error; err != nil {
		return nil, 0, err
	}
	return list, total, nil
}

func (r *stocktakeItemRepo) UpdateTx(tx *gorm.DB, c *gin.Context, id int64, fields map[string]any) error {
	if len(fields) == 0 {
		return nil
	}
	return tx.WithContext(c).Model(&model.StocktakeItem{}).
		Where("tenant_id = ? AND id = ?", context.TenantID(c), id).
		Updates(fields).Error
}

func (r *stocktakeItemRepo) ExistsProduct(c *gin.Context, stocktakeID, productID int64) (bool, error) {
	var cnt int64
	err := r.db.WithContext(c).Model(&model.StocktakeItem{}).
		Where("tenant_id = ? AND stocktake_id = ? AND product_id = ?", context.TenantID(c), stocktakeID, productID).
		Count(&cnt).Error
	return cnt > 0, err
}

func (r *stocktakeItemRepo) ExistsSku(c *gin.Context, stocktakeID, skuID int64) (bool, error) {
	var cnt int64
	err := r.db.WithContext(c).Model(&model.StocktakeItem{}).
		Where("tenant_id = ? AND stocktake_id = ? AND sku_id = ?", context.TenantID(c), stocktakeID, skuID).
		Count(&cnt).Error
	return cnt > 0, err
}

func (r *stocktakeItemRepo) Stats(tx *gorm.DB, c *gin.Context, stocktakeID int64) (total, counted, profit, loss int64, err error) {
	if tx == nil {
		tx = r.db
	}
	type statRow struct {
		Total   int64
		Counted int64
		Profit  int64
		Loss    int64
	}
	var row statRow
	err = tx.WithContext(c).Model(&model.StocktakeItem{}).
		Select("COUNT(*) AS total, "+
			"COALESCE(SUM(CASE WHEN counted = 1 THEN 1 ELSE 0 END),0) AS counted, "+
			"COALESCE(SUM(CASE WHEN diff_qty > 0 THEN diff_qty ELSE 0 END),0) AS profit, "+
			"COALESCE(SUM(CASE WHEN diff_qty < 0 THEN -diff_qty ELSE 0 END),0) AS loss").
		Where("tenant_id = ? AND stocktake_id = ?", context.TenantID(c), stocktakeID).
		Scan(&row).Error
	return row.Total, row.Counted, row.Profit, row.Loss, err
}

func (r *stocktakeItemRepo) DeleteByStocktakeTx(tx *gorm.DB, c *gin.Context, stocktakeID int64) error {
	return tx.WithContext(c).
		Where("tenant_id = ? AND stocktake_id = ?", context.TenantID(c), stocktakeID).
		Delete(&model.StocktakeItem{}).Error
}

// ---------- 聚合 ----------

// StocktakeRepos 盘点仓储聚合（表头 + 明细），集中注入 *gorm.DB。
type StocktakeRepos struct {
	Stocktake StocktakeRepository
	Item      StocktakeItemRepository
}

// NewStocktakeRepos 构造盘点仓储聚合。
func NewStocktakeRepos(db *gorm.DB) *StocktakeRepos {
	return &StocktakeRepos{
		Stocktake: NewStocktakeRepositoryDB(db),
		Item:      NewStocktakeItemRepositoryDB(db),
	}
}
