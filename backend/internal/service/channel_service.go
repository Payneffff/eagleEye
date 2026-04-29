package service

import (
	"context"
	"eagleeye/internal/dao"
	"eagleeye/internal/model/dto"
	"eagleeye/internal/model/entity"
	"eagleeye/internal/model/request"
	"eagleeye/internal/pkg/errorx"
)

// ChannelService 通道服务接口
type ChannelService interface {
	List(ctx context.Context, req request.ChannelListRequest) ([]*dto.ChannelResponse, int64, error)
	GetByID(ctx context.Context, id uint64) (*dto.ChannelResponse, error)
	ListByDeviceID(ctx context.Context, deviceID uint64) ([]*dto.ChannelResponse, error)
	Update(ctx context.Context, id uint64, req *dto.UpdateChannelRequest) (*dto.ChannelResponse, error)
}

// channelService 通道服务实现
type channelService struct {
	daoProvider dao.DAOProvider
}

// NewChannelService 创建通道服务
func NewChannelService(daoProvider dao.DAOProvider) ChannelService {
	return &channelService{daoProvider: daoProvider}
}

func (s *channelService) List(ctx context.Context, req request.ChannelListRequest) ([]*dto.ChannelResponse, int64, error) {
	channels, total, err := s.daoProvider.ChannelDAO().List(ctx, req.Page, req.PageSize, req.DeviceID, req.OnlineStatus)
	if err != nil {
		return nil, 0, errorx.Wrap(errorx.ErrDatabaseError, err)
	}

	var responses []*dto.ChannelResponse
	for _, ch := range channels {
		responses = append(responses, &dto.ChannelResponse{
			ID:           ch.ID,
			DeviceID:     ch.DeviceID,
			ChannelNo:    ch.ChannelNo,
			ChannelName:  ch.ChannelName,
			StreamURL:    ch.StreamURL,
			OnlineStatus: ch.OnlineStatus,
			AIEnabled:    ch.AIEnabled,
			AIConfigID:   ch.AIConfigID,
			PTZEnabled:   ch.PTZEnabled,
			Status:       ch.Status,
		})
	}

	return responses, total, nil
}

func (s *channelService) GetByID(ctx context.Context, id uint64) (*dto.ChannelResponse, error) {
	channel, err := s.daoProvider.ChannelDAO().GetByID(ctx, id)
	if err != nil {
		return nil, errorx.Wrap(errorx.ErrInternal, err)
	}
	if channel == nil {
		return nil, errorx.New(errorx.ErrChannelNotFound)
	}

	return &dto.ChannelResponse{
		ID:           channel.ID,
		DeviceID:     channel.DeviceID,
		ChannelNo:    channel.ChannelNo,
		ChannelName:  channel.ChannelName,
		StreamURL:    channel.StreamURL,
		OnlineStatus: channel.OnlineStatus,
		AIEnabled:    channel.AIEnabled,
		AIConfigID:   channel.AIConfigID,
		PTZEnabled:   channel.PTZEnabled,
		Status:       channel.Status,
	}, nil
}

func (s *channelService) ListByDeviceID(ctx context.Context, deviceID uint64) ([]*dto.ChannelResponse, error) {
	channels, err := s.daoProvider.ChannelDAO().ListByDeviceID(ctx, deviceID)
	if err != nil {
		return nil, errorx.Wrap(errorx.ErrDatabaseError, err)
	}

	var responses []*dto.ChannelResponse
	for _, ch := range channels {
		responses = append(responses, &dto.ChannelResponse{
			ID:           ch.ID,
			DeviceID:     ch.DeviceID,
			ChannelNo:    ch.ChannelNo,
			ChannelName:  ch.ChannelName,
			StreamURL:    ch.StreamURL,
			OnlineStatus: ch.OnlineStatus,
			AIEnabled:    ch.AIEnabled,
			AIConfigID:   ch.AIConfigID,
			PTZEnabled:   ch.PTZEnabled,
			Status:       ch.Status,
		})
	}

	return responses, nil
}

func (s *channelService) Update(ctx context.Context, id uint64, req *dto.UpdateChannelRequest) (*dto.ChannelResponse, error) {
	channel, err := s.daoProvider.ChannelDAO().GetByID(ctx, id)
	if err != nil {
		return nil, errorx.Wrap(errorx.ErrInternal, err)
	}
	if channel == nil {
		return nil, errorx.New(errorx.ErrChannelNotFound)
	}

	channel.ChannelName = req.ChannelName
	channel.AIEnabled = req.AIEnabled
	channel.PTZEnabled = req.PTZEnabled
	channel.Status = req.Status

	if err := s.daoProvider.ChannelDAO().Update(ctx, channel); err != nil {
		return nil, errorx.Wrap(errorx.ErrDatabaseError, err)
	}

	return s.GetByID(ctx, id)
}
