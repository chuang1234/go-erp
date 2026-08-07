package service

import (
	"encoding/json"
	"errors"
	"fmt"
	"math/rand"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"whalecloud/go-webapp/internal/context"
	"whalecloud/go-webapp/internal/model"
	"whalecloud/go-webapp/internal/repository"
	"whalecloud/go-webapp/pkg/logger"
)

// OrderService 订单业务逻辑（按租户隔离，创建时快照 SKU 价格，库存随状态机流转）
type OrderService struct {
	orderRepo     repository.OrderRepository
	productRepo   repository.ProductRepository
	skuRepo       repository.ProductSkuRepository
	warehouseRepo repository.WarehouseRepository
	inventoryRepo repository.InventoryRepository
	customerRepo  repository.CustomerRepository
	db            *gorm.DB
}

func NewOrderService(
	orderRepo repository.OrderRepository,
	productRepo repository.ProductRepository,
	skuRepo repository.ProductSkuRepository,
	warehouseRepo repository.WarehouseRepository,
	inventoryRepo repository.InventoryRepository,
	customerRepo repository.CustomerRepository,
	db *gorm.DB,
) *OrderService {
	return &OrderService{
		orderRepo:     orderRepo,
		productRepo:   productRepo,
		skuRepo:       skuRepo,
		warehouseRepo: warehouseRepo,
		inventoryRepo: inventoryRepo,
		customerRepo:  customerRepo,
		db:            db,
	}
}

// Create 创建订单：校验仓库/区域/商品/库存 -> 创建订单（快照价格）-> 扣减库存并写流水。
func (s *OrderService) Create(c *gin.Context, req *model.CreateOrderRequest) (*model.Order, error) {
	tenantID := context.TenantID(c)
	cur, _ := context.GetCurrentUser(c)

	// 1) 校验发货仓库存在且启用
	wh, err := s.warehouseRepo.GetByID(c, req.WarehouseID)
	if err != nil {
		return nil, err
	}
	if wh == nil {
		return nil, errors.New("发货仓库不存在")
	}
	if wh.Status != 1 {
		return nil, errors.New("发货仓库已停用")
	}
	// 2) 校验销售区域是否被仓库允许
	if !model.RegionAllowed(wh.SalesRegions, req.Region) {
		return nil, fmt.Errorf("仓库「%s」不支持销售区域「%s」", wh.Name, req.Region)
	}

	now := time.Now()

	// 1.1) 校验关联客户存在且属本租户
	customer, err := s.customerRepo.GetByID(c, req.CustomerID)
	if err != nil {
		return nil, err
	}
	if customer == nil {
		return nil, errors.New("客户不存在")
	}

	order := &model.Order{
		TenantID:      tenantID,
		OrderNo:       generateOrderNo(),
		WarehouseID:   req.WarehouseID,
		Region:        req.Region,
		CustomerID:    customer.ID,
		CustomerName:  customer.Name,
		CustomerPhone: customer.Phone,
		Status:        model.OrderStatusPending,
		Remark:        req.Remark,
		CreatedBy:     cur.UserID,
		CreatedAt:     now,
		UpdatedAt:     now,
	}

	var items []model.OrderItem
	var total float64

	// 3) 校验商品存在 + 可用库存足够（先全部校验，避免半途失败）
	//    注意：创建订单（pending）不直接扣库存，只在「确认」时预留，避免 pending 订单占用库存。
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
		inv, err := s.inventoryRepo.Get(c, req.WarehouseID, it.SkuID, it.ProductID)
		if err != nil {
			return nil, err
		}
		available := int64(0)
		if inv != nil {
			available = inv.Quantity
		}
		if available < it.Quantity {
			return nil, fmt.Errorf("可用库存不足：商品「%s」(SKU %s) 在该仓库仅剩 %d，需 %d", p.Name, sku.SkuCode, available, it.Quantity)
		}
		amount := sku.Price * float64(it.Quantity)
		items = append(items, model.OrderItem{
			ProductID:   p.ID,
			SkuID:       sku.ID,
			SkuCode:     sku.SkuCode,
			Specs:       sku.SpecSnapshot,
			ProductName: p.Name,
			Quantity:    it.Quantity,
			UnitPrice:   sku.Price,
			Amount:      amount,
			CreatedAt:   now,
		})
		total += amount
	}
	order.TotalAmount = total

	// 4) 创建订单（主表 + 明细，自身事务）。库存将在状态流转时按状态机变动。
	if err := s.orderRepo.Create(c, order, items); err != nil {
		return nil, err
	}

	// 写入订单创建历史（订单 ID 由 GORM 回填）
	s.recordHistory(c, order, model.OrderOpCreate, "", toJSON(order), "", "")

	// 重新加载（带明细）
	return s.orderRepo.GetByID(c, order.ID)
}

func (s *OrderService) GetByID(c *gin.Context, id int64) (*model.Order, error) {
	o, err := s.orderRepo.GetByID(c, id)
	if err != nil {
		return nil, err
	}
	if o == nil {
		return nil, errors.New("订单不存在")
	}
	return o, nil
}

