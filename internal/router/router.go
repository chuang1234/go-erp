package router

import (
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"whalecloud/go-webapp/internal/config"
	"whalecloud/go-webapp/internal/handler"
	"whalecloud/go-webapp/internal/middleware"
	"whalecloud/go-webapp/internal/model"
	"whalecloud/go-webapp/internal/nlq"
	"whalecloud/go-webapp/internal/repository"
	"whalecloud/go-webapp/internal/service"
	"whalecloud/go-webapp/pkg/logger"
)

// Router 路由管理器
type Router struct {
	engine *gin.Engine
}

// NewRouter 创建路由（依赖注入在此完成）。
// cfg 提供 JWT 密钥与令牌有效期；db 为 GORM 连接实例（本项目使用真实数据库）。
func NewRouter(cfg *config.Config, db *gorm.DB) *Router {
	gin.SetMode(cfg.Server.Mode)
	engine := gin.New()

	// --- 中间件 ---
	engine.Use(middleware.Recovery())
	engine.Use(middleware.CORS())
	engine.Use(logger.GinLogger())

	// --- 依赖注入：仓储（全部基于 GORM） ---
	userRepo := repository.NewUserRepositoryDB(db)
	tenantRepo := repository.NewTenantRepositoryDB(db)
	refreshRepo := repository.NewRefreshTokenRepositoryDB(db)
	warehouseRepo := repository.NewWarehouseRepositoryDB(db)
	productRepo := repository.NewProductRepositoryDB(db)
	skuRepo := repository.NewProductSkuRepositoryDB(db)
	specRepo := repository.NewProductSpecRepositoryDB(db)
	orderRepo := repository.NewOrderRepositoryDB(db)
	categoryRepo := repository.NewCategoryRepositoryDB(db)
	inventoryRepo := repository.NewInventoryRepositoryDB(db)
	customerRepo := repository.NewCustomerRepositoryDB(db)
	supplierRepo := repository.NewSupplierRepositoryDB(db)
	purchaseRepo := repository.NewPurchaseRepositoryDB(db)
	pwRepo := repository.NewProductWarehouseRepositoryDB(db)
	financeRepo := repository.NewFinanceRepositoryDB(db)
	stocktakeRepo := repository.NewStocktakeRepos(db)

	// --- 依赖注入：服务 ---
	authSvc := service.NewAuthService(userRepo, tenantRepo, refreshRepo,
		cfg.JWT.Secret, cfg.JWT.AccessExp, cfg.JWT.RefreshExp)
	userSvc := service.NewUserService(userRepo)
	warehouseSvc := service.NewWarehouseService(warehouseRepo)
	categorySvc := service.NewCategoryService(categoryRepo, db)
	inventorySvc := service.NewInventoryService(inventoryRepo, warehouseRepo, productRepo, skuRepo, userRepo)
	customerSvc := service.NewCustomerService(customerRepo)
	supplierSvc := service.NewSupplierService(supplierRepo)
	purchaseSvc := service.NewPurchaseService(purchaseRepo, supplierRepo, warehouseRepo, productRepo, skuRepo, inventoryRepo)
	productSvc := service.NewProductService(productRepo, skuRepo, specRepo, categoryRepo, inventoryRepo, pwRepo, warehouseRepo, db)
	orderSvc := service.NewOrderService(orderRepo, productRepo, skuRepo, warehouseRepo, inventoryRepo, customerRepo, db)
	statSvc := service.NewStatisticsService(db, inventoryRepo, productRepo)
	financeSvc := service.NewFinanceService(financeRepo, customerRepo, supplierRepo, orderRepo, purchaseRepo, db)
	stocktakeSvc := service.NewStocktakeService(stocktakeRepo, inventoryRepo, productRepo, skuRepo, warehouseRepo, db)

	// --- 依赖注入：处理器 ---
	authHandler := handler.NewAuthHandler(authSvc)
	userHandler := handler.NewUserHandler(userSvc)
	warehouseHandler := handler.NewWarehouseHandler(warehouseSvc)
	categoryHandler := handler.NewCategoryHandler(categorySvc)
	inventoryHandler := handler.NewInventoryHandler(inventorySvc)
	productHandler := handler.NewProductHandler(productSvc)
	orderHandler := handler.NewOrderHandler(orderSvc)
	customerHandler := handler.NewCustomerHandler(customerSvc)
	supplierHandler := handler.NewSupplierHandler(supplierSvc)
	purchaseHandler := handler.NewPurchaseHandler(purchaseSvc)
	statHandler := handler.NewStatisticsHandler(statSvc)
	financeHandler := handler.NewFinanceHandler(financeSvc)
	stocktakeHandler := handler.NewStocktakeHandler(stocktakeSvc)

	// 智能问数（NLQ）：自然语言 → 只读模板查询 → 模型汇总
	// 大模型客户端可配置为本地 Ollama 或云端 OpenAI 兼容（DeepSeek / 通义千问 / 等），
	// 通过 config.yaml 的 llm 段（或旧版 ollama 段）选择；可配置 fallback 自动降级。
	var nlqHandler *nlq.Handler
	if cfg.NLQ.Enabled {
		llmClient, llmEnabled, llmErr := nlq.NewLLMClient(cfg)
		if llmErr != nil {
			logger.Error("[router] 构造大模型客户端失败: %v", llmErr)
		}
		if llmClient != nil && llmEnabled {
			nlqSvc := nlq.NewService(llmClient, db, cfg.NLQ)
			nlqHandler = nlq.NewHandler(nlqSvc)
		}
	}

	// --- 注册路由 ---
	registerRoutes(engine, cfg.JWT.Secret,
		authHandler, userHandler, warehouseHandler, categoryHandler, inventoryHandler, productHandler, orderHandler, customerHandler, supplierHandler, purchaseHandler, statHandler, nlqHandler, financeHandler, stocktakeHandler)

	return &Router{engine: engine}
}

