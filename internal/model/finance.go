package model

import (
	"time"

	"gorm.io/gorm"
)

// 财务单据状态
const (
	FinanceStatusPending = "pending" // 未结清（全额未收/付）
	FinanceStatusPartial = "partial" // 部分收/付
	FinanceStatusPaid    = "paid"    // 已结清
	FinanceStatusOverdue = "overdue" // 逾期（超过到期日且仍有余额）
)

// 收付款方式
const (
	PayMethodCash   = "cash"
	PayMethodBank   = "bank"
	PayMethodAlipay = "alipay"
	PayMethodWechat = "wechat"
	PayMethodOther  = "other"
)

// 来源类型
const (
	FinanceSourceOrder    = "order"    // 来自销售订单
	FinanceSourcePurchase = "purchase" // 来自采购单
	FinanceSourceManual   = "manual"   // 手工录入
)

// financeAmountEpsilon 金额比较精度，避免浮点误差误判结清
const financeAmountEpsilon = 1e-9

// FinanceAmountEpsilon 导出供服务层使用的金额比较精度。
func FinanceAmountEpsilon() float64 { return financeAmountEpsilon }

// RecomputeFinanceStatus 根据总额/已收(付)与到期日推算单据状态。
// 优先级：结清 > 部分 > 逾期(未付且过到期日) > 未结清。
func RecomputeFinanceStatus(amount, paid float64, dueDate, today string) string {
	outstanding := amount - paid
	switch {
	case outstanding <= financeAmountEpsilon:
		return FinanceStatusPaid
	case paid > financeAmountEpsilon:
		return FinanceStatusPartial
	case dueDate != "" && dueDate < today:
		return FinanceStatusOverdue
	default:
		return FinanceStatusPending
	}
}

// Receivable 应收账款（客户欠款）
type Receivable struct {
	ID           int64          `json:"id" gorm:"primaryKey;autoIncrement;comment:主键"`
	TenantID     int64          `json:"tenantId" gorm:"index;not null;comment:租户ID(多租户隔离)"`
	CustomerID   int64          `json:"customerId" gorm:"index;not null;default:0;comment:客户ID"`
	CustomerName string         `json:"customerName" gorm:"size:100;comment:客户名快照"`
	SourceType   string         `json:"sourceType" gorm:"size:20;not null;default:'manual';comment:来源:order/manual"`
	SourceID     int64          `json:"sourceId" gorm:"default:0;comment:来源单ID(如订单ID)"`
	InvoiceNo    string         `json:"invoiceNo" gorm:"size:64;comment:发票/单据号"`
	Amount       float64        `json:"amount" gorm:"type:decimal(12,2);default:0;comment:应收总额"`
	PaidAmount   float64        `json:"paidAmount" gorm:"type:decimal(12,2);default:0;comment:已收金额"`
	Outstanding  float64        `json:"outstanding" gorm:"type:decimal(12,2);default:0;comment:待收余额"`
	DueDate      string         `json:"dueDate" gorm:"size:20;comment:到期日(yyyy-MM-dd)"`
	Status       string         `json:"status" gorm:"size:20;not null;default:'pending';comment:状态:pending/partial/paid/overdue"`
	Remark       string         `json:"remark" gorm:"size:500;comment:备注"`
	CreatedAt    time.Time      `json:"createdAt"`
	UpdatedAt    time.Time      `json:"updatedAt"`
	DeletedAt    gorm.DeletedAt `json:"-" gorm:"index;comment:软删除时间"`
}

// Payable 应付账款（欠供应商）
type Payable struct {
	ID           int64          `json:"id" gorm:"primaryKey;autoIncrement;comment:主键"`
	TenantID     int64          `json:"tenantId" gorm:"index;not null;comment:租户ID(多租户隔离)"`
	SupplierID   int64          `json:"supplierId" gorm:"index;not null;default:0;comment:供应商ID"`
	SupplierName string         `json:"supplierName" gorm:"size:128;comment:供应商名快照"`
	SourceType   string         `json:"sourceType" gorm:"size:20;not null;default:'manual';comment:来源:purchase/manual"`
	SourceID     int64          `json:"sourceId" gorm:"default:0;comment:来源单ID(如采购单ID)"`
	InvoiceNo    string         `json:"invoiceNo" gorm:"size:64;comment:发票/单据号"`
	Amount       float64        `json:"amount" gorm:"type:decimal(12,2);default:0;comment:应付总额"`
	PaidAmount   float64        `json:"paidAmount" gorm:"type:decimal(12,2);default:0;comment:已付金额"`
	Outstanding  float64        `json:"outstanding" gorm:"type:decimal(12,2);default:0;comment:待付余额"`
	DueDate      string         `json:"dueDate" gorm:"size:20;comment:到期日(yyyy-MM-dd)"`
	Status       string         `json:"status" gorm:"size:20;not null;default:'pending';comment:状态:pending/partial/paid/overdue"`
	Remark       string         `json:"remark" gorm:"size:500;comment:备注"`
	CreatedAt    time.Time      `json:"createdAt"`
	UpdatedAt    time.Time      `json:"updatedAt"`
	DeletedAt    gorm.DeletedAt `json:"-" gorm:"index;comment:软删除时间"`
}

