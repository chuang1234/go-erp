package service

import (
	"errors"
	"fmt"
	"math/rand"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"whalecloud/go-webapp/internal/context"
	"whalecloud/go-webapp/internal/model"
	"whalecloud/go-webapp/internal/repository"
)

// StocktakeService 库存盘点业务逻辑（按租户隔离）。
//
// 生命周期：
//  1. Create   建单：按仓库当前库存生成「账面快照」明细（book = 可用 + 锁定）
//  2. RecordItem/BatchRecord 录入实盘数：diff = 实盘 - 账面，单据转 counting
//  3. Complete 完成：在同一事务内，对每条已盘明细按「实盘 - 当前在库」校正可用库存并写流水
//  4. Cancel   取消：不产生任何库存变动
type StocktakeService struct {
	repo          *repository.StocktakeRepos
	inventoryRepo repository.InventoryRepository
	productRepo   repository.ProductRepository
	skuRepo       repository.ProductSkuRepository
	warehouseRepo repository.WarehouseRepository
	db            *gorm.DB
}

// NewStocktakeService 构造盘点服务。
func NewStocktakeService(
	repo *repository.StocktakeRepos,
	inventoryRepo repository.InventoryRepository,
	productRepo repository.ProductRepository,
	skuRepo repository.ProductSkuRepository,
	warehouseRepo repository.WarehouseRepository,
	db *gorm.DB,
) *StocktakeService {
	return &StocktakeService{
		repo:          repo,
		inventoryRepo: inventoryRepo,
		productRepo:   productRepo,
		skuRepo:       skuRepo,
		warehouseRepo: warehouseRepo,
		db:            db,
	}
}

// generateStocktakeNo 生成盘点单号：ST + 日期时间 + 随机后缀（租户内基本唯一）
func generateStocktakeNo() string {
	rand.Seed(time.Now().UnixNano())
	return "ST" + time.Now().Format("20060102150405") + fmt.Sprintf("%04d", rand.Intn(10000))
}

// Create 创建盘点单，并按仓库 SKU 库存生成账面快照明细。
// req.SkuIDs 为空 = 全仓盘点；非空 = 抽盘（指定 SKU，未建库存的按账面 0 处理）。
func (s *StocktakeService) Create(c *gin.Context, req *model.CreateStocktakeRequest) (*model.StocktakeDetail, error) {
	wh, err := s.warehouseRepo.GetByID(c, req.WarehouseID)
	if err != nil {
		return nil, err
	}
	if wh == nil {
		return nil, errors.New("仓库不存在")
	}

	tenantID := context.TenantID(c)
	operatorID, operatorName := currentOperator(c)
	st := &model.Stocktake{
		TenantID:      tenantID,
		Code:          generateStocktakeNo(),
		WarehouseID:   req.WarehouseID,
		WarehouseName: wh.Name,
		Status:        model.StocktakeStatusDraft,
		Remark:        req.Remark,
		OperatorID:    operatorID,
		OperatorName:  operatorName,
	}

	var items []model.StocktakeItem
	// 事务外读取：解析 SKU 列表与每条的快照/账面数。
	// 严禁在事务内调用非事务的 repo 方法（会另开连接，单连接下直接死锁），
	// 与库存 Transfer「事务外预取」范式一致。
	skuIDs := req.SkuIDs
	if len(skuIDs) == 0 {
		invs, e := s.inventoryRepo.ListByWarehouse(c, req.WarehouseID)
		if e != nil {
			return nil, e
		}
		skuIDs = make([]int64, 0, len(invs))
		for _, inv := range invs {
			skuIDs = append(skuIDs, inv.SkuID)
		}
	}
	skuIDs = dedupInt64(skuIDs)
	items = make([]model.StocktakeItem, 0, len(skuIDs))
	for _, skuID := range skuIDs {
		sku, e := s.skuRepo.GetByID(c, skuID)
		if e != nil {
			return nil, e
		}
		if sku == nil {
			continue
		}
		p, e := s.productRepo.GetByID(c, sku.ProductID)
		if e != nil {
			return nil, e
		}
		if p == nil {
			continue
		}
		inv, e := s.inventoryRepo.Get(c, req.WarehouseID, skuID, sku.ProductID)
		if e != nil {
			return nil, e
		}
		bookQty := int64(0)
		if inv != nil {
			bookQty = inv.Quantity + inv.LockedQuantity
		}
		items = append(items, model.StocktakeItem{
			TenantID:    tenantID,
			StocktakeID: st.ID,
			ProductID:   sku.ProductID,
			SkuID:       sku.ID,
			ProductName: p.Name,
			SkuCode:     sku.SkuCode,
			Specs:       sku.SpecSnapshot,
			Unit:        p.Unit,
			BookQty:     bookQty,
		})
	}
	if len(items) == 0 {
		return nil, errors.New("没有可盘点的 SKU（指定 SKU 不存在或不属于当前租户）")
	}

	// 事务内只做写入（建单 + 批量建明细 + 更新明细数）
	err = s.db.WithContext(c).Transaction(func(tx *gorm.DB) error {
		if e := s.repo.Stocktake.CreateTx(tx, c, st); e != nil {
			return e
		}
		// st.ID 由 CreateTx 生成，回填到明细的 StocktakeID 后再批量插入
		for i := range items {
			items[i].StocktakeID = st.ID
		}
		if e := s.repo.Item.BulkCreateTx(tx, c, items); e != nil {
			return e
		}
		st.TotalItems = int64(len(items))
		return s.repo.Stocktake.UpdateTx(tx, c, st.ID, map[string]any{"total_items": st.TotalItems})
	})
	if err != nil {
		return nil, err
	}

	return &model.StocktakeDetail{Stocktake: *st, Items: items}, nil
}

