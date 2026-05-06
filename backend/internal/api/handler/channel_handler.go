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

// ChannelHandler 通道处理器
type ChannelHandler struct {
	channelService service.ChannelService
}

// NewChannelHandler 创建通道处理器
func NewChannelHandler(channelService service.ChannelService) *ChannelHandler {
	return &ChannelHandler{channelService: channelService}
}

// List 通道列表
func (h *ChannelHandler) List(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	deviceID, _ := strconv.ParseUint(c.Query("device_id"), 10, 64)
	onlineStatus, _ := strconv.Atoi(c.Query("online_status"))

	req := request.ChannelListRequest{
		PageRequest: request.PageRequest{
			Page:     page,
			PageSize: pageSize,
		},
		DeviceID:     deviceID,
		OnlineStatus: onlineStatus,
	}

	channels, total, err := h.channelService.List(c.Request.Context(), req)
	if err != nil {
		response.Error(c, errorx.ErrInternal, "查询失败")
		return
	}

	response.Success(c, gin.H{"list": channels, "total": total})
}

// ListByDevice 通道列表 (按设备)
func (h *ChannelHandler) ListByDevice(c *gin.Context) {
	deviceID, _ := strconv.ParseUint(c.Param("id"), 10, 64)

	channels, err := h.channelService.ListByDeviceID(c.Request.Context(), deviceID)
	if err != nil {
		response.Error(c, errorx.ErrInternal, "查询失败")
		return
	}

	response.Success(c, gin.H{"list": channels})
}

// Update 更新通道
func (h *ChannelHandler) Update(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)

	var req dto.UpdateChannelRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, errorx.ErrInvalidParam, "参数错误")
		return
	}

	channel, err := h.channelService.Update(c.Request.Context(), id, &req)
	if err != nil {
		response.Error(c, errorx.ErrInternal, "更新失败")
		return
	}

	response.Success(c, channel)
}
