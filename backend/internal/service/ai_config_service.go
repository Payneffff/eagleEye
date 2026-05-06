package service

import (
	"context"
	"encoding/json"
	"eagleeye/internal/dao"
	"eagleeye/internal/model/dto"
	"eagleeye/internal/model/entity"
	"eagleeye/internal/pkg/errorx"
)

type AIConfigService interface {
	List(ctx context.Context, page, pageSize int) ([]*dto.AIConfigResponse, int64, error)
	GetByChannelID(ctx context.Context, channelID uint64) (*dto.AIConfigResponse, error)
	Save(ctx context.Context, channelID uint64, req *dto.CreateAIConfigRequest) (*dto.AIConfigResponse, error)
	BatchUpdate(ctx context.Context, channelIDs []uint64, config map[string]interface{}) error
	GetDetectTypes(ctx context.Context) ([]dto.DetectTypeResponse, error)
	CreateDetectType(ctx context.Context, req *dto.CreateDetectTypeRequest) (*dto.DetectTypeResponse, error)
	UpdateDetectType(ctx context.Context, id uint64, req *dto.UpdateDetectTypeRequest) (*dto.DetectTypeResponse, error)
	DeleteDetectType(ctx context.Context, id uint64) error
	ListModels(ctx context.Context) ([]dto.AIModelResponse, error)
	GetModel(ctx context.Context, id uint64) (*dto.AIModelResponse, error)
	CreateModel(ctx context.Context, req *dto.CreateAIModelRequest) (*dto.AIModelResponse, error)
	UpdateModel(ctx context.Context, id uint64, req *dto.UpdateAIModelRequest) (*dto.AIModelResponse, error)
	DeleteModel(ctx context.Context, id uint64) error
	SetDefaultModel(ctx context.Context, id uint64) error
}

type aiConfigService struct {
	daoProvider dao.DAOProvider
}

func NewAIConfigService(daoProvider dao.DAOProvider) AIConfigService {
	return &aiConfigService{daoProvider: daoProvider}
}

func (s *aiConfigService) List(ctx context.Context, page, pageSize int) ([]*dto.AIConfigResponse, int64, error) {
	configs, total, err := s.daoProvider.AIConfigDAO().List(ctx, page, pageSize)
	if err != nil {
		return nil, 0, errorx.Wrap(errorx.ErrInternal, err)
	}

	var responses []*dto.AIConfigResponse
	for _, config := range configs {
		rois, _ := s.daoProvider.AIConfigDAO().GetROIByConfigID(ctx, config.ID)
		var roiDTOs []dto.ROIConfigDTO
		for _, roi := range rois {
			var coords []map[string]float64
			if err := json.Unmarshal([]byte(roi.Coordinates), &coords); err != nil {
				coords = nil
			}
			roiDTOs = append(roiDTOs, dto.ROIConfigDTO{
				ID:          roi.ID,
				ConfigID:    roi.ConfigID,
				ROIType:     roi.ROIType,
				ROIName:     roi.ROIName,
				Coordinates: coords,
				Direction:   roi.Direction,
				Color:       roi.Color,
			})
		}

		var scheduleConfig interface{}
		if err := json.Unmarshal([]byte(config.ScheduleConfig), &scheduleConfig); err != nil {
			scheduleConfig = nil
		}

		responses = append(responses, &dto.AIConfigResponse{
			ID:                  config.ID,
			ConfigName:          config.ConfigName,
			ChannelID:           config.ChannelID,
			DetectPerson:        config.DetectPerson,
			DetectVehicle:       config.DetectVehicle,
			DetectHelmet:        config.DetectHelmet,
			DetectVest:          config.DetectVest,
			DetectIntrusion:     config.DetectIntrusion,
			DetectCrossline:     config.DetectCrossline,
			DetectGather:        config.DetectGather,
			DetectLoiter:        config.DetectLoiter,
			DetectFire:          config.DetectFire,
			DetectParking:       config.DetectParking,
			ConfidenceThreshold: config.ConfidenceThreshold,
			DetectInterval:      config.DetectInterval,
			ScheduleType:        config.ScheduleType,
			ScheduleConfig:      scheduleConfig,
			SuppressDuration:    config.SuppressDuration,
			Status:              config.Status,
			ROIConfigs:          roiDTOs,
		})
	}

	return responses, total, nil
}

