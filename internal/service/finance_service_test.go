package service_test

import (
	"strings"
	"testing"
	"time"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"

	"whalecloud/go-webapp/internal/model"
	"whalecloud/go-webapp/internal/repository"
	"whalecloud/go-webapp/internal/service"
)

// setupFinanceDB 构造含财务模型的 sqlite 内存库。
func setupFinanceDB(t *testing.T) *gorm.DB {
	dsn := "file:" + strings.ReplaceAll(t.Name(), "/", "_") + "?mode=memory&cache=shared"
	db, err := gorm.Open(sqlite.Open(dsn), &gorm.Config{Logger: gormlogger.Default.LogMode(gormlogger.Silent)})
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	sqlDB, _ := db.DB()
	sqlDB.SetMaxOpenConns(1)
	if err := db.AutoMigrate(
		&model.Customer{}, &model.Supplier{},
		&model.Order{}, &model.OrderItem{},
		&model.PurchaseOrder{}, &model.PurchaseOrderItem{},
		&model.Receivable{}, &model.Payable{}, &model.Receipt{}, &model.Payment{},
	); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	return db
}

func newFinanceSvc(db *gorm.DB) *service.FinanceService {
	fr := repository.NewFinanceRepositoryDB(db)
	return service.NewFinanceService(fr,
		repository.NewCustomerRepositoryDB(db),
		repository.NewSupplierRepositoryDB(db),
		repository.NewOrderRepositoryDB(db),
		repository.NewPurchaseRepositoryDB(db),
		db)
}

// TestReceivableReceiptFlow 验证：创建应收 → 部分收款 → 结清，余额与状态联动正确。
func TestReceivableReceiptFlow(t *testing.T) {
	db := setupFinanceDB(t)
	db.Create(&model.Customer{ID: 1, TenantID: 11, Name: "客户甲", Status: 1})
	svc := newFinanceSvc(db)
	c := testCtx(11, 1)

	rec, err := svc.CreateReceivable(c, &model.CreateReceivableRequest{
		CustomerID: 1, Amount: 1000, DueDate: "2099-01-01",
	})
	if err != nil {
		t.Fatalf("CreateReceivable: %v", err)
	}
	if rec.Outstanding != 1000 || rec.Status != model.FinanceStatusPending {
		t.Fatalf("初始状态错误: outstanding=%v status=%v", rec.Outstanding, rec.Status)
	}
	if rec.CustomerName != "客户甲" {
		t.Fatalf("客户名快照未写入: %q", rec.CustomerName)
	}

	// 部分收款 400
	if _, err := svc.RecordReceipt(c, rec.ID, &model.RecordReceiptRequest{Amount: 400, Method: model.PayMethodBank}); err != nil {
		t.Fatalf("RecordReceipt(400): %v", err)
	}
	got, _ := svc.GetReceivable(c, rec.ID)
	if got.PaidAmount != 400 || got.Outstanding != 600 || got.Status != model.FinanceStatusPartial {
		t.Fatalf("部分收款后状态错误: paid=%v out=%v status=%v", got.PaidAmount, got.Outstanding, got.Status)
	}

	// 超额收款应被拒绝
	if _, err := svc.RecordReceipt(c, rec.ID, &model.RecordReceiptRequest{Amount: 700}); err == nil {
		t.Fatalf("超额收款未被拒绝")
	}

	// 结清剩余 600
	if _, err := svc.RecordReceipt(c, rec.ID, &model.RecordReceiptRequest{Amount: 600}); err != nil {
		t.Fatalf("RecordReceipt(600): %v", err)
	}
	got, _ = svc.GetReceivable(c, rec.ID)
	if got.PaidAmount != 1000 || got.Outstanding != 0 || got.Status != model.FinanceStatusPaid {
		t.Fatalf("结清后状态错误: paid=%v out=%v status=%v", got.PaidAmount, got.Outstanding, got.Status)
	}

	// 已结清再收款应被拒绝
	if _, err := svc.RecordReceipt(c, rec.ID, &model.RecordReceiptRequest{Amount: 1}); err == nil {
		t.Fatalf("已结清仍允许收款")
	}

	// 汇总：应收余额 0，已收 1000
	sum, err := svc.Summary(c)
	if err != nil {
		t.Fatalf("Summary: %v", err)
	}
	if sum.TotalReceivable != 0 || sum.TotalReceived != 1000 {
		t.Fatalf("汇总错误: receivable=%v received=%v", sum.TotalReceivable, sum.TotalReceived)
	}
}

// TestSyncReceivablesFromOrders 验证：从已确认订单同步生成应收，且不会重复生成。
func TestSyncReceivablesFromOrders(t *testing.T) {
	db := setupFinanceDB(t)
	db.Create(&model.Customer{ID: 2, TenantID: 11, Name: "客户乙", Status: 1})
	db.Create(&model.Order{
		ID: 100, TenantID: 11, OrderNo: "SO100", CustomerID: 2, CustomerName: "客户乙",
		Status: model.OrderStatusPaid, TotalAmount: 2500, CreatedAt: time.Now(), UpdatedAt: time.Now(),
	})
	svc := newFinanceSvc(db)
	c := testCtx(11, 1)

	n, err := svc.SyncReceivables(c)
	if err != nil {
		t.Fatalf("SyncReceivables: %v", err)
	}
	if n != 1 {
		t.Fatalf("首次同步应生成 1 条, got=%d", n)
	}
	// 再次同步不应重复
	n2, err := svc.SyncReceivables(c)
	if err != nil {
		t.Fatalf("SyncReceivables 2nd: %v", err)
	}
	if n2 != 0 {
		t.Fatalf("重复同步不应生成, got=%d", n2)
	}
	// 校验生成的应收来源与金额
	list, _, _ := svc.ListReceivables(c, &model.ReceivableListQuery{ListQuery: model.ListQuery{Page: 1, Size: 10}})
	if len(list) != 1 || list[0].SourceType != model.FinanceSourceOrder || list[0].SourceID != 100 || list[0].Amount != 2500 {
		t.Fatalf("同步生成的应收内容错误: %+v", list)
	}
}

