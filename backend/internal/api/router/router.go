package router

import (
	"eagleeye/internal/api/handler"
	"eagleeye/internal/api/middleware"
	"eagleeye/internal/service"
	"net/http"
	"os"
	"strings"

	"github.com/gin-gonic/gin"
)

// Router 路由器
type Router struct {
	authHandler     *handler.AuthHandler
	userHandler     *handler.UserHandler
	roleHandler     *handler.RoleHandler
	deptHandler     *handler.DeptHandler
	deviceHandler   *handler.DeviceHandler
	channelHandler  *handler.ChannelHandler
	aiConfigHandler *handler.AIConfigHandler
	alertHandler    *handler.AlertHandler
	ptzHandler      *handler.PTZHandler
	streamHandler   *handler.StreamHandler
	statsHandler    *handler.StatisticsHandler
	systemHandler   *handler.SystemHandler
	wsHandler       *handler.WebSocketHandler
	openapiHandler  *handler.OpenAPIHandler
	jwtSecret       string
}

// NewRouter 创建路由器
func NewRouter(
	authHandler *handler.AuthHandler,
	userHandler *handler.UserHandler,
	roleHandler *handler.RoleHandler,
	deptHandler *handler.DeptHandler,
	deviceHandler *handler.DeviceHandler,
	channelHandler *handler.ChannelHandler,
	aiConfigHandler *handler.AIConfigHandler,
	alertHandler *handler.AlertHandler,
	ptzHandler *handler.PTZHandler,
	streamHandler *handler.StreamHandler,
	statsHandler *handler.StatisticsHandler,
	systemHandler *handler.SystemHandler,
	wsHandler *handler.WebSocketHandler,
	openapiHandler *handler.OpenAPIHandler,
	jwtSecret string,
) *Router {
	return &Router{
		authHandler:     authHandler,
		userHandler:     userHandler,
		roleHandler:     roleHandler,
		deptHandler:     deptHandler,
		deviceHandler:   deviceHandler,
		channelHandler:  channelHandler,
		aiConfigHandler: aiConfigHandler,
		alertHandler:    alertHandler,
		ptzHandler:      ptzHandler,
		streamHandler:   streamHandler,
		statsHandler:    statsHandler,
		systemHandler:   systemHandler,
		wsHandler:       wsHandler,
		openapiHandler:  openapiHandler,
		jwtSecret:       jwtSecret,
	}
}

