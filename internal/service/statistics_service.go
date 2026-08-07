package service

import (
	"sort"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"whalecloud/go-webapp/internal/context"
	"whalecloud/go-webapp/internal/model"
	"whalecloud/go-webapp/internal/repository"
)

// StatisticsService 仪表盘统计（实时聚合，按租户隔离）
type StatisticsService struct {
	db            *gorm.DB
	inventoryRepo repository.InventoryRepository
	productRepo   repository.ProductRepository
}

func NewStatisticsService(db *gorm.DB, inventoryRepo repository.InventoryRepository, productRepo repository.ProductRepository) *StatisticsService {
	return &StatisticsService{db: db, inventoryRepo: inventoryRepo, productRepo: productRepo}
}

// GetDashboard 计算并返回仪表盘真实指标。
// 所有指标均按当前租户范围从数据库实时聚合，无硬编码。
func (s *StatisticsService) GetDashboard(c *gin.Context) (*model.DashboardStats, error) {
	tid := context.TenantID(c)
	now := time.Now()
	monthStart := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location())

	stats := &model.DashboardStats{
		MonthLabel: now.Format("2006年01月"),
	}

	// 基础档案计数
	s.db.Model(&model.Product{}).Where("tenant_id = ?", tid).Count(&stats.ProductTotal)
	s.db.Model(&model.Product{}).Where("tenant_id = ? AND status = ?", tid, 1).Count(&stats.ProductOnSale)
	s.db.Model(&model.Customer{}).Where("tenant_id = ?", tid).Count(&stats.CustomerTotal)
	s.db.Model(&model.Supplier{}).Where("tenant_id = ?", tid).Count(&stats.SupplierTotal)
	s.db.Model(&model.Warehouse{}).Where("tenant_id = ?", tid).Count(&stats.WarehouseTotal)

	// 订单计数
	s.db.Model(&model.Order{}).Where("tenant_id = ?", tid).Count(&stats.OrderTotal)
	s.db.Model(&model.Order{}).
		Where("tenant_id = ? AND status IN ?", tid, []string{
			model.OrderStatusPending, model.OrderStatusPaid, model.OrderStatusShipped,
		}).Count(&stats.OrderProcessing)
	s.db.Model(&model.Order{}).Where("tenant_id = ? AND created_at >= ?", tid, monthStart).Count(&stats.OrderThisMonth)

	// 本月销售额：仅统计已确认/已发货/已完成（不计待确认、取消、退货）
	var sales float64
	s.db.Model(&model.Order{}).
		Where("tenant_id = ? AND created_at >= ? AND status IN ?", tid, monthStart, []string{
			model.OrderStatusPaid, model.OrderStatusShipped, model.OrderStatusCompleted,
		}).Select("COALESCE(SUM(total_amount), 0)").Scan(&sales)
	stats.SalesThisMonth = sales

	// 采购额（仅已入库采购单计入成本）
	var purchaseTotal float64
	s.db.Model(&model.PurchaseOrder{}).
		Where("tenant_id = ? AND status = ?", tid, model.PurchaseStatusCompleted).
		Select("COALESCE(SUM(total_amount), 0)").Scan(&purchaseTotal)
	stats.PurchaseTotal = purchaseTotal

	var purchaseThisMonth float64
	s.db.Model(&model.PurchaseOrder{}).
		Where("tenant_id = ? AND status = ? AND created_at >= ?", tid, model.PurchaseStatusCompleted, monthStart).
		Select("COALESCE(SUM(total_amount), 0)").Scan(&purchaseThisMonth)
	stats.PurchaseThisMonth = purchaseThisMonth

	// 库存预警
	lowItems, err := s.lowStock(c, tid)
	if err != nil {
		return nil, err
	}
	stats.LowStockItems = lowItems
	stats.LowStockCount = int64(len(lowItems))

	// 图表：订单状态分布
	stats.OrderStatusStats = s.orderStatusStats(tid)
	// 图表：各分类商品数量
	stats.CategoryStats = s.categoryStats(tid)
	// 图表：近 6 个月新增客户数
	stats.CustomerTrend = s.customerTrend(tid, now)

	return stats, nil
}

// orderStatusStats 统计订单各状态的数量（饼图数据）。
func (s *StatisticsService) orderStatusStats(tid int64) []model.StatusCount {
	type row struct {
		Status string
		Cnt    int64
	}
	var rows []row
	s.db.Model(&model.Order{}).
		Select("status, COUNT(*) as cnt").
		Where("tenant_id = ?", tid).
		Group("status").
		Scan(&rows)
	out := make([]model.StatusCount, 0, len(rows))
	for _, r := range rows {
		out = append(out, model.StatusCount{Status: r.Status, Count: r.Cnt})
	}
	return out
}