// UpdateStatus 订单状态机：按合法流转更新状态，并联动库存（预留/释放/出库/回补），
// 所有库存变动与状态更新在同一个事务中完成，保证库存数字可信。
//
// 流转与库存联动：
//
//	pending  → paid        预留（可用→锁定）
//	pending  → cancelled   无库存变动
//	paid     → shipped     发货出库（锁定→实物离库）
//	paid     → cancelled   释放预留（锁定→可用）
//	shipped  → completed   无库存变动
//	shipped  → returned    退货回补（可用+）
//	completed→ returned    退货回补（可用+）
func (s *OrderService) UpdateStatus(c *gin.Context, id int64, status string) (*model.Order, error) {
	o, err := s.orderRepo.GetByID(c, id)
	if err != nil {
		return nil, err
	}
	if o == nil {
		return nil, errors.New("订单不存在")
	}
	if !model.CanTransitionOrder(o.Status, status) {
		return nil, fmt.Errorf("非法的订单状态流转：%s → %s", o.Status, status)
	}
	if o.Status == status {
		return o, nil // 幂等，无副作用
	}

	// 库存联动：在一笔事务内完成预留/释放/出库/回补 + 状态更新。
	// 任一步库存不足或出错，整笔事务回滚（状态也不会变）。
	invErr := s.db.WithContext(c).Transaction(func(tx *gorm.DB) error {
		for _, it := range o.Items {
			var e error
			switch {
			case o.Status == model.OrderStatusPending && status == model.OrderStatusPaid:
				e = s.inventoryRepo.ReserveTx(tx, c, o.WarehouseID, it.SkuID, it.ProductID, it.Quantity, o.ID, "订单确认-预留库存")
			case o.Status == model.OrderStatusPaid && status == model.OrderStatusShipped:
				e = s.inventoryRepo.ShipOutTx(tx, c, o.WarehouseID, it.SkuID, it.ProductID, it.Quantity, o.ID, "订单发货-出库")
			case o.Status == model.OrderStatusPaid && status == model.OrderStatusCancelled:
				e = s.inventoryRepo.ReleaseTx(tx, c, o.WarehouseID, it.SkuID, it.ProductID, it.Quantity, o.ID, "订单取消-释放预留")
			case (o.Status == model.OrderStatusShipped || o.Status == model.OrderStatusCompleted) && status == model.OrderStatusReturned:
				e = s.inventoryRepo.RestockTx(tx, c, o.WarehouseID, it.SkuID, it.ProductID, it.Quantity, o.ID, "订单退货-回补入库")
			}
			if e != nil {
				return e
			}
		}
		return s.orderRepo.UpdateStatusTx(c, tx, o.ID, status)
	})
	if invErr != nil {
		return nil, invErr
	}

	// 写入状态变更历史（o.Status 为变更前状态，status 为新状态）
	before := toJSON(map[string]string{"status": o.Status})
	after := toJSON(map[string]string{"status": status})
	changes := toJSON(map[string]interface{}{
		"status": map[string]string{"from": o.Status, "to": status},
	})
	s.recordHistory(c, o, model.OrderOpStatusChange, before, after, changes, "")

	return s.orderRepo.GetByID(c, id)
}

func (s *OrderService) Delete(c *gin.Context, id int64) error {
	o, err := s.orderRepo.GetByID(c, id)
	if err != nil {
		return err
	}
	if o == nil {
		return errors.New("订单不存在")
	}
	if err := s.orderRepo.Delete(c, id); err != nil {
		return err
	}
	// 写入删除历史（历史表独立于订单主表，软删后记录仍保留）
	s.recordHistory(c, o, model.OrderOpDelete, toJSON(o), "", "", "")
	return nil
}

func (s *OrderService) List(c *gin.Context, query *model.OrderListQuery) ([]model.Order, int64, error) {
	return s.orderRepo.List(c, query)
}

// recordHistory 写入一条订单修改历史（失败仅告警，不影响主流程）。
func (s *OrderService) recordHistory(c *gin.Context, o *model.Order, opType, before, after, changes, remark string) {
	opBy, opByName := int64(0), ""
	if cur, ok := context.GetCurrentUser(c); ok && cur != nil {
		opBy = cur.UserID
		opByName = cur.Username
	}
	h := &model.OrderHistory{
		TenantID:  o.TenantID,
		OrderID:   o.ID,
		OrderNo:   o.OrderNo,
		OpType:    opType,
		OpBy:      opBy,
		OpByName:  opByName,
		Before:    normJSON(before),
		After:     normJSON(after),
		Changes:   normJSON(changes),
		Remark:    remark,
		CreatedAt: time.Now(),
	}
	if err := s.orderRepo.CreateHistory(c, h); err != nil {
		logger.Warn("写入订单历史失败: %v", err)
	}
}

// toJSON 将任意值序列化为 JSON 字符串（用于历史快照/变更明细）。
func toJSON(v interface{}) string {
	b, err := json.Marshal(v)
	if err != nil {
		return ""
	}
	return string(b)
}

// normJSON 将空字符串规整为合法空 JSON 对象 "{}"。
// 原因：order_histories 的 before/after/changes 为 JSON 文本列，若存空串 "",
// 后续用 JSON_EXTRACT 提取时会报 "Invalid JSON text ... The document is empty."。
// 规整为 "{}" 后，JSON_EXTRACT('{}', '$.x') 安全返回 NULL，不会报错。
func normJSON(s string) string {
	if s == "" {
		return "{}"
	}
	return s
}

// ListHistory 订单修改历史列表（可按订单/操作类型过滤，按租户隔离）
func (s *OrderService) ListHistory(c *gin.Context, q *model.ListOrderHistoryQuery) ([]model.OrderHistory, int64, error) {
	page, size := q.Paginate()
	return s.orderRepo.ListHistory(c, page, size, q.OrderID, q.OrderNo, q.OpType)
}

// generateOrderNo 生成订单号：NO + 日期时间 + 随机后缀（租户内基本唯一）
func generateOrderNo() string {
	rand.Seed(time.Now().UnixNano())
	return "NO" + time.Now().Format("20060102150405") + fmt.Sprintf("%04d", rand.Intn(10000))
}
