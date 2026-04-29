package middleware

import (
	"eagleeye/internal/pkg/logger"
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// PerformanceMonitor 性能监控中间件
func PerformanceMonitor() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()

		c.Next()

		duration := time.Since(start)
		path := c.Request.URL.Path
		method := c.Request.Method
		status := c.Writer.Status()
		clientIP := c.ClientIP()

		// 记录访问日志
		logger.Info("API请求",
			zap.String("method", method),
			zap.String("path", path),
			zap.Int("status", status),
			zap.Int64("duration_ms", duration.Milliseconds()),
			zap.String("client_ip", clientIP),
		)

		// 慢查询告警 (P99红线: 100ms)
		if duration > 100*time.Millisecond {
			logger.Warn("慢请求告警",
				zap.String("method", method),
				zap.String("path", path),
				zap.Int64("duration_ms", duration.Milliseconds()),
				zap.String("client_ip", clientIP),
			)
		}

		// 严重慢查询 (>500ms)
		if duration > 500*time.Millisecond {
			logger.Error("严重慢请求",
				zap.String("method", method),
				zap.String("path", path),
				zap.Int64("duration_ms", duration.Milliseconds()),
				zap.String("client_ip", clientIP),
			)
		}
	}
}