// registerRoutes 注册所有 API 路由
func registerRoutes(
	r *gin.Engine,
	secret string,
	authHandler *handler.AuthHandler,
	userHandler *handler.UserHandler,
	warehouseHandler *handler.WarehouseHandler,
	categoryHandler *handler.CategoryHandler,
	inventoryHandler *handler.InventoryHandler,
	productHandler *handler.ProductHandler,
	orderHandler *handler.OrderHandler,
	customerHandler *handler.CustomerHandler,
	supplierHandler *handler.SupplierHandler,
	purchaseHandler *handler.PurchaseHandler,
	statHandler *handler.StatisticsHandler,
	nlqHandler *nlq.Handler,
	financeHandler *handler.FinanceHandler,
	stocktakeHandler *handler.StocktakeHandler,
) {
	// 健康检查
	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	v1 := r.Group("/api/v1")

	// ---------- 公开认证接口（无需登录） ----------
	auth := v1.Group("/auth")
	{
		auth.POST("/register", authHandler.Register) // 一步注册租户 + 管理员
		auth.POST("/login", authHandler.Login)
		auth.POST("/refresh", authHandler.Refresh)
	}

	// ---------- 受保护接口（需登录，统一挂鉴权中间件） ----------
	protected := v1.Group("")
	protected.Use(middleware.AuthMiddleware(secret))
	{
		// 个人信息与令牌维护（任意登录用户）
		pa := protected.Group("/auth")
		{
			pa.POST("/logout", authHandler.Logout)
			pa.GET("/me", authHandler.Me)
			pa.PUT("/profile", authHandler.Profile)
			pa.PUT("/password", authHandler.ChangePassword)
		}

		// 用户管理：仅租户管理员
		users := protected.Group("/users")
		users.Use(middleware.RequireRole(model.RoleAdmin))
		{
			users.POST("", userHandler.Create)
			users.GET("", userHandler.List)
			users.GET("/:id", userHandler.GetByID)
			users.PUT("/:id", userHandler.Update)
			users.DELETE("/:id", userHandler.Delete)
		}

		// 仓库：管理员 / 经理
		warehouses := protected.Group("/warehouses")
		warehouses.Use(middleware.RequireRole(model.RoleAdmin, model.RoleManager))
		{
			warehouses.POST("", warehouseHandler.Create)
			warehouses.GET("", warehouseHandler.List)
			warehouses.GET("/:id", warehouseHandler.GetByID)
			warehouses.PUT("/:id", warehouseHandler.Update)
			warehouses.DELETE("/:id", warehouseHandler.Delete)
		}

		// 商品目录：管理员 / 经理
		categories := protected.Group("/categories")
		categories.Use(middleware.RequireRole(model.RoleAdmin, model.RoleManager))
		{
			categories.POST("", categoryHandler.Create)
			categories.GET("", categoryHandler.List)
			categories.GET("/:id", categoryHandler.GetByID)
			categories.PUT("/:id", categoryHandler.Update)
			categories.DELETE("/:id", categoryHandler.Delete)
		}

		// 库存与库存流水：管理员 / 经理
		inventories := protected.Group("/inventories")
		inventories.Use(middleware.RequireRole(model.RoleAdmin, model.RoleManager))
		{
			inventories.POST("/stock-in", inventoryHandler.StockIn)         // 入库 / 调整
			inventories.POST("/transfer", inventoryHandler.Transfer)        // 库存调拨（跨仓库，原子操作）
			inventories.GET("", inventoryHandler.List)                      // 库存列表
			inventories.GET("/history", inventoryHandler.History)           // 库存流水
			inventories.GET("/transfers", inventoryHandler.TransferHistory) // 调拨历史
		}

		// 商品：管理员 / 经理
		products := protected.Group("/products")
		products.Use(middleware.RequireRole(model.RoleAdmin, model.RoleManager))
		{
			products.POST("", productHandler.Create)
			products.GET("", productHandler.List)
			products.GET("/:id", productHandler.GetByID)
			products.GET("/:id/detail", productHandler.GetDetail)
			products.PUT("/:id", productHandler.Update)
			products.DELETE("/:id", productHandler.Delete)
			products.POST("/:id/skus", productHandler.AddSku)
			products.POST("/:id/specs", productHandler.AddSpec)
			products.DELETE("/:id/specs/:specId", productHandler.DeleteSpec)
			products.PUT("/skus/:skuId", productHandler.UpdateSku)
			products.DELETE("/skus/:skuId", productHandler.DeleteSku)
		}

		// 订单：管理员 / 经理 / 员工（员工可下单）
		orders := protected.Group("/orders")
		orders.Use(middleware.RequireRole(model.RoleAdmin, model.RoleManager, model.RoleStaff))
		{
			orders.POST("", orderHandler.Create)
			orders.GET("", orderHandler.List)
			orders.GET("/:id", orderHandler.GetByID)
			orders.PUT("/:id/status", orderHandler.UpdateStatus)
			orders.DELETE("/:id", orderHandler.Delete)
		}

		// 订单修改历史（审计日志）：管理员 / 经理 / 员工
		orderHistory := protected.Group("/order-history")
		orderHistory.Use(middleware.RequireRole(model.RoleAdmin, model.RoleManager, model.RoleStaff))
		{
			orderHistory.GET("", orderHandler.History)
		}

		// 客户：管理员 / 经理
		customers := protected.Group("/customers")
		customers.Use(middleware.RequireRole(model.RoleAdmin, model.RoleManager))
		{
			customers.POST("", customerHandler.Create)
			customers.GET("", customerHandler.List)
			customers.GET("/:id", customerHandler.GetByID)
			customers.PUT("/:id", customerHandler.Update)
			customers.DELETE("/:id", customerHandler.Delete)
		}

		// 供应商：管理员 / 经理
		suppliers := protected.Group("/suppliers")
		suppliers.Use(middleware.RequireRole(model.RoleAdmin, model.RoleManager))
		{
			suppliers.POST("", supplierHandler.Create)
			suppliers.GET("", supplierHandler.List)
			suppliers.GET("/:id", supplierHandler.GetByID)
			suppliers.PUT("/:id", supplierHandler.Update)
			suppliers.DELETE("/:id", supplierHandler.Delete)
		}

		// 采购单：管理员 / 经理（确认入库、取消等）
		purchases := protected.Group("/purchase-orders")
		purchases.Use(middleware.RequireRole(model.RoleAdmin, model.RoleManager))
		{
			purchases.POST("", purchaseHandler.Create)
			purchases.GET("", purchaseHandler.List)
			purchases.GET("/:id", purchaseHandler.GetByID)
			purchases.POST("/:id/confirm", purchaseHandler.Confirm) // 确认入库（增库存 + 写采购流水）
			purchases.PUT("/:id/status", purchaseHandler.UpdateStatus)
			purchases.DELETE("/:id", purchaseHandler.Delete)
		}

		// 财务管理：管理员 / 经理（应收应付、收付款、报表导出）
		finance := protected.Group("/finance")
		finance.Use(middleware.RequireRole(model.RoleAdmin, model.RoleManager))
		{
			finance.GET("/summary", financeHandler.Summary)
			// 应收账款
			finance.GET("/receivables", financeHandler.ListReceivables)
			finance.GET("/receivables/export", financeHandler.ExportReceivables)
			finance.POST("/receivables", financeHandler.CreateReceivable)
			finance.GET("/receivables/:id", financeHandler.GetReceivable)
			finance.PUT("/receivables/:id", financeHandler.UpdateReceivable)
			finance.DELETE("/receivables/:id", financeHandler.DeleteReceivable)
			finance.POST("/receivables/:id/receipt", financeHandler.RecordReceivableReceipt)
			finance.POST("/receivables/:id/mark-paid", financeHandler.MarkReceivablePaid)
			// 应付账款
			finance.GET("/payables", financeHandler.ListPayables)
			finance.GET("/payables/export", financeHandler.ExportPayables)
			finance.POST("/payables", financeHandler.CreatePayable)
			finance.GET("/payables/:id", financeHandler.GetPayable)
			finance.PUT("/payables/:id", financeHandler.UpdatePayable)
			finance.DELETE("/payables/:id", financeHandler.DeletePayable)
			finance.POST("/payables/:id/payment", financeHandler.RecordPayablePayment)
			finance.POST("/payables/:id/mark-paid", financeHandler.MarkPayablePaid)
			// 收付款记录
			finance.GET("/receipts", financeHandler.ListReceipts)
			finance.GET("/payments", financeHandler.ListPayments)
			// 从订单 / 采购单同步生成
			finance.POST("/sync/receivables", financeHandler.SyncReceivables)
			finance.POST("/sync/payables", financeHandler.SyncPayables)
		}

		// 库存盘点：管理员 / 经理（建单、录实盘、完成校正库存、差异表导出）
		stocktake := protected.Group("/stocktakes")
		stocktake.Use(middleware.RequireRole(model.RoleAdmin, model.RoleManager))
		{
			stocktake.GET("", stocktakeHandler.List)
			stocktake.POST("", stocktakeHandler.Create)
			stocktake.GET("/summary", stocktakeHandler.Summary)
			stocktake.GET("/:id", stocktakeHandler.Get)
			stocktake.DELETE("/:id", stocktakeHandler.Delete)
			stocktake.GET("/:id/export", stocktakeHandler.Export)
			stocktake.GET("/:id/items", stocktakeHandler.ListItems)
			stocktake.POST("/:id/items", stocktakeHandler.AddItem)
			stocktake.PUT("/:id/items", stocktakeHandler.BatchRecord)
			stocktake.PUT("/:id/items/:itemId", stocktakeHandler.RecordItem)
			stocktake.POST("/:id/complete", stocktakeHandler.Complete)
			stocktake.POST("/:id/cancel", stocktakeHandler.Cancel)
		}

		// 仪表盘统计：任意登录用户可见（老板/经理/员工都能看经营概览）
		dashboard := protected.Group("/dashboard")
		{
			dashboard.GET("", statHandler.Dashboard)
		}

		// 智能问数（NLQ）：任意登录用户可见（只读 + 租户隔离，模型仅选择预置模板）
		if nlqHandler != nil {
			nlqGroup := protected.Group("/nlq")
			nlqGroup.POST("", nlqHandler.Ask)
		}
	}
}

// Engine 返回 Gin 引擎
func (r *Router) Engine() *gin.Engine {
	return r.engine
}
