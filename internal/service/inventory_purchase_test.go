package service_test

import (
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"

	"whalecloud/go-webapp/internal/context"
	"whalecloud/go-webapp/internal/model"
	"whalecloud/go-webapp/internal/repository"
	"whalecloud/go-webapp/internal/service"
)

// setupTestDB 用纯 Go 的 sqlite 内存库（每个测试独立库名）做集成测试，
// 覆盖采购确认幂等、库存调拨原子性这类依赖真实事务的逻辑。
func setupTestDB(t *testing.T) *gorm.DB {
	dsn := "file:" + strings.ReplaceAll(t.Name(), "/", "_") + "?mode=memory&cache=shared"
	db, err := gorm.Open(sqlite.Open(dsn), &gorm.Config{
		Logger: gormlogger.Default.LogMode(gormlogger.Silent),
	})
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	sqlDB, _ := db.DB()
	sqlDB.SetMaxOpenConns(1) // 内存库单连接，保证事务可见性
	if err := db.AutoMigrate(
		&model.Tenant{}, &model.User{}, &model.RefreshToken{},
		&model.Warehouse{}, &model.Customer{}, &model.Category{}, &model.Product{},
		&model.ProductSku{}, &model.ProductSpec{}, &model.ProductSpecValue{},
		&model.ProductWarehouse{}, &model.Inventory{}, &model.InventoryHistory{}, &model.InventoryTransfer{},
		&model.Order{}, &model.OrderItem{}, &model.OrderHistory{},
		&model.Supplier{}, &model.PurchaseOrder{}, &model.PurchaseOrderItem{},
	); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	return db
}

// seedProductWithSku 创建商品并附带一个默认 SKU，返回 sku 的 ID。
func seedProductWithSku(t *testing.T, db *gorm.DB, tenantID, productID int64, skuCode string) int64 {
	t.Helper()
	if err := db.Create(&model.Product{ID: productID, TenantID: tenantID, Name: "P" + skuCode}).Error; err != nil {
		t.Fatalf("create product: %v", err)
	}
	sku := &model.ProductSku{
		TenantID:   tenantID,
		ProductID:  productID,
		SkuCode:    skuCode,
		Status:     model.ProductStatusOnSale,
		Price:      1,
		Currency:   "CNY",
		CreatedAt:  time.Now(),
		UpdatedAt:  time.Now(),
	}
	if err := db.Create(sku).Error; err != nil {
		t.Fatalf("create sku: %v", err)
	}
	return sku.ID
}

func testCtx(tenantID, userID int64) *gin.Context {
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	context.SetCurrentUser(c, &context.CurrentUser{TenantID: tenantID, UserID: userID, Role: "admin"})
	return c
}

// TestPurchaseConfirmIdempotent 验证：重复确认同一采购单，库存只增加一次（幂等）。
func TestPurchaseConfirmIdempotent(t *testing.T) {
	db := setupTestDB(t)
	db.Create(&model.Warehouse{ID: 1, TenantID: 1, Name: "WH-A", Status: 1})
	skuID := seedProductWithSku(t, db, 1, 1, "SKU1")
	db.Create(&model.Inventory{TenantID: 1, WarehouseID: 1, ProductID: 1, SkuID: skuID, Quantity: 0})

	po := &model.PurchaseOrder{
		TenantID: 1, OrderNo: "PO1", WarehouseID: 1, SupplierID: 1,
		Status: model.PurchaseStatusPending, CreatedAt: time.Now(), UpdatedAt: time.Now(),
	}
	items := []model.PurchaseOrderItem{{ProductID: 1, SkuID: skuID, Quantity: 10, UnitPrice: 1, Amount: 10}}
	purchaseRepo := repository.NewPurchaseRepositoryDB(db)
	if err := purchaseRepo.Create(testCtx(1, 1), po, items); err != nil {
		t.Fatalf("create PO: %v", err)
	}

	invRepo := repository.NewInventoryRepositoryDB(db)
	skuRepo := repository.NewProductSkuRepositoryDB(db)
	svc := service.NewPurchaseService(
		purchaseRepo,
		repository.NewSupplierRepositoryDB(db),
		repository.NewWarehouseRepositoryDB(db),
		repository.NewProductRepositoryDB(db),
		skuRepo,
		invRepo,
	)

	// 第一次确认：入库 10
	if _, err := svc.Confirm(testCtx(1, 1), po.ID); err != nil {
		t.Fatalf("first confirm: %v", err)
	}
	inv, _ := invRepo.Get(testCtx(1, 1), 1, skuID, 1)
	if inv == nil || inv.Quantity != 10 {
		t.Fatalf("after first confirm, expected qty 10, got %v", inv)
	}

	// 第二次确认：必须幂等，库存仍 10（不重复加）
	if _, err := svc.Confirm(testCtx(1, 1), po.ID); err != nil {
		t.Fatalf("second confirm should be idempotent: %v", err)
	}
	inv, _ = invRepo.Get(testCtx(1, 1), 1, skuID, 1)
	if inv.Quantity != 10 {
		t.Fatalf("after second confirm, qty must remain 10, got %d", inv.Quantity)
	}
}

