package service

import (
	"errors"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"whalecloud/go-webapp/internal/context"
	"whalecloud/go-webapp/internal/model"
	"whalecloud/go-webapp/internal/repository"
)

// FinanceService 财务业务逻辑（应收应付 + 收付款，按租户隔离）
type FinanceService struct {
	repo         *repository.FinanceRepositoryDB
	customerRepo repository.CustomerRepository
	supplierRepo repository.SupplierRepository
	orderRepo    repository.OrderRepository
	purchaseRepo repository.PurchaseRepository
	db           *gorm.DB
}

// NewFinanceService 构造财务服务。
func NewFinanceService(
	repo *repository.FinanceRepositoryDB,
	customerRepo repository.CustomerRepository,
	supplierRepo repository.SupplierRepository,
	orderRepo repository.OrderRepository,
	purchaseRepo repository.PurchaseRepository,
	db *gorm.DB,
) *FinanceService {
	return &FinanceService{
		repo:         repo,
		customerRepo: customerRepo,
		supplierRepo: supplierRepo,
		orderRepo:    orderRepo,
		purchaseRepo: purchaseRepo,
		db:           db,
	}
}

func todayStr() string { return time.Now().Format("2006-01-02") }

// ---------- 应收账款 ----------

func (s *FinanceService) CreateReceivable(c *gin.Context, req *model.CreateReceivableRequest) (*model.Receivable, error) {
	now := time.Now()
	name := ""
	if cu, _ := s.customerRepo.GetByID(c, req.CustomerID); cu != nil {
		name = cu.Name
	}
	src := req.SourceType
	if src == "" {
		src = model.FinanceSourceManual
	}
	rec := &model.Receivable{
		TenantID:     context.TenantID(c),
		CustomerID:   req.CustomerID,
		CustomerName: name,
		SourceType:   src,
		SourceID:     req.SourceID,
		InvoiceNo:    req.InvoiceNo,
		Amount:       req.Amount,
		PaidAmount:   0,
		Outstanding:  req.Amount,
		DueDate:      req.DueDate,
		Status:       model.RecomputeFinanceStatus(req.Amount, 0, req.DueDate, todayStr()),
		Remark:       req.Remark,
		CreatedAt:    now,
		UpdatedAt:    now,
	}
	if err := s.repo.Receivable.Create(c, rec); err != nil {
		return nil, err
	}
	return rec, nil
}

func (s *FinanceService) GetReceivable(c *gin.Context, id int64) (*model.Receivable, error) {
	rec, err := s.repo.Receivable.GetByID(c, id)
	if err != nil {
		return nil, err
	}
	if rec == nil {
		return nil, errors.New("应收账款不存在")
	}
	return rec, nil
}

func (s *FinanceService) UpdateReceivable(c *gin.Context, id int64, req *model.UpdateReceivableRequest) (*model.Receivable, error) {
	rec, err := s.repo.Receivable.GetByID(c, id)
	if err != nil {
		return nil, err
	}
	if rec == nil {
		return nil, errors.New("应收账款不存在")
	}
	if req.CustomerID != nil {
		rec.CustomerID = *req.CustomerID
		if cu, _ := s.customerRepo.GetByID(c, *req.CustomerID); cu != nil {
			rec.CustomerName = cu.Name
		}
	}
	if req.InvoiceNo != nil {
		rec.InvoiceNo = *req.InvoiceNo
	}
	if req.Amount != nil {
		rec.Amount = *req.Amount
		rec.Outstanding = rec.Amount - rec.PaidAmount
	}
	if req.DueDate != nil {
		rec.DueDate = *req.DueDate
	}
	if req.Remark != nil {
		rec.Remark = *req.Remark
	}
	rec.UpdatedAt = time.Now()
	// 状态：显式指定优先；否则按金额/到期日重算
	if req.Status != nil && *req.Status != "" {
		rec.Status = *req.Status
	} else {
		rec.Status = model.RecomputeFinanceStatus(rec.Amount, rec.PaidAmount, rec.DueDate, todayStr())
	}
	if err := s.repo.Receivable.Update(c, rec); err != nil {
		return nil, err
	}
	return rec, nil
}

