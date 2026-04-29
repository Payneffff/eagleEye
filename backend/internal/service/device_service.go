package service

import (
	"context"
	"eagleeye/internal/dao"
	"eagleeye/internal/model/dto"
	"eagleeye/internal/model/entity"
	"eagleeye/internal/model/request"
	"eagleeye/internal/pkg/errorx"
)

// DeviceService 设备服务接口
type DeviceService interface {
	Create(ctx context.Context, req *dto.CreateDeviceRequest) (*dto.DeviceResponse, error)
	Update(ctx context.Context, id uint64, req *dto.UpdateDeviceRequest) (*dto.DeviceResponse, error)
	Delete(ctx context.Context, id uint64) error
	GetByID(ctx context.Context, id uint64) (*dto.DeviceResponse, error)
	List(ctx context.Context, req request.DeviceListRequest) ([]*dto.DeviceResponse, int64, error)
	UpdateOnlineStatus(ctx context.Context, id uint64, status int) error
	RefreshStatus(ctx context.Context, id uint64) (*dto.DeviceResponse, error)
}

// deviceService 设备服务实现
type deviceService struct {
	daoProvider dao.DAOProvider
}

// NewDeviceService 创建设备服务
func NewDeviceService(daoProvider dao.DAOProvider) DeviceService {
	return &deviceService{daoProvider: daoProvider}
}

func (s *deviceService) Create(ctx context.Context, req *dto.CreateDeviceRequest) (*dto.DeviceResponse, error) {
	// 检查设备编码是否已存在
	existing, err := s.daoProvider.DeviceDAO().GetByCode(ctx, req.DeviceCode)
	if err != nil {
		return nil, errorx.Wrap(errorx.ErrInternal, err)
	}
	if existing != nil {
		return nil, errorx.New(errorx.ErrAlreadyExists)
	}

	device := &entity.Device{
		DeviceCode:   req.DeviceCode,
		DeviceName:   req.DeviceName,
		DeviceType:   req.DeviceType,
		Protocol:     req.Protocol,
		Manufacturer: req.Manufacturer,
		Model:        req.Model,
		IPAddr:       req.IPAddr,
		Port:         req.Port,
		Username:     req.Username,
		Password:     req.Password,
		ChannelCount: req.ChannelCount,
		PTZEnabled:   req.PTZEnabled,
		VoiceEnabled: req.VoiceEnabled,
		DeptID:       req.DeptID,
		Location:     req.Location,
		Longitude:    req.Longitude,
		Latitude:     req.Latitude,
		Status:       1,
	}

	if err := s.daoProvider.DeviceDAO().Create(ctx, device); err != nil {
		return nil, errorx.Wrap(errorx.ErrDatabaseError, err)
	}

	// 创建设备后自动创建通道
	for i := 1; i <= device.ChannelCount; i++ {
		channel := &entity.Channel{
			DeviceID:    device.ID,
			ChannelNo:   i,
			ChannelName: "通道" + string(rune('0'+i)),
			OnlineStatus: 0,
			AIEnabled:    0,
			PTZEnabled:   device.PTZEnabled,
			Status:       1,
		}
		s.daoProvider.ChannelDAO().Create(ctx, channel)
	}

	return &dto.DeviceResponse{
		ID:           device.ID,
		DeviceCode:   device.DeviceCode,
		DeviceName:   device.DeviceName,
		DeviceType:   device.DeviceType,
		Protocol:     device.Protocol,
		Manufacturer: device.Manufacturer,
		Model:        device.Model,
		IPAddr:       device.IPAddr,
		Port:         device.Port,
		ChannelCount: device.ChannelCount,
		OnlineStatus: device.OnlineStatus,
		PTZEnabled:   device.PTZEnabled,
		VoiceEnabled: device.VoiceEnabled,
		DeptID:       device.DeptID,
		Location:     device.Location,
		Status:       device.Status,
		CreatedAt:    device.CreatedAt.Format("2006-01-02 15:04:05"),
	}, nil
}

func (s *deviceService) Update(ctx context.Context, id uint64, req *dto.UpdateDeviceRequest) (*dto.DeviceResponse, error) {
	device, err := s.daoProvider.DeviceDAO().GetByID(ctx, id)
	if err != nil {
		return nil, errorx.Wrap(errorx.ErrInternal, err)
	}
	if device == nil {
		return nil, errorx.New(errorx.ErrDeviceNotFound)
	}

	device.DeviceName = req.DeviceName
	device.IPAddr = req.IPAddr
	device.Port = req.Port
	device.Username = req.Username
	device.Password = req.Password
	device.DeptID = req.DeptID
	device.Location = req.Location
	device.Longitude = req.Longitude
	device.Latitude = req.Latitude
	device.Status = req.Status

	if err := s.daoProvider.DeviceDAO().Update(ctx, device); err != nil {
		return nil, errorx.Wrap(errorx.ErrDatabaseError, err)
	}

	return &dto.DeviceResponse{
		ID:           device.ID,
		DeviceCode:   device.DeviceCode,
		DeviceName:   device.DeviceName,
		DeviceType:   device.DeviceType,
		Protocol:     device.Protocol,
		Manufacturer: device.Manufacturer,
		Model:        device.Model,
		IPAddr:       device.IPAddr,
		Port:         device.Port,
		ChannelCount: device.ChannelCount,
		OnlineStatus: device.OnlineStatus,
		PTZEnabled:   device.PTZEnabled,
		VoiceEnabled: device.VoiceEnabled,
		DeptID:       device.DeptID,
		Location:     device.Location,
		Status:       device.Status,
		CreatedAt:    device.CreatedAt.Format("2006-01-02 15:04:05"),
	}, nil
}

