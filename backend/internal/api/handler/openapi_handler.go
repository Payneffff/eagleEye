package handler

import (
	"eagleeye/internal/model/request"
	"eagleeye/internal/pkg/errorx"
	"eagleeye/internal/pkg/response"
	"eagleeye/internal/service"
	"strconv"
	"crypto/rand"
	"encoding/hex"
	"net/http"
	"os"
	"strings"
	"sync"

	"github.com/gin-gonic/gin"
)

var (
	openAPITokens     = make(map[string]int64)
	openAPITokensLock sync.RWMutex
)

type OpenAPIHandler struct {
	deviceService service.DeviceService
	alertService  service.AlertService
}

func NewOpenAPIHandler(deviceService service.DeviceService, alertService service.AlertService) *OpenAPIHandler {
	return &OpenAPIHandler{
		deviceService: deviceService,
		alertService:  alertService,
	}
}

func (h *OpenAPIHandler) GetToken(c *gin.Context) {
	var req struct {
		AppKey    string `json:"app_key" binding:"required"`
		AppSecret string `json:"app_secret" binding:"required"`
		Scope     string `json:"scope"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, errorx.ErrInvalidParam, "参数错误")
		return
	}

	validKeys := os.Getenv("OPEN_API_KEYS")
	if validKeys == "" {
		response.Error(c, errorx.ErrOpenAPIKeyInvalid, "开放接口未配置")
		return
	}

	matched := false
	for _, pair := range strings.Split(validKeys, ",") {
		parts := strings.SplitN(strings.TrimSpace(pair), ":", 2)
		if len(parts) == 2 && parts[0] == req.AppKey && parts[1] == req.AppSecret {
			matched = true
			break
		}
	}
	if !matched {
		response.Error(c, errorx.ErrOpenAPIKeyInvalid, "API密钥无效")
		return
	}

	tokenBytes := make([]byte, 32)
	rand.Read(tokenBytes)
	token := "open_" + hex.EncodeToString(tokenBytes)

	openAPITokensLock.Lock()
	openAPITokens[token] = 86400
	openAPITokensLock.Unlock()

	response.Success(c, gin.H{
		"access_token": token,
		"token_type":   "Bearer",
		"expires_in":   86400,
	})
}

func OpenAPIAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		auth := c.GetHeader("Authorization")
		if auth == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"code": 401, "message": "缺少认证信息"})
			return
		}

		token := strings.TrimPrefix(auth, "Bearer ")
		if token == auth {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"code": 401, "message": "认证格式错误"})
			return
		}

		openAPITokensLock.RLock()
		_, exists := openAPITokens[token]
		openAPITokensLock.RUnlock()

		if !exists {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"code": 401, "message": "无效的访问令牌"})
			return
		}

		c.Next()
	}
}

func (h *OpenAPIHandler) ListDevices(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))

	devices, total, err := h.deviceService.List(c.Request.Context(), request.DeviceListRequest{
		PageRequest: request.PageRequest{Page: page, PageSize: pageSize},
	})
	if err != nil {
		response.Error(c, errorx.ErrInternal, "查询失败")
		return
	}

	response.PageSuccess(c, devices, page, pageSize, total)
}

func (h *OpenAPIHandler) ListAlerts(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))

	result, err := h.alertService.List(c.Request.Context(), request.AlertListRequest{
		PageRequest: request.PageRequest{Page: page, PageSize: pageSize},
	})
	if err != nil {
		response.Error(c, errorx.ErrInternal, "查询失败")
		return
	}

	response.PageSuccess(c, result.List, page, pageSize, result.Total)
}

func (h *OpenAPIHandler) AckAlert(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.Error(c, errorx.ErrInvalidParam, "无效的ID参数")
		return
	}

	if err := h.alertService.Acknowledge(c.Request.Context(), id); err != nil {
		response.Error(c, errorx.ErrInternal, "确认失败")
		return
	}

	response.Success(c, nil)
}
