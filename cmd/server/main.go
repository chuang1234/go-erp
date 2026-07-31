package main

import (
	"flag"
	"fmt"
	"os"

	"whalecloud/go-webapp/internal/config"
	"whalecloud/go-webapp/internal/db"
	"whalecloud/go-webapp/internal/router"
	"whalecloud/go-webapp/pkg/logger"
	"gorm.io/gorm"
)

func main() {
	// 命令行参数
	configPath := flag.String("config", "configs/config.yaml", "配置文件路径")
	flag.Parse()

	// 加载配置
	cfg, err := config.Load(*configPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "加载配置失败: %v\n", err)
		os.Exit(1)
	}

	// 设置日志级别
	logger.SetLevel(cfg.Log.Level)
	logger.Info("配置加载完成: mode=%s, port=%d", cfg.Server.Mode, cfg.Server.Port)

	// 初始化数据库（driver 为空/none/memory 时返回 nil，使用内存仓储）
	var gdb *gorm.DB
	if cfg.Database.Driver != "" && cfg.Database.Driver != "none" && cfg.Database.Driver != "memory" {
		var err error
		gdb, err = db.Init(&cfg.Database)
		if err != nil {
			fmt.Fprintf(os.Stderr, "数据库初始化失败: %v\n", err)
			os.Exit(1)
		}
		logger.Info("数据库连接成功: driver=%s dbname=%s", cfg.Database.Driver, cfg.Database.Name)
	}

	// 初始化路由（传入完整配置以读取 JWT 设置）
	r := router.NewRouter(cfg, gdb)

	// 启动服务
	addr := fmt.Sprintf(":%d", cfg.Server.Port)
	logger.Info("服务启动: http://localhost%s", addr)
	if err := r.Engine().Run(addr); err != nil {
		logger.Error("服务启动失败: %v", err)
		os.Exit(1)
	}
}
