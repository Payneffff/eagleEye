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
	"github.com/joho/godotenv"
	"go.uber.org/zap"
)

func main() {
	godotenv.Load()

	cfg := config.Load()

	logger.Init()
	defer logger.Sync()

	logger.Info("Starting EagleEye Server...")

	db, err := postgres.NewDB(&cfg.Database)
	if err != nil {
		logger.Fatal("Failed to connect database", zap.Error(err))
	}
	defer db.Close()

	if err := db.AutoMigrate(); err != nil {
		logger.Fatal("Failed to migrate database", zap.Error(err))
	}

	logger.Info("Database connected and migrated")

	daoProvider := dao.NewDAOProvider(db)

	svcProvider := service.NewServiceProvider(daoProvider, cfg)

	gin.SetMode(cfg.Server.Mode)

	e := gin.New()

	r := router.NewRouterWithService(svcProvider, cfg.JWT.Secret)
	r.Register(e)

	srv := &http.Server{
		Addr:    fmt.Sprintf("%s:%d", cfg.Server.Host, cfg.Server.Port),
		Handler: e,
	}

	logger.Info("Server starting", zap.String("addr", srv.Addr))

	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		logger.Fatal("Server failed to start", zap.Error(err))
	}
}
