package service

import (
	"context"
	"eagleeye/internal/dao"
	"eagleeye/internal/model/dto"
	"eagleeye/internal/model/entity"
	"eagleeye/internal/model/request"
	"eagleeye/internal/pkg/errorx"
	"fmt"
)

type DeviceService interface {
	Create(ctx context.Context, req *dto.CreateDeviceRequest) (*dto.DeviceResponse, error)
	Update(ctx context.Context, id uint64, req *dto.UpdateDeviceRequest) (*dto.DeviceResponse, error)
	Delete(ctx context.Context, id uint64) error
	GetByID(ctx context.Context, id uint64) (*dto.DeviceResponse, error)
	List(ctx context.Context, req request.DeviceListRequest) ([]*dto.DeviceResponse, int64, error)
	UpdateOnlineStatus(ctx context.Context, id uint64, status int) error
	RefreshStatus(ctx context.Context, id uint64) (*dto.DeviceResponse, error)
}

type deviceService struct {
	daoProvider dao.DAOProvider
}

func NewDeviceService(daoProvider dao.DAOProvider) DeviceService {
	return &deviceService{daoProvider: daoProvider}
}

func deviceToResponse(device *entity.Device) *dto.DeviceResponse {
	return &dto.DeviceResponse{
		ID:           device.ID,
		DeviceCode:   device.DeviceCode,
		DeviceName:   device.DeviceName,
		DeviceType:   device.DeviceType,
		Protocol:     device.Protocol,
		Manufacturer: device.Manufacturer,
		Model:        device.Model,
		IPAddress:    device.IPAddress,
		Port:         device.Port,
		StreamURL:    device.StreamURL,
		GBDeviceID:   device.GBDeviceID,
		GBPlatformID: device.GBPlatformID,
		ChannelCount: device.ChannelCount,
		OnlineStatus: device.OnlineStatus,
		PTZEnabled:   device.PTZEnabled,
		VoiceEnabled: device.VoiceEnabled,
		DeptID:       device.DeptID,
		Location:     device.Location,
		Longitude:    device.Longitude,
		Latitude:     device.Latitude,
		Status:       device.Status,
		Remark:       device.Remark,
		CreatedAt:    device.CreatedAt.Format("2006-01-02 15:04:05"),
	}
}

func (s *deviceService) Create(ctx context.Context, req *dto.CreateDeviceRequest) (*dto.DeviceResponse, error) {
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
		IPAddress:    req.IPAddress,
		Port:         req.Port,
		Username:     req.Username,
		Password:     req.Password,
		StreamURL:    req.StreamURL,
		GBDeviceID:   req.GBDeviceID,
		GBPlatformID: req.GBPlatformID,
		ChannelCount: req.ChannelCount,
		PTZEnabled:   req.PTZEnabled,
		VoiceEnabled: req.VoiceEnabled,
		DeptID:       req.DeptID,
		Location:     req.Location,
		Longitude:    req.Longitude,
		Latitude:     req.Latitude,
		Remark:       req.Remark,
		Status:       1,
	}

	db := s.daoProvider.DB()
	tx := db.WithContext(ctx).Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	if err := tx.Create(device).Error; err != nil {
		tx.Rollback()
		return nil, errorx.Wrap(errorx.ErrDatabaseError, err)
	}

	for i := 1; i <= device.ChannelCount; i++ {
		channel := &entity.Channel{
			DeviceID:     device.ID,
			ChannelNo:    i,
			ChannelName:  fmt.Sprintf("通道%d", i),
			OnlineStatus: 0,
			AIEnabled:    0,
			PTZEnabled:   device.PTZEnabled,
			Status:       1,
		}
		if err := tx.Create(channel).Error; err != nil {
			tx.Rollback()
			return nil, errorx.Wrap(errorx.ErrDatabaseError, err)
		}
	}

	if err := tx.Commit().Error; err != nil {
		return nil, errorx.Wrap(errorx.ErrDatabaseError, err)
	}

	return deviceToResponse(device), nil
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
	device.IPAddress = req.IPAddress
	device.Port = req.Port
	device.Username = req.Username
	device.Password = req.Password
	device.StreamURL = req.StreamURL
	device.GBDeviceID = req.GBDeviceID
	device.GBPlatformID = req.GBPlatformID
	device.DeptID = req.DeptID
	device.Location = req.Location
	device.Longitude = req.Longitude
	device.Latitude = req.Latitude
	device.Status = req.Status
	device.Remark = req.Remark

	if err := s.daoProvider.DeviceDAO().Update(ctx, device); err != nil {
		return nil, errorx.Wrap(errorx.ErrDatabaseError, err)
	}

	return deviceToResponse(device), nil
}

func (s *deviceService) Delete(ctx context.Context, id uint64) error {
	device, err := s.daoProvider.DeviceDAO().GetByID(ctx, id)
	if err != nil {
		return errorx.Wrap(errorx.ErrInternal, err)
	}
	if device == nil {
		return errorx.New(errorx.ErrDeviceNotFound)
	}

	db := s.daoProvider.DB()
	tx := db.WithContext(ctx).Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	if err := tx.Where("device_id = ?", id).Delete(&entity.Channel{}).Error; err != nil {
		tx.Rollback()
		return errorx.Wrap(errorx.ErrDatabaseError, err)
	}
	if err := tx.Delete(device).Error; err != nil {
		tx.Rollback()
		return errorx.Wrap(errorx.ErrDatabaseError, err)
	}

	return tx.Commit().Error
}

func (s *deviceService) GetByID(ctx context.Context, id uint64) (*dto.DeviceResponse, error) {
	device, err := s.daoProvider.DeviceDAO().GetByID(ctx, id)
	if err != nil {
		return nil, errorx.Wrap(errorx.ErrInternal, err)
	}
	if device == nil {
		return nil, errorx.New(errorx.ErrDeviceNotFound)
	}

	return deviceToResponse(device), nil
}

func (s *deviceService) List(ctx context.Context, req request.DeviceListRequest) ([]*dto.DeviceResponse, int64, error) {
	devices, total, err := s.daoProvider.DeviceDAO().List(ctx, req.Page, req.PageSize, req.Keyword, req.Protocol, req.OnlineStatus, int(req.DeptID))
	if err != nil {
		return nil, 0, errorx.Wrap(errorx.ErrDatabaseError, err)
	}

	var responses []*dto.DeviceResponse
	for _, device := range devices {
		responses = append(responses, deviceToResponse(device))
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
	if device.StreamURL != "" || device.Protocol == "rtsp" || device.Protocol == "onvif" || device.Protocol == "hikvision" || device.Protocol == "dahua" || device.Protocol == "gb28181" {
		newStatus = 1
	}

	device.OnlineStatus = newStatus
	if err := s.daoProvider.DeviceDAO().Update(ctx, device); err != nil {
		return nil, errorx.Wrap(errorx.ErrDatabaseError, err)
	}

	return deviceToResponse(device), nil
}