func (s *FinanceService) DeleteReceivable(c *gin.Context, id int64) error {
	rec, err := s.repo.Receivable.GetByID(c, id)
	if err != nil {
		return err
	}
	if rec == nil {
		return errors.New("应收账款不存在")
	}
	return s.repo.Receivable.Delete(c, id)
}

func (s *FinanceService) ListReceivables(c *gin.Context, q *model.ReceivableListQuery) ([]model.Receivable, int64, error) {
	return s.repo.Receivable.List(c, q)
}

// RecordReceipt 记录一笔收款：在事务内写入收款记录并冲销应收余额与状态。
func (s *FinanceService) RecordReceipt(c *gin.Context, receivableID int64, req *model.RecordReceiptRequest) (*model.Receipt, error) {
	rec, err := s.repo.Receivable.GetByID(c, receivableID)
	if err != nil {
		return nil, err
	}
	if rec == nil {
		return nil, errors.New("应收账款不存在")
	}
	if rec.Outstanding <= model.FinanceAmountEpsilon() || rec.Status == model.FinanceStatusPaid {
		return nil, errors.New("该应收已结清，无需再收款")
	}
	if req.Amount <= 0 {
		return nil, errors.New("收款金额必须大于 0")
	}
	if req.Amount > rec.Outstanding+model.FinanceAmountEpsilon() {
		return nil, errors.New("收款金额不能超过待收余额")
	}
	amt := req.Amount
	method := req.Method
	if method == "" {
		method = model.PayMethodOther
	}
	rcvAt := req.ReceivedAt
	if rcvAt == "" {
		rcvAt = todayStr()
	}
	tid := context.TenantID(c)
	receipt := &model.Receipt{
		TenantID:     tid,
		CustomerID:   rec.CustomerID,
		CustomerName: rec.CustomerName,
		ReceivableID: rec.ID,
		Amount:       amt,
		Method:       method,
		ReceivedAt:   rcvAt,
		Remark:       req.Remark,
		CreatedAt:    time.Now(),
	}
	txErr := s.db.WithContext(c).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(receipt).Error; err != nil {
			return err
		}
		var cur model.Receivable
		if err := tx.Where("tenant_id = ?", tid).First(&cur, receivableID).Error; err != nil {
			return err
		}
		cur.PaidAmount += amt
		cur.Outstanding = cur.Amount - cur.PaidAmount
		if cur.Outstanding < 0 {
			cur.Outstanding = 0
		}
		cur.Status = model.RecomputeFinanceStatus(cur.Amount, cur.PaidAmount, cur.DueDate, todayStr())
		cur.UpdatedAt = time.Now()
		return tx.Model(&model.Receivable{}).Where("id = ? AND tenant_id = ?", cur.ID, tid).
			Updates(map[string]interface{}{
				"paid_amount": cur.PaidAmount,
				"outstanding": cur.Outstanding,
				"status":      cur.Status,
				"updated_at":  cur.UpdatedAt,
			}).Error
	})
	if txErr != nil {
		return nil, txErr
	}
	return receipt, nil
}

// MarkReceivablePaid 直接标记应收为已结清（将余额清零）。
func (s *FinanceService) MarkReceivablePaid(c *gin.Context, receivableID int64) (*model.Receivable, error) {
	rec, err := s.repo.Receivable.GetByID(c, receivableID)
	if err != nil {
		return nil, err
	}
	if rec == nil {
		return nil, errors.New("应收账款不存在")
	}
	if rec.Status == model.FinanceStatusPaid || rec.Outstanding <= model.FinanceAmountEpsilon() {
		return nil, errors.New("该应收已结清，无需重复标记")
	}
	rec.PaidAmount = rec.Amount
	rec.Outstanding = 0
	rec.Status = model.FinanceStatusPaid
	rec.UpdatedAt = time.Now()
	if err := s.repo.Receivable.Update(c, rec); err != nil {
		return nil, err
	}
	return rec, nil
}

