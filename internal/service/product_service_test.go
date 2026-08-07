package service_test

import (
	"strings"
	"testing"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"

	"whalecloud/go-webapp/internal/model"
	"whalecloud/go-webapp/internal/repository"
	"whalecloud/go-webapp/internal/service"
)

// setupProductDB 构造含商品及其关联模型的 sqlite 内存库。
func setupProductDB(t *testing.T) *gorm.DB {
	dsn := "file:" + strings.ReplaceAll(t.Name(), "/", "_") + "?mode=memory&cache=shared"
	db, err := gorm.Open(sqlite.Open(dsn), &gorm.Config{Logger: gormlogger.Default.LogMode(gormlogger.Silent)})
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	sqlDB, _ := db.DB()
	sqlDB.SetMaxOpenConns(1)
	if err := db.AutoMigrate(
		&model.Category{},
		&model.Warehouse{},
		&model.Product{},
		&model.ProductSku{},
		&model.ProductSpec{},
		&model.ProductSpecValue{},
		&model.ProductWarehouse{},
		&model.Inventory{},
		&model.OrderItem{},
		&model.PurchaseOrderItem{},
		&model.StocktakeItem{},
	); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	return db
}

func newProductSvc(db *gorm.DB) *service.ProductService {
	return service.NewProductService(
		repository.NewProductRepositoryDB(db),
		repository.NewProductSkuRepositoryDB(db),
		repository.NewProductSpecRepositoryDB(db),
		repository.NewCategoryRepositoryDB(db),
		repository.NewInventoryRepositoryDB(db),
		repository.NewProductWarehouseRepositoryDB(db),
		repository.NewWarehouseRepositoryDB(db),
		db,
	)
}

// TestProductDeleteReferencedByOrder 验证：被订单引用的商品不能删除。
func TestProductDeleteReferencedByOrder(t *testing.T) {
	db := setupProductDB(t)
	svc := newProductSvc(db)
	c := testCtx(11, 1)

	p, err := svc.Create(c, &model.CreateProductRequest{Name: "商品A"})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	// 订单明细引用该商品
	db.Create(&model.OrderItem{TenantID: 11, ProductID: p.ID, Quantity: 2})

	if err := svc.Delete(c, p.ID); err == nil {
		t.Fatalf("被订单引用的商品应拒绝删除")
	}
	// 确认未被删除
	if got, _ := svc.GetByID(c, p.ID); got == nil {
		t.Fatalf("商品不应被删除")
	}
}

// TestProductDeleteReferencedByPurchase 验证：被采购单引用的商品不能删除。
func TestProductDeleteReferencedByPurchase(t *testing.T) {
	db := setupProductDB(t)
	svc := newProductSvc(db)
	c := testCtx(11, 1)

	p, err := svc.Create(c, &model.CreateProductRequest{Name: "商品B"})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	db.Create(&model.PurchaseOrderItem{TenantID: 11, ProductID: p.ID, Quantity: 3})

	if err := svc.Delete(c, p.ID); err == nil {
		t.Fatalf("被采购单引用的商品应拒绝删除")
	}
}

// TestProductDeleteWithStock 验证：仍有实物库存的商品不能删除。
func TestProductDeleteWithStock(t *testing.T) {
	db := setupProductDB(t)
	svc := newProductSvc(db)
	c := testCtx(11, 1)

	db.Create(&model.Warehouse{ID: 1, TenantID: 11, Name: "仓库1"})
	p, err := svc.Create(c, &model.CreateProductRequest{Name: "商品C"})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	db.Create(&model.Inventory{TenantID: 11, WarehouseID: 1, ProductID: p.ID, Quantity: 5, LockedQuantity: 1})

	if err := svc.Delete(c, p.ID); err == nil {
		t.Fatalf("有库存的商品应拒绝删除")
	}
}

// TestProductDeleteSuccessCleansLinks 验证：无引用无库存的商品可删除，并清理仓库关联。
func TestProductDeleteSuccessCleansLinks(t *testing.T) {
	db := setupProductDB(t)
	svc := newProductSvc(db)
	c := testCtx(11, 1)

	db.Create(&model.Warehouse{ID: 1, TenantID: 11, Name: "仓库1"})
	p, err := svc.Create(c, &model.CreateProductRequest{Name: "商品D", WarehouseIDs: []int64{1}})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	var pwCnt int64
	db.Model(&model.ProductWarehouse{}).Where("tenant_id = ? AND product_id = ?", 11, p.ID).Count(&pwCnt)
	if pwCnt != 1 {
		t.Fatalf("应创建 1 条仓库关联, got=%d", pwCnt)
	}

	if err := svc.Delete(c, p.ID); err != nil {
		t.Fatalf("无引用无库存应删除成功: %v", err)
	}
	// 商品已软删
	if got, _ := svc.GetByID(c, p.ID); got != nil {
		t.Fatalf("商品应被软删")
	}
	// 仓库关联已清理
	db.Model(&model.ProductWarehouse{}).Where("tenant_id = ? AND product_id = ?", 11, p.ID).Count(&pwCnt)
	if pwCnt != 0 {
		t.Fatalf("仓库关联应被清理, got=%d", pwCnt)
	}
}

// TestProductCreateInactiveStatus 验证：status 为字符串枚举后，可创建下架(off_shelf)商品，不传则默认在售(on_sale)。
func TestProductCreateInactiveStatus(t *testing.T) {
	db := setupProductDB(t)
	svc := newProductSvc(db)
	c := testCtx(11, 1)

	off := model.ProductStatusOffShelf
	p, err := svc.Create(c, &model.CreateProductRequest{Name: "下架商品", Status: &off})
	if err != nil {
		t.Fatalf("创建下架商品失败: %v", err)
	}
	if p.Status != model.ProductStatusOffShelf {
		t.Fatalf("下架商品 status 应为 off_shelf, got=%s", p.Status)
	}

	// 不传 status 应默认为在售(on_sale)
	p2, err := svc.Create(c, &model.CreateProductRequest{Name: "默认商品"})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if p2.Status != model.ProductStatusOnSale {
		t.Fatalf("默认 status 应为 on_sale, got=%s", p2.Status)
	}
}

// TestCategoryDeleteReferencedByProduct 验证：仍关联商品的目录不能删除。
func TestCategoryDeleteReferencedByProduct(t *testing.T) {
	db := setupProductDB(t)
	catSvc := service.NewCategoryService(repository.NewCategoryRepositoryDB(db), db)
	prodSvc := newProductSvc(db)
	c := testCtx(11, 1)

	cat, err := catSvc.Create(c, &model.CreateCategoryRequest{Name: "分类X"})
	if err != nil {
		t.Fatalf("CreateCategory: %v", err)
	}
	// 商品挂在该分类下
	if _, err := prodSvc.Create(c, &model.CreateProductRequest{Name: "商品E", CategoryID: &cat.ID}); err != nil {
		t.Fatalf("CreateProduct: %v", err)
	}
	if err := catSvc.Delete(c, cat.ID); err == nil {
		t.Fatalf("关联商品的目录应拒绝删除")
	}
}
