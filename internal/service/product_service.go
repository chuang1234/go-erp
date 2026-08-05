package service

import (
	"errors"
	"time"

	"github.com/gin-gonic/gin"

	"whalecloud/go-webapp/internal/context"
	"whalecloud/go-webapp/internal/model"
	"whalecloud/go-webapp/internal/repository"
)

// ProductService 商品业务逻辑（按租户隔离）
type ProductService struct {
	repo          repository.ProductRepository
	categoryRepo  repository.CategoryRepository
	inventoryRepo repository.InventoryRepository
	pwRepo        repository.ProductWarehouseRepository
	warehouseRepo repository.WarehouseRepository
}

func NewProductService(
	repo repository.ProductRepository,
	categoryRepo repository.CategoryRepository,
	inventoryRepo repository.InventoryRepository,
	pwRepo repository.ProductWarehouseRepository,
	warehouseRepo repository.WarehouseRepository,
) *ProductService {
	return &ProductService{
		repo:          repo,
		categoryRepo:  categoryRepo,
		inventoryRepo: inventoryRepo,
		pwRepo:        pwRepo,
		warehouseRepo: warehouseRepo,
	}
}

func (s *ProductService) Create(c *gin.Context, req *model.CreateProductRequest) (*model.Product, error) {
	status := req.Status
	if status == 0 {
		status = 1
	}
	now := time.Now()
	var categoryID int64
	if req.CategoryID != nil {
		categoryID = *req.CategoryID
	}
	currency := req.Currency
	if currency == "" {
		currency = "CNY"
	}
	p := &model.Product{
		TenantID:    context.TenantID(c),
		SKU:         req.SKU,
		Name:        req.Name,
		CategoryID:  categoryID,
		Unit:        req.Unit,
		Price:       req.Price,
		Currency:    currency,
		WarningThreshold: req.WarningThreshold,
		Description: req.Description,
		Status:      status,
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	if err := s.repo.Create(c, p); err != nil {
		return nil, err
	}
	// 显式关联归属仓库（建商品时即选择）
	if err := s.syncWarehouses(c, p.ID, req.WarehouseIDs); err != nil {
		return nil, err
	}
	s.attachCategory(c, p)
	s.attachWarehouses(c, p)
	return p, nil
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
	s.attachWarehouses(c, p)
	return p, nil
}

func (s *ProductService) Update(c *gin.Context, id int64, req *model.UpdateProductRequest) (*model.Product, error) {
	p, err := s.repo.GetByID(c, id)
	if err != nil {
		return nil, err
	}
	if p == nil {
		return nil, errors.New("商品不存在")
	}
	if req.SKU != nil {
		p.SKU = *req.SKU
	}
	if req.Name != nil {
		p.Name = *req.Name
	}
	if req.CategoryID != nil {
		p.CategoryID = *req.CategoryID
	}
	if req.Unit != nil {
		p.Unit = *req.Unit
	}
	if req.Price != nil {
		p.Price = *req.Price
	}
	if req.Currency != nil {
		p.Currency = *req.Currency
	}
	if req.WarningThreshold != nil {
		p.WarningThreshold = *req.WarningThreshold
	}
	if req.Description != nil {
		p.Description = *req.Description
	}
	if req.Status != nil {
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
	s.attachWarehouses(c, p)
	return p, nil
}

func (s *ProductService) Delete(c *gin.Context, id int64) error {
	p, err := s.repo.GetByID(c, id)
	if err != nil {
		return err
	}
	if p == nil {
		return errors.New("商品不存在")
	}
	return s.repo.Delete(c, id)
}

func (s *ProductService) List(c *gin.Context, query *model.ListQuery) ([]model.Product, int64, error) {
	page, size := query.Paginate()
	list, total, err := s.repo.List(c, page, size)
	if err != nil {
		return nil, 0, err
	}
	// 批量附带目录名 + 总库存，避免 N+1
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
