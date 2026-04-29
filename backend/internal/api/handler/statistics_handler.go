package handler

import (
	"eagleeye/internal/pkg/response"
	"eagleeye/internal/service"
	"strconv"

	"github.com/gin-gonic/gin"
)

// StatisticsHandler 统计处理器
type StatisticsHandler struct {
	statsService service.StatisticsService
}

// NewStatisticsHandler 创建统计处理器
func NewStatisticsHandler(statsService service.StatisticsService) *StatisticsHandler {
	return &StatisticsHandler{statsService: statsService}
}

// Dashboard 首页统计
func (h *StatisticsHandler) Dashboard(c *gin.Context) {
	stats, err := h.statsService.GetDashboard(c.Request.Context())
	if err != nil {
		response.Error(c, 500, "获取统计数据失败")
		return
	}

	response.Success(c, stats)
}

// DetectionStats 识别统计
func (h *StatisticsHandler) Detection(c *gin.Context) {
	startDate := c.Query("start_date")
	endDate := c.Query("end_date")
	channelID, _ := strconv.ParseUint(c.Query("channel_id"), 10, 64)

	stats, err := h.statsService.GetDetectionStats(c.Request.Context(), startDate, endDate, channelID)
	if err != nil {
		response.Error(c, 500, "获取识别统计失败")
		return
	}

	response.Success(c, stats)
}

// DeviceOnlineRate 设备在线率统计
func (h *StatisticsHandler) DeviceOnlineRate(c *gin.Context) {
	startDate := c.Query("start_date")
	endDate := c.Query("end_date")
	deviceID, _ := strconv.ParseUint(c.Query("device_id"), 10, 64)

	stats, err := h.statsService.GetDeviceOnlineRate(c.Request.Context(), startDate, endDate, deviceID)
	if err != nil {
		response.Error(c, 500, "获取设备在线率失败")
		return
	}

	response.Success(c, gin.H{"list": stats})
}
