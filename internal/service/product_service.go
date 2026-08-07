package service

import (
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"whalecloud/go-webapp/internal/context"
	"whalecloud/go-webapp/internal/model"
	"whalecloud/go-webapp/internal/repository"
)

// ProductService 商品业务逻辑（按租户隔离）
type ProductService struct {
	repo          repository.ProductRepository
	skuRepo       repository.ProductSkuRepository
	specRepo      repository.ProductSpecRepository
	categoryRepo  repository.CategoryRepository
	inventoryRepo repository.InventoryRepository
	pwRepo        repository.ProductWarehouseRepository
	warehouseRepo repository.WarehouseRepository
	db            *gorm.DB
}

func NewProductService(
	repo repository.ProductRepository,
	skuRepo repository.ProductSkuRepository,
	specRepo repository.ProductSpecRepository,
	categoryRepo repository.CategoryRepository,
	inventoryRepo repository.InventoryRepository,
	pwRepo repository.ProductWarehouseRepository,
	warehouseRepo repository.WarehouseRepository,
	db *gorm.DB,
) *ProductService {
	return &ProductService{
		repo:          repo,
		skuRepo:       skuRepo,
		specRepo:      specRepo,
		categoryRepo:  categoryRepo,
		inventoryRepo: inventoryRepo,
		pwRepo:        pwRepo,
		warehouseRepo: warehouseRepo,
		db:            db,
	}
}