// Get 盘点单详情（表头 + 全部明细）
func (s *StocktakeService) Get(c *gin.Context, id int64) (*model.StocktakeDetail, error) {
	st, err := s.repo.Stocktake.GetByID(c, id)
	if err != nil {
		return nil, err
	}
	if st == nil {
		return nil, nil
	}
	items, err := s.repo.Item.ListByStocktake(c, id)
	if err != nil {
		return nil, err
	}
	return &model.StocktakeDetail{Stocktake: *st, Items: items}, nil
}

// List 盘点单列表
func (s *StocktakeService) List(c *gin.Context, q *model.StocktakeListQuery) ([]model.Stocktake, int64, error) {
	return s.repo.Stocktake.List(c, q)
}

// ListItems 盘点明细列表（分页/过滤）
func (s *StocktakeService) ListItems(c *gin.Context, q *model.StocktakeItemListQuery) ([]model.StocktakeItem, int64, error) {
	return s.repo.Item.ListItems(c, q)
}

// Summary 盘点概览
func (s *StocktakeService) Summary(c *gin.Context) (*model.StocktakeSummary, error) {
	return s.repo.Stocktake.Summary(c)
}

// AddItem 手动补一条盘点明细（建单后发现漏盘的商品）
func (s *StocktakeService) AddItem(c *gin.Context, stocktakeID int64, req *model.AddStocktakeItemRequest) (*model.StocktakeItem, error) {
	st, err := s.repo.Stocktake.GetByID(c, stocktakeID)
	if err != nil {
		return nil, err
	}
	if st == nil {
		return nil, errors.New("盘点单不存在")
	}
	if !model.StocktakeEditable(st.Status) {
		return nil, errors.New("盘点单已完成或已取消，无法修改明细")
	}
	exists, err := s.repo.Item.ExistsSku(c, stocktakeID, req.SkuID)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, errors.New("该 SKU 已在盘点明细中")
	}
	sku, err := s.skuRepo.GetByID(c, req.SkuID)
	if err != nil {
		return nil, err
	}
	if sku == nil {
		return nil, errors.New("SKU 不存在")
	}
	p, err := s.productRepo.GetByID(c, sku.ProductID)
	if err != nil {
		return nil, err
	}
	if p == nil {
		return nil, errors.New("商品不存在")
	}
	inv, err := s.inventoryRepo.Get(c, st.WarehouseID, req.SkuID, sku.ProductID)
	if err != nil {
		return nil, err
	}
	var bookQty int64
	if inv != nil {
		bookQty = inv.Quantity + inv.LockedQuantity
	}
	item := &model.StocktakeItem{
		TenantID:    context.TenantID(c),
		StocktakeID: stocktakeID,
		ProductID:   sku.ProductID,
		SkuID:       sku.ID,
		ProductName: p.Name,
		SkuCode:     sku.SkuCode,
		Specs:       sku.SpecSnapshot,
		Unit:        p.Unit,
		BookQty:     bookQty,
		Remark:      req.Remark,
	}
	if err := s.repo.Item.Create(c, item); err != nil {
		return nil, err
	}
	if err := s.refreshStats(c, nil, stocktakeID); err != nil {
		return nil, err
	}
	return item, nil
}