// Register 注册所有路由
func (r *Router) Register(e *gin.Engine) {
	e.Use(middleware.RequestID())
	e.Use(middleware.PerformanceMonitor())
	e.Use(middleware.ErrorHandler())
	e.Use(corsMiddleware())

	e.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	api := e.Group("/api/v1")
	{
		auth := api.Group("/auth")
		{
			auth.POST("/login", r.authHandler.Login)
		}

		authorized := api.Group("")
		authorized.Use(middleware.JWTAuth(r.jwtSecret))
		{
			authProtected := authorized.Group("/auth")
			{
				authProtected.POST("/logout", r.authHandler.Logout)
				authProtected.GET("/me", r.authHandler.GetCurrentUser)
				authProtected.PUT("/password", r.authHandler.UpdatePassword)
				authProtected.POST("/refresh", r.authHandler.RefreshToken)
			}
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

			// 角色权限
			roles := authorized.Group("/roles")
			{
				roles.GET("", r.roleHandler.List)
				roles.POST("", r.roleHandler.Create)
				roles.GET("/:id", r.roleHandler.Get)
				roles.PUT("/:id", r.roleHandler.Update)
				roles.DELETE("/:id", r.roleHandler.Delete)
				roles.PUT("/:id/permissions", r.roleHandler.AssignPermissions)
			}
			authorized.GET("/permissions/tree", r.roleHandler.GetPermissionTree)

			// 部门管理
			depts := authorized.Group("/depts")
			{
				depts.GET("/tree", r.deptHandler.GetTree)
				depts.GET("/:id", r.deptHandler.Get)
				depts.GET("/:id/members", r.deptHandler.GetMembers)
				depts.POST("", r.deptHandler.Create)
				depts.PUT("/:id", r.deptHandler.Update)
				depts.DELETE("/:id", r.deptHandler.Delete)
			}

			// 设备管理
			devices := authorized.Group("/devices")
			{
				devices.GET("", r.deviceHandler.List)
				devices.POST("", r.deviceHandler.Create)
				devices.GET("/:id", r.deviceHandler.Get)
				devices.PUT("/:id", r.deviceHandler.Update)
				devices.DELETE("/:id", r.deviceHandler.Delete)
				devices.POST("/:id/refresh-status", r.deviceHandler.RefreshStatus)
				devices.GET("/:id/channels", r.channelHandler.ListByDevice)
				devices.POST("/import", r.deviceHandler.Import)
			}

			// 通道管理
			channels := authorized.Group("/channels")
			{
				channels.GET("", r.channelHandler.List)
				channels.PUT("/:id", r.channelHandler.Update)
				channels.GET("/:id/ai-config", r.aiConfigHandler.Get)
				channels.PUT("/:id/ai-config", r.aiConfigHandler.Save)
				channels.GET("/:id/stream-url", r.streamHandler.GetStreamURL)
				channels.POST("/:id/record/start", r.streamHandler.StartRecord)
				channels.POST("/:id/record/stop", r.streamHandler.StopRecord)
				channels.POST("/:id/snapshot", r.streamHandler.Snapshot)
				channels.GET("/:id/recordings", r.streamHandler.GetRecordings)

				channels.POST("/:id/ptz/direction", r.ptzHandler.DirectionControl)
				channels.POST("/:id/ptz/zoom", r.ptzHandler.ZoomControl)
				channels.POST("/:id/ptz/focus", r.ptzHandler.FocusControl)
				channels.POST("/:id/ptz/presets", r.ptzHandler.SetPreset)
				channels.GET("/:id/ptz/presets", r.ptzHandler.GetPresets)
				channels.POST("/:id/ptz/presets/:preset_no/call", r.ptzHandler.CallPreset)
				channels.DELETE("/:id/ptz/presets/:preset_no", r.ptzHandler.DeletePreset)
			}

			// AI配置
			authorized.GET("/ai-config", r.aiConfigHandler.List)
			authorized.POST("/ai-config/batch", r.aiConfigHandler.BatchUpdate)
			authorized.GET("/ai-config/detect-types", r.aiConfigHandler.GetDetectTypes)
			authorized.POST("/ai-config/detect-types", r.aiConfigHandler.CreateDetectType)
			authorized.PUT("/ai-config/detect-types/:id", r.aiConfigHandler.UpdateDetectType)
			authorized.DELETE("/ai-config/detect-types/:id", r.aiConfigHandler.DeleteDetectType)

			// AI模型管理
			aiModels := authorized.Group("/ai-models")
			{
				aiModels.GET("", r.aiConfigHandler.ListModels)
				aiModels.POST("", r.aiConfigHandler.CreateModel)
				aiModels.GET("/:id", r.aiConfigHandler.GetModel)
				aiModels.PUT("/:id", r.aiConfigHandler.UpdateModel)
				aiModels.DELETE("/:id", r.aiConfigHandler.DeleteModel)
				aiModels.PUT("/:id/set-default", r.aiConfigHandler.SetDefaultModel)
			}

			// 告警规则
			alertRules := authorized.Group("/alert-rules")
			{
				alertRules.GET("", r.alertHandler.ListRules)
				alertRules.POST("", r.alertHandler.CreateRule)
				alertRules.PUT("/:id", r.alertHandler.UpdateRule)
				alertRules.DELETE("/:id", r.alertHandler.DeleteRule)
				alertRules.PATCH("/:id/status", r.alertHandler.ToggleRuleStatus)
			}

			// 告警记录
			alerts := authorized.Group("/alerts")
			{
				alerts.GET("", r.alertHandler.List)
				alerts.GET("/:id", r.alertHandler.Get)
				alerts.POST("/:id/ack", r.alertHandler.Ack)
				alerts.POST("/:id/handle", r.alertHandler.Handle)
				alerts.POST("/batch-handle", r.alertHandler.BatchHandle)
				alerts.GET("/statistics", r.alertHandler.Statistics)
			}

			// 统计
			stats := authorized.Group("/statistics")
			{
				stats.GET("/dashboard", r.statsHandler.Dashboard)
				stats.GET("/detection", r.statsHandler.Detection)
				stats.GET("/device-online", r.statsHandler.DeviceOnlineRate)
			}

			// 系统管理
			sys := authorized.Group("/system")
			{
				sys.GET("/config", r.systemHandler.GetConfig)
				sys.PUT("/config", r.systemHandler.UpdateConfig)
				sys.GET("/logs", r.systemHandler.GetLogs)
				sys.GET("/logs/export", r.systemHandler.ExportLogs)
				sys.GET("/services/status", r.systemHandler.GetServiceStatus)
				sys.GET("/resources", r.systemHandler.GetResources)
				sys.GET("/dicts", r.systemHandler.GetDicts)
				sys.GET("/dicts/:type", r.systemHandler.GetDictsByType)
			}
		}

		// 开放接口 (无需JWT)
		open := api.Group("/open")
		{
			open.POST("/auth/token", r.openapiHandler.GetToken)
			open.GET("/devices", handler.OpenAPIAuth(), r.openapiHandler.ListDevices)
			open.GET("/alerts", handler.OpenAPIAuth(), r.openapiHandler.ListAlerts)
			open.POST("/alerts/:id/ack", handler.OpenAPIAuth(), r.openapiHandler.AckAlert)
		}
	}

	// WebSocket
	e.GET("/ws", r.wsHandler.HandleWebSocket)
}

