package service

import (
	"context"
	"eagleeye/internal/dao"
	"eagleeye/internal/model/dto"
	"eagleeye/internal/pkg/errorx"
)

type StatisticsService interface {
	GetDashboard(ctx context.Context) (*dto.DashboardStatsResponse, error)
	GetDetectionStats(ctx context.Context, startDate, endDate string, channelID uint64) (map[string]interface{}, error)
	GetDeviceOnlineRate(ctx context.Context, startDate, endDate string, deviceID uint64) ([]map[string]interface{}, error)
}

type statisticsService struct {
	daoProvider dao.DAOProvider
}

func NewStatisticsService(daoProvider dao.DAOProvider) StatisticsService {
	return &statisticsService{daoProvider: daoProvider}
}

func (s *statisticsService) GetDashboard(ctx context.Context) (*dto.DashboardStatsResponse, error) {
	deviceTotal, _, err := s.daoProvider.DeviceDAO().List(ctx, 1, 1000, "", "", -1, 0)
	if err != nil {
		return nil, errorx.Wrap(errorx.ErrDatabaseError, err)
	}
	onlineCount := 0
	for _, d := range deviceTotal {
		if d.OnlineStatus == 1 {
			onlineCount++
		}
	}

	channelTotal, _, err := s.daoProvider.ChannelDAO().List(ctx, 1, 1000, 0, -1)
	if err != nil {
		return nil, errorx.Wrap(errorx.ErrDatabaseError, err)
	}
	aiEnabled := 0
	for _, ch := range channelTotal {
		if ch.AIEnabled == 1 {
			aiEnabled++
		}
	}

	alertStats, err := s.daoProvider.AlertDAO().GetStatistics(ctx, "", "")
	if err != nil {
		return nil, errorx.Wrap(errorx.ErrDatabaseError, err)
	}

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

	onlineRate := 0.0
	if len(deviceTotal) > 0 {
		onlineRate = float64(onlineCount) / float64(len(deviceTotal)) * 100
	}

	storageStats := dto.StorageStats{}

	return &dto.DashboardStatsResponse{
		Devices: dto.DeviceStats{
			Total:      len(deviceTotal),
			Online:     onlineCount,
			Offline:    len(deviceTotal) - onlineCount,
			OnlineRate: onlineRate,
		},
		Channels: dto.ChannelStats{
			Total:     len(channelTotal),
			AIEnabled: aiEnabled,
		},
		Alerts: dto.AlertStats{
			Today:   todayCount,
			Pending: pendingCount,
		},
		Storage: storageStats,
	}, nil
}

func (s *statisticsService) GetDetectionStats(ctx context.Context, startDate, endDate string, channelID uint64) (map[string]interface{}, error) {
	stats, err := s.daoProvider.AlertDAO().GetStatistics(ctx, startDate, endDate)
	if err != nil {
		return nil, errorx.Wrap(errorx.ErrDatabaseError, err)
	}
	return stats, nil
}

func (s *statisticsService) GetDeviceOnlineRate(ctx context.Context, startDate, endDate string, deviceID uint64) ([]map[string]interface{}, error) {
	stats, err := s.daoProvider.AlertDAO().GetStatistics(ctx, startDate, endDate)
	if err != nil {
		return nil, errorx.Wrap(errorx.ErrDatabaseError, err)
	}
	if rates, ok := stats["online_rates"]; ok {
		if rateList, ok := rates.([]map[string]interface{}); ok {
			return rateList, nil
		}
	}
	return []map[string]interface{}{}, nil
}