// TestPurchaseConfirmAtomicOnFailure 验证：多次确认（模拟并发重试）最终库存不翻倍。
func TestPurchaseConfirmAtomicOnFailure(t *testing.T) {
	db := setupTestDB(t)
	db.Create(&model.Warehouse{ID: 1, TenantID: 1, Name: "WH-A", Status: 1})
	skuID := seedProductWithSku(t, db, 1, 1, "SKU1")
	db.Create(&model.Inventory{TenantID: 1, WarehouseID: 1, ProductID: 1, SkuID: skuID, Quantity: 0})

	po := &model.PurchaseOrder{
		TenantID: 1, OrderNo: "PO2", WarehouseID: 1, SupplierID: 1,
		Status: model.PurchaseStatusPending, CreatedAt: time.Now(), UpdatedAt: time.Now(),
	}
	items := []model.PurchaseOrderItem{{ProductID: 1, SkuID: skuID, Quantity: 5, UnitPrice: 1, Amount: 5}}
	purchaseRepo := repository.NewPurchaseRepositoryDB(db)
	if err := purchaseRepo.Create(testCtx(1, 1), po, items); err != nil {
		t.Fatalf("create PO: %v", err)
	}
	invRepo := repository.NewInventoryRepositoryDB(db)
	skuRepo := repository.NewProductSkuRepositoryDB(db)
	svc := service.NewPurchaseService(
		purchaseRepo,
		repository.NewSupplierRepositoryDB(db),
		repository.NewWarehouseRepositoryDB(db),
		repository.NewProductRepositoryDB(db),
		skuRepo,
		invRepo,
	)

	// 连续确认 3 次（模拟并发重试），最终库存必须等于 5
	for i := 0; i < 3; i++ {
		if _, err := svc.Confirm(testCtx(1, 1), po.ID); err != nil {
			t.Fatalf("confirm #%d: %v", i+1, err)
		}
	}
	inv, _ := invRepo.Get(testCtx(1, 1), 1, skuID, 1)
	if inv.Quantity != 5 {
		t.Fatalf("after 3 confirms, qty must be 5 (no double counting), got %d", inv.Quantity)
	}
}

// TestInventoryTransferAtomic 验证：调拨是原子操作——成功时源减目标加、两笔流水同 refID；
// 失败时（源库存不足）整体回滚，目标仓不变。
func TestInventoryTransferAtomic(t *testing.T) {
	db := setupTestDB(t)
	db.Create(&model.Warehouse{ID: 1, TenantID: 1, Name: "WH-A", Status: 1})
	db.Create(&model.Warehouse{ID: 2, TenantID: 1, Name: "WH-B", Status: 1})
	skuID := seedProductWithSku(t, db, 1, 1, "SKU1")
	db.Create(&model.Inventory{TenantID: 1, WarehouseID: 1, ProductID: 1, SkuID: skuID, Quantity: 100})
	db.Create(&model.Inventory{TenantID: 1, WarehouseID: 2, ProductID: 1, SkuID: skuID, Quantity: 0})

	invRepo := repository.NewInventoryRepositoryDB(db)
	skuRepo := repository.NewProductSkuRepositoryDB(db)
	svc := service.NewInventoryService(invRepo,
		repository.NewWarehouseRepositoryDB(db), repository.NewProductRepositoryDB(db), skuRepo, repository.NewUserRepositoryDB(db))

	// 正常调拨 30：A 100->70，B 0->30
	if err := svc.Transfer(testCtx(1, 1), &model.TransferRequest{
		FromWarehouseID: 1, ToWarehouseID: 2, ProductID: 1, SkuID: skuID, Quantity: 30,
	}); err != nil {
		t.Fatalf("transfer: %v", err)
	}
	a, _ := invRepo.Get(testCtx(1, 1), 1, skuID, 1)
	b, _ := invRepo.Get(testCtx(1, 1), 2, skuID, 1)
	if a.Quantity != 70 || b.Quantity != 30 {
		t.Fatalf("after transfer: A=%d B=%d, want 70/30", a.Quantity, b.Quantity)
	}
	// 两笔流水 refID 相同、refType=transfer
	var hs []model.InventoryHistory
	db.Where("tenant_id = ? AND product_id = ? AND ref_type = ?", 1, 1, model.InvRefTransfer).Find(&hs)
	if len(hs) != 2 {
		t.Fatalf("expected 2 transfer histories, got %d", len(hs))
	}
	if hs[0].RefID != hs[1].RefID {
		t.Fatalf("transfer histories refID mismatch: %d vs %d", hs[0].RefID, hs[1].RefID)
	}

	// 超额调拨（A 仅 70）应整体回滚：A、B 不变
	if err := svc.Transfer(testCtx(1, 1), &model.TransferRequest{
		FromWarehouseID: 1, ToWarehouseID: 2, ProductID: 1, SkuID: skuID, Quantity: 9999,
	}); err == nil {
		t.Fatalf("expected insufficient stock error, got nil")
	}
	a, _ = invRepo.Get(testCtx(1, 1), 1, skuID, 1)
	b, _ = invRepo.Get(testCtx(1, 1), 2, skuID, 1)
	if a.Quantity != 70 || b.Quantity != 30 {
		t.Fatalf("after failed transfer, must rollback: A=%d B=%d, want 70/30", a.Quantity, b.Quantity)
	}
}

// TestInventoryTransferSameWarehouse 验证：源仓与目标仓相同应被拒绝。
func TestInventoryTransferSameWarehouse(t *testing.T) {
	db := setupTestDB(t)
	db.Create(&model.Warehouse{ID: 1, TenantID: 1, Name: "WH-A", Status: 1})
	skuID := seedProductWithSku(t, db, 1, 1, "SKU1")

	invRepo := repository.NewInventoryRepositoryDB(db)
	skuRepo := repository.NewProductSkuRepositoryDB(db)
	svc := service.NewInventoryService(invRepo,
		repository.NewWarehouseRepositoryDB(db), repository.NewProductRepositoryDB(db), skuRepo, repository.NewUserRepositoryDB(db))

	if err := svc.Transfer(testCtx(1, 1), &model.TransferRequest{
		FromWarehouseID: 1, ToWarehouseID: 1, ProductID: 1, SkuID: skuID, Quantity: 10,
	}); err == nil {
		t.Fatalf("expected error for same warehouse transfer")
	}
}