// ---------- 应付账款 ----------

func (s *FinanceService) CreatePayable(c *gin.Context, req *model.CreatePayableRequest) (*model.Payable, error) {
	now := time.Now()
	name := ""
	if sp, _ := s.supplierRepo.GetByID(c, req.SupplierID); sp != nil {
		name = sp.Name
	}
	src := req.SourceType
	if src == "" {
		src = model.FinanceSourceManual
	}
	p := &model.Payable{
		TenantID:     context.TenantID(c),
		SupplierID:   req.SupplierID,
		SupplierName: name,
		SourceType:   src,
		SourceID:     req.SourceID,
		InvoiceNo:    req.InvoiceNo,
		Amount:       req.Amount,
		PaidAmount:   0,
		Outstanding:  req.Amount,
		DueDate:      req.DueDate,
		Status:       model.RecomputeFinanceStatus(req.Amount, 0, req.DueDate, todayStr()),
		Remark:       req.Remark,
		CreatedAt:    now,
		UpdatedAt:    now,
	}
	if err := s.repo.Payable.Create(c, p); err != nil {
		return nil, err
	}
	return p, nil
}

func (s *FinanceService) GetPayable(c *gin.Context, id int64) (*model.Payable, error) {
	p, err := s.repo.Payable.GetByID(c, id)
	if err != nil {
		return nil, err
	}
	if p == nil {
		return nil, errors.New("应付账款不存在")
	}
	return p, nil
}

func (s *FinanceService) UpdatePayable(c *gin.Context, id int64, req *model.UpdatePayableRequest) (*model.Payable, error) {
	p, err := s.repo.Payable.GetByID(c, id)
	if err != nil {
		return nil, err
	}
	if p == nil {
		return nil, errors.New("应付账款不存在")
	}
	if req.SupplierID != nil {
		p.SupplierID = *req.SupplierID
		if sp, _ := s.supplierRepo.GetByID(c, *req.SupplierID); sp != nil {
			p.SupplierName = sp.Name
		}
	}
	if req.InvoiceNo != nil {
		p.InvoiceNo = *req.InvoiceNo
	}
	if req.Amount != nil {
		p.Amount = *req.Amount
		p.Outstanding = p.Amount - p.PaidAmount
	}
	if req.DueDate != nil {
		p.DueDate = *req.DueDate
	}
	if req.Remark != nil {
		p.Remark = *req.Remark
	}
	p.UpdatedAt = time.Now()
	if req.Status != nil && *req.Status != "" {
		p.Status = *req.Status
	} else {
		p.Status = model.RecomputeFinanceStatus(p.Amount, p.PaidAmount, p.DueDate, todayStr())
	}
	if err := s.repo.Payable.Update(c, p); err != nil {
		return nil, err
	}
	return p, nil
}

func (s *FinanceService) DeletePayable(c *gin.Context, id int64) error {
	p, err := s.repo.Payable.GetByID(c, id)
	if err != nil {
		return err
	}
	if p == nil {
		return errors.New("应付账款不存在")
	}
	return s.repo.Payable.Delete(c, id)
}

func (s *FinanceService) ListPayables(c *gin.Context, q *model.PayableListQuery) ([]model.Payable, int64, error) {
	return s.repo.Payable.List(c, q)
}