// categoryStats 统计各分类下的商品数量（柱状/饼图数据）。
// 未分类（category_id 为 0 或无对应目录）归入常量键 "uncategorized"，由前端映射为 i18n 文案。
func (s *StatisticsService) categoryStats(tid int64) []model.NameCount {
	type row struct {
		Name string
		Cnt  int64
	}
	var rows []row
	s.db.Model(&model.Product{}).
		Select("COALESCE(categories.name, '') as name, COUNT(*) as cnt").
		Joins("LEFT JOIN categories ON categories.id = products.category_id").
		Where("products.tenant_id = ?", tid).
		Group("COALESCE(categories.name, '')").
		Scan(&rows)
	out := make([]model.NameCount, 0, len(rows))
	for _, r := range rows {
		name := r.Name
		if name == "" {
			name = "uncategorized"
		}
		out = append(out, model.NameCount{Name: name, Count: r.Cnt})
	}
	return out
}

// customerTrend 统计最近 6 个月（含本月）每月新增客户数（折线图数据）。
func (s *StatisticsService) customerTrend(tid int64, now time.Time) []model.MonthCount {
	y, m, _ := now.Date()
	out := make([]model.MonthCount, 0, 6)
	for i := 5; i >= 0; i-- {
		ms := time.Date(y, time.Month(int(m)-i), 1, 0, 0, 0, 0, now.Location())
		me := ms.AddDate(0, 1, 0)
		var cnt int64
		s.db.Model(&model.Customer{}).
			Where("tenant_id = ? AND created_at >= ? AND created_at < ?", tid, ms, me).
			Count(&cnt)
		out = append(out, model.MonthCount{Month: ms.Format("2006-01"), Count: cnt})
	}
	return out
}

// lowStock 计算库存预警明细（按 SKU 维度，安全库存已下沉到 SKU）。
// 预警规则（仅对在售 SKU 生效）：
//  1. 缺货：可用库存 == 0；
//  2. 低于安全库存：可用库存 < 安全库存阈值（阈值需 > 0）。
func (s *StatisticsService) lowStock(c *gin.Context, tid int64) ([]model.LowStockItem, error) {
	var skus []model.ProductSku
	if err := s.db.WithContext(c).Where("tenant_id = ? AND status = ?", tid, model.ProductStatusOnSale).Find(&skus).Error; err != nil {
		return nil, err
	}
	if len(skus) == 0 {
		return []model.LowStockItem{}, nil
	}

	ids := make([]int64, 0, len(skus))
	for _, sku := range skus {
		ids = append(ids, sku.ID)
	}
	avail, err := s.inventoryRepo.SumAvailableBySkus(c, ids)
	if err != nil {
		return nil, err
	}

	// 批量取 SPU 名称
	pids := make([]int64, 0, len(skus))
	for _, sku := range skus {
		pids = append(pids, sku.ProductID)
	}
	pMap := make(map[int64]model.Product)
	if prods, e := s.productRepo.ListByIDs(c, dedupInt64(pids)); e == nil {
		for _, p := range prods {
			pMap[p.ID] = p
		}
	}

	items := make([]model.LowStockItem, 0, len(skus))
	for _, sku := range skus {
		a := avail[sku.ID]
		name := sku.ProductName
		if p, ok := pMap[sku.ProductID]; ok {
			name = p.Name
		}
		if sku.WarningThreshold > 0 && a < sku.WarningThreshold {
			level := "low"
			if a == 0 {
				level = "out"
			}
			items = append(items, model.LowStockItem{
				ProductID:        sku.ProductID,
				SkuID:            sku.ID,
				Name:             name,
				SkuCode:          sku.SkuCode,
				AvailableStock:   a,
				WarningThreshold: sku.WarningThreshold,
				Level:            level,
			})
		} else if a == 0 {
			items = append(items, model.LowStockItem{
				ProductID:        sku.ProductID,
				SkuID:            sku.ID,
				Name:             name,
				SkuCode:          sku.SkuCode,
				AvailableStock:   a,
				WarningThreshold: sku.WarningThreshold,
				Level:            "out",
			})
		}
	}

	// 排序：缺货优先，其次可用库存升序
	sort.Slice(items, func(i, j int) bool {
		if items[i].Level != items[j].Level {
			return items[i].Level == "out"
		}
		return items[i].AvailableStock < items[j].AvailableStock
	})
	if len(items) > 50 {
		items = items[:50]
	}
	return items, nil
}
