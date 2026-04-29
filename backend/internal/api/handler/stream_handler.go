package handler

import (
	"eagleeye/internal/pkg/errorx"
	"eagleeye/internal/pkg/response"
	"eagleeye/internal/service"
	"strconv"

	"github.com/gin-gonic/gin"
)

// StreamHandler 视频流处理器
type StreamHandler struct {
	streamService service.StreamService
}

// NewStreamHandler 创建视频流处理器
func NewStreamHandler(streamService service.StreamService) *StreamHandler {
	return &StreamHandler{streamService: streamService}
}

// GetStreamURL 获取播放地址
func (h *StreamHandler) GetStreamURL(c *gin.Context) {
	channelID, _ := strconv.ParseUint(c.Param("channel_id"), 10, 64)
	protocol := c.DefaultQuery("protocol", "webrtc")

	url, err := h.streamService.GetStreamURL(c.Request.Context(), channelID, protocol)
	if err != nil {
		response.Error(c, errorx.ErrInternal, "获取播放地址失败")
		return
	}

	response.Success(c, url)
}

// StartRecord 开始录像
func (h *StreamHandler) StartRecord(c *gin.Context) {
	channelID, _ := strconv.ParseUint(c.Param("channel_id"), 10, 64)

	if err := h.streamService.StartRecord(c.Request.Context(), channelID); err != nil {
		response.Error(c, errorx.ErrInternal, "开始录像失败")
		return
	}

	response.Success(c, nil)
}

// StopRecord 停止录像
func (h *StreamHandler) StopRecord(c *gin.Context) {
	channelID, _ := strconv.ParseUint(c.Param("channel_id"), 10, 64)

	if err := h.streamService.StopRecord(c.Request.Context(), channelID); err != nil {
		response.Error(c, errorx.ErrInternal, "停止录像失败")
		return
	}

	response.Success(c, nil)
}

// Snapshot 抓拍截图
func (h *StreamHandler) Snapshot(c *gin.Context) {
	channelID, _ := strconv.ParseUint(c.Param("channel_id"), 10, 64)

	snapshot, err := h.streamService.Snapshot(c.Request.Context(), channelID)
	if err != nil {
		response.Error(c, errorx.ErrInternal, "抓拍失败")
		return
	}

	response.Success(c, snapshot)
}

// GetRecordings 获取录像列表
func (h *StreamHandler) GetRecordings(c *gin.Context) {
	channelID, _ := strconv.ParseUint(c.Param("channel_id"), 10, 64)
	startTime := c.Query("start_time")
	endTime := c.Query("end_time")

	recordings, err := h.streamService.GetRecordings(c.Request.Context(), channelID, startTime, endTime)
	if err != nil {
		response.Error(c, errorx.ErrInternal, "获取录像列表失败")
		return
	}

	response.Success(c, gin.H{"list": recordings})
}