// Receipt 收款记录
type Receipt struct {
	ID           int64     `json:"id" gorm:"primaryKey;autoIncrement;comment:主键"`
	TenantID     int64     `json:"tenantId" gorm:"index;not null;comment:租户ID(多租户隔离)"`
	CustomerID   int64     `json:"customerId" gorm:"index;not null;default:0;comment:客户ID"`
	CustomerName string    `json:"customerName" gorm:"size:100;comment:客户名快照"`
	ReceivableID int64     `json:"receivableId" gorm:"index;not null;default:0;comment:关联应收ID"`
	Amount       float64   `json:"amount" gorm:"type:decimal(12,2);default:0;comment:收款金额"`
	Method       string    `json:"method" gorm:"size:20;comment:收款方式:cash/bank/alipay/wechat/other"`
	ReceivedAt   string    `json:"receivedAt" gorm:"size:20;comment:收款日期(yyyy-MM-dd)"`
	Remark       string    `json:"remark" gorm:"size:500;comment:备注"`
	CreatedAt    time.Time `json:"createdAt"`
}

// Payment 付款记录
type Payment struct {
	ID           int64     `json:"id" gorm:"primaryKey;autoIncrement;comment:主键"`
	TenantID     int64     `json:"tenantId" gorm:"index;not null;comment:租户ID(多租户隔离)"`
	SupplierID   int64     `json:"supplierId" gorm:"index;not null;default:0;comment:供应商ID"`
	SupplierName string    `json:"supplierName" gorm:"size:128;comment:供应商名快照"`
	PayableID    int64     `json:"payableId" gorm:"index;not null;default:0;comment:关联应付ID"`
	Amount       float64   `json:"amount" gorm:"type:decimal(12,2);default:0;comment:付款金额"`
	Method       string    `json:"method" gorm:"size:20;comment:付款方式:cash/bank/alipay/wechat/other"`
	PaidAt       string    `json:"paidAt" gorm:"size:20;comment:付款日期(yyyy-MM-dd)"`
	Remark       string    `json:"remark" gorm:"size:500;comment:备注"`
	CreatedAt    time.Time `json:"createdAt"`
}

// ---------- 应收账款请求 / 查询 ----------

// CreateReceivableRequest 创建应收账款
type CreateReceivableRequest struct {
	CustomerID int64   `json:"customerId" binding:"required"`
	InvoiceNo  string  `json:"invoiceNo"`
	Amount     float64 `json:"amount" binding:"required,min=0"`
	DueDate    string  `json:"dueDate"`
	SourceType string  `json:"sourceType"`
	SourceID   int64   `json:"sourceId"`
	Remark     string  `json:"remark"`
}

// UpdateReceivableRequest 更新应收账款
type UpdateReceivableRequest struct {
	CustomerID *int64   `json:"customerId"`
	InvoiceNo  *string  `json:"invoiceNo"`
	Amount     *float64 `json:"amount"`
	DueDate    *string  `json:"dueDate"`
	Status     *string  `json:"status"`
	Remark     *string  `json:"remark"`
}

// RecordReceiptRequest 记录收款
type RecordReceiptRequest struct {
	Amount     float64 `json:"amount" binding:"required,min=0"`
	Method     string  `json:"method"`
	ReceivedAt string  `json:"receivedAt"`
	Remark     string  `json:"remark"`
}

// ReceivableListQuery 应收账款列表查询
type ReceivableListQuery struct {
	ListQuery
	CustomerName   string `form:"customerName"`
	Status         string `form:"status"`
	InvoiceNo      string `form:"invoiceNo"`
	CreatedAtStart string `form:"createdAtStart"`
	CreatedAtEnd   string `form:"createdAtEnd"`
}

// ---------- 应付账款请求 / 查询 ----------

// CreatePayableRequest 创建应付账款
type CreatePayableRequest struct {
	SupplierID int64   `json:"supplierId" binding:"required"`
	InvoiceNo  string  `json:"invoiceNo"`
	Amount     float64 `json:"amount" binding:"required,min=0"`
	DueDate    string  `json:"dueDate"`
	SourceType string  `json:"sourceType"`
	SourceID   int64   `json:"sourceId"`
	Remark     string  `json:"remark"`
}

// UpdatePayableRequest 更新应付账款
type UpdatePayableRequest struct {
	SupplierID *int64   `json:"supplierId"`
	InvoiceNo  *string  `json:"invoiceNo"`
	Amount     *float64 `json:"amount"`
	DueDate    *string  `json:"dueDate"`
	Status     *string  `json:"status"`
	Remark     *string  `json:"remark"`
}

// RecordPaymentRequest 记录付款
type RecordPaymentRequest struct {
	Amount float64 `json:"amount" binding:"required,min=0"`
	Method string  `json:"method"`
	PaidAt string  `json:"paidAt"`
	Remark string  `json:"remark"`
}

// PayableListQuery 应付账款列表查询
type PayableListQuery struct {
	ListQuery
	SupplierName   string `form:"supplierName"`
	Status         string `form:"status"`
	InvoiceNo      string `form:"invoiceNo"`
	CreatedAtStart string `form:"createdAtStart"`
	CreatedAtEnd   string `form:"createdAtEnd"`
}

// ---------- 收付款记录查询 ----------

// ReceiptListQuery 收款记录列表查询
type ReceiptListQuery struct {
	ListQuery
	CustomerID   int64  `form:"customerId"`
	ReceivableID int64  `form:"receivableId"`
	Method       string `form:"method"`
}

// PaymentListQuery 付款记录列表查询
type PaymentListQuery struct {
	ListQuery
	SupplierID int64  `form:"supplierId"`
	PayableID  int64  `form:"payableId"`
	Method     string `form:"method"`
}

// FinanceSummary 财务汇总（仪表盘风格的概览数字）
type FinanceSummary struct {
	TotalReceivable   float64 `json:"totalReceivable"`   // 应收余额合计
	TotalReceived     float64 `json:"totalReceived"`     // 已收合计
	OverdueReceivable float64 `json:"overdueReceivable"` // 逾期应收余额
	TotalPayable      float64 `json:"totalPayable"`      // 应付余额合计
	TotalPaid         float64 `json:"totalPaid"`         // 已付合计
}