func (s *aiConfigService) GetByChannelID(ctx context.Context, channelID uint64) (*dto.AIConfigResponse, error) {
	config, err := s.daoProvider.AIConfigDAO().GetByChannelID(ctx, channelID)
	if err != nil {
		return nil, errorx.Wrap(errorx.ErrInternal, err)
	}
	if config == nil {
		return nil, errorx.New(errorx.ErrAIConfigNotFound)
	}

	rois, err := s.daoProvider.AIConfigDAO().GetROIByConfigID(ctx, config.ID)
	if err != nil {
		return nil, errorx.Wrap(errorx.ErrInternal, err)
	}
	var roiDTOs []dto.ROIConfigDTO
	for _, roi := range rois {
		var coords []map[string]float64
		if err := json.Unmarshal([]byte(roi.Coordinates), &coords); err != nil {
			coords = nil
		}

		roiDTOs = append(roiDTOs, dto.ROIConfigDTO{
			ID:          roi.ID,
			ConfigID:    roi.ConfigID,
			ROIType:     roi.ROIType,
			ROIName:     roi.ROIName,
			Coordinates: coords,
			Direction:   roi.Direction,
			Color:       roi.Color,
		})
	}

	var scheduleConfig interface{}
	if err := json.Unmarshal([]byte(config.ScheduleConfig), &scheduleConfig); err != nil {
		scheduleConfig = nil
	}

	return &dto.AIConfigResponse{
		ID:                  config.ID,
		ConfigName:          config.ConfigName,
		ChannelID:           config.ChannelID,
		DetectPerson:        config.DetectPerson,
		DetectVehicle:       config.DetectVehicle,
		DetectHelmet:        config.DetectHelmet,
		DetectVest:          config.DetectVest,
		DetectIntrusion:     config.DetectIntrusion,
		DetectCrossline:     config.DetectCrossline,
		DetectGather:        config.DetectGather,
		DetectLoiter:        config.DetectLoiter,
		DetectFire:          config.DetectFire,
		DetectParking:       config.DetectParking,
		ConfidenceThreshold: config.ConfidenceThreshold,
		DetectInterval:      config.DetectInterval,
		ScheduleType:        config.ScheduleType,
		ScheduleConfig:      scheduleConfig,
		SuppressDuration:    config.SuppressDuration,
		ROIConfigs:          roiDTOs,
		Status:              config.Status,
		CreatedAt:           config.CreatedAt.Format("2006-01-02 15:04:05"),
		UpdatedAt:           config.UpdatedAt.Format("2006-01-02 15:04:05"),
	}, nil
}

