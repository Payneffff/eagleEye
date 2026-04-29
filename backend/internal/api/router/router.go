package router

import (
	"eagleeye/internal/api/handler"
	"eagleeye/internal/api/middleware"
	"eagleeye/internal/service"

	"github.com/gin-gonic/gin"
)

// Router 路由器
type Router struct {
	authHandler   *handler.AuthHandler
	userHandler   *handler.UserHandler
	deviceHandler *handler.DeviceHandler
	jwtSecret     string
}

// NewRouter 创建路由器
func NewRouter(
	authHandler *handler.AuthHandler,
	userHandler *handler.UserHandler,
	deviceHandler *handler.DeviceHandler,
	jwtSecret string,
) *Router {
	return &Router{
		authHandler:   authHandler,
		userHandler:   userHandler,
		deviceHandler: deviceHandler,
		jwtSecret:     jwtSecret,
	}
}

// Register 注册路由
func (r *Router) Register(e *gin.Engine) {
	// 全局中间件
	e.Use(middleware.RequestID())
	e.Use(middleware.PerformanceMonitor())
	e.Use(middleware.ErrorHandler())

	// 健康检查
	e.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	// API路由组
	api := e.Group("/api/v1")
	{
		// 认证路由 (公开)
		auth := api.Group("/auth")
		{
			auth.POST("/login", r.authHandler.Login)
			auth.POST("/logout", r.authHandler.Logout)
			auth.GET("/me", r.authHandler.GetCurrentUser)
		}

		// 需要认证的路由
		authorized := api.Group("")
		authorized.Use(middleware.JWTAuth(r.jwtSecret))
		{
			// 用户管理
			users := authorized.Group("/users")
			{
				users.GET("", r.userHandler.List)
				users.POST("", r.userHandler.Create)
				users.GET("/:id", r.userHandler.Get)
				users.PUT("/:id", r.userHandler.Update)
				users.DELETE("/:id", r.userHandler.Delete)
				users.POST("/:id/reset-password", r.userHandler.ResetPassword)
			}

			// 设备管理
			devices := authorized.Group("/devices")
			{
				devices.GET("", r.deviceHandler.List)
				devices.POST("", r.deviceHandler.Create)
				devices.GET("/:id", r.deviceHandler.Get)
				devices.PUT("/:id", r.deviceHandler.Update)
				devices.DELETE("/:id", r.deviceHandler.Delete)
			}
		}
	}
}

// NewRouterWithService 从ServiceProvider创建路由器
func NewRouterWithService(svcProvider service.ServiceProvider, jwtSecret string) *Router {
	authHandler := handler.NewAuthHandler(svcProvider.UserService())
	userHandler := handler.NewUserHandler(svcProvider.UserService())
	deviceHandler := handler.NewDeviceHandler(svcProvider.DeviceService())

	return NewRouter(authHandler, userHandler, deviceHandler, jwtSecret)
}
