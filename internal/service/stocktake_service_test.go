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

// setupStocktakeDB 构造含盘点/库存模型的 sqlite 内存库。
func setupStocktakeDB(t *testing.T) *gorm.DB {
	dsn := "file:" + strings.ReplaceAll(t.Name(), "/", "_") + "?mode=memory&cache=shared"
	db, err := gorm.Open(sqlite.Open(dsn), &gorm.Config{Logger: gormlogger.Default.LogMode(gormlogger.Silent)})
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	sqlDB, _ := db.DB()
	sqlDB.SetMaxOpenConns(1)
	if err := db.AutoMigrate(
		&model.Warehouse{}, &model.Product{},
		&model.ProductSku{}, &model.ProductSpec{}, &model.ProductSpecValue{},
		&model.Inventory{}, &model.InventoryHistory{},
		&model.Stocktake{}, &model.StocktakeItem{},
	); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	return db
}

func newStocktakeSvc(db *gorm.DB) *service.StocktakeService {
	return service.NewStocktakeService(
		repository.NewStocktakeRepos(db),
		repository.NewInventoryRepositoryDB(db),
		repository.NewProductRepositoryDB(db),
		repository.NewProductSkuRepositoryDB(db),
		repository.NewWarehouseRepositoryDB(db),
		db,
	)
}

// seedStocktakeBase 建仓库 + 两个商品（各一个 SKU）+ 库存（P1 可用100，P2 可用50/锁定10），
// 返回两个 SKU 的 ID。
func seedStocktakeBase(t *testing.T, db *gorm.DB) (skuID1, skuID2 int64) {
	t.Helper()
	db.Create(&model.Warehouse{ID: 1, TenantID: 7, Name: "主仓", Status: 1})
	db.Create(&model.Product{ID: 1, TenantID: 7, Name: "商品一", Unit: "PIECE"})
	db.Create(&model.Product{ID: 2, TenantID: 7, Name: "商品二", Unit: "BOX"})
	now := time.Now()
	sku1 := &model.ProductSku{TenantID: 7, ProductID: 1, SkuCode: "SKU1", Status: model.ProductStatusOnSale, CreatedAt: now, UpdatedAt: now}
	sku2 := &model.ProductSku{TenantID: 7, ProductID: 2, SkuCode: "SKU2", Status: model.ProductStatusOnSale, CreatedAt: now, UpdatedAt: now}
	if err := db.Create(sku1).Error; err != nil {
		t.Fatalf("create sku1: %v", err)
	}
	if err := db.Create(sku2).Error; err != nil {
		t.Fatalf("create sku2: %v", err)
	}
	db.Create(&model.Inventory{TenantID: 7, WarehouseID: 1, ProductID: 1, SkuID: sku1.ID, Quantity: 100})
	db.Create(&model.Inventory{TenantID: 7, WarehouseID: 1, ProductID: 2, SkuID: sku2.ID, Quantity: 50, LockedQuantity: 10})
	return sku1.ID, sku2.ID
}

// TestStocktakeSnapshotAndComplete 验证：建单生成账面快照（含锁定量）→ 录实盘 → 完成后库存被校正、流水落库。
func TestStocktakeSnapshotAndComplete(t *testing.T) {
	db := setupStocktakeDB(t)
	seedStocktakeBase(t, db)
	svc := newStocktakeSvc(db)
	c := testCtx(7, 1)

	detail, err := svc.Create(c, &model.CreateStocktakeRequest{WarehouseID: 1, Remark: "月末全盘"})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if detail.Status != model.StocktakeStatusDraft || detail.TotalItems != 2 {
		t.Fatalf("建单状态错误: status=%s total=%d", detail.Status, detail.TotalItems)
	}
	if detail.WarehouseName != "主仓" || detail.Code == "" {
		t.Fatalf("表头快照错误: warehouse=%q code=%q", detail.WarehouseName, detail.Code)
	}

	book := map[int64]int64{}
	itemID := map[int64]int64{}
	for _, it := range detail.Items {
		book[it.ProductID] = it.BookQty
		itemID[it.ProductID] = it.ID
	}
	// 账面 = 可用 + 锁定：P2 应为 60 而非 50
	if book[1] != 100 || book[2] != 60 {
		t.Fatalf("账面快照错误: p1=%d p2=%d（P2 应含锁定量）", book[1], book[2])
	}

	// P1 盘亏 5（实盘 95），P2 盘盈 3（实盘 63）
	if _, err := svc.RecordItem(c, detail.ID, itemID[1], &model.RecordStocktakeItemRequest{PhysicalQty: 95}); err != nil {
		t.Fatalf("RecordItem p1: %v", err)
	}
	mid, err := svc.Get(c, detail.ID)
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	if mid.Status != model.StocktakeStatusCounting {
		t.Fatalf("录入后应转 counting，实际 %s", mid.Status)
	}
	if mid.CountedItems != 1 {
		t.Fatalf("已盘条数应为 1，实际 %d", mid.CountedItems)
	}

	// 未盘完不允许完成
	if _, err := svc.Complete(c, detail.ID); err == nil {
		t.Fatal("还有未盘明细时 Complete 应该报错")
	}

	if _, err := svc.RecordItem(c, detail.ID, itemID[2], &model.RecordStocktakeItemRequest{PhysicalQty: 63}); err != nil {
		t.Fatalf("RecordItem p2: %v", err)
	}

	done, err := svc.Complete(c, detail.ID)
	if err != nil {
		t.Fatalf("Complete: %v", err)
	}
	if done.Status != model.StocktakeStatusCompleted {
		t.Fatalf("完成后状态错误: %s", done.Status)
	}
	if done.LossQty != 5 || done.ProfitQty != 3 {
		t.Fatalf("盘盈盘亏统计错误: profit=%d loss=%d", done.ProfitQty, done.LossQty)
	}
	if done.CompletedAt == nil {
		t.Fatal("完成时间未写入")
	}

	// 库存校正：P1 可用 95；P2 可用 53（锁定 10 不动，总量 63）
	var inv1, inv2 model.Inventory
	db.Where("tenant_id = ? AND warehouse_id = ? AND product_id = ?", 7, 1, 1).First(&inv1)
	db.Where("tenant_id = ? AND warehouse_id = ? AND product_id = ?", 7, 1, 2).First(&inv2)
	if inv1.Quantity != 95 {
		t.Fatalf("P1 库存未校正: %d", inv1.Quantity)
	}
	if inv2.Quantity != 53 || inv2.LockedQuantity != 10 {
		t.Fatalf("P2 库存校正错误: qty=%d locked=%d", inv2.Quantity, inv2.LockedQuantity)
	}

	// 流水：两条 adjust
	var hist []model.InventoryHistory
	db.Where("tenant_id = ? AND change_type = ?", 7, model.InvChangeAdjust).Find(&hist)
	if len(hist) != 2 {
		t.Fatalf("应写入 2 条盘点流水，实际 %d", len(hist))
	}
	for _, h := range hist {
		if h.RefType != model.InvRefAdjust || h.RefID != done.ID {
			t.Fatalf("流水关联错误: refType=%s refID=%d", h.RefType, h.RefID)
		}
	}

	// 幂等：重复完成应报错，且库存不再变化
	if _, err := svc.Complete(c, detail.ID); err == nil {
		t.Fatal("重复完成应报错")
	}
	db.Where("tenant_id = ? AND warehouse_id = ? AND product_id = ?", 7, 1, 1).First(&inv1)
	if inv1.Quantity != 95 {
		t.Fatalf("重复完成后库存被二次修改: %d", inv1.Quantity)
	}
}

