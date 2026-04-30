package middleware

import (
	"eagleeye/internal/pkg/errorx"
	"eagleeye/internal/pkg/response"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

func JWTAuth(secret string) gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			response.Error(c, errorx.ErrUnauthorized, "未提供认证信息")
			c.Abort()
			return
		}

		parts := strings.SplitN(authHeader, " ", 2)
		if !(len(parts) == 2 && parts[0] == "Bearer") {
			response.Error(c, errorx.ErrUnauthorized, "认证格式错误")
			c.Abort()
			return
		}

		tokenString := parts[1]
		token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
			if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, jwt.ErrSignatureInvalid
			}
			return []byte(secret), nil
		})

		if err != nil {
			response.Error(c, errorx.ErrTokenInvalid, "Token无效")
			c.Abort()
			return
		}

		claims, ok := token.Claims.(jwt.MapClaims)
		if !ok || !token.Valid {
			response.Error(c, errorx.ErrTokenInvalid, "Token无效")
			c.Abort()
			return
		}

		userIDFloat, ok := claims["user_id"].(float64)
		if !ok {
			response.Error(c, errorx.ErrTokenInvalid, "Token缺少用户信息")
			c.Abort()
			return
		}

		username, ok := claims["username"].(string)
		if !ok {
			response.Error(c, errorx.ErrTokenInvalid, "Token缺少用户名信息")
			c.Abort()
			return
		}

		c.Set("user_id", uint64(userIDFloat))
		c.Set("username", username)
		c.Next()
	}
}