func (s *aiConfigService) Save(ctx context.Context, channelID uint64, req *dto.CreateAIConfigRequest) (*dto.AIConfigResponse, error) {
	existing, err := s.daoProvider.AIConfigDAO().GetByChannelID(ctx, channelID)
	if err != nil {
		return nil, errorx.Wrap(errorx.ErrInternal, err)
	}

	scheduleJSON, _ := json.Marshal(req.ScheduleConfig)

	config := &entity.AIConfig{
		ConfigName:          req.ConfigName,
		ChannelID:           channelID,
		DetectPerson:        req.DetectPerson,
		DetectVehicle:       req.DetectVehicle,
		DetectHelmet:        req.DetectHelmet,
		DetectVest:          req.DetectVest,
		DetectIntrusion:     req.DetectIntrusion,
		DetectCrossline:     req.DetectCrossline,
		DetectGather:        req.DetectGather,
		DetectLoiter:        req.DetectLoiter,
		DetectFire:          req.DetectFire,
		DetectParking:       req.DetectParking,
		ConfidenceThreshold: req.ConfidenceThreshold,
		DetectInterval:      req.DetectInterval,
		ScheduleType:        req.ScheduleType,
		ScheduleConfig:      string(scheduleJSON),
		SuppressDuration:    req.SuppressDuration,
		Status:              1,
	}

	db := s.daoProvider.DB()
	tx := db.WithContext(ctx).Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	if existing != nil {
		config.ID = existing.ID
		if err := tx.Where("config_id = ?", existing.ID).Delete(&entity.ROIConfig{}).Error; err != nil {
			tx.Rollback()
			return nil, errorx.Wrap(errorx.ErrDatabaseError, err)
		}
		if err := tx.Save(config).Error; err != nil {
			tx.Rollback()
			return nil, errorx.Wrap(errorx.ErrDatabaseError, err)
		}
	} else {
		if err := tx.Create(config).Error; err != nil {
			tx.Rollback()
			return nil, errorx.Wrap(errorx.ErrDatabaseError, err)
		}
	}

	for _, roiReq := range req.ROIConfigs {
		coordJSON, _ := json.Marshal(roiReq.Coordinates)
		roi := &entity.ROIConfig{
			ConfigID:    config.ID,
			ROIType:     roiReq.ROIType,
			ROIName:     roiReq.ROIName,
			Coordinates: string(coordJSON),
			Direction:   roiReq.Direction,
			Color:       roiReq.Color,
		}
		if err := tx.Create(roi).Error; err != nil {
			tx.Rollback()
			return nil, errorx.Wrap(errorx.ErrDatabaseError, err)
		}
	}

	if err := tx.Commit().Error; err != nil {
		return nil, errorx.Wrap(errorx.ErrDatabaseError, err)
	}

	return s.GetByChannelID(ctx, channelID)
}

func (s *aiConfigService) BatchUpdate(ctx context.Context, channelIDs []uint64, configMap map[string]interface{}) error {
	db := s.daoProvider.DB()
	tx := db.WithContext(ctx).Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	for _, channelID := range channelIDs {
		var existing entity.AIConfig
		if err := tx.Where("channel_id = ?", channelID).First(&existing).Error; err != nil {
			continue
		}

		updates := map[string]interface{}{}
		if v, ok := configMap["detect_person"]; ok {
			if intVal, ok := toInt(v); ok {
				updates["detect_person"] = intVal
			}
		}
		if v, ok := configMap["confidence_threshold"]; ok {
			if floatVal, ok := toFloat64(v); ok {
				updates["confidence_threshold"] = floatVal
			}
		}
		if v, ok := configMap["detect_interval"]; ok {
			if intVal, ok := toInt(v); ok {
				updates["detect_interval"] = intVal
			}
		}
		if v, ok := configMap["suppress_duration"]; ok {
			if intVal, ok := toInt(v); ok {
				updates["suppress_duration"] = intVal
			}
		}

		if len(updates) > 0 {
			if err := tx.Model(&existing).Updates(updates).Error; err != nil {
				tx.Rollback()
				return errorx.Wrap(errorx.ErrDatabaseError, err)
			}
		}
	}

	if err := tx.Commit().Error; err != nil {
		return errorx.Wrap(errorx.ErrDatabaseError, err)
	}
	return nil
}

func toInt(v interface{}) (int, bool) {
	switch val := v.(type) {
	case int:
		return val, true
	case int64:
		return int(val), true
	case float64:
		return int(val), true
	case json.Number:
		if i, err := val.Int64(); err == nil {
			return int(i), true
		}
	}
	return 0, false
}

func toFloat64(v interface{}) (float64, bool) {
	switch val := v.(type) {
	case float64:
		return val, true
	case int:
		return float64(val), true
	case int64:
		return float64(val), true
	case json.Number:
		if f, err := val.Float64(); err == nil {
			return f, true
		}
	}
	return 0, false
}

func (s *aiConfigService) GetDetectTypes(ctx context.Context) ([]dto.DetectTypeResponse, error) {
	db := s.daoProvider.DB()
	var types []entity.DetectType
	if err := db.WithContext(ctx).Where("status = ?", 1).Order("sort_order ASC, id ASC").Find(&types).Error; err != nil {
		return nil, errorx.Wrap(errorx.ErrInternal, err)
	}

	if len(types) == 0 {
		s.initBuiltinDetectTypes(ctx)
		if err := db.WithContext(ctx).Where("status = ?", 1).Order("sort_order ASC, id ASC").Find(&types).Error; err != nil {
			return nil, errorx.Wrap(errorx.ErrInternal, err)
		}
	}

	result := make([]dto.DetectTypeResponse, 0, len(types))
	for _, t := range types {
		result = append(result, dto.DetectTypeResponse{
			ID:          t.ID,
			Code:        t.Code,
			Name:        t.Name,
			Category:    t.Category,
			Icon:        t.Icon,
			Description: t.Description,
			Color:       t.Color,
			IsBuiltin:   t.IsBuiltin,
			SortOrder:   t.SortOrder,
			Status:      t.Status,
		})
	}
	return result, nil
}