// RecordPayment 记录一笔付款：在事务内写入付款记录并冲销应付余额与状态。
func (s *FinanceService) RecordPayment(c *gin.Context, payableID int64, req *model.RecordPaymentRequest) (*model.Payment, error) {
	p, err := s.repo.Payable.GetByID(c, payableID)
	if err != nil {
		return nil, err
	}
	if p == nil {
		return nil, errors.New("应付账款不存在")
	}
	if p.Outstanding <= model.FinanceAmountEpsilon() || p.Status == model.FinanceStatusPaid {
		return nil, errors.New("该应付已结清，无需再付款")
	}
	if req.Amount <= 0 {
		return nil, errors.New("付款金额必须大于 0")
	}
	if req.Amount > p.Outstanding+model.FinanceAmountEpsilon() {
		return nil, errors.New("付款金额不能超过待付余额")
	}
	amt := req.Amount
	method := req.Method
	if method == "" {
		method = model.PayMethodOther
	}
	paidAt := req.PaidAt
	if paidAt == "" {
		paidAt = todayStr()
	}
	tid := context.TenantID(c)
	payment := &model.Payment{
		TenantID:     tid,
		SupplierID:   p.SupplierID,
		SupplierName: p.SupplierName,
		PayableID:    p.ID,
		Amount:       amt,
		Method:       method,
		PaidAt:       paidAt,
		Remark:       req.Remark,
		CreatedAt:    time.Now(),
	}
	txErr := s.db.WithContext(c).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(payment).Error; err != nil {
			return err
		}
		var cur model.Payable
		if err := tx.Where("tenant_id = ?", tid).First(&cur, payableID).Error; err != nil {
			return err
		}
		cur.PaidAmount += amt
		cur.Outstanding = cur.Amount - cur.PaidAmount
		if cur.Outstanding < 0 {
			cur.Outstanding = 0
		}
		cur.Status = model.RecomputeFinanceStatus(cur.Amount, cur.PaidAmount, cur.DueDate, todayStr())
		cur.UpdatedAt = time.Now()
		return tx.Model(&model.Payable{}).Where("id = ? AND tenant_id = ?", cur.ID, tid).
			Updates(map[string]interface{}{
				"paid_amount": cur.PaidAmount,
				"outstanding": cur.Outstanding,
				"status":      cur.Status,
				"updated_at":  cur.UpdatedAt,
			}).Error
	})
	if txErr != nil {
		return nil, txErr
	}
	return payment, nil
}

// MarkPayablePaid 直接标记应付为已结清（将余额清零）。
func (s *FinanceService) MarkPayablePaid(c *gin.Context, payableID int64) (*model.Payable, error) {
	p, err := s.repo.Payable.GetByID(c, payableID)
	if err != nil {
		return nil, err
	}
	if p == nil {
		return nil, errors.New("应付账款不存在")
	}
	if p.Status == model.FinanceStatusPaid || p.Outstanding <= model.FinanceAmountEpsilon() {
		return nil, errors.New("该应付已结清，无需重复标记")
	}
	p.PaidAmount = p.Amount
	p.Outstanding = 0
	p.Status = model.FinanceStatusPaid
	p.UpdatedAt = time.Now()
	if err := s.repo.Payable.Update(c, p); err != nil {
		return nil, err
	}
	return p, nil
}

// ---------- 收付款记录 ----------

func (s *FinanceService) ListReceipts(c *gin.Context, q *model.ReceiptListQuery) ([]model.Receipt, int64, error) {
	return s.repo.Receipt.List(c, q)
}

func (s *FinanceService) ListPayments(c *gin.Context, q *model.PaymentListQuery) ([]model.Payment, int64, error) {
	return s.repo.Payment.List(c, q)
}

// ---------- 同步生成 ----------