func (s *ProductService) Create(c *gin.Context, req *model.CreateProductRequest) (*model.Product, error) {
	status := model.ProductStatusOnSale
	if req.Status != nil && *req.Status != "" {
		if !model.ProductStatusValid(*req.Status) {
			return nil, errors.New("商品状态非法")
		}
		status = *req.Status
	}
	now := time.Now()
	var categoryID int64
	if req.CategoryID != nil {
		categoryID = *req.CategoryID
	}
	tid := context.TenantID(c)
	p := &model.Product{
		TenantID:    tid,
		Name:        req.Name,
		CategoryID:  categoryID,
		Brand:       req.Brand,
		Unit:        req.Unit,
		Image:       req.Image,
		Description: req.Description,
		Status:      status,
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	if err := s.repo.Create(c, p); err != nil {
		return nil, err
	}
	// 逐条创建 SKU（解析规格维度/值并落独立表，同时写 JSON 冗余快照）
	for i := range req.Skus {
		if err := s.createSku(c, p, &req.Skus[i]); err != nil {
			return nil, err
		}
	}
	// 显式关联归属仓库（建商品时即选择）
	if err := s.syncWarehouses(c, p.ID, req.WarehouseIDs); err != nil {
		return nil, err
	}
	s.attachCategory(c, p)
	s.attachTotalStock(c, p)
	s.attachSkuCount(c, p)
	s.attachWarehouses(c, p)
	return p, nil
}

// createSku 创建单个 SKU：解析规格 -> 落独立表 -> 写 JSON 快照 -> 入库。
// buildSpecSnapshot 把 SKU 的规格组合写入规格维度/值表（幂等 upsert），并返回冗余快照 JSON。
// createSku 与 updateSku 共用，确保「SKU 选了某规格」会同步沉淀到 SPU 的规格目录。
func (s *ProductService) buildSpecSnapshot(c *gin.Context, tid, productID int64, specs []model.SpecKV) (string, error) {
	snapshot := make([]model.SpecKV, 0, len(specs))
	for _, kv := range specs {
		if kv.Name == "" || kv.Value == "" {
			continue
		}
		spec, err := s.specRepo.UpsertSpec(c, tid, productID, kv.Name)
		if err != nil {
			return "", err
		}
		if _, err := s.specRepo.UpsertValue(c, tid, spec.ID, kv.Value); err != nil {
			return "", err
		}
		snapshot = append(snapshot, model.SpecKV{Name: kv.Name, Value: kv.Value})
	}
	b, err := json.Marshal(snapshot)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

func (s *ProductService) createSku(c *gin.Context, p *model.Product, in *model.CreateSkuInput) error {
	tid := context.TenantID(c)
	if in.SkuCode == "" {
		return errors.New("SKU 编码不能为空")
	}
	exists, err := s.skuRepo.ExistsCode(c, in.SkuCode, 0)
	if err != nil {
		return err
	}
	if exists {
		return fmt.Errorf("SKU 编码 %s 已存在", in.SkuCode)
	}
	// 解析规格维度/值（独立表），同时构建 JSON 冗余快照
	snapJSON, err := s.buildSpecSnapshot(c, tid, p.ID, in.Specs)
	if err != nil {
		return err
	}
	status := in.Status
	if status == "" {
		status = model.ProductStatusOnSale
	}
	if !model.ProductStatusValid(status) {
		status = model.ProductStatusOnSale
	}
	currency := in.Currency
	if currency == "" {
		currency = "CNY"
	}
	sku := &model.ProductSku{
		TenantID:         tid,
		ProductID:        p.ID,
		ProductName:      p.Name,
		SkuCode:          in.SkuCode,
		SpecSnapshot:     snapJSON,
		Price:            in.Price,
		CostPrice:        in.CostPrice,
		Currency:         currency,
		WarningThreshold: in.WarningThreshold,
		Barcode:          in.Barcode,
		Status:           status,
		CreatedAt:        time.Now(),
		UpdatedAt:        time.Now(),
	}
	return s.skuRepo.Create(c, sku)
}

func (s *ProductService) GetByID(c *gin.Context, id int64) (*model.Product, error) {
	p, err := s.repo.GetByID(c, id)
	if err != nil {
		return nil, err
	}
	if p == nil {
		return nil, errors.New("商品不存在")
	}
	s.attachCategory(c, p)
	s.attachTotalStock(c, p)
	s.attachSkuCount(c, p)
	s.attachWarehouses(c, p)
	return p, nil
}

// GetDetail 返回 SPU 详情（含规格维度与 SKU 列表），供详情页使用。
func (s *ProductService) GetDetail(c *gin.Context, id int64) (*model.ProductDetail, error) {
	p, err := s.repo.GetByID(c, id)
	if err != nil {
		return nil, err
	}
	if p == nil {
		return nil, errors.New("商品不存在")
	}
	detail := &model.ProductDetail{Product: *p}
	if specs, e := s.specRepo.ListSpecs(c, id); e == nil {
		s.attachSpecValues(c, specs)
		detail.Specs = specs
	}
	if skus, e := s.skuRepo.ListByProduct(c, id); e == nil {
		detail.Skus = skus
	}
	detail.SkuCount = int64(len(detail.Skus))
	s.attachCategory(c, &detail.Product)
	s.attachTotalStock(c, &detail.Product)
	s.attachWarehouses(c, &detail.Product)
	return detail, nil
}

// attachSpecValues 给每个规格维度附上其取值列表（用于详情展示）。
func (s *ProductService) attachSpecValues(c *gin.Context, specs []model.ProductSpec) {
	for i := range specs {
		if vals, e := s.specRepo.ListValues(c, specs[i].ID); e == nil {
			vs := make([]string, 0, len(vals))
			for _, v := range vals {
				vs = append(vs, v.Value)
			}
			specs[i].Values = vs
		}
	}
}

// DeleteSpec 删除 SPU 的某个规格维度（含其取值）。SKU 上的 SpecSnapshot 为独立副本，不受影响。
func (s *ProductService) DeleteSpec(c *gin.Context, productID, specID int64) error {
	p, err := s.repo.GetByID(c, productID)
	if err != nil {
		return err
	}
	if p == nil {
		return errors.New("商品不存在")
	}
	return s.specRepo.DeleteSpec(c, productID, specID)
}

func (s *ProductService) Update(c *gin.Context, id int64, req *model.UpdateProductRequest) (*model.Product, error) {
	p, err := s.repo.GetByID(c, id)
	if err != nil {
		return nil, err
	}
	if p == nil {
		return nil, errors.New("商品不存在")
	}
	if req.Name != nil {
		p.Name = *req.Name
	}
	if req.CategoryID != nil {
		p.CategoryID = *req.CategoryID
	}
	if req.Brand != nil {
		p.Brand = *req.Brand
	}
	if req.Unit != nil {
		p.Unit = *req.Unit
	}
	if req.Image != nil {
		p.Image = *req.Image
	}
	if req.Description != nil {
		p.Description = *req.Description
	}
	if req.Status != nil {
		if !model.ProductStatusValid(*req.Status) {
			return nil, errors.New("商品状态非法")
		}
		p.Status = *req.Status
	}
	p.UpdatedAt = time.Now()
	if err := s.repo.Update(c, p); err != nil {
		return nil, err
	}
	// 显式关联：传了 warehouseIds 才整体替换（nil 表示不修改关联）
	if req.WarehouseIDs != nil {
		if err := s.syncWarehouses(c, p.ID, *req.WarehouseIDs); err != nil {
			return nil, err
		}
	}
	s.attachCategory(c, p)
	s.attachTotalStock(c, p)
	s.attachSkuCount(c, p)
	s.attachWarehouses(c, p)
	return p, nil
}

// AddSku 给已有 SPU 追加一个 SKU。
func (s *ProductService) AddSku(c *gin.Context, productID int64, in *model.AddSkuInput) (*model.ProductSku, error) {
	p, err := s.repo.GetByID(c, productID)
	if err != nil {
		return nil, err
	}
	if p == nil {
		return nil, errors.New("商品不存在")
	}
	si := &model.CreateSkuInput{
		SkuCode:          in.SkuCode,
		Specs:            in.Specs,
		Price:            in.Price,
		CostPrice:        in.CostPrice,
		Currency:         in.Currency,
		Barcode:          in.Barcode,
		WarningThreshold: in.WarningThreshold,
		Status:           in.Status,
	}
	if err := s.createSku(c, p, si); err != nil {
		return nil, err
	}
	// 返回刚创建的 SKU
	return s.skuRepo.GetByCode(c, in.SkuCode)
}

// UpdateSku 更新 SKU（价格/条码/状态等，规格一般不变）。
func (s *ProductService) UpdateSku(c *gin.Context, skuID int64, in *model.UpdateSkuInput) (*model.ProductSku, error) {
	sku, err := s.skuRepo.GetByID(c, skuID)
	if err != nil {
		return nil, err
	}
	if sku == nil {
		return nil, errors.New("SKU 不存在")
	}
	if in.SkuCode != nil {
		if *in.SkuCode != sku.SkuCode {
			exists, e := s.skuRepo.ExistsCode(c, *in.SkuCode, skuID)
			if e != nil {
				return nil, e
			}
			if exists {
				return nil, fmt.Errorf("SKU 编码 %s 已存在", *in.SkuCode)
			}
		}
		sku.SkuCode = *in.SkuCode
	}
	if in.Price != nil {
		sku.Price = *in.Price
	}
	if in.CostPrice != nil {
		sku.CostPrice = *in.CostPrice
	}
	if in.Currency != nil {
		sku.Currency = *in.Currency
	}
	if in.Barcode != nil {
		sku.Barcode = *in.Barcode
	}
	if in.WarningThreshold != nil {
		sku.WarningThreshold = *in.WarningThreshold
	}
	if in.Status != nil {
		if !model.ProductStatusValid(*in.Status) {
			return nil, errors.New("SKU 状态非法")
		}
		sku.Status = *in.Status
	}
	if in.Specs != nil {
		snap, err := s.buildSpecSnapshot(c, context.TenantID(c), sku.ProductID, in.Specs)
		if err != nil {
			return nil, err
		}
		sku.SpecSnapshot = snap
	}
	sku.UpdatedAt = time.Now()
	if err := s.skuRepo.Update(c, sku); err != nil {
		return nil, err
	}
	return sku, nil
}

// DeleteSku 删除 SKU；要求删除后该 SPU 仍至少保留 1 个 SKU。
func (s *ProductService) DeleteSku(c *gin.Context, skuID int64) error {
	sku, err := s.skuRepo.GetByID(c, skuID)
	if err != nil {
		return err
	}
	if sku == nil {
		return errors.New("SKU 不存在")
	}
	// 仍被订单/采购/盘点引用的 SKU 不可删
	tid := context.TenantID(c)
	var orderCnt, purchaseCnt, stocktakeCnt int64
	s.db.WithContext(c).Model(&model.OrderItem{}).Where("tenant_id = ? AND sku_id = ?", tid, skuID).Count(&orderCnt)
	s.db.WithContext(c).Model(&model.PurchaseOrderItem{}).Where("tenant_id = ? AND sku_id = ?", tid, skuID).Count(&purchaseCnt)
	s.db.WithContext(c).Model(&model.StocktakeItem{}).Where("tenant_id = ? AND sku_id = ?", tid, skuID).Count(&stocktakeCnt)
	if orderCnt > 0 || purchaseCnt > 0 {
		return fmt.Errorf("该 SKU 已用于 %d 笔订单、%d 笔采购单，无法删除", orderCnt, purchaseCnt)
	}
	if stocktakeCnt > 0 {
		return fmt.Errorf("该 SKU 已用于 %d 笔盘点单，无法删除", stocktakeCnt)
	}
	// 库存校验
	var totalStock int64
	s.db.WithContext(c).Model(&model.Inventory{}).
		Where("tenant_id = ? AND sku_id = ?", tid, skuID).
		Select("COALESCE(SUM(quantity + locked_quantity), 0)").Scan(&totalStock)
	if totalStock > 0 {
		return fmt.Errorf("该 SKU 仍有库存 %d 件，请先处理库存后再删除", totalStock)
	}
	// 至少保留 1 个 SKU
	skus, err := s.skuRepo.ListByProduct(c, sku.ProductID)
	if err != nil {
		return err
	}
	if len(skus) <= 1 {
		return errors.New("商品至少需保留 1 个 SKU")
	}
	return s.skuRepo.Delete(c, skuID)
}

// AddSpec 给已有 SPU 新增一个规格维度（含若干取值）。
func (s *ProductService) AddSpec(c *gin.Context, productID int64, in *model.AddSpecInput) (*model.ProductSpec, error) {
	p, err := s.repo.GetByID(c, productID)
	if err != nil {
		return nil, err
	}
	if p == nil {
		return nil, errors.New("商品不存在")
	}
	tid := context.TenantID(c)
	spec, err := s.specRepo.UpsertSpec(c, tid, productID, in.Name)
	if err != nil {
		return nil, err
	}
	for _, v := range in.Values {
		if v == "" {
			continue
		}
		if _, e := s.specRepo.UpsertValue(c, tid, spec.ID, v); e != nil {
			return nil, e
		}
	}
	return spec, nil
}

func (s *ProductService) Delete(c *gin.Context, id int64) error {
	p, err := s.repo.GetByID(c, id)
	if err != nil {
		return err
	}
	if p == nil {
		return errors.New("商品不存在")
	}
	tid := context.TenantID(c)

	// 引用校验：订单 / 采购 / 盘点单（业务历史不可破坏，不能删除）
	var orderCnt, purchaseCnt, stocktakeCnt int64
	s.db.WithContext(c).Model(&model.OrderItem{}).Where("tenant_id = ? AND product_id = ?", tid, id).Count(&orderCnt)
	s.db.WithContext(c).Model(&model.PurchaseOrderItem{}).Where("tenant_id = ? AND product_id = ?", tid, id).Count(&purchaseCnt)
	s.db.WithContext(c).Model(&model.StocktakeItem{}).Where("tenant_id = ? AND product_id = ?", tid, id).Count(&stocktakeCnt)
	if orderCnt > 0 || purchaseCnt > 0 {
		return fmt.Errorf("该商品已用于 %d 笔订单、%d 笔采购单，无法删除", orderCnt, purchaseCnt)
	}
	if stocktakeCnt > 0 {
		return fmt.Errorf("该商品已用于 %d 笔盘点单，无法删除", stocktakeCnt)
	}

	// 库存校验：仍有实物库存不能删
	var totalStock int64
	s.db.WithContext(c).Model(&model.Inventory{}).
		Where("tenant_id = ? AND product_id = ?", tid, id).
		Select("COALESCE(SUM(quantity + locked_quantity), 0)").Scan(&totalStock)
	if totalStock > 0 {
		return fmt.Errorf("该商品仍有库存 %d 件，请先处理库存后再删除", totalStock)
	}

	// 事务内：软删商品 + 级联清理 SKU / 规格 / 规格值 / 仓库关联，避免孤儿数据
	return s.db.WithContext(c).Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("id = ? AND tenant_id = ?", id, tid).Delete(&model.Product{}).Error; err != nil {
			return err
		}
		// 事务内必须复用 tx 句柄，禁止调用非事务的 repo 方法（会另开连接，单连接下死锁）
		if err := s.skuRepo.DeleteByProductTx(tx, c, id); err != nil {
			return err
		}
		if err := s.specRepo.DeleteByProductTx(tx, c, id); err != nil {
			return err
		}
		if err := tx.Where("tenant_id = ? AND product_id = ?", tid, id).Delete(&model.ProductWarehouse{}).Error; err != nil {
			return err
		}
		return nil
	})
}

