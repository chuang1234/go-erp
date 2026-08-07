package service

import (
	"errors"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"whalecloud/go-webapp/internal/context"
	"whalecloud/go-webapp/internal/model"
	"whalecloud/go-webapp/internal/repository"
)

var errInvalidQty = errors.New("变动数量无效")

// InventoryView 库存展示（附带仓库名/商品名/SKU，方便前端表格直接渲染）
type InventoryView struct {
	WarehouseID     int64  `json:"warehouseId"`
	WarehouseName   string `json:"warehouseName"`
	ProductID       int64  `json:"productId"`
	ProductName     string `json:"productName"`
	SkuID           int64  `json:"skuId"`
	SkuCode         string `json:"skuCode"`
	Specs           string `json:"specs"`
	Quantity        int64  `json:"quantity"`       // 可用库存
	LockedQuantity  int64  `json:"lockedQuantity"` // 锁定（预留）库存
	UpdatedAt       string `json:"updatedAt"`
}

// InventoryHistoryView 库存流水展示（附带仓库名/商品名/SKU/规格）
type InventoryHistoryView struct {
	ID            int64  `json:"id"`
	WarehouseID   int64  `json:"warehouseId"`
	WarehouseName string `json:"warehouseName"`
	ProductID     int64  `json:"productId"`
	ProductName   string `json:"productName"`
	SkuID         int64  `json:"skuId"`
	SkuCode       string `json:"skuCode"`
	Specs         string `json:"specs"`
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
	skuRepo       repository.ProductSkuRepository
	userRepo      repository.UserRepository
}

func NewInventoryService(
	repo repository.InventoryRepository,
	warehouseRepo repository.WarehouseRepository,
	productRepo repository.ProductRepository,
	skuRepo repository.ProductSkuRepository,
	userRepo repository.UserRepository,
) *InventoryService {
	return &InventoryService{repo: repo, warehouseRepo: warehouseRepo, productRepo: productRepo, skuRepo: skuRepo, userRepo: userRepo}
}

// StockIn 入库（手动增加库存）
func (s *InventoryService) StockIn(c *gin.Context, warehouseID, skuID, productID, qty int64, remark string) error {
	if qty <= 0 {
		return errInvalidQty
	}
	return s.repo.Adjust(c, warehouseID, skuID, productID, qty, model.InvChangeIn, model.InvRefManual, 0, remark)
}

// Adjust 调整（盘盈/盘亏，可正可负）
func (s *InventoryService) Adjust(c *gin.Context, warehouseID, skuID, productID, delta int64, remark string) error {
	if delta == 0 {
		return errInvalidQty
	}
	return s.repo.Adjust(c, warehouseID, skuID, productID, delta, model.InvChangeAdjust, model.InvRefAdjust, 0, remark)
}

// List 库存列表（附带名称）
func (s *InventoryService) List(c *gin.Context, q *model.ListInventoryQuery) ([]InventoryView, int64, error) {
	list, total, err := s.repo.List(c, q)
	if err != nil {
		return nil, 0, err
	}
	views := make([]InventoryView, 0, len(list))
	for _, inv := range list {
		v := InventoryView{
			WarehouseID:    inv.WarehouseID,
			ProductID:      inv.ProductID,
			SkuID:          inv.SkuID,
			Quantity:       inv.Quantity,
			LockedQuantity: inv.LockedQuantity,
			UpdatedAt:      inv.UpdatedAt.Format("2006-01-02 15:04:05"),
		}
		if w, _ := s.warehouseRepo.GetByID(c, inv.WarehouseID); w != nil {
			v.WarehouseName = w.Name
		}
		if p, _ := s.productRepo.GetByID(c, inv.ProductID); p != nil {
			v.ProductName = p.Name
		}
		if sku, _ := s.skuRepo.GetByID(c, inv.SkuID); sku != nil {
			v.SkuCode = sku.SkuCode
			v.Specs = sku.SpecSnapshot
		}
		views = append(views, v)
	}
	return views, total, nil
}

