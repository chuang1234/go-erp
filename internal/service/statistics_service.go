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
}

func NewStatisticsService(db *gorm.DB, inventoryRepo repository.InventoryRepository) *StatisticsService {
	return &StatisticsService{db: db, inventoryRepo: inventoryRepo}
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

	return stats, nil
}

// lowStock 计算库存预警明细。
// 预警规则（仅对在售商品生效）：
//  1. 缺货：可用库存 == 0；
//  2. 低于安全库存：可用库存 < 安全库存阈值（阈值需 > 0）。
func (s *StatisticsService) lowStock(c *gin.Context, tid int64) ([]model.LowStockItem, error) {
	var products []model.Product
	if err := s.db.WithContext(c).Where("tenant_id = ? AND status = ?", tid, 1).Find(&products).Error; err != nil {
		return nil, err
	}
	if len(products) == 0 {
		return []model.LowStockItem{}, nil
	}

	ids := make([]int64, 0, len(products))
	for _, p := range products {
		ids = append(ids, p.ID)
	}
	avail, err := s.inventoryRepo.SumAvailableByProducts(c, ids)
	if err != nil {
		return nil, err
	}

	items := make([]model.LowStockItem, 0, len(products))
	for _, p := range products {
		a := avail[p.ID]
		if p.WarningThreshold > 0 && a < p.WarningThreshold {
			level := "low"
			if a == 0 {
				level = "out"
			}
			items = append(items, model.LowStockItem{
				ProductID:        p.ID,
				Name:             p.Name,
				SKU:              p.SKU,
				AvailableStock:   a,
				WarningThreshold: p.WarningThreshold,
				Level:            level,
			})
		} else if a == 0 {
			items = append(items, model.LowStockItem{
				ProductID:        p.ID,
				Name:             p.Name,
				SKU:              p.SKU,
				AvailableStock:   a,
				WarningThreshold: p.WarningThreshold,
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