// NewRouterWithService 从ServiceProvider创建完整路由器
func NewRouterWithService(svcProvider service.ServiceProvider, jwtSecret string) *Router {
	return NewRouter(
		handler.NewAuthHandler(svcProvider.UserService()),
		handler.NewUserHandler(svcProvider.UserService()),
		handler.NewRoleHandler(svcProvider.RoleService()),
		handler.NewDeptHandler(svcProvider.DeptService()),
		handler.NewDeviceHandler(svcProvider.DeviceService()),
		handler.NewChannelHandler(svcProvider.ChannelService()),
		handler.NewAIConfigHandler(svcProvider.AIConfigService()),
		handler.NewAlertHandler(svcProvider.AlertService(), svcProvider.AlertRuleService()),
		handler.NewPTZHandler(svcProvider.PTZService()),
		handler.NewStreamHandler(svcProvider.StreamService()),
		handler.NewStatisticsHandler(svcProvider.StatisticsService()),
		handler.NewSystemHandler(svcProvider.SystemService()),
		handler.NewWebSocketHandler(),
		handler.NewOpenAPIHandler(svcProvider.DeviceService(), svcProvider.AlertService()),
		jwtSecret,
	)
}

func corsMiddleware() gin.HandlerFunc {
	allowedOrigins := os.Getenv("CORS_ORIGINS")
	origins := []string{}
	if allowedOrigins != "" {
		origins = strings.Split(allowedOrigins, ",")
	}

	return func(c *gin.Context) {
		origin := c.GetHeader("Origin")
		allowed := false

		if len(origins) == 0 {
			allowed = true
		} else {
			for _, o := range origins {
				if strings.TrimSpace(o) == origin {
					allowed = true
					break
				}
			}
		}

		if allowed && origin != "" {
			c.Header("Access-Control-Allow-Origin", origin)
			c.Header("Access-Control-Allow-Credentials", "true")
		}
		c.Header("Access-Control-Allow-Methods", "GET,POST,PUT,DELETE,PATCH,OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Content-Type,Authorization,X-Request-ID")
		c.Header("Access-Control-Max-Age", "86400")

		if c.Request.Method == http.MethodOptions {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}

		c.Next()
	}
}
