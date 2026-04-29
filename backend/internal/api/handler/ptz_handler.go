package handler

import (
	"eagleeye/internal/pkg/errorx"
	"eagleeye/internal/pkg/response"
	"eagleeye/internal/service"
	"strconv"

	"github.com/gin-gonic/gin"
)

// PTZHandler 云台控制处理器
type PTZHandler struct {
	ptzService service.PTZService
}

// NewPTZHandler 创建云台处理器
func NewPTZHandler(ptzService service.PTZService) *PTZHandler {
	return &PTZHandler{ptzService: ptzService}
}

// DirectionControl 方向控制
func (h *PTZHandler) DirectionControl(c *gin.Context) {
	channelID, _ := strconv.ParseUint(c.Param("channel_id"), 10, 64)

	var req struct {
	Direction string `json:"direction" binding:"required"`
	Speed     int    `json:"speed"`
	Duration  int    `json:"duration"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, errorx.ErrInvalidParam, "参数错误")
		return
	}

	if err := h.ptzService.DirectionControl(c.Request.Context(), channelID, req.Direction, req.Speed, req.Duration); err != nil {
		response.Error(c, errorx.ErrInternal, "控制失败")
		return
	}

	response.Success(c, nil)
}

// ZoomControl 变焦控制
func (h *PTZHandler) ZoomControl(c *gin.Context) {
	channelID, _ := strconv.ParseUint(c.Param("channel_id"), 10, 64)

	var req struct {
		Action string `json:"action" binding:"required"`
	Speed  int    `json:"speed"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, errorx.ErrInvalidParam, "参数错误")
		return
	}

	if err := h.ptzService.ZoomControl(c.Request.Context(), channelID, req.Action, req.Speed); err != nil {
		response.Error(c, errorx.ErrInternal, "变焦失败")
		return
	}

	response.Success(c, nil)
}

// FocusControl 聚焦控制
func (h *PTZHandler) FocusControl(c *gin.Context) {
	channelID, _ := strconv.ParseUint(c.Param("channel_id"), 10, 64)

	var req struct {
		Action string `json:"action" binding:"required"`
	Speed  int    `json:"speed"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, errorx.ErrInvalidParam, "参数错误")
		return
	}

	if err := h.ptzService.FocusControl(c.Request.Context(), channelID, req.Action, req.Speed); err != nil {
		response.Error(c, errorx.ErrInternal, "聚焦失败")
		return
	}

	response.Success(c, nil)
}

// SetPreset 设置预置位
func (h *PTZHandler) SetPreset(c *gin.Context) {
	channelID, _ := strconv.ParseUint(c.Param("channel_id"), 10, 64)

	var req struct {
		PresetNo   int    `json:"preset_no" binding:"required"`
		PresetName string `json:"preset_name" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, errorx.ErrInvalidParam, "参数错误")
		return
	}

	if err := h.ptzService.SetPreset(c.Request.Context(), channelID, req.PresetNo, req.PresetName); err != nil {
		response.Error(c, errorx.ErrInternal, "设置失败")
		return
	}

	response.Success(c, nil)
}

// CallPreset 调用预置位
func (h *PTZHandler) CallPreset(c *gin.Context) {
	channelID, _ := strconv.ParseUint(c.Param("channel_id"), 10, 64)
	presetNo, _ := strconv.Atoi(c.Param("preset_no"))

	if err := h.ptzService.CallPreset(c.Request.Context(), channelID, presetNo); err != nil {
		response.Error(c, errorx.ErrInternal, "调用失败")
		return
	}

	response.Success(c, nil)
}

// DeletePreset 删除预置位
func (h *PTZHandler) DeletePreset(c *gin.Context) {
	channelID, _ := strconv.ParseUint(c.Param("channel_id"), 10, 64)
	presetNo, _ := strconv.Atoi(c.Param("preset_no"))

	if err := h.ptzService.DeletePreset(c.Request.Context(), channelID, presetNo); err != nil {
		response.Error(c, errorx.ErrInternal, "删除失败")
		return
	}

	response.Success(c, nil)
}

// GetPresets 获取预置位列表
func (h *PTZHandler) GetPresets(c *gin.Context) {
	channelID, _ := strconv.ParseUint(c.Param("channel_id"), 10, 64)

	presets, err := h.ptzService.GetPresets(c.Request.Context(), channelID)
	if err != nil {
		response.Error(c, errorx.ErrInternal, "获取失败")
		return
	}

	response.Success(c, presets)
}