// RecordItem 录入某条明细的实盘数量，并推进单据到 counting。
func (s *StocktakeService) RecordItem(c *gin.Context, stocktakeID, itemID int64, req *model.RecordStocktakeItemRequest) (*model.StocktakeItem, error) {
	st, err := s.repo.Stocktake.GetByID(c, stocktakeID)
	if err != nil {
		return nil, err
	}
	if st == nil {
		return nil, errors.New("盘点单不存在")
	}
	if !model.StocktakeEditable(st.Status) {
		return nil, errors.New("盘点单已完成或已取消，无法录入实盘数")
	}
	item, err := s.repo.Item.GetItemByID(c, itemID)
	if err != nil {
		return nil, err
	}
	if item == nil || item.StocktakeID != stocktakeID {
		return nil, errors.New("盘点明细不存在")
	}
	if req.PhysicalQty < 0 {
		return nil, errors.New("实盘数量不能为负")
	}

	diff := req.PhysicalQty - item.BookQty
	err = s.db.WithContext(c).Transaction(func(tx *gorm.DB) error {
		fields := map[string]any{
			"physical_qty": req.PhysicalQty,
			"diff_qty":     diff,
			"counted":      true,
		}
		if req.Remark != "" {
			fields["remark"] = req.Remark
		}
		if e := s.repo.Item.UpdateTx(tx, c, itemID, fields); e != nil {
			return e
		}
		return s.refreshStats(c, tx, stocktakeID)
	})
	if err != nil {
		return nil, err
	}
	item.PhysicalQty = req.PhysicalQty
	item.DiffQty = diff
	item.Counted = true
	if req.Remark != "" {
		item.Remark = req.Remark
	}
	return item, nil
}

// BatchRecord 批量录入实盘数量（同一事务，全成功或全回滚）。
func (s *StocktakeService) BatchRecord(c *gin.Context, stocktakeID int64, req *model.BatchRecordStocktakeRequest) error {
	st, err := s.repo.Stocktake.GetByID(c, stocktakeID)
	if err != nil {
		return err
	}
	if st == nil {
		return errors.New("盘点单不存在")
	}
	if !model.StocktakeEditable(st.Status) {
		return errors.New("盘点单已完成或已取消，无法录入实盘数")
	}
	return s.db.WithContext(c).Transaction(func(tx *gorm.DB) error {
		for _, in := range req.Items {
			if in.PhysicalQty < 0 {
				return errors.New("实盘数量不能为负")
			}
			item, e := s.repo.Item.GetItemByIDTx(tx, c, in.ItemID)
			if e != nil {
				return e
			}
			if item == nil || item.StocktakeID != stocktakeID {
				return fmt.Errorf("盘点明细 %d 不存在", in.ItemID)
			}
			fields := map[string]any{
				"physical_qty": in.PhysicalQty,
				"diff_qty":     in.PhysicalQty - item.BookQty,
				"counted":      true,
			}
			if in.Remark != "" {
				fields["remark"] = in.Remark
			}
			if e := s.repo.Item.UpdateTx(tx, c, in.ItemID, fields); e != nil {
				return e
			}
		}
		return s.refreshStats(c, tx, stocktakeID)
	})
}