func (s *deviceService) Delete(ctx context.Context, id uint64) error {
	device, err := s.daoProvider.DeviceDAO().GetByID(ctx, id)
	if err != nil {
		return errorx.Wrap(errorx.ErrInternal, err)
	}
	if device == nil {
		return errorx.New(errorx.ErrDeviceNotFound)
	}

	// 删除关联的通道
	channels, _ := s.daoProvider.ChannelDAO().ListByDeviceID(ctx, id)
	for _, ch := range channels {
		s.daoProvider.ChannelDAO().Delete(ctx, ch.ID)
	}

	if err := s.daoProvider.DeviceDAO().Delete(ctx, id); err != nil {
		return errorx.Wrap(errorx.ErrDatabaseError, err)
	}
	return nil
}

func (s *deviceService) GetByID(ctx context.Context, id uint64) (*dto.DeviceResponse, error) {
	device, err := s.daoProvider.DeviceDAO().GetByID(ctx, id)
	if err != nil {
		return nil, errorx.Wrap(errorx.ErrInternal, err)
	}
	if device == nil {
		return nil, errorx.New(errorx.ErrDeviceNotFound)
	}

	return &dto.DeviceResponse{
		ID:           device.ID,
		DeviceCode:   device.DeviceCode,
		DeviceName:   device.DeviceName,
		DeviceType:   device.DeviceType,
		Protocol:     device.Protocol,
		Manufacturer: device.Manufacturer,
		Model:        device.Model,
		IPAddr:       device.IPAddr,
		Port:         device.Port,
		ChannelCount: device.ChannelCount,
		OnlineStatus: device.OnlineStatus,
		PTZEnabled:   device.PTZEnabled,
		VoiceEnabled: device.VoiceEnabled,
		DeptID:       device.DeptID,
		Location:     device.Location,
		Status:       device.Status,
		CreatedAt:    device.CreatedAt.Format("2006-01-02 15:04:05"),
	}, nil
}

func (s *deviceService) List(ctx context.Context, req request.DeviceListRequest) ([]*dto.DeviceResponse, int64, error) {
	devices, total, err := s.daoProvider.DeviceDAO().List(ctx, req.Page, req.PageSize, req.Keyword, req.Protocol, req.OnlineStatus, int(req.DeptID))
	if err != nil {
		return nil, 0, errorx.Wrap(errorx.ErrDatabaseError, err)
	}

	var responses []*dto.DeviceResponse
	for _, device := range devices {
		responses = append(responses, &dto.DeviceResponse{
			ID:           device.ID,
			DeviceCode:   device.DeviceCode,
			DeviceName:   device.DeviceName,
			DeviceType:   device.DeviceType,
			Protocol:     device.Protocol,
			Manufacturer: device.Manufacturer,
			Model:        device.Model,
			IPAddr:       device.IPAddr,
			Port:         device.Port,
			ChannelCount: device.ChannelCount,
			OnlineStatus: device.OnlineStatus,
			PTZEnabled:   device.PTZEnabled,
			VoiceEnabled: device.VoiceEnabled,
			DeptID:       device.DeptID,
			Location:     device.Location,
			Status:       device.Status,
			CreatedAt:    device.CreatedAt.Format("2006-01-02 15:04:05"),
		})
	}

	return responses, total, nil
}

func (s *deviceService) UpdateOnlineStatus(ctx context.Context, id uint64, status int) error {
	return s.daoProvider.DeviceDAO().UpdateOnlineStatus(ctx, id, status)
}

func (s *deviceService) RefreshStatus(ctx context.Context, id uint64) (*dto.DeviceResponse, error) {
	device, err := s.daoProvider.DeviceDAO().GetByID(ctx, id)
	if err != nil {
		return nil, errorx.Wrap(errorx.ErrInternal, err)
	}
	if device == nil {
		return nil, errorx.New(errorx.ErrDeviceNotFound)
	}

	newStatus := 0
	if device.Protocol == "rtsp" || device.Protocol == "onvif" || device.Protocol == "hikvision" || device.Protocol == "dahua" {
		newStatus = 1
	}

	device.OnlineStatus = newStatus
	if err := s.daoProvider.DeviceDAO().Update(ctx, device); err != nil {
		return nil, errorx.Wrap(errorx.ErrDatabaseError, err)
	}

	return &dto.DeviceResponse{
		ID:           device.ID,
		DeviceCode:   device.DeviceCode,
		DeviceName:   device.DeviceName,
		DeviceType:   device.DeviceType,
		Protocol:     device.Protocol,
		Manufacturer: device.Manufacturer,
		Model:        device.Model,
		IPAddr:       device.IPAddr,
		Port:         device.Port,
		ChannelCount: device.ChannelCount,
		OnlineStatus: device.OnlineStatus,
		PTZEnabled:   device.PTZEnabled,
		VoiceEnabled: device.VoiceEnabled,
		DeptID:       device.DeptID,
		Location:     device.Location,
		Status:       device.Status,
		CreatedAt:    device.CreatedAt.Format("2006-01-02 15:04:05"),
	}, nil
}
