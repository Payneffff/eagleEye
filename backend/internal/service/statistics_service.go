package service

import (
	"context"
	"eagleeye/internal/dao"
	"eagleeye/internal/model/dto"
)

// StatisticsService 统计服务接口
type StatisticsService interface {
	GetDashboard(ctx context.Context) (*dto.DashboardStatsResponse, error)
	GetDetectionStats(ctx context.Context, startDate, endDate string, channelID uint64) (map[string]interface{}, error)
	GetDeviceOnlineRate(ctx context.Context, startDate, endDate string, deviceID uint64) ([]map[string]interface{}, error)
}

// statisticsService 统计服务实现
type statisticsService struct {
	daoProvider dao.DAOProvider
}

// NewStatisticsService 创建统计服务
func NewStatisticsService(daoProvider dao.DAOProvider) StatisticsService {
	return &statisticsService{daoProvider: daoProvider}
}

func (s *statisticsService) GetDashboard(ctx context.Context) (*dto.DashboardStatsResponse, error) {
	deviceTotal, _, _ := s.daoProvider.DeviceDAO().List(ctx, 1, 1000, "", "", -1, 0)
	onlineCount := 0
	for _, d := range deviceTotal {
		if d.OnlineStatus == 1 {
			onlineCount++
		}
	}

	channelTotal, _, _ := s.daoProvider.ChannelDAO().List(ctx, 1, 1000, 0, -1)
	aiEnabled := 0
	for _, ch := range channelTotal {
		if ch.AIEnabled == 1 {
			aiEnabled++
		}
	}

	alertStats, _ := s.daoProvider.AlertDAO().GetStatistics(ctx, "", "")

	todayCount := 0
	pendingCount := 0
	if v, ok := alertStats["today"]; ok {
		switch val := v.(type) {
		case int64:
			todayCount = int(val)
		case float64:
			todayCount = int(val)
		case int:
			todayCount = val
		}
	}
	if v, ok := alertStats["pending"]; ok {
		switch val := v.(type) {
		case int64:
			pendingCount = int(val)
		case float64:
			pendingCount = int(val)
		case int:
			pendingCount = val
		}
	}

	return &dto.DashboardStatsResponse{
		Devices: dto.DeviceStats{
			Total:      len(deviceTotal),
			Online:     onlineCount,
			Offline:    len(deviceTotal) - onlineCount,
			OnlineRate: float64(onlineCount) / float64(len(deviceTotal)) * 100,
		},
		Channels: dto.ChannelStats{
			Total:     len(channelTotal),
			AIEnabled: aiEnabled,
		},
		Alerts: dto.AlertStats{
			Today:   todayCount,
			Pending: pendingCount,
		},
		Storage: dto.StorageStats{
			Total:     2000,
			Used:      1500,
			Free:      500,
			UsageRate: 75,
		},
	}, nil
}

func (s *statisticsService) GetDetectionStats(ctx context.Context, startDate, endDate string, channelID uint64) (map[string]interface{}, error) {
	return map[string]interface{}{
		"by_type": []map[string]interface{}{
			{"type": "person_intrusion", "name": "人员入侵", "count": 500},
			{"type": "helmet_missing", "name": "未戴安全帽", "count": 300},
		},
		"by_level": []map[string]interface{}{
			{"level": 1, "name": "紧急", "count": 100},
			{"level": 2, "name": "重要", "count": 400},
		},
	}, nil
}

func (s *statisticsService) GetDeviceOnlineRate(ctx context.Context, startDate, endDate string, deviceID uint64) ([]map[string]interface{}, error) {
	return []map[string]interface{}{
		{"date": "2026-04-28", "online_rate": 96, "total": 50, "online": 48},
		{"date": "2026-04-29", "online_rate": 98, "total": 50, "online": 49},
	}, nil
}