func (s *aiConfigService) initBuiltinDetectTypes(ctx context.Context) {
	builtins := []entity.DetectType{
		{Code: "person_intrusion", Name: "人员入侵", Category: "security", Icon: "UserCheck", Description: "检测区域入侵人员", Color: "#3b82f6", IsBuiltin: 1, SortOrder: 1},
		{Code: "helmet_missing", Name: "未戴安全帽", Category: "safety", Icon: "HardHat", Description: "检测人员是否佩戴安全帽", Color: "#ef4444", IsBuiltin: 1, SortOrder: 2},
		{Code: "vest_missing", Name: "未穿反光衣", Category: "safety", Icon: "ShieldCheck", Description: "检测人员是否穿反光衣", Color: "#f97316", IsBuiltin: 1, SortOrder: 3},
		{Code: "vehicle_detection", Name: "车辆检测", Category: "traffic", Icon: "Car", Description: "检测各类车辆", Color: "#22c55e", IsBuiltin: 1, SortOrder: 4},
		{Code: "smoke_fire", Name: "烟火检测", Category: "safety", Icon: "Flame", Description: "检测火焰和烟雾", Color: "#a855f7", IsBuiltin: 1, SortOrder: 5},
		{Code: "area_occupancy", Name: "区域占用", Category: "security", Icon: "Grid3x3", Description: "检测区域占用情况", Color: "#06b6d4", IsBuiltin: 1, SortOrder: 6},
		{Code: "loitering", Name: "徘徊滞留", Category: "security", Icon: "Timer", Description: "检测异常滞留行为", Color: "#eab308", IsBuiltin: 1, SortOrder: 7},
		{Code: "fall_detection", Name: "跌倒检测", Category: "safety", Icon: "PersonStanding", Description: "检测人员跌倒", Color: "#f43f5e", IsBuiltin: 1, SortOrder: 8},
		{Code: "boundary_crossing", Name: "越界检测", Category: "security", Icon: "Move", Description: "检测越线行为", Color: "#6366f1", IsBuiltin: 1, SortOrder: 9},
		{Code: "person_gathering", Name: "人员聚集", Category: "security", Icon: "Users", Description: "检测人员聚集", Color: "#ec4899", IsBuiltin: 1, SortOrder: 10},
		{Code: "vehicle_parking", Name: "车辆违停", Category: "traffic", Icon: "ParkingCircle", Description: "检测违规停车", Color: "#14b8a6", IsBuiltin: 1, SortOrder: 11},
		{Code: "face_recognition", Name: "人脸识别", Category: "identity", Icon: "ScanFace", Description: "人脸检测与识别", Color: "#8b5cf6", IsBuiltin: 1, SortOrder: 12},
	}

	db := s.daoProvider.DB()
	for _, bt := range builtins {
		db.WithContext(ctx).Where(entity.DetectType{Code: bt.Code}).FirstOrCreate(&bt)
	}
}

func (s *aiConfigService) CreateDetectType(ctx context.Context, req *dto.CreateDetectTypeRequest) (*dto.DetectTypeResponse, error) {
	dt := &entity.DetectType{
		Code:        req.Code,
		Name:        req.Name,
		Category:    req.Category,
		Icon:        req.Icon,
		Description: req.Description,
		Color:       req.Color,
		IsBuiltin:   0,
		SortOrder:   req.SortOrder,
		Status:      1,
	}
	db := s.daoProvider.DB()
	if err := db.WithContext(ctx).Create(dt).Error; err != nil {
		return nil, errorx.Wrap(errorx.ErrInternal, err)
	}
	return &dto.DetectTypeResponse{
		ID: dt.ID, Code: dt.Code, Name: dt.Name, Category: dt.Category,
		Icon: dt.Icon, Description: dt.Description, Color: dt.Color,
		IsBuiltin: dt.IsBuiltin, SortOrder: dt.SortOrder, Status: dt.Status,
	}, nil
}