// ListHistory 库存流水列表（附带名称）
func (s *InventoryService) ListHistory(c *gin.Context, q *model.ListHistoryQuery) ([]InventoryHistoryView, int64, error) {
	list, total, err := s.repo.ListHistory(c, q)
	if err != nil {
		return nil, 0, err
	}
	views := make([]InventoryHistoryView, 0, len(list))
	for _, h := range list {
		v := InventoryHistoryView{
			ID:           h.ID,
			WarehouseID:  h.WarehouseID,
			ProductID:    h.ProductID,
			SkuID:        h.SkuID,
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
		if sku, _ := s.skuRepo.GetByID(c, h.SkuID); sku != nil {
			v.SkuCode = sku.SkuCode
			v.Specs = sku.SpecSnapshot
		}
		views = append(views, v)
	}
	return views, total, nil
}

// TransferHistoryView 调拨历史展示（附带仓库名/商品名/SKU/规格）
type TransferHistoryView struct {
	ID                int64  `json:"id"`
	FromWarehouseID   int64  `json:"fromWarehouseId"`
	FromWarehouseName string `json:"fromWarehouseName"`
	ToWarehouseID     int64  `json:"toWarehouseId"`
	ToWarehouseName   string `json:"toWarehouseName"`
	ProductID         int64  `json:"productId"`
	ProductName       string `json:"productName"`
	SkuID             int64  `json:"skuId"`
	SkuCode           string `json:"skuCode"`
	Specs             string `json:"specs"`
	Quantity          int64  `json:"quantity"`
	Remark            string `json:"remark"`
	OperatorID        int64  `json:"operatorId"`
	OperatorName      string `json:"operatorName"`
	CreatedAt         string `json:"createdAt"`
}

// Transfer 库存调拨（跨仓库转移，原子操作）：先写调拨单（拿到自增 ID），
// 再在源仓减、目标仓加，两笔流水 RefID 均为该调拨单 ID（便于追溯），同一事务。
// 源仓库存不足时由 changeCore 自动报错（可用库存不可为负），整体回滚。
func (s *InventoryService) Transfer(c *gin.Context, req *model.TransferRequest) error {
	if req.FromWarehouseID == req.ToWarehouseID {
		return errors.New("源仓库与目标仓库不能相同")
	}
	if req.Quantity <= 0 {
		return errInvalidQty
	}
	// 校验仓库存在且启用
	fromWH, err := s.warehouseRepo.GetByID(c, req.FromWarehouseID)
	if err != nil {
		return err
	}
	if fromWH == nil || fromWH.Status != 1 {
		return errors.New("源仓库不存在或已停用")
	}
	toWH, err := s.warehouseRepo.GetByID(c, req.ToWarehouseID)
	if err != nil {
		return err
	}
	if toWH == nil || toWH.Status != 1 {
		return errors.New("目标仓库不存在或已停用")
	}
	p, err := s.productRepo.GetByID(c, req.ProductID)
	if err != nil {
		return err
	}
	if p == nil {
		return errors.New("商品不存在")
	}
	sku, err := s.skuRepo.GetByID(c, req.SkuID)
	if err != nil {
		return err
	}
	if sku == nil || sku.ProductID != req.ProductID {
		return errors.New("SKU 不存在或不属于该商品")
	}
	// 预取操作人姓名（事务外读取，避免事务内另开连接导致死锁；详见事务内禁止串库约定）
	operatorName := ""
	if cur, ok := context.GetCurrentUser(c); ok && cur.UserID > 0 {
		if u, _ := s.userRepo.GetByID(c, cur.UserID); u != nil {
			operatorName = u.Name
		}
	}
	return s.repo.Transact(c, func(tx *gorm.DB) error {
		// 先写调拨单，拿到自增 ID 作为两笔流水的 RefID
		tf := &model.InventoryTransfer{
			FromWarehouseID: req.FromWarehouseID,
			ToWarehouseID:   req.ToWarehouseID,
			ProductID:       req.ProductID,
			SkuID:           req.SkuID,
			Quantity:        req.Quantity,
			Remark:          req.Remark,
			OperatorName:    operatorName,
		}
		if e := s.repo.CreateTransferTx(tx, c, tf); e != nil {
			return e
		}
		// 源仓减（可用库存不足会由 changeCore 报错并整体回滚）
		if e := s.repo.AdjustTx(tx, c, req.FromWarehouseID, req.SkuID, req.ProductID, -req.Quantity,
			model.InvChangeTransfer, model.InvRefTransfer, tf.ID, "库存调拨转出"); e != nil {
			return e
		}
		// 目标仓加
		if e := s.repo.AdjustTx(tx, c, req.ToWarehouseID, req.SkuID, req.ProductID, req.Quantity,
			model.InvChangeTransfer, model.InvRefTransfer, tf.ID, "库存调拨转入"); e != nil {
			return e
		}
		return nil
	})
}

// ListTransfers 调拨历史列表（附带仓库名/商品名/SKU）
func (s *InventoryService) ListTransfers(c *gin.Context, q *model.ListTransferQuery) ([]TransferHistoryView, int64, error) {
	list, total, err := s.repo.ListTransfers(c, q)
	if err != nil {
		return nil, 0, err
	}
	views := make([]TransferHistoryView, 0, len(list))
	for _, tf := range list {
		v := TransferHistoryView{
			ID:              tf.ID,
			FromWarehouseID: tf.FromWarehouseID,
			ToWarehouseID:   tf.ToWarehouseID,
			ProductID:       tf.ProductID,
			SkuID:           tf.SkuID,
			Quantity:        tf.Quantity,
			Remark:          tf.Remark,
			OperatorID:      tf.OperatorID,
			OperatorName:    tf.OperatorName,
			CreatedAt:       tf.CreatedAt.Format("2006-01-02 15:04:05"),
		}
		if w, _ := s.warehouseRepo.GetByID(c, tf.FromWarehouseID); w != nil {
			v.FromWarehouseName = w.Name
		}
		if w, _ := s.warehouseRepo.GetByID(c, tf.ToWarehouseID); w != nil {
			v.ToWarehouseName = w.Name
		}
		if p, _ := s.productRepo.GetByID(c, tf.ProductID); p != nil {
			v.ProductName = p.Name
		}
		if sku, _ := s.skuRepo.GetByID(c, tf.SkuID); sku != nil {
			v.SkuCode = sku.SkuCode
			v.Specs = sku.SpecSnapshot
		}
		views = append(views, v)
	}
	return views, total, nil
}