func (s *ProductService) List(c *gin.Context, query *model.ProductListQuery) ([]model.Product, int64, error) {
	list, total, err := s.repo.List(c, query)
	if err != nil {
		return nil, 0, err
	}
	// 批量附带目录名 + 总库存 + SKU 数，避免 N+1
	s.attachCategories(c, list)
	if len(list) > 0 {
		ids := make([]int64, 0, len(list))
		for _, p := range list {
			ids = append(ids, p.ID)
		}
		sums, err := s.inventoryRepo.SumByProducts(c, ids)
		if err != nil {
			return nil, 0, err
		}
		for i := range list {
			list[i].TotalStock = sums[list[i].ID]
		}
		s.attachSkuCounts(c, list)
		s.attachWarehousesBatch(c, list)
	}
	return list, total, nil
}

// syncWarehouses 校验仓库存在（租户内）后，整体替换商品的仓库关联。
func (s *ProductService) syncWarehouses(c *gin.Context, productID int64, warehouseIDs []int64) error {
	if len(warehouseIDs) == 0 {
		return s.pwRepo.ReplaceForProduct(c, productID, nil)
	}
	whs, err := s.warehouseRepo.ListByIDs(c, warehouseIDs)
	if err != nil {
		return err
	}
	if len(whs) != len(dedupInt64(warehouseIDs)) {
		return errors.New("存在无效的仓库（不属于当前租户）")
	}
	return s.pwRepo.ReplaceForProduct(c, productID, warehouseIDs)
}

