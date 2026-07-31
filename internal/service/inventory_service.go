package service

import (
	"errors"

	"github.com/gin-gonic/gin"

	"whalecloud/go-webapp/internal/model"
	"whalecloud/go-webapp/internal/repository"
)

var errInvalidQty = errors.New("变动数量无效")

// InventoryView 库存展示（附带仓库名/商品名，方便前端表格直接渲染）
type InventoryView struct {
	WarehouseID     int64  `json:"warehouseId"`
	WarehouseName   string `json:"warehouseName"`
	ProductID       int64  `json:"productId"`
	ProductName     string `json:"productName"`
	SKU             string `json:"sku"`
	Quantity        int64  `json:"quantity"`        // 可用库存
	LockedQuantity  int64  `json:"lockedQuantity"`  // 锁定（预留）库存
	UpdatedAt       string `json:"updatedAt"`
}

// InventoryHistoryView 库存流水展示（附带仓库名/商品名）
type InventoryHistoryView struct {
	ID            int64  `json:"id"`
	WarehouseID   int64  `json:"warehouseId"`
	WarehouseName string `json:"warehouseName"`
	ProductID     int64  `json:"productId"`
	ProductName   string `json:"productName"`
	ChangeType    string `json:"changeType"`
	ChangeQty     int64  `json:"changeQty"`
	BeforeQty     int64  `json:"beforeQty"`
	AfterQty      int64  `json:"afterQty"`
	BeforeLocked  int64  `json:"beforeLocked"`
	AfterLocked   int64  `json:"afterLocked"`
	RefType       string `json:"refType"`
	RefID         int64  `json:"refId"`
	Remark        string `json:"remark"`
	OperatorID    int64  `json:"operatorId"`
	CreatedAt     string `json:"createdAt"`
}

// InventoryService 库存业务逻辑（按租户隔离，变动统一走仓储的事务）
type InventoryService struct {
	repo         repository.InventoryRepository
	warehouseRepo repository.WarehouseRepository
	productRepo   repository.ProductRepository
}

func NewInventoryService(
	repo repository.InventoryRepository,
	warehouseRepo repository.WarehouseRepository,
	productRepo repository.ProductRepository,
) *InventoryService {
	return &InventoryService{repo: repo, warehouseRepo: warehouseRepo, productRepo: productRepo}
}

// StockIn 入库（手动增加库存）
func (s *InventoryService) StockIn(c *gin.Context, warehouseID, productID, qty int64, remark string) error {
	if qty <= 0 {
		return errInvalidQty
	}
	return s.repo.Adjust(c, warehouseID, productID, qty, model.InvChangeIn, model.InvRefManual, 0, remark)
}

// Adjust 调整（盘盈/盘亏，可正可负）
func (s *InventoryService) Adjust(c *gin.Context, warehouseID, productID, delta int64, remark string) error {
	if delta == 0 {
		return errInvalidQty
	}
	return s.repo.Adjust(c, warehouseID, productID, delta, model.InvChangeAdjust, model.InvRefAdjust, 0, remark)
}

// List 库存列表（附带名称）
func (s *InventoryService) List(c *gin.Context, q *model.ListInventoryQuery) ([]InventoryView, int64, error) {
	page, size := q.Paginate()
	list, total, err := s.repo.List(c, page, size, q.WarehouseID, q.ProductID)
	if err != nil {
		return nil, 0, err
	}
	views := make([]InventoryView, 0, len(list))
	for _, inv := range list {
		v := InventoryView{
			WarehouseID:   inv.WarehouseID,
			ProductID:     inv.ProductID,
			Quantity:      inv.Quantity,
			LockedQuantity: inv.LockedQuantity,
			UpdatedAt:     inv.UpdatedAt.Format("2006-01-02 15:04:05"),
		}
		if w, _ := s.warehouseRepo.GetByID(c, inv.WarehouseID); w != nil {
			v.WarehouseName = w.Name
		}
		if p, _ := s.productRepo.GetByID(c, inv.ProductID); p != nil {
			v.ProductName = p.Name
			v.SKU = p.SKU
		}
		views = append(views, v)
	}
	return views, total, nil
}

// ListHistory 库存流水列表（附带名称）
func (s *InventoryService) ListHistory(c *gin.Context, q *model.ListHistoryQuery) ([]InventoryHistoryView, int64, error) {
	page, size := q.Paginate()
	list, total, err := s.repo.ListHistory(c, page, size, q.WarehouseID, q.ProductID)
	if err != nil {
		return nil, 0, err
	}
	views := make([]InventoryHistoryView, 0, len(list))
	for _, h := range list {
		v := InventoryHistoryView{
			ID:           h.ID,
			WarehouseID:  h.WarehouseID,
			ProductID:    h.ProductID,
			ChangeType:   h.ChangeType,
			ChangeQty:    h.ChangeQty,
			BeforeQty:    h.BeforeQty,
			AfterQty:     h.AfterQty,
			BeforeLocked: h.BeforeLocked,
			AfterLocked:  h.AfterLocked,
			RefType:      h.RefType,
			RefID:        h.RefID,
			Remark:       h.Remark,
			OperatorID:   h.OperatorID,
			CreatedAt:    h.CreatedAt.Format("2006-01-02 15:04:05"),
		}
		if w, _ := s.warehouseRepo.GetByID(c, h.WarehouseID); w != nil {
			v.WarehouseName = w.Name
		}
		if p, _ := s.productRepo.GetByID(c, h.ProductID); p != nil {
			v.ProductName = p.Name
		}
		views = append(views, v)
	}
	return views, total, nil
}
