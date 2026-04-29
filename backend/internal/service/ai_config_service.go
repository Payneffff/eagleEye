package service

import (
	"context"
	"encoding/json"
	"eagleeye/internal/dao"
	"eagleeye/internal/model/dto"
	"eagleeye/internal/model/entity"
	"eagleeye/internal/pkg/errorx"
	"time"
)

// AIConfigService AI配置服务接口
type AIConfigService interface {
	GetByChannelID(ctx context.Context, channelID uint64) (*dto.AIConfigResponse, error)
	Save(ctx context.Context, channelID uint64, req *dto.CreateAIConfigRequest) (*dto.AIConfigResponse, error)
	BatchUpdate(ctx context.Context, channelIDs []uint64, config map[string]interface{}) error
	GetDetectTypes() []map[string]string
}

// aiConfigService AI配置服务实现
type aiConfigService struct {
	daoProvider dao.DAOProvider
}

// NewAIConfigService 创建AI配置服务
func NewAIConfigService(daoProvider dao.DAOProvider) AIConfigService {
	return &aiConfigService{daoProvider: daoProvider}
}

func (s *aiConfigService) GetByChannelID(ctx context.Context, channelID uint64) (*dto.AIConfigResponse, error) {
	config, err := s.daoProvider.AIConfigDAO().GetByChannelID(ctx, channelID)
	if err != nil {
		return nil, errorx.Wrap(errorx.ErrInternal, err)
	}
	if config == nil {
		return nil, errorx.New(errorx.ErrAIConfigNotFound)
	}

	rois, _ := s.daoProvider.AIConfigDAO().GetROIByConfigID(ctx, config.ID)
	var roiDTOs []dto.ROIConfigDTO
	for _, roi := range rois {
		var coords []map[string]float64
		json.Unmarshal([]byte(roi.Coordinates), &coords)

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
	json.Unmarshal([]byte(config.ScheduleConfig), &scheduleConfig)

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
	existing, _ := s.daoProvider.AIConfigDAO().GetByChannelID(ctx, channelID)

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

	if existing != nil {
		config.ID = existing.ID
		s.daoProvider.AIConfigDAO().DeleteROIByConfigID(ctx, existing.ID)
		s.daoProvider.AIConfigDAO().Update(ctx, config)
	} else {
		s.daoProvider.AIConfigDAO().Create(ctx, config)
	}

	for _, roiReq := range req.ROIConfigs {
		coordJSON, _ := json.Marshal(roiReq.Coordinates)
		roi := &entity.ROIConfig{
			ConfigID:   config.ID,
			ROIType:    roiReq.ROIType,
			ROIName:    roiReq.ROIName,
			Coordinates: string(coordJSON),
			Direction:  roiReq.Direction,
			Color:      roiReq.Color,
		}
		s.daoProvider.AIConfigDAO().CreateROI(ctx, roi)
	}

	return s.GetByChannelID(ctx, channelID)
}

func (s *aiConfigService) BatchUpdate(ctx context.Context, channelIDs []uint64, configMap map[string]interface{}) error {
	for _, channelID := range channelIDs {
		existing, _ := s.daoProvider.AIConfigDAO().GetByChannelID(ctx, channelID)
		if existing != nil {
			if detectPerson, ok := configMap["detect_person"]; ok {
				existing.DetectPerson = detectPerson.(int)
			}
			if threshold, ok := configMap["confidence_threshold"]; ok {
				existing.ConfidenceThreshold = threshold.(float64)
			}
			s.daoProvider.AIConfigDAO().Update(ctx, existing)
		}
	}
	return nil
}

func (s *aiConfigService) GetDetectTypes() []map[string]string {
	return []map[string]string{
		{"code": "person", "name": "人员检测", "icon": "icon-person", "description": "检测画面中的人员"},
		{"code": "vehicle", "name": "车辆检测", "icon": "icon-car", "description": "检测车辆"},
		{"code": "helmet", "name": "安全帽检测", "icon": "icon-helmet", "description": "检测人员是否佩戴安全帽"},
		{"code": "vest", "name": "反光衣检测", "icon": "icon-vest", "description": "检测人员是否穿反光衣"},
		{"code": "intrusion", "name": "入侵检测", "icon": "icon-intrusion", "description": "检测区域入侵行为"},
		{"code": "crossline", "name": "越线检测", "icon": "icon-line", "description": "检测越线行为"},
		{"code": "gather", "name": "聚集检测", "icon": "icon-gather", "description": "检测人员聚集"},
		{"code": "loiter", "name": "徘徊检测", "icon": "icon-loiter", "description": "检测徘徊行为"},
		{"code": "fire", "name": "火灾检测", "icon": "icon-fire", "description": "检测火灾"},
		{"code": "parking", "name": "违停检测", "icon": "icon-parking", "description": "检测违规停车"},
	}
}
