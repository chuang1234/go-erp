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

// PurchaseService 采购业务逻辑（按租户隔离，确认入库时增加库存并写采购流水）
type PurchaseService struct {
	purchaseRepo  repository.PurchaseRepository
	supplierRepo  repository.SupplierRepository
	warehouseRepo repository.WarehouseRepository
	productRepo   repository.ProductRepository
	skuRepo       repository.ProductSkuRepository
	inventoryRepo repository.InventoryRepository
}

func NewPurchaseService(
	purchaseRepo repository.PurchaseRepository,
	supplierRepo repository.SupplierRepository,
	warehouseRepo repository.WarehouseRepository,
	productRepo repository.ProductRepository,
	skuRepo repository.ProductSkuRepository,
	inventoryRepo repository.InventoryRepository,
) *PurchaseService {
	return &PurchaseService{
		purchaseRepo:  purchaseRepo,
		supplierRepo:  supplierRepo,
		warehouseRepo: warehouseRepo,
		productRepo:   productRepo,
		skuRepo:       skuRepo,
		inventoryRepo: inventoryRepo,
	}
}

// Create 创建采购单：校验供应商/仓库/商品 -> 写主表 + 明细（金额计算），不直接动库存。
func (s *PurchaseService) Create(c *gin.Context, req *model.CreatePurchaseOrderRequest) (*model.PurchaseOrder, error) {
	tenantID := context.TenantID(c)
	cur, _ := context.GetCurrentUser(c)

	// 1) 校验供应商存在且启用
	supplier, err := s.supplierRepo.GetByID(c, req.SupplierID)
	if err != nil {
		return nil, err
	}
	if supplier == nil {
		return nil, errors.New("供应商不存在")
	}
	if supplier.Status != 1 {
		return nil, errors.New("供应商已停用")
	}

	// 2) 校验收货仓库存在且启用
	wh, err := s.warehouseRepo.GetByID(c, req.WarehouseID)
	if err != nil {
		return nil, err
	}
	if wh == nil {
		return nil, errors.New("收货仓库不存在")
	}
	if wh.Status != 1 {
		return nil, errors.New("收货仓库已停用")
	}

	now := time.Now()
	po := &model.PurchaseOrder{
		TenantID:    tenantID,
		OrderNo:     generatePurchaseNo(),
		SupplierID:  supplier.ID,
		SupplierName: supplier.Name,
		WarehouseID: wh.ID,
		Status:      model.PurchaseStatusPending,
		Remark:      req.Remark,
		CreatedBy:   cur.UserID,
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	var items []model.PurchaseOrderItem
	var total float64

	for _, it := range req.Items {
		p, err := s.productRepo.GetByID(c, it.ProductID)
		if err != nil {
			return nil, err
		}
		if p == nil {
			return nil, fmt.Errorf("商品不存在: id=%d", it.ProductID)
		}
		sku, err := s.skuRepo.GetByID(c, it.SkuID)
		if err != nil {
			return nil, err
		}
		if sku == nil || sku.ProductID != it.ProductID {
			return nil, fmt.Errorf("SKU 不存在或不属于该商品: product=%d sku=%d", it.ProductID, it.SkuID)
		}
		amount := it.UnitPrice * float64(it.Quantity)
		items = append(items, model.PurchaseOrderItem{
			ProductID:   p.ID,
			SkuID:       sku.ID,
			SkuCode:     sku.SkuCode,
			Specs:       sku.SpecSnapshot,
			ProductName: p.Name,
			Quantity:    it.Quantity,
			UnitPrice:   it.UnitPrice,
			Amount:      amount,
			CreatedAt:   now,
		})
		total += amount
	}
	po.TotalAmount = total

	// 3) 写主表 + 明细（事务）
	if err := s.purchaseRepo.Create(c, po, items); err != nil {
		return nil, err
	}

	return s.purchaseRepo.GetByID(c, po.ID)
}

// Confirm 确认入库：仅 pending 可入库。
// 改造为「单事务 + 行级抢锁」：在库存仓储提供的事务内，先把状态由 pending 原子置为 completed
// （ConfirmTx 返回受影响行数），再逐条把明细入库（AdjustTx，与状态更新在同一事务）：
//   - 受影响行数=1：抢到锁，入库明细；任一明细失败整体回滚，状态也回到 pending，后续重试安全。
//   - 受影响行数=0：状态已不是 pending（并发请求或重复确认）；若当前已是 completed 则幂等返回成功，
//     否则报错。
// 这样保证了原子性（中途失败不残留已提交的部分入库）与并发/重试幂等（库存不会重复加）。
func (s *PurchaseService) Confirm(c *gin.Context, id int64) (*model.PurchaseOrder, error) {
	po, err := s.purchaseRepo.GetByID(c, id)
	if err != nil {
		return nil, err
	}
	if po == nil {
		return nil, errors.New("采购单不存在")
	}
	if len(po.Items) == 0 {
		return nil, errors.New("采购单没有明细，无法入库")
	}

	confirmErr := s.inventoryRepo.Transact(c, func(tx *gorm.DB) error {
		affected, e := s.purchaseRepo.ConfirmTx(tx, c, id)
		if e != nil {
			return e
		}
		if affected == 0 {
			// 状态已不是 pending：可能是并发请求或重复确认。查询当前状态，completed 则幂等成功。
			// 注意：必须用同一事务句柄 tx 读，走 repo 的非事务 db 会另开连接，
			// 既看不到本事务视图，也会在连接受限时死锁。
			cur, e2 := s.purchaseRepo.GetStatusTx(tx, c, id)
			if e2 != nil {
				return e2
			}
			if cur == model.PurchaseStatusCompleted {
				return nil
			}
			return errors.New("采购单状态已变更，无法重复入库")
		}
		// 已抢到锁，逐条入库（与状态更新同一事务；任一失败整体回滚，后续重试安全）
		for _, it := range po.Items {
			if e := s.inventoryRepo.AdjustTx(tx, c, po.WarehouseID, it.SkuID, it.ProductID, it.Quantity,
				model.InvChangeIn, model.InvRefPurchase, po.ID, "采购入库"); e != nil {
				return fmt.Errorf("入库失败（商品 %d SKU %d）：%w", it.ProductID, it.SkuID, e)
			}
		}
		return nil
	})
	if confirmErr != nil {
		return nil, confirmErr
	}
	// 返回最新采购单（含最新状态）
	return s.purchaseRepo.GetByID(c, id)
}

func (s *PurchaseService) GetByID(c *gin.Context, id int64) (*model.PurchaseOrder, error) {
	po, err := s.purchaseRepo.GetByID(c, id)
	if err != nil {
		return nil, err
	}
	if po == nil {
		return nil, errors.New("采购单不存在")
	}
	return po, nil
}

func (s *PurchaseService) UpdateStatus(c *gin.Context, id int64, status string) (*model.PurchaseOrder, error) {
	po, err := s.purchaseRepo.GetByID(c, id)
	if err != nil {
		return nil, err
	}
	if po == nil {
		return nil, errors.New("采购单不存在")
	}
	switch status {
	case model.PurchaseStatusPending, model.PurchaseStatusCompleted, model.PurchaseStatusCancelled:
		// 合法状态
	default:
		return nil, errors.New("无效的采购单状态")
	}
	if err := s.purchaseRepo.UpdateStatus(c, id, status); err != nil {
		return nil, err
	}
	return s.purchaseRepo.GetByID(c, id)
}

func (s *PurchaseService) Delete(c *gin.Context, id int64) error {
	po, err := s.purchaseRepo.GetByID(c, id)
	if err != nil {
		return err
	}
	if po == nil {
		return errors.New("采购单不存在")
	}
	return s.purchaseRepo.Delete(c, id)
}

func (s *PurchaseService) List(c *gin.Context, query *model.PurchaseListQuery) ([]model.PurchaseOrder, int64, error) {
	return s.purchaseRepo.List(c, query)
}

// generatePurchaseNo 生成采购单号：PO + 日期时间 + 随机后缀（租户内基本唯一）
func generatePurchaseNo() string {
	rand.Seed(time.Now().UnixNano())
	return "PO" + time.Now().Format("20060102150405") + fmt.Sprintf("%04d", rand.Intn(10000))
}