// Complete 完成盘点：在同一事务内按差异校正库存并写流水。
//
// 关键点：
//   - 差异按「实盘 - 当前在库(可用+锁定)」实时重算，而不是建单时的账面快照，
//     避免建单后到完成前库存发生变动导致校正结果错误；
//   - 只调整可用库存（不动锁定），若实盘数少于已锁定量会被库存内核拒绝；
//   - 用条件更新抢状态锁（draft/counting -> completed），并发下只有一方能完成。
func (s *StocktakeService) Complete(c *gin.Context, id int64) (*model.StocktakeDetail, error) {
	st, err := s.repo.Stocktake.GetByID(c, id)
	if err != nil {
		return nil, err
	}
	if st == nil {
		return nil, errors.New("盘点单不存在")
	}
	switch st.Status {
	case model.StocktakeStatusCompleted:
		return nil, errors.New("盘点单已完成，请勿重复提交")
	case model.StocktakeStatusCancelled:
		return nil, errors.New("盘点单已取消，无法完成")
	}

	err = s.inventoryRepo.Transact(c, func(tx *gorm.DB) error {
		items, e := s.repo.Item.ListByStocktakeTx(tx, c, id)
		if e != nil {
			return e
		}
		if len(items) == 0 {
			return errors.New("盘点单没有明细，无法完成")
		}
		var uncounted int
		for _, it := range items {
			if !it.Counted {
				uncounted++
			}
		}
		if uncounted > 0 {
			return fmt.Errorf("还有 %d 条明细未录入实盘数，无法完成盘点", uncounted)
		}

		var profit, loss int64
		for _, it := range items {
			// 事务内读当前库存（禁止调用非事务的 Get，会脱离事务视图）
			inv, e := s.inventoryRepo.GetTx(tx, c, st.WarehouseID, it.SkuID, it.ProductID)
			if e != nil {
				return e
			}
			var curTotal, curLocked int64
			if inv != nil {
				curTotal = inv.Quantity + inv.LockedQuantity
				curLocked = inv.LockedQuantity
			}
			delta := it.PhysicalQty - curTotal
			// 记录到明细上的差异按最终实际校正量回写，保证单据与流水一致
			if delta != it.DiffQty {
				if e := s.repo.Item.UpdateTx(tx, c, it.ID, map[string]any{"diff_qty": delta}); e != nil {
					return e
				}
			}
			switch {
			case delta > 0:
				profit += delta
			case delta < 0:
				loss += -delta
			default:
				continue // 无差异，不写流水
			}
			if it.PhysicalQty < curLocked {
				return fmt.Errorf("商品[%s]实盘数 %d 小于已锁定(在途)库存 %d，请先处理相关订单",
					it.ProductName, it.PhysicalQty, curLocked)
			}
			remark := fmt.Sprintf("盘点校正 %s（账面%d→实盘%d）", st.Code, curTotal, it.PhysicalQty)
			if e := s.inventoryRepo.AdjustTx(tx, c, st.WarehouseID, it.SkuID, it.ProductID, delta,
				model.InvChangeAdjust, model.InvRefAdjust, st.ID, remark); e != nil {
				return e
			}
		}

		now := time.Now()
		affected, e := s.repo.Stocktake.UpdateStatusTx(tx, c, id,
			[]string{model.StocktakeStatusDraft, model.StocktakeStatusCounting},
			map[string]any{
				"status":        model.StocktakeStatusCompleted,
				"profit_qty":    profit,
				"loss_qty":      loss,
				"counted_items": int64(len(items)),
				"total_items":   int64(len(items)),
				"completed_at":  &now,
			})
		if e != nil {
			return e
		}
		if affected == 0 {
			// 并发下已被其他请求完成/取消
			return errors.New("盘点单状态已变更，请刷新后重试")
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return s.Get(c, id)
}

// Cancel 取消盘点单（不产生任何库存变动）
func (s *StocktakeService) Cancel(c *gin.Context, id int64) (*model.Stocktake, error) {
	st, err := s.repo.Stocktake.GetByID(c, id)
	if err != nil {
		return nil, err
	}
	if st == nil {
		return nil, errors.New("盘点单不存在")
	}
	if st.Status == model.StocktakeStatusCompleted {
		return nil, errors.New("盘点单已完成，无法取消")
	}
	if st.Status == model.StocktakeStatusCancelled {
		return st, nil // 幂等
	}
	affected, err := s.repo.Stocktake.UpdateStatusTx(s.db, c, id,
		[]string{model.StocktakeStatusDraft, model.StocktakeStatusCounting},
		map[string]any{"status": model.StocktakeStatusCancelled})
	if err != nil {
		return nil, err
	}
	if affected == 0 {
		return nil, errors.New("盘点单状态已变更，请刷新后重试")
	}
	st.Status = model.StocktakeStatusCancelled
	return st, nil
}

// Delete 删除盘点单（连同明细）。已完成的单据不允许删除，保留审计痕迹。
func (s *StocktakeService) Delete(c *gin.Context, id int64) error {
	st, err := s.repo.Stocktake.GetByID(c, id)
	if err != nil {
		return err
	}
	if st == nil {
		return errors.New("盘点单不存在")
	}
	if st.Status == model.StocktakeStatusCompleted {
		return errors.New("已完成的盘点单不可删除")
	}
	return s.db.WithContext(c).Transaction(func(tx *gorm.DB) error {
		if e := s.repo.Item.DeleteByStocktakeTx(tx, c, id); e != nil {
			return e
		}
		return s.repo.Stocktake.UpdateTx(tx, c, id, map[string]any{"deleted_at": time.Now()})
	})
}

// refreshStats 重算表头统计（明细数/已盘数/盘盈盘亏），并在已录入实盘时把 draft 推进到 counting。
// tx 为 nil 时使用主库句柄（非事务场景）。
func (s *StocktakeService) refreshStats(c *gin.Context, tx *gorm.DB, stocktakeID int64) error {
	handle := tx
	if handle == nil {
		handle = s.db
	}
	total, counted, profit, loss, err := s.repo.Item.Stats(handle, c, stocktakeID)
	if err != nil {
		return err
	}
	fields := map[string]any{
		"total_items":   total,
		"counted_items": counted,
		"profit_qty":    profit,
		"loss_qty":      loss,
	}
	if counted > 0 {
		// 只把 draft 推到 counting，不覆盖 completed/cancelled
		if _, err := s.repo.Stocktake.UpdateStatusTx(handle, c, stocktakeID,
			[]string{model.StocktakeStatusDraft},
			map[string]any{"status": model.StocktakeStatusCounting}); err != nil {
			return err
		}
	}
	return s.repo.Stocktake.UpdateTx(handle, c, stocktakeID, fields)
}

// currentOperator 取当前登录用户 ID 与用户名（未登录返回 0/""）
func currentOperator(c *gin.Context) (int64, string) {
	if cur, ok := context.GetCurrentUser(c); ok {
		return cur.UserID, cur.Username
	}
	return 0, ""
}