// TestStocktakeRejectBelowLocked 验证：实盘数小于已锁定库存时拒绝完成，且不产生任何库存变动。
func TestStocktakeRejectBelowLocked(t *testing.T) {
	db := setupStocktakeDB(t)
	_, sku2 := seedStocktakeBase(t, db)
	svc := newStocktakeSvc(db)
	c := testCtx(7, 1)

	detail, err := svc.Create(c, &model.CreateStocktakeRequest{WarehouseID: 1, SkuIDs: []int64{sku2}})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if len(detail.Items) != 1 || detail.Items[0].ProductID != 2 {
		t.Fatalf("抽盘明细错误: %+v", detail.Items)
	}
	// P2 锁定 10，实盘只有 8 → 不允许
	if _, err := svc.RecordItem(c, detail.ID, detail.Items[0].ID, &model.RecordStocktakeItemRequest{PhysicalQty: 8}); err != nil {
		t.Fatalf("RecordItem: %v", err)
	}
	if _, err := svc.Complete(c, detail.ID); err == nil {
		t.Fatal("实盘数小于锁定量时应拒绝完成")
	}

	var inv model.Inventory
	db.Where("tenant_id = ? AND warehouse_id = ? AND product_id = ?", 7, 1, 2).First(&inv)
	if inv.Quantity != 50 || inv.LockedQuantity != 10 {
		t.Fatalf("失败事务应整体回滚，实际 qty=%d locked=%d", inv.Quantity, inv.LockedQuantity)
	}
	var cnt int64
	db.Model(&model.InventoryHistory{}).Where("tenant_id = ?", 7).Count(&cnt)
	if cnt != 0 {
		t.Fatalf("失败事务不应写流水，实际 %d 条", cnt)
	}
}

// TestStocktakeCancelAndTenantIsolation 验证：取消不动库存；跨租户不可见。
func TestStocktakeCancelAndTenantIsolation(t *testing.T) {
	db := setupStocktakeDB(t)
	sku1, _ := seedStocktakeBase(t, db)
	svc := newStocktakeSvc(db)
	c := testCtx(7, 1)

	detail, err := svc.Create(c, &model.CreateStocktakeRequest{WarehouseID: 1, SkuIDs: []int64{sku1}})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if _, err := svc.RecordItem(c, detail.ID, detail.Items[0].ID, &model.RecordStocktakeItemRequest{PhysicalQty: 1}); err != nil {
		t.Fatalf("RecordItem: %v", err)
	}
	st, err := svc.Cancel(c, detail.ID)
	if err != nil {
		t.Fatalf("Cancel: %v", err)
	}
	if st.Status != model.StocktakeStatusCancelled {
		t.Fatalf("取消后状态错误: %s", st.Status)
	}
	var inv model.Inventory
	db.Where("tenant_id = ? AND warehouse_id = ? AND product_id = ?", 7, 1, 1).First(&inv)
	if inv.Quantity != 100 {
		t.Fatalf("取消不应改动库存，实际 %d", inv.Quantity)
	}
	// 取消后不可再录入
	if _, err := svc.RecordItem(c, detail.ID, detail.Items[0].ID, &model.RecordStocktakeItemRequest{PhysicalQty: 2}); err == nil {
		t.Fatal("已取消的单据不应允许录入")
	}

	// 跨租户不可见
	other := testCtx(8, 2)
	got, err := svc.Get(other, detail.ID)
	if err != nil {
		t.Fatalf("Get(other tenant): %v", err)
	}
	if got != nil {
		t.Fatal("跨租户不应读到盘点单")
	}
}
