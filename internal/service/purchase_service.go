package service

import (
	"errors"
	"fmt"
	"math/rand"
	"time"

	"github.com/gin-gonic/gin"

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
	inventoryRepo repository.InventoryRepository
}

func NewPurchaseService(
	purchaseRepo repository.PurchaseRepository,
	supplierRepo repository.SupplierRepository,
	warehouseRepo repository.WarehouseRepository,
	productRepo repository.ProductRepository,
	inventoryRepo repository.InventoryRepository,
) *PurchaseService {
	return &PurchaseService{
		purchaseRepo:  purchaseRepo,
		supplierRepo:  supplierRepo,
		warehouseRepo: warehouseRepo,
		productRepo:   productRepo,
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
		amount := it.UnitPrice * float64(it.Quantity)
		items = append(items, model.PurchaseOrderItem{
			ProductID:   p.ID,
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

// Confirm 确认入库：仅 pending 可入库；逐条增加库存并写 refType=purchase 流水，状态置 completed。
func (s *PurchaseService) Confirm(c *gin.Context, id int64) (*model.PurchaseOrder, error) {
	po, err := s.purchaseRepo.GetByID(c, id)
	if err != nil {
		return nil, err
	}
	if po == nil {
		return nil, errors.New("采购单不存在")
	}
	if po.Status != model.PurchaseStatusPending {
		return nil, errors.New("仅待入库的采购单可以确认入库")
	}
	if len(po.Items) == 0 {
		return nil, errors.New("采购单没有明细，无法入库")
	}

	// 逐条入库（Adjust 自带事务与库存校验，after<0 不会发生在入库场景）
	for _, it := range po.Items {
		if err := s.inventoryRepo.Adjust(
			c, po.WarehouseID, it.ProductID, it.Quantity,
			model.InvChangeIn, model.InvRefPurchase, po.ID, "采购入库",
		); err != nil {
			return nil, fmt.Errorf("入库失败（商品 %d）：%w", it.ProductID, err)
		}
	}

	if err := s.purchaseRepo.UpdateStatus(c, id, model.PurchaseStatusCompleted); err != nil {
		return nil, err
	}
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

func (s *PurchaseService) List(c *gin.Context, query *model.ListQuery) ([]model.PurchaseOrder, int64, error) {
	page, size := query.Paginate()
	return s.purchaseRepo.List(c, page, size)
}

// generatePurchaseNo 生成采购单号：PO + 日期时间 + 随机后缀（租户内基本唯一）
func generatePurchaseNo() string {
	rand.Seed(time.Now().UnixNano())
	return "PO" + time.Now().Format("20060102150405") + fmt.Sprintf("%04d", rand.Intn(10000))
}