func (s *aiConfigService) UpdateDetectType(ctx context.Context, id uint64, req *dto.UpdateDetectTypeRequest) (*dto.DetectTypeResponse, error) {
	db := s.daoProvider.DB()
	var dt entity.DetectType
	if err := db.WithContext(ctx).First(&dt, id).Error; err != nil {
		return nil, errorx.New(errorx.ErrNotFound)
	}
	if dt.IsBuiltin == 1 && req.Code != nil && *req.Code != dt.Code {
		return nil, errorx.NewWithMsg(errorx.ErrDetectTypeBuiltin, "内置类型不可修改编码")
	}
	updates := map[string]interface{}{}
	if req.Name != nil { updates["name"] = *req.Name }
	if req.Category != nil { updates["category"] = *req.Category }
	if req.Icon != nil { updates["icon"] = *req.Icon }
	if req.Description != nil { updates["description"] = *req.Description }
	if req.Color != nil { updates["color"] = *req.Color }
	if req.SortOrder != nil { updates["sort_order"] = *req.SortOrder }
	if req.Status != nil { updates["status"] = *req.Status }
	if err := db.WithContext(ctx).Model(&dt).Updates(updates).Error; err != nil {
		return nil, errorx.Wrap(errorx.ErrInternal, err)
	}
	db.WithContext(ctx).First(&dt, id)
	return &dto.DetectTypeResponse{
		ID: dt.ID, Code: dt.Code, Name: dt.Name, Category: dt.Category,
		Icon: dt.Icon, Description: dt.Description, Color: dt.Color,
		IsBuiltin: dt.IsBuiltin, SortOrder: dt.SortOrder, Status: dt.Status,
	}, nil
}

func (s *aiConfigService) DeleteDetectType(ctx context.Context, id uint64) error {
	db := s.daoProvider.DB()
	var dt entity.DetectType
	if err := db.WithContext(ctx).First(&dt, id).Error; err != nil {
		return errorx.New(errorx.ErrNotFound)
	}
	if dt.IsBuiltin == 1 {
		return errorx.NewWithMsg(errorx.ErrDetectTypeBuiltin, "内置类型不可删除")
	}
	return db.WithContext(ctx).Delete(&dt).Error
}

func (s *aiConfigService) ListModels(ctx context.Context) ([]dto.AIModelResponse, error) {
	db := s.daoProvider.DB()
	var models []entity.AIModel
	if err := db.WithContext(ctx).Order("is_default DESC, id ASC").Find(&models).Error; err != nil {
		return nil, errorx.Wrap(errorx.ErrInternal, err)
	}
	result := make([]dto.AIModelResponse, 0, len(models))
	for _, m := range models {
		result = append(result, dto.AIModelResponse{
			ID: m.ID, ModelName: m.ModelName, ModelCode: m.ModelCode,
			ModelType: m.ModelType, Version: m.Version, Framework: m.Framework,
			FilePath: m.FilePath, FileSize: m.FileSize, InputShape: m.InputShape,
			Labels: m.Labels, Accuracy: m.Accuracy, LatencyMs: m.LatencyMs,
			GPUMemoryMB: m.GPUMemoryMB, IsDefault: m.IsDefault, Status: m.Status,
			Remark: m.Remark,
			CreatedAt: m.CreatedAt.Format("2006-01-02 15:04:05"),
			UpdatedAt: m.UpdatedAt.Format("2006-01-02 15:04:05"),
		})
	}
	return result, nil
}

