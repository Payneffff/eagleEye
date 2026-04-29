package middleware

import (
	"eagleeye/internal/pkg/errorx"
	"eagleeye/internal/pkg/logger"
	"eagleeye/internal/pkg/response"
	"fmt"
	"runtime/debug"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// ErrorHandler 全局错误处理中间件
func ErrorHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if err := recover(); err != nil {
				// 记录panic日志
				logger.Error("panic recovered",
					zap.String("error", fmt.Sprintf("%v", err)),
					zap.String("path", c.Request.URL.Path),
					zap.String("method", c.Request.Method),
					zap.String("stack", string(debug.Stack())),
				)
				response.Error(c, errorx.ErrInternal, "服务器内部错误")
				c.Abort()
			}
		}()

		c.Next()

		// 处理业务错误
		if len(c.Errors) > 0 {
			err := c.Errors.Last().Err

			if bizErr, ok := errorx.IsBusinessError(err); ok {
				// 业务错误，返回定义的错误码
				response.Error(c, bizErr.Code, bizErr.Message)
			} else {
				// 非业务错误，记录日志并返回通用错误
				logger.Error("request error",
					zap.String("error", err.Error()),
					zap.String("path", c.Request.URL.Path),
				)
				response.Error(c, errorx.ErrInternal, "服务器内部错误")
			}
		}
	}
}
