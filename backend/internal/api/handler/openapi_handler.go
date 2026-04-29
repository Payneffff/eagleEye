package handler

import (
	"eagleeye/internal/model/request"
	"eagleeye/internal/pkg/errorx"
	"eagleeye/internal/pkg/response"
	"eagleeye/internal/service"
	"strconv"
	"crypto/rand"
	"encoding/hex"

	"github.com/gin-gonic/gin"
)

// OpenAPIHandler 开放接口处理器
type OpenAPIHandler struct {
	deviceService service.DeviceService
	alertService  service.AlertService
}

// NewOpenAPIHandler 创建开放接口处理器
func NewOpenAPIHandler(deviceService service.DeviceService, alertService service.AlertService) *OpenAPIHandler {
	return &OpenAPIHandler{
		deviceService: deviceService,
		alertService:  alertService,
	}
}

// GetToken 获取访问令牌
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

	tokenBytes := make([]byte, 32)
	rand.Read(tokenBytes)
	token := "open_" + hex.EncodeToString(tokenBytes)
	response.Success(c, gin.H{
		"access_token": token,
		"token_type":   "Bearer",
		"expires_in":   86400,
	})
}

// ListDevices 获取设备列表 (开放)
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

// ListAlerts 获取告警列表 (开放)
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

// AckAlert 确认告警 (开放)
func (h *OpenAPIHandler) AckAlert(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)

	if err := h.alertService.Acknowledge(c.Request.Context(), id); err != nil {
		response.Error(c, errorx.ErrInternal, "确认失败")
		return
	}

	response.Success(c, nil)
}