// attachWarehouses 为单个商品附带归属仓库 ID 与名称。
func (s *ProductService) attachWarehouses(c *gin.Context, p *model.Product) {
	ids, err := s.pwRepo.ListByProduct(c, p.ID)
	if err != nil || len(ids) == 0 {
		p.WarehouseIDs = []int64{}
		p.WarehouseNames = []string{}
		return
	}
	p.WarehouseIDs = ids
	whs, err := s.warehouseRepo.ListByIDs(c, ids)
	if err != nil {
		p.WarehouseNames = []string{}
		return
	}
	nameByID := make(map[int64]string, len(whs))
	for _, w := range whs {
		nameByID[w.ID] = w.Name
	}
	names := make([]string, 0, len(ids))
	for _, id := range ids {
		if n, ok := nameByID[id]; ok {
			names = append(names, n)
		}
	}
	p.WarehouseNames = names
}

// attachWarehousesBatch 批量附带归属仓库（一次查询仓库名，避免 N+1）。
func (s *ProductService) attachWarehousesBatch(c *gin.Context, list []model.Product) {
	ids := make([]int64, 0, len(list))
	for i := range list {
		ids = append(ids, list[i].ID)
	}
	pwMap, err := s.pwRepo.ListByProducts(c, ids)
	if err != nil || len(pwMap) == 0 {
		for i := range list {
			list[i].WarehouseIDs = []int64{}
			list[i].WarehouseNames = []string{}
		}
		return
	}
	// 收集去重的所有仓库 id
	whSet := make(map[int64]struct{})
	for _, wids := range pwMap {
		for _, wid := range wids {
			whSet[wid] = struct{}{}
		}
	}
	whIDs := make([]int64, 0, len(whSet))
	for wid := range whSet {
		whIDs = append(whIDs, wid)
	}
	whs, err := s.warehouseRepo.ListByIDs(c, whIDs)
	if err != nil {
		for i := range list {
			list[i].WarehouseIDs = pwMap[list[i].ID]
			list[i].WarehouseNames = []string{}
		}
		return
	}
	nameByID := make(map[int64]string, len(whs))
	for _, w := range whs {
		nameByID[w.ID] = w.Name
	}
	for i := range list {
		wids := pwMap[list[i].ID]
		list[i].WarehouseIDs = wids
		names := make([]string, 0, len(wids))
		for _, wid := range wids {
			if n, ok := nameByID[wid]; ok {
				names = append(names, n)
			}
		}
		list[i].WarehouseNames = names
	}
}

