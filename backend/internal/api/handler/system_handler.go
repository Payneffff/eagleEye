package handler

import (
	"eagleeye/internal/model/dto"
	"eagleeye/internal/pkg/errorx"
	"eagleeye/internal/pkg/response"
	"eagleeye/internal/service"
	"strconv"

	"github.com/gin-gonic/gin"
)

// SystemHandler 系统管理处理器
type SystemHandler struct {
	systemService service.SystemService
}

// NewSystemHandler 创建系统管理处理器
func NewSystemHandler(systemService service.SystemService) *SystemHandler {
	return &SystemHandler{systemService: systemService}
}

// GetConfig 获取系统配置
func (h *SystemHandler) GetConfig(c *gin.Context) {
	config, err := h.systemService.GetConfig(c.Request.Context())
	if err != nil {
		response.Error(c, errorx.ErrInternal, "获取配置失败")
		return
	}

	response.Success(c, config)
}

// UpdateConfig 更新系统配置
func (h *SystemHandler) UpdateConfig(c *gin.Context) {
	var req dto.SystemConfigRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, errorx.ErrInvalidParam, "参数错误")
		return
	}

	if err := h.systemService.UpdateConfig(c.Request.Context(), &req); err != nil {
		response.Error(c, errorx.ErrInternal, "更新配置失败")
		return
	}

	response.Success(c, nil)
}

// GetLogs 获取操作日志
func (h *SystemHandler) GetLogs(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	username := c.Query("username")
	operationType := c.Query("operation_type")

	logs, total, err := h.systemService.GetLogs(c.Request.Context(), page, pageSize, username, operationType)
	if err != nil {
		response.Error(c, errorx.ErrInternal, "获取日志失败")
		return
	}

	response.PageSuccess(c, logs, page, pageSize, total)
}

// GetServiceStatus 获取服务状态
func (h *SystemHandler) GetServiceStatus(c *gin.Context) {
	services := h.systemService.GetServiceStatus()
	response.Success(c, gin.H{"services": services})
}

// GetResources 获取服务器资源
func (h *SystemHandler) GetResources(c *gin.Context) {
	resources := h.systemService.GetServerResources()
	response.Success(c, resources)
}

// ExportLogs 导出操作日志
func (h *SystemHandler) ExportLogs(c *gin.Context) {
	username := c.Query("username")
	operationType := c.Query("operation_type")
	startTime := c.Query("start_time")
	endTime := c.Query("end_time")

	logs, err := h.systemService.ExportLogs(c.Request.Context(), username, operationType, startTime, endTime)
	if err != nil {
		response.Error(c, errorx.ErrInternal, "导出日志失败")
		return
	}

	c.Header("Content-Type", "application/json")
	c.Header("Content-Disposition", "attachment; filename=operation_logs.json")
	c.JSON(200, logs)
}

// GetDicts 获取所有字典
func (h *SystemHandler) GetDicts(c *gin.Context) {
	dicts, err := h.systemService.GetDicts(c.Request.Context())
	if err != nil {
		response.Error(c, errorx.ErrInternal, "获取字典失败")
		return
	}
	response.Success(c, dicts)
}

// GetDictsByType 按类型获取字典
func (h *SystemHandler) GetDictsByType(c *gin.Context) {
	dictType := c.Param("type")
	dicts, err := h.systemService.GetDictsByType(c.Request.Context(), dictType)
	if err != nil {
		response.Error(c, errorx.ErrInternal, "获取字典失败")
		return
	}
	response.Success(c, dicts)
}
