package handler

import (
	"eagleeye/internal/pkg/errorx"
	"eagleeye/internal/pkg/response"
	"eagleeye/internal/service"
	"strconv"

	"github.com/gin-gonic/gin"
)

type PTZHandler struct {
	ptzService service.PTZService
}

func NewPTZHandler(ptzService service.PTZService) *PTZHandler {
	return &PTZHandler{ptzService: ptzService}
}

func parseChannelID(c *gin.Context) (uint64, bool) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.Error(c, errorx.ErrInvalidParam, "无效的通道ID参数")
		return 0, false
	}
	return id, true
}

func (h *PTZHandler) DirectionControl(c *gin.Context) {
	channelID, ok := parseChannelID(c)
	if !ok {
		return
	}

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

func (h *PTZHandler) ZoomControl(c *gin.Context) {
	channelID, ok := parseChannelID(c)
	if !ok {
		return
	}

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

func (h *PTZHandler) FocusControl(c *gin.Context) {
	channelID, ok := parseChannelID(c)
	if !ok {
		return
	}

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

func (h *PTZHandler) SetPreset(c *gin.Context) {
	channelID, ok := parseChannelID(c)
	if !ok {
		return
	}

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

func (h *PTZHandler) CallPreset(c *gin.Context) {
	channelID, ok := parseChannelID(c)
	if !ok {
		return
	}
	presetNo, err := strconv.Atoi(c.Param("preset_no"))
	if err != nil {
		response.Error(c, errorx.ErrInvalidParam, "无效的预置位编号")
		return
	}

	if err := h.ptzService.CallPreset(c.Request.Context(), channelID, presetNo); err != nil {
		response.Error(c, errorx.ErrInternal, "调用失败")
		return
	}

	response.Success(c, nil)
}

func (h *PTZHandler) DeletePreset(c *gin.Context) {
	channelID, ok := parseChannelID(c)
	if !ok {
		return
	}
	presetNo, err := strconv.Atoi(c.Param("preset_no"))
	if err != nil {
		response.Error(c, errorx.ErrInvalidParam, "无效的预置位编号")
		return
	}

	if err := h.ptzService.DeletePreset(c.Request.Context(), channelID, presetNo); err != nil {
		response.Error(c, errorx.ErrInternal, "删除失败")
		return
	}

	response.Success(c, nil)
}

func (h *PTZHandler) GetPresets(c *gin.Context) {
	channelID, ok := parseChannelID(c)
	if !ok {
		return
	}

	presets, err := h.ptzService.GetPresets(c.Request.Context(), channelID)
	if err != nil {
		response.Error(c, errorx.ErrInternal, "获取失败")
		return
	}

	response.Success(c, presets)
}