func (s *aiConfigService) GetModel(ctx context.Context, id uint64) (*dto.AIModelResponse, error) {
	db := s.daoProvider.DB()
	var m entity.AIModel
	if err := db.WithContext(ctx).First(&m, id).Error; err != nil {
		return nil, errorx.New(errorx.ErrNotFound)
	}
	return &dto.AIModelResponse{
		ID: m.ID, ModelName: m.ModelName, ModelCode: m.ModelCode,
		ModelType: m.ModelType, Version: m.Version, Framework: m.Framework,
		FilePath: m.FilePath, FileSize: m.FileSize, InputShape: m.InputShape,
		Labels: m.Labels, Accuracy: m.Accuracy, LatencyMs: m.LatencyMs,
		GPUMemoryMB: m.GPUMemoryMB, IsDefault: m.IsDefault, Status: m.Status,
		Remark: m.Remark,
		CreatedAt: m.CreatedAt.Format("2006-01-02 15:04:05"),
		UpdatedAt: m.UpdatedAt.Format("2006-01-02 15:04:05"),
	}, nil
}

func (s *aiConfigService) CreateModel(ctx context.Context, req *dto.CreateAIModelRequest) (*dto.AIModelResponse, error) {
	m := &entity.AIModel{
		ModelName: req.ModelName, ModelCode: req.ModelCode,
		ModelType: req.ModelType, Version: req.Version, Framework: req.Framework,
		FilePath: req.FilePath, FileSize: req.FileSize, InputShape: req.InputShape,
		Labels: req.Labels, Accuracy: req.Accuracy, LatencyMs: req.LatencyMs,
		GPUMemoryMB: req.GPUMemoryMB, IsDefault: 0, Status: 1, Remark: req.Remark,
	}
	db := s.daoProvider.DB()
	if err := db.WithContext(ctx).Create(m).Error; err != nil {
		return nil, errorx.Wrap(errorx.ErrInternal, err)
	}
	return s.GetModel(ctx, m.ID)
}

func (s *aiConfigService) UpdateModel(ctx context.Context, id uint64, req *dto.UpdateAIModelRequest) (*dto.AIModelResponse, error) {
	db := s.daoProvider.DB()
	var m entity.AIModel
	if err := db.WithContext(ctx).First(&m, id).Error; err != nil {
		return nil, errorx.New(errorx.ErrNotFound)
	}
	updates := map[string]interface{}{}
	if req.ModelName != nil { updates["model_name"] = *req.ModelName }
	if req.Version != nil { updates["version"] = *req.Version }
	if req.FilePath != nil { updates["file_path"] = *req.FilePath }
	if req.Accuracy != nil { updates["accuracy"] = *req.Accuracy }
	if req.LatencyMs != nil { updates["latency_ms"] = *req.LatencyMs }
	if req.GPUMemoryMB != nil { updates["gpu_memory_mb"] = *req.GPUMemoryMB }
	if req.Status != nil { updates["status"] = *req.Status }
	if req.Remark != nil { updates["remark"] = *req.Remark }
	if err := db.WithContext(ctx).Model(&m).Updates(updates).Error; err != nil {
		return nil, errorx.Wrap(errorx.ErrInternal, err)
	}
	return s.GetModel(ctx, id)
}

func (s *aiConfigService) DeleteModel(ctx context.Context, id uint64) error {
	db := s.daoProvider.DB()
	var m entity.AIModel
	if err := db.WithContext(ctx).First(&m, id).Error; err != nil {
		return errorx.New(errorx.ErrNotFound)
	}
	if m.IsDefault == 1 {
		return errorx.NewWithMsg(errorx.ErrModelBuiltin, "默认模型不可删除")
	}
	return db.WithContext(ctx).Delete(&m).Error
}

func (s *aiConfigService) SetDefaultModel(ctx context.Context, id uint64) error {
	db := s.daoProvider.DB()
	var m entity.AIModel
	if err := db.WithContext(ctx).First(&m, id).Error; err != nil {
		return errorx.New(errorx.ErrNotFound)
	}
	tx := db.WithContext(ctx).Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()
	if err := tx.Model(&entity.AIModel{}).Where("is_default = ?", 1).Update("is_default", 0).Error; err != nil {
		tx.Rollback()
		return errorx.Wrap(errorx.ErrDatabaseError, err)
	}
	if err := tx.Model(&m).Update("is_default", 1).Error; err != nil {
		tx.Rollback()
		return errorx.Wrap(errorx.ErrDatabaseError, err)
	}
	return tx.Commit().Error
}
