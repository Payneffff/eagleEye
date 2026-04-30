package service

import (
	"context"
	"eagleeye/internal/dao"
	"eagleeye/internal/model/dto"
	"eagleeye/internal/model/entity"
	"eagleeye/internal/pkg/errorx"
)

// SystemService 系统管理服务接口
type SystemService interface {
	GetConfig(ctx context.Context) (*dto.SystemConfigResponse, error)
	UpdateConfig(ctx context.Context, req *dto.SystemConfigRequest) error
	GetLogs(ctx context.Context, page, pageSize int, username, operationType string) ([]*dto.OperationLogResponse, int64, error)
	GetServiceStatus() []dto.ServiceStatusItem
	GetServerResources() *dto.ServerResourcesResponse
	ExportLogs(ctx context.Context, username, operationType, startTime, endTime string) ([]*dto.OperationLogResponse, error)
	GetDicts(ctx context.Context) (map[string][]dto.SysDictResponse, error)
	GetDictsByType(ctx context.Context, dictType string) ([]dto.SysDictResponse, error)
}

// systemService 系统管理服务实现
type systemService struct {
	daoProvider dao.DAOProvider
}

// NewSystemService 创建系统管理服务
func NewSystemService(daoProvider dao.DAOProvider) SystemService {
	return &systemService{daoProvider: daoProvider}
}

func (s *systemService) GetConfig(ctx context.Context) (*dto.SystemConfigResponse, error) {
	configs, err := s.daoProvider.SysConfigDAO().List(ctx)
	if err != nil {
		return nil, errorx.Wrap(errorx.ErrDatabaseError, err)
	}

	resp := &dto.SystemConfigResponse{}
	for _, cfg := range configs {
		switch cfg.ConfigKey {
		case "system.name":
			resp.SystemName = cfg.ConfigValue
		case "system.logo":
			resp.Logo = cfg.ConfigValue
		case "storage.record.path":
			resp.RecordPath = cfg.ConfigValue
		case "storage.snapshot.path":
			resp.SnapshotPath = cfg.ConfigValue
		case "storage.record.retention_days":
			if v, err := parseInt(cfg.ConfigValue); err == nil {
				resp.RetainDays = v
			}
		}
	}

	if resp.SystemName == "" {
		resp.SystemName = "EagleEye 安防监控系统"
	}
	return resp, nil
}

func (s *systemService) UpdateConfig(ctx context.Context, req *dto.SystemConfigRequest) error {
	updates := map[string]string{
		"system.name":                  req.SystemName,
		"system.logo":                  req.Logo,
		"storage.record.path":          req.RecordPath,
		"storage.snapshot.path":        req.SnapshotPath,
		"storage.record.retention_days": parseIntToStr(req.RetainDays),
	}

	for key, value := range updates {
		cfg, err := s.daoProvider.SysConfigDAO().GetByKey(ctx, key)
		if err != nil {
			return errorx.Wrap(errorx.ErrDatabaseError, err)
		}
		if cfg != nil {
			cfg.ConfigValue = value
			if err := s.daoProvider.SysConfigDAO().Update(ctx, cfg); err != nil {
				return errorx.Wrap(errorx.ErrDatabaseError, err)
			}
		} else {
			if err := s.daoProvider.SysConfigDAO().Create(ctx, &entity.SysConfig{
				ConfigKey:   key,
				ConfigValue: value,
				ValueType:   "string",
				IsSystem:    1,
			}); err != nil {
				return errorx.Wrap(errorx.ErrDatabaseError, err)
			}
		}
	}
	return nil
}

func (s *systemService) GetLogs(ctx context.Context, page, pageSize int, username, operationType string) ([]*dto.OperationLogResponse, int64, error) {
	logs, total, err := s.daoProvider.OperationLogDAO().List(ctx, page, pageSize, username, "", operationType, "", "")
	if err != nil {
		return nil, 0, errorx.Wrap(errorx.ErrDatabaseError, err)
	}

	var resp []*dto.OperationLogResponse
	for _, log := range logs {
		resp = append(resp, &dto.OperationLogResponse{
			ID:        log.ID,
			UserID:    log.UserID,
			Username:  log.Username,
			Module:    log.Module,
			Operation: log.Operation,
			Method:    log.Method,
			Path:      log.Path,
			Duration:  log.Duration,
			Status:    log.Status,
		})
	}
	return resp, total, nil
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

func (s *systemService) ExportLogs(ctx context.Context, username, operationType, startTime, endTime string) ([]*dto.OperationLogResponse, error) {
	logs, _, err := s.daoProvider.OperationLogDAO().List(ctx, 1, 10000, username, "", operationType, startTime, endTime)
	if err != nil {
		return nil, errorx.Wrap(errorx.ErrDatabaseError, err)
	}

	var resp []*dto.OperationLogResponse
	for _, log := range logs {
		resp = append(resp, &dto.OperationLogResponse{
			ID:        log.ID,
			UserID:    log.UserID,
			Username:  log.Username,
			Module:    log.Module,
			Operation: log.Operation,
			Method:    log.Method,
			Path:      log.Path,
			Duration:  log.Duration,
			Status:    log.Status,
		})
	}
	return resp, nil
}

func (s *systemService) GetDicts(ctx context.Context) (map[string][]dto.SysDictResponse, error) {
	dicts, err := s.daoProvider.SysDictDAO().ListAll(ctx)
	if err != nil {
		return nil, errorx.Wrap(errorx.ErrDatabaseError, err)
	}

	result := make(map[string][]dto.SysDictResponse)
	for _, d := range dicts {
		result[d.DictType] = append(result[d.DictType], dto.SysDictResponse{
			ID:        d.ID,
			DictType:  d.DictType,
			DictCode:  d.DictCode,
			DictValue: d.DictValue,
			SortOrder: d.SortOrder,
			Status:    d.Status,
			Remark:    d.Remark,
		})
	}
	return result, nil
}

func (s *systemService) GetDictsByType(ctx context.Context, dictType string) ([]dto.SysDictResponse, error) {
	dicts, err := s.daoProvider.SysDictDAO().ListByType(ctx, dictType)
	if err != nil {
		return nil, errorx.Wrap(errorx.ErrDatabaseError, err)
	}

	var resp []dto.SysDictResponse
	for _, d := range dicts {
		resp = append(resp, dto.SysDictResponse{
			ID:        d.ID,
			DictType:  d.DictType,
			DictCode:  d.DictCode,
			DictValue: d.DictValue,
			SortOrder: d.SortOrder,
			Status:    d.Status,
			Remark:    d.Remark,
		})
	}
	return resp, nil
}

func parseInt(s string) (int, error) {
	v := 0
	for _, c := range s {
		if c >= '0' && c <= '9' {
			v = v*10 + int(c-'0')
		} else {
			break
		}
	}
	return v, nil
}

func parseIntToStr(v int) string {
	if v == 0 {
		return "0"
	}
	result := ""
	for v > 0 {
		result = string(rune('0'+v%10)) + result
		v /= 10
	}
	return result
}
