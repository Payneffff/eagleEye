package service

import (
	"context"
	"eagleeye/internal/dao"
	"eagleeye/internal/model/dto"
)

// SystemService 系统管理服务接口
type SystemService interface {
	GetConfig(ctx context.Context) (*dto.SystemConfigResponse, error)
	UpdateConfig(ctx context.Context, req *dto.SystemConfigRequest) error
	GetLogs(ctx context.Context, page, pageSize int, username, operationType string) ([]*dto.OperationLogResponse, int64, error)
	GetServiceStatus() []dto.ServiceStatusItem
	GetServerResources() *dto.ServerResourcesResponse
}

// systemService 系统管理服务实现
type systemService struct {
	daoProvider dao.DAOProvider
}

// NewSystemService 创建系统管理服务
func NewSystemService(daoProvider dao.DAOProvider) SystemService {
	return &systemService{daoProvider: daoprovider}
}

func (s *systemService) GetConfig(ctx context.Context) (*dto.SystemConfigResponse, error) {
	return &dto.SystemConfigResponse{
		SystemName:   "EagleEye 安防监控系统",
		Logo:         "/assets/logo.png",
		RecordPath:   "/data/recordings",
		SnapshotPath: "/data/snapshots",
		RetainDays:   30,
	}, nil
}

func (s *systemService) UpdateConfig(ctx context.Context, req *dto.SystemConfigRequest) error {
	return nil
}

func (s *systemService) GetLogs(ctx context.Context, page, pageSize int, username, operationType string) ([]*dto.OperationLogResponse, int64, error) {
	logs := []*dto.OperationLogResponse{
		{ID: 1, UserID: 1, Username: "admin", Module: "用户管理", Operation: "创建用户", Method: "POST", Path: "/api/v1/users", Duration: 50, Status: 200},
	}
	return logs, 1, nil
}

func (s *systemService) GetServiceStatus() []dto.ServiceStatusItem {
	return []dto.ServiceStatusItem{
		{Name: "user-service", Status: "running", Version: "1.0.0", Uptime: "10d 5h 30m", CPUUsage: 5.2, MemoryUsage: 45.6},
		{Name: "device-service", Status: "running", Version: "1.0.0", Uptime: "10d 5h 30m", CPUUsage: 3.1, MemoryUsage: 32.4},
		{Name: "ai-engine", Status: "running", Version: "1.0.0", Uptime: "10d 5h 30m", CPUUsage: 45.8, MemoryUsage: 78.2},
	}
}

func (s *systemService) GetServerResources() *dto.ServerResourcesResponse {
	return &dto.ServerResourcesResponse{
		CPU: dto.CPUInfo{
			Usage: 35.5,
			Cores: 16,
		},
		Memory: dto.MemoryInfo{
			Total:     32,
			Used:      20,
			Free:      12,
			UsageRate: 62.5,
		},
		Disk: dto.DiskInfo{
			Total:     2000,
			Used:      1500,
			Free:      500,
			UsageRate: 75,
		},
		GPU: dto.GPUInfo{
			Name:        "NVIDIA RTX 4090",
			MemoryTotal: 24,
			MemoryUsed:  8,
			Utilization: 45,
		},
	}
}
