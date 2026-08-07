package db

import (
	"database/sql"
	"fmt"

	"whalecloud/go-webapp/internal/config"
	"whalecloud/go-webapp/internal/model"

	"gorm.io/driver/mysql"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// Init 根据配置初始化数据库连接并自动迁移表结构。
// driver 为空 / none / memory 时返回 (nil, nil)，上层会退回到内存仓储，
// 方便本地无数据库时直接跑起来。
func Init(cfg *config.DatabaseConfig) (*gorm.DB, error) {
	switch cfg.Driver {
	case "", "none", "memory":
		return nil, nil
	}

	dsn := cfg.DSNString()
	if dsn == "" {
		return nil, fmt.Errorf("数据库配置无效，无法生成连接串: driver=%s", cfg.Driver)
	}

	// MySQL 需要确保目标数据库已存在（GORM 不会自动建库）
	if cfg.Driver == "mysql" {
		if err := ensureMySQLDatabase(cfg); err != nil {
			return nil, err
		}
	}

	var dialector gorm.Dialector
	switch cfg.Driver {
	case "mysql":
		dialector = mysql.Open(dsn)
	case "postgres":
		dialector = postgres.Open(dsn)
	default:
		return nil, fmt.Errorf("不支持的数据库驱动: %s，当前仅支持 mysql / postgres", cfg.Driver)
	}

	conn, err := gorm.Open(dialector, &gorm.Config{
		Logger: logger.Default.LogMode(logger.Warn),
	})
	if err != nil {
		return nil, fmt.Errorf("连接数据库失败: %w", err)
	}

	// 自动迁移：首次运行创建所有表（后续只增量更新，不会删数据）
	if err := conn.AutoMigrate(
		&model.Tenant{},
		&model.User{},
		&model.RefreshToken{},
		&model.Warehouse{},
		&model.Customer{},
		&model.Category{},
		&model.Product{},
		&model.ProductSku{},
		&model.ProductSpec{},
		&model.ProductSpecValue{},
		&model.ProductWarehouse{},
		&model.Inventory{},
		&model.InventoryHistory{},
		&model.InventoryTransfer{},
		&model.Order{},
		&model.OrderItem{},
		&model.OrderHistory{},
		&model.Supplier{},
		&model.PurchaseOrder{},
		&model.PurchaseOrderItem{},
		&model.Receivable{},
		&model.Payable{},
		&model.Receipt{},
		&model.Payment{},
		&model.Stocktake{},
		&model.StocktakeItem{},
	); err != nil {
		return nil, fmt.Errorf("数据库迁移失败: %w", err)
	}

	return conn, nil
}

// ensureMySQLDatabase 连接 MySQL 服务器并创建目标库（若不存在）。
// 这样你无需手动建库，服务起来后会自动CREATE DATABASE IF NOT EXISTS。
func ensureMySQLDatabase(cfg *config.DatabaseConfig) error {
	// 原始密码直连（驱动不做解码），用于建库
	rootDSN := fmt.Sprintf("%s:%s@tcp(%s:%d)/?charset=utf8mb4&parseTime=True&loc=Local",
		cfg.User, cfg.Password, cfg.Host, cfg.Port)

	sqlDB, err := sql.Open("mysql", rootDSN)
	if err != nil {
		return fmt.Errorf("连接 MySQL 服务器失败: %w", err)
	}
	defer sqlDB.Close()

	stmt := fmt.Sprintf(
		"CREATE DATABASE IF NOT EXISTS `%s` CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci",
		cfg.Name,
	)
	if _, err := sqlDB.Exec(stmt); err != nil {
		return fmt.Errorf("创建数据库 %s 失败: %w", cfg.Name, err)
	}
	return nil
}