// TestMarkReceivablePaidIdempotent 验证：MarkPaid 会正确清零 outstanding；重复 MarkPaid 或 MarkPaid 后再收款均被拒绝。
func TestMarkReceivablePaidIdempotent(t *testing.T) {
	db := setupFinanceDB(t)
	db.Create(&model.Customer{ID: 4, TenantID: 11, Name: "客户丁", Status: 1})
	svc := newFinanceSvc(db)
	c := testCtx(11, 1)

	rec, err := svc.CreateReceivable(c, &model.CreateReceivableRequest{CustomerID: 4, Amount: 400})
	if err != nil {
		t.Fatalf("CreateReceivable: %v", err)
	}

	// MarkPaid 后应余额清零、状态 paid
	marked, err := svc.MarkReceivablePaid(c, rec.ID)
	if err != nil {
		t.Fatalf("MarkReceivablePaid: %v", err)
	}
	if marked.PaidAmount != 400 || marked.Outstanding != 0 || marked.Status != model.FinanceStatusPaid {
		t.Fatalf("MarkPaid 后状态错误: paid=%v out=%v status=%v", marked.PaidAmount, marked.Outstanding, marked.Status)
	}

	// 从数据库重新读取，确认 outstanding 真的落库为 0（此前 bug：Updates 跳过零值）
	got, _ := svc.GetReceivable(c, rec.ID)
	if got.Outstanding != 0 || got.Status != model.FinanceStatusPaid {
		t.Fatalf("MarkPaid 落库错误: out=%v status=%v", got.Outstanding, got.Status)
	}

	// 重复 MarkPaid 应被拒绝
	if _, err := svc.MarkReceivablePaid(c, rec.ID); err == nil {
		t.Fatalf("重复 MarkPaid 未被拒绝")
	}

	// MarkPaid 后再收款应被拒绝，且 paidAmount 不会重复累加
	if _, err := svc.RecordReceipt(c, rec.ID, &model.RecordReceiptRequest{Amount: 1}); err == nil {
		t.Fatalf("MarkPaid 后仍允许收款")
	}
	got, _ = svc.GetReceivable(c, rec.ID)
	if got.PaidAmount != 400 {
		t.Fatalf("MarkPaid 后 paidAmount 被异常修改: %v", got.PaidAmount)
	}
}

// TestUpdateReceivableZeroOutstanding 验证：修改应收金额使其刚好结清时，Outstanding=0 能正确落库。
func TestUpdateReceivableZeroOutstanding(t *testing.T) {
	db := setupFinanceDB(t)
	db.Create(&model.Customer{ID: 5, TenantID: 11, Name: "客户戊", Status: 1})
	svc := newFinanceSvc(db)
	c := testCtx(11, 1)

	rec, err := svc.CreateReceivable(c, &model.CreateReceivableRequest{CustomerID: 5, Amount: 1000})
	if err != nil {
		t.Fatalf("CreateReceivable: %v", err)
	}
	// 部分收款 600
	if _, err := svc.RecordReceipt(c, rec.ID, &model.RecordReceiptRequest{Amount: 600}); err != nil {
		t.Fatalf("RecordReceipt: %v", err)
	}

	// 修改金额从 1000 到 600，Outstanding 重算为 0（零值必须落库）
	newAmt := 600.0
	updated, err := svc.UpdateReceivable(c, rec.ID, &model.UpdateReceivableRequest{Amount: &newAmt})
	if err != nil {
		t.Fatalf("UpdateReceivable: %v", err)
	}
	if updated.Outstanding != 0 || updated.Status != model.FinanceStatusPaid {
		t.Fatalf("更新后状态错误: out=%v status=%v", updated.Outstanding, updated.Status)
	}
	got, _ := svc.GetReceivable(c, rec.ID)
	if got.Outstanding != 0 {
		t.Fatalf("更新后 outstanding 未落库为 0: %v", got.Outstanding)
	}
}

// TestPayablePaymentFlow 验证：应付创建与付款冲销。
func TestPayablePaymentFlow(t *testing.T) {
	db := setupFinanceDB(t)
	db.Create(&model.Supplier{ID: 3, TenantID: 11, Name: "供应商丙", Status: 1})
	svc := newFinanceSvc(db)
	c := testCtx(11, 1)

	p, err := svc.CreatePayable(c, &model.CreatePayableRequest{SupplierID: 3, Amount: 800})
	if err != nil {
		t.Fatalf("CreatePayable: %v", err)
	}
	if p.SupplierName != "供应商丙" || p.Outstanding != 800 {
		t.Fatalf("应付初始错误: %+v", p)
	}
	if _, err := svc.RecordPayment(c, p.ID, &model.RecordPaymentRequest{Amount: 800, Method: model.PayMethodCash}); err != nil {
		t.Fatalf("RecordPayment: %v", err)
	}
	got, _ := svc.GetPayable(c, p.ID)
	if got.Outstanding != 0 || got.Status != model.FinanceStatusPaid {
		t.Fatalf("付款后状态错误: out=%v status=%v", got.Outstanding, got.Status)
	}
}
