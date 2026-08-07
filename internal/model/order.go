package model

import (
	"time"

	"gorm.io/gorm"
)

// 订单状态
const (
	OrderStatusPending   = "pending"   // 待付款/待确认
	OrderStatusPaid      = "paid"      // 已确认（已预留库存）
	OrderStatusShipped   = "shipped"   // 已发货（库存已出库）
	OrderStatusCompleted = "completed" // 已完成
	OrderStatusCancelled = "cancelled" // 已取消（未发货，释放预留）
	OrderStatusReturned  = "returned"  // 已退货（已回补库存）
)

// orderTransitions 定义合法的订单状态流转（状态机白名单）。
// 未列出的流转一律视为非法，避免库存数字因随意改状态而错乱。
var orderTransitions = map[string][]string{
	OrderStatusPending:   {OrderStatusPaid, OrderStatusCancelled},
	OrderStatusPaid:      {OrderStatusShipped, OrderStatusCancelled},
	OrderStatusShipped:   {OrderStatusCompleted, OrderStatusReturned},
	OrderStatusCompleted: {OrderStatusReturned},
	OrderStatusCancelled: {}, // 终态
	OrderStatusReturned:  {}, // 终态
}

// CanTransitionOrder 判断订单从 from 流转到 to 是否合法。
func CanTransitionOrder(from, to string) bool {
	if from == to {
		return true // 幂等，允许空流转
	}
	for _, t := range orderTransitions[from] {
		if t == to {
			return true
		}
	}
	return false
}

// Order 订单（主表）
type Order struct {
	ID            int64          `json:"id" gorm:"primaryKey;autoIncrement;comment:主键"`
	TenantID      int64          `json:"tenantId" gorm:"index;not null;comment:租户ID(多租户隔离)"`
	OrderNo       string         `json:"orderNo" gorm:"size:50;not null;uniqueIndex:idx_tenant_orderno;comment:订单号(租户内唯一)"`
	WarehouseID   int64          `json:"warehouseId" gorm:"index;not null;default:0;comment:发货仓库ID"`
	Region        string         `json:"region" gorm:"size:50;comment:销售区域"`
	CustomerID    int64          `json:"customerId" gorm:"index;not null;default:0;comment:关联客户ID"`
	CustomerName  string         `json:"customerName" gorm:"size:100;comment:下单时客户名快照"`
	CustomerPhone string         `json:"customerPhone" gorm:"size:20;comment:下单时客户电话快照"`
	Status        string         `json:"status" gorm:"size:20;not null;default:'pending';comment:订单状态:pending/paid/shipped/completed/cancelled/returned"`
	TotalAmount   float64        `json:"totalAmount" gorm:"type:decimal(12,2);default:0;comment:订单总金额"`
	Remark        string         `json:"remark" gorm:"size:500;comment:备注"`
	CreatedBy     int64          `json:"createdBy"`
	CreatedAt     time.Time      `json:"createdAt"`
	UpdatedAt     time.Time      `json:"updatedAt"`
	DeletedAt     gorm.DeletedAt `json:"-" gorm:"index;comment:软删除时间"`
	Items         []OrderItem    `json:"items" gorm:"foreignKey:OrderID;constraint:OnDelete:CASCADE"`
}

// OrderListQuery 订单列表查询条件（orderNo/customerName 模糊，status/warehouseId/region/customerId 精确，createdAt/updatedAt 区间）
type OrderListQuery struct {
	ListQuery
	OrderNo        string `form:"orderNo"`
	Status         string `form:"status"`
	CustomerName   string `form:"customerName"`
	WarehouseID    int64  `form:"warehouseId"`
	Region         string `form:"region"`
	CustomerID     int64  `form:"customerId"`
	CreatedAtStart string `form:"createdAtStart"`
	CreatedAtEnd   string `form:"createdAtEnd"`
	UpdatedAtStart string `form:"updatedAtStart"`
	UpdatedAtEnd   string `form:"updatedAtEnd"`
}

// OrderItem 订单明细（快照 SKU 价格与规格）
type OrderItem struct {
	ID          int64     `json:"id" gorm:"primaryKey;autoIncrement;comment:主键"`
	TenantID    int64     `json:"tenantId" gorm:"index;comment:租户ID(多租户隔离)"`
	OrderID     int64     `json:"orderId" gorm:"index;comment:订单ID"`
	ProductID   int64     `json:"productId" gorm:"index;comment:商品(SPU)ID"`
	SkuID       int64     `json:"skuId" gorm:"index;comment:SKU ID"`
	SkuCode     string    `json:"skuCode" gorm:"size:50;comment:SKU编码快照"`
	Specs       string    `json:"specs" gorm:"size:500;comment:规格组合快照JSON"`
	ProductName string    `json:"productName" gorm:"size:100;comment:下单时商品名(SPU)快照"`
	Quantity    int64     `json:"quantity"`
	UnitPrice   float64   `json:"unitPrice" gorm:"type:decimal(12,2);default:0;comment:下单时单价快照"`
	Amount      float64   `json:"amount" gorm:"type:decimal(12,2);default:0;comment:明细金额"`
	CreatedAt   time.Time `json:"createdAt"`
}

// OrderItemInput 创建订单时的明细输入
type OrderItemInput struct {
	ProductID int64 `json:"productId" binding:"required"`
	SkuID     int64 `json:"skuId" binding:"required"`
	Quantity  int64 `json:"quantity" binding:"required,min=1"`
}

// CreateOrderRequest 创建订单请求
type CreateOrderRequest struct {
	WarehouseID int64            `json:"warehouseId" binding:"required"` // 发货仓库（必须）
	Region      string           `json:"region" binding:"required"`      // 销售区域（必须）
	CustomerID  int64            `json:"customerId" binding:"required"`  // 关联客户（必须）
	Remark      string           `json:"remark"`
	Items       []OrderItemInput `json:"items" binding:"required,min=1"`
}

// UpdateOrderStatusRequest 更新订单状态
type UpdateOrderStatusRequest struct {
	Status string `json:"status" binding:"required,oneof=pending paid shipped completed cancelled returned"`
}