// SyncReceivables 从「已确认/已发货/已完成」的销售订单批量生成应收账款（自动去重）。
func (s *FinanceService) SyncReceivables(c *gin.Context) (int, error) {
	tid := context.TenantID(c)
	var orders []model.Order
	if err := s.db.WithContext(c).
		Where("tenant_id = ? AND status IN ?", tid, []string{model.OrderStatusPaid, model.OrderStatusShipped, model.OrderStatusCompleted}).
		Find(&orders).Error; err != nil {
		return 0, err
	}
	var existing []model.Receivable
	s.db.WithContext(c).Where("tenant_id = ? AND source_type = ?", tid, model.FinanceSourceOrder).Find(&existing)
	have := make(map[int64]bool, len(existing))
	for _, e := range existing {
		have[e.SourceID] = true
	}
	now := time.Now()
	count := 0
	for _, o := range orders {
		if have[o.ID] || o.TotalAmount <= model.FinanceAmountEpsilon() {
			continue
		}
		rec := &model.Receivable{
			TenantID:     tid,
			CustomerID:   o.CustomerID,
			CustomerName: o.CustomerName,
			SourceType:   model.FinanceSourceOrder,
			SourceID:     o.ID,
			InvoiceNo:    o.OrderNo,
			Amount:       o.TotalAmount,
			PaidAmount:   0,
			Outstanding:  o.TotalAmount,
			Status:       model.RecomputeFinanceStatus(o.TotalAmount, 0, "", todayStr()),
			CreatedAt:    now,
			UpdatedAt:    now,
		}
		if err := s.repo.Receivable.Create(c, rec); err != nil {
			return count, err
		}
		count++
	}
	return count, nil
}

// SyncPayables 从「已入库」的采购单批量生成应付账款（自动去重）。
func (s *FinanceService) SyncPayables(c *gin.Context) (int, error) {
	tid := context.TenantID(c)
	var purchases []model.PurchaseOrder
	if err := s.db.WithContext(c).
		Where("tenant_id = ? AND status = ?", tid, model.PurchaseStatusCompleted).
		Find(&purchases).Error; err != nil {
		return 0, err
	}
	var existing []model.Payable
	s.db.WithContext(c).Where("tenant_id = ? AND source_type = ?", tid, model.FinanceSourcePurchase).Find(&existing)
	have := make(map[int64]bool, len(existing))
	for _, e := range existing {
		have[e.SourceID] = true
	}
	now := time.Now()
	count := 0
	for _, p := range purchases {
		if have[p.ID] || p.TotalAmount <= model.FinanceAmountEpsilon() {
			continue
		}
		pay := &model.Payable{
			TenantID:     tid,
			SupplierID:   p.SupplierID,
			SupplierName: p.SupplierName,
			SourceType:   model.FinanceSourcePurchase,
			SourceID:     p.ID,
			InvoiceNo:    p.OrderNo,
			Amount:       p.TotalAmount,
			PaidAmount:   0,
			Outstanding:  p.TotalAmount,
			Status:       model.RecomputeFinanceStatus(p.TotalAmount, 0, "", todayStr()),
			CreatedAt:    now,
			UpdatedAt:    now,
		}
		if err := s.repo.Payable.Create(c, pay); err != nil {
			return count, err
		}
		count++
	}
	return count, nil
}

// ---------- 汇总 ----------

// Summary 财务汇总：应收余额/已收/逾期、应付余额/已付。
func (s *FinanceService) Summary(c *gin.Context) (*model.FinanceSummary, error) {
	tid := context.TenantID(c)
	var out model.FinanceSummary
	s.db.WithContext(c).Model(&model.Receivable{}).Where("tenant_id = ?", tid).Select("COALESCE(SUM(outstanding),0)").Scan(&out.TotalReceivable)
	s.db.WithContext(c).Model(&model.Receivable{}).Where("tenant_id = ?", tid).Select("COALESCE(SUM(paid_amount),0)").Scan(&out.TotalReceived)
	s.db.WithContext(c).Model(&model.Receivable{}).Where("tenant_id = ? AND status = ?", tid, model.FinanceStatusOverdue).Select("COALESCE(SUM(outstanding),0)").Scan(&out.OverdueReceivable)
	s.db.WithContext(c).Model(&model.Payable{}).Where("tenant_id = ?", tid).Select("COALESCE(SUM(outstanding),0)").Scan(&out.TotalPayable)
	s.db.WithContext(c).Model(&model.Payable{}).Where("tenant_id = ?", tid).Select("COALESCE(SUM(paid_amount),0)").Scan(&out.TotalPaid)
	return &out, nil
}