// dedupInt64 去重并保持顺序。
func dedupInt64(in []int64) []int64 {
	seen := make(map[int64]struct{}, len(in))
	out := make([]int64, 0, len(in))
	for _, v := range in {
		if v <= 0 {
			continue
		}
		if _, ok := seen[v]; ok {
			continue
		}
		seen[v] = struct{}{}
		out = append(out, v)
	}
	return out
}

// attachCategory 为单个商品附带目录名
func (s *ProductService) attachCategory(c *gin.Context, p *model.Product) {
	if p.CategoryID <= 0 {
		p.CategoryName = "未分类"
		return
	}
	if cat, _ := s.categoryRepo.GetByID(c, p.CategoryID); cat != nil {
		p.CategoryName = cat.Name
	} else {
		p.CategoryName = "未分类"
	}
}

// attachCategories 批量附带目录名
func (s *ProductService) attachCategories(c *gin.Context, list []model.Product) {
	for i := range list {
		s.attachCategory(c, &list[i])
	}
}

// attachTotalStock 为单个商品附带总库存
func (s *ProductService) attachTotalStock(c *gin.Context, p *model.Product) {
	sums, err := s.inventoryRepo.SumByProducts(c, []int64{p.ID})
	if err != nil {
		return
	}
	p.TotalStock = sums[p.ID]
}

// attachSkuCount 为单个商品附带 SKU 数量
func (s *ProductService) attachSkuCount(c *gin.Context, p *model.Product) {
	skus, err := s.skuRepo.ListByProduct(c, p.ID)
	if err != nil {
		p.SkuCount = 0
		return
	}
	p.SkuCount = int64(len(skus))
}

// attachSkuCounts 批量附带 SKU 数量
func (s *ProductService) attachSkuCounts(c *gin.Context, list []model.Product) {
	ids := make([]int64, 0, len(list))
	for i := range list {
		ids = append(ids, list[i].ID)
	}
	counts, err := s.skuRepo.CountByProducts(c, ids)
	if err != nil {
		return
	}
	for i := range list {
		list[i].SkuCount = counts[list[i].ID]
	}
}
