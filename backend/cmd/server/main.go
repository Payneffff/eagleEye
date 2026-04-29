package main

import (
	"eagleeye/internal/config"
	"eagleeye/internal/dao"
	"eagleeye/internal/dao/postgres"
	"eagleeye/internal/api/router"
	"eagleeye/internal/pkg/logger"
	"eagleeye/internal/service"
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
)

func main() {
	// 加载配置
	cfg := config.Load()

	// 初始化日志
	logger.Init()
	defer logger.Sync()

	logger.Info("Starting EagleEye Server...")

	// 连接数据库
	db, err := postgres.NewDB(&cfg.Database)
	if err != nil {
		logger.Fatal("Failed to connect database", "error", err)
	}
	defer db.Close()

	// 自动迁移
	if err := db.AutoMigrate(); err != nil {
		logger.Fatal("Failed to migrate database", "error", err)
	}

	logger.Info("Database connected and migrated")

	// 创建DAO提供者
	daoProvider := dao.NewDAOProvider(db)

	// 创建服务提供者
	svcProvider := service.NewServiceProvider(daoProvider, cfg)

	// 设置Gin模式
	gin.SetMode(cfg.Server.Mode)

	// 创建Gin引擎
	e := gin.New()

	// 注册路由
	r := router.NewRouterWithService(svcProvider, cfg.JWT.Secret)
	r.Register(e)

	// 创建HTTP服务器
	srv := &http.Server{
		Addr:    fmt.Sprintf("%s:%d", cfg.Server.Host, cfg.Server.Port),
		Handler: e,
	}

	logger.Info("Server starting", "addr", srv.Addr)

	// 启动服务器
	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		logger.Fatal("Server failed to start", "error", err)
	}
}
