package handler

import (
	"eagleeye/internal/model/dto"
	"eagleeye/internal/model/request"
	"eagleeye/internal/pkg/errorx"
	"eagleeye/internal/pkg/response"
	"eagleeye/internal/service"
	"strconv"

	"github.com/gin-gonic/gin"
)

// DeviceHandler 设备处理器
type DeviceHandler struct {
	deviceService service.DeviceService
}

// NewDeviceHandler 创建设备处理器
func NewDeviceHandler(deviceService service.DeviceService) *DeviceHandler {
	return &DeviceHandler{deviceService: deviceService}
}

// List 设备列表
func (h *DeviceHandler) List(c *gin.Context) {
	var req request.DeviceListRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		response.Error(c, errorx.ErrInvalidParam, "参数错误: "+err.Error())
		return
	}

	devices, total, err := h.deviceService.List(c.Request.Context(), req)
	if err != nil {
		if bizErr, ok := errorx.IsBusinessError(err); ok {
			response.Error(c, bizErr.Code, bizErr.Message)
			return
		}
		response.Error(c, errorx.ErrInternal, "查询失败")
		return
	}

	response.PageSuccess(c, devices, req.Page, req.PageSize, total)
}

// Create 创建设备
func (h *DeviceHandler) Create(c *gin.Context) {
	var req dto.CreateDeviceRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, errorx.ErrInvalidParam, "参数错误: "+err.Error())
		return
	}

	device, err := h.deviceService.Create(c.Request.Context(), &req)
	if err != nil {
		if bizErr, ok := errorx.IsBusinessError(err); ok {
			response.Error(c, bizErr.Code, bizErr.Message)
			return
		}
		response.Error(c, errorx.ErrInternal, "创建失败")
		return
	}

	response.Success(c, device)
}

// Get 获取设备详情
func (h *DeviceHandler) Get(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.Error(c, errorx.ErrInvalidParam, "设备ID格式错误")
		return
	}

	device, err := h.deviceService.GetByID(c.Request.Context(), id)
	if err != nil {
		if bizErr, ok := errorx.IsBusinessError(err); ok {
			response.Error(c, bizErr.Code, bizErr.Message)
			return
		}
		response.Error(c, errorx.ErrInternal, "查询失败")
		return
	}

	response.Success(c, device)
}

// Update 更新设备
func (h *DeviceHandler) Update(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.Error(c, errorx.ErrInvalidParam, "设备ID格式错误")
		return
	}

	var req dto.UpdateDeviceRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, errorx.ErrInvalidParam, "参数错误: "+err.Error())
		return
	}

	device, err := h.deviceService.Update(c.Request.Context(), id, &req)
	if err != nil {
		if bizErr, ok := errorx.IsBusinessError(err); ok {
			response.Error(c, bizErr.Code, bizErr.Message)
			return
		}
		response.Error(c, errorx.ErrInternal, "更新失败")
		return
	}

	response.Success(c, device)
}

// Delete 删除设备
func (h *DeviceHandler) Delete(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.Error(c, errorx.ErrInvalidParam, "设备ID格式错误")
		return
	}

	if err := h.deviceService.Delete(c.Request.Context(), id); err != nil {
		if bizErr, ok := errorx.IsBusinessError(err); ok {
			response.Error(c, bizErr.Code, bizErr.Message)
			return
		}
		response.Error(c, errorx.ErrInternal, "删除失败")
		return
	}

	response.Success(c, nil)
}

// RefreshStatus 刷新设备状态
func (h *DeviceHandler) RefreshStatus(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.Error(c, errorx.ErrInvalidParam, "设备ID格式错误")
		return
	}

	device, err := h.deviceService.RefreshStatus(c.Request.Context(), id)
	if err != nil {
		if bizErr, ok := errorx.IsBusinessError(err); ok {
			response.Error(c, bizErr.Code, bizErr.Message)
			return
		}
		response.Error(c, errorx.ErrInternal, "刷新状态失败")
		return
	}

	response.Success(c, device)
}

// Import 批量导入设备
func (h *DeviceHandler) Import(c *gin.Context) {
	var req struct {
		Devices []dto.CreateDeviceRequest `json:"devices" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, errorx.ErrInvalidParam, "参数错误: "+err.Error())
		return
	}

	results := make([]map[string]interface{}, 0)
	successCount := 0
	for _, d := range req.Devices {
		device, err := h.deviceService.Create(c.Request.Context(), &d)
		if err != nil {
			results = append(results, map[string]interface{}{"success": false, "message": err.Error()})
		} else {
			results = append(results, map[string]interface{}{"success": true, "device": device})
			successCount++
		}
	}

	response.Success(c, gin.H{
		"total":   len(req.Devices),
		"success": successCount,
		"failed":  len(req.Devices) - successCount,
		"details": results,
	})
}
