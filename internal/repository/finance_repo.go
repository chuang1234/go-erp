package repository

import (
	"errors"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"whalecloud/go-webapp/internal/context"
	"whalecloud/go-webapp/internal/model"
)

// ---------- 应收账款 ----------

// ReceivableRepository 应收账款仓储（按租户隔离）
type ReceivableRepository interface {
	Create(c *gin.Context, r *model.Receivable) error
	GetByID(c *gin.Context, id int64) (*model.Receivable, error)
	Update(c *gin.Context, r *model.Receivable) error
	Delete(c *gin.Context, id int64) error
	List(c *gin.Context, q *model.ReceivableListQuery) ([]model.Receivable, int64, error)
}

type receivableRepo struct{ db *gorm.DB }

func NewReceivableRepositoryDB(db *gorm.DB) ReceivableRepository { return &receivableRepo{db: db} }

func (r *receivableRepo) Create(c *gin.Context, rec *model.Receivable) error {
	return r.db.WithContext(c).Create(rec).Error
}

func (r *receivableRepo) GetByID(c *gin.Context, id int64) (*model.Receivable, error) {
	var rec model.Receivable
	if err := r.db.WithContext(c).Where("tenant_id = ?", context.TenantID(c)).First(&rec, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &rec, nil
}

func (r *receivableRepo) Update(c *gin.Context, rec *model.Receivable) error {
	return r.db.WithContext(c).Model(rec).Select("*").Updates(rec).Error
}

func (r *receivableRepo) Delete(c *gin.Context, id int64) error {
	return r.db.WithContext(c).Where("tenant_id = ?", context.TenantID(c)).Delete(&model.Receivable{}, id).Error
}

func (r *receivableRepo) List(c *gin.Context, q *model.ReceivableListQuery) ([]model.Receivable, int64, error) {
	page, size := q.Paginate()
	var list []model.Receivable
	var total int64
	db := r.db.WithContext(c).Model(&model.Receivable{}).Where("tenant_id = ?", context.TenantID(c))
	if q.CustomerName != "" {
		db = db.Where("customer_name LIKE ?", "%"+q.CustomerName+"%")
	}
	if q.InvoiceNo != "" {
		db = db.Where("invoice_no LIKE ?", "%"+q.InvoiceNo+"%")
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
	allowed := map[string]string{"id": "id", "amount": "amount", "outstanding": "outstanding", "due_date": "due_date", "created_at": "created_at"}
	if err := db.Order(q.OrderBy(allowed, "id DESC")).Offset((page - 1) * size).Limit(size).Find(&list).Error; err != nil {
		return nil, 0, err
	}
	return list, total, nil
}

// ---------- 应付账款 ----------

// PayableRepository 应付账款仓储（按租户隔离）
type PayableRepository interface {
	Create(c *gin.Context, p *model.Payable) error
	GetByID(c *gin.Context, id int64) (*model.Payable, error)
	Update(c *gin.Context, p *model.Payable) error
	Delete(c *gin.Context, id int64) error
	List(c *gin.Context, q *model.PayableListQuery) ([]model.Payable, int64, error)
}

type payableRepo struct{ db *gorm.DB }

func NewPayableRepositoryDB(db *gorm.DB) PayableRepository { return &payableRepo{db: db} }

func (r *payableRepo) Create(c *gin.Context, p *model.Payable) error {
	return r.db.WithContext(c).Create(p).Error
}

func (r *payableRepo) GetByID(c *gin.Context, id int64) (*model.Payable, error) {
	var p model.Payable
	if err := r.db.WithContext(c).Where("tenant_id = ?", context.TenantID(c)).First(&p, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &p, nil
}

func (r *payableRepo) Update(c *gin.Context, p *model.Payable) error {
	return r.db.WithContext(c).Model(p).Select("*").Updates(p).Error
}

func (r *payableRepo) Delete(c *gin.Context, id int64) error {
	return r.db.WithContext(c).Where("tenant_id = ?", context.TenantID(c)).Delete(&model.Payable{}, id).Error
}

func (r *payableRepo) List(c *gin.Context, q *model.PayableListQuery) ([]model.Payable, int64, error) {
	page, size := q.Paginate()
	var list []model.Payable
	var total int64
	db := r.db.WithContext(c).Model(&model.Payable{}).Where("tenant_id = ?", context.TenantID(c))
	if q.SupplierName != "" {
		db = db.Where("supplier_name LIKE ?", "%"+q.SupplierName+"%")
	}
	if q.InvoiceNo != "" {
		db = db.Where("invoice_no LIKE ?", "%"+q.InvoiceNo+"%")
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
	allowed := map[string]string{"id": "id", "amount": "amount", "outstanding": "outstanding", "due_date": "due_date", "created_at": "created_at"}
	if err := db.Order(q.OrderBy(allowed, "id DESC")).Offset((page - 1) * size).Limit(size).Find(&list).Error; err != nil {
		return nil, 0, err
	}
	return list, total, nil
}

// ---------- 收款记录 ----------

// ReceiptRepository 收款记录仓储（按租户隔离）
type ReceiptRepository interface {
	Create(c *gin.Context, r *model.Receipt) error
	List(c *gin.Context, q *model.ReceiptListQuery) ([]model.Receipt, int64, error)
}

type receiptRepo struct{ db *gorm.DB }

func NewReceiptRepositoryDB(db *gorm.DB) ReceiptRepository { return &receiptRepo{db: db} }

func (r *receiptRepo) Create(c *gin.Context, rec *model.Receipt) error {
	return r.db.WithContext(c).Create(rec).Error
}

func (r *receiptRepo) List(c *gin.Context, q *model.ReceiptListQuery) ([]model.Receipt, int64, error) {
	page, size := q.Paginate()
	var list []model.Receipt
	var total int64
	db := r.db.WithContext(c).Model(&model.Receipt{}).Where("tenant_id = ?", context.TenantID(c))
	if q.CustomerID != 0 {
		db = db.Where("customer_id = ?", q.CustomerID)
	}
	if q.ReceivableID != 0 {
		db = db.Where("receivable_id = ?", q.ReceivableID)
	}
	if q.Method != "" {
		db = db.Where("method = ?", q.Method)
	}
	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	if err := db.Order("id DESC").Offset((page - 1) * size).Limit(size).Find(&list).Error; err != nil {
		return nil, 0, err
	}
	return list, total, nil
}

// ---------- 付款记录 ----------

// PaymentRepository 付款记录仓储（按租户隔离）
type PaymentRepository interface {
	Create(c *gin.Context, p *model.Payment) error
	List(c *gin.Context, q *model.PaymentListQuery) ([]model.Payment, int64, error)
}

type paymentRepo struct{ db *gorm.DB }

func NewPaymentRepositoryDB(db *gorm.DB) PaymentRepository { return &paymentRepo{db: db} }

func (r *paymentRepo) Create(c *gin.Context, p *model.Payment) error {
	return r.db.WithContext(c).Create(p).Error
}

func (r *paymentRepo) List(c *gin.Context, q *model.PaymentListQuery) ([]model.Payment, int64, error) {
	page, size := q.Paginate()
	var list []model.Payment
	var total int64
	db := r.db.WithContext(c).Model(&model.Payment{}).Where("tenant_id = ?", context.TenantID(c))
	if q.SupplierID != 0 {
		db = db.Where("supplier_id = ?", q.SupplierID)
	}
	if q.PayableID != 0 {
		db = db.Where("payable_id = ?", q.PayableID)
	}
	if q.Method != "" {
		db = db.Where("method = ?", q.Method)
	}
	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	if err := db.Order("id DESC").Offset((page - 1) * size).Limit(size).Find(&list).Error; err != nil {
		return nil, 0, err
	}
	return list, total, nil
}

// FinanceRepositoryDB 财务仓储聚合（应收/应付/收付款记录），集中注入 *gorm.DB。
type FinanceRepositoryDB struct {
	Receivable ReceivableRepository
	Payable    PayableRepository
	Receipt    ReceiptRepository
	Payment    PaymentRepository
}

// NewFinanceRepositoryDB 构造财务仓储聚合。
func NewFinanceRepositoryDB(db *gorm.DB) *FinanceRepositoryDB {
	return &FinanceRepositoryDB{
		Receivable: NewReceivableRepositoryDB(db),
		Payable:    NewPayableRepositoryDB(db),
		Receipt:    NewReceiptRepositoryDB(db),
		Payment:    NewPaymentRepositoryDB(db),
	}
}
