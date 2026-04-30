package service

import (
	"context"
	"eagleeye/internal/dao"
	"eagleeye/internal/model/dto"
	"eagleeye/internal/pkg/errorx"
)

// PTZService 云台控制服务接口
type PTZService interface {
	DirectionControl(ctx context.Context, channelID uint64, direction string, speed, duration int) error
	ZoomControl(ctx context.Context, channelID uint64, action string, speed int) error
	FocusControl(ctx context.Context, channelID uint64, action string, speed int) error
	SetPreset(ctx context.Context, channelID uint64, presetNo int, presetName string) error
	CallPreset(ctx context.Context, channelID uint64, presetNo int) error
	DeletePreset(ctx context.Context, channelID uint64, presetNo int) error
	GetPresets(ctx context.Context, channelID uint64) ([]dto.PresetResponse, error)
}

// ptzService 云台控制服务实现
type ptzService struct {
	daoProvider dao.DAOProvider
}

// NewPTZService 创建云台服务
func NewPTZService(daoProvider dao.DAOProvider) PTZService {
	return &ptzService{daoProvider: daoProvider}
}

func (s *ptzService) DirectionControl(ctx context.Context, channelID uint64, direction string, speed, duration int) error {
	channel, err := s.daoProvider.ChannelDAO().GetByID(ctx, channelID)
	if err != nil || channel == nil {
		return errorx.New(errorx.ErrChannelNotFound)
	}
	if channel.PTZEnabled != 1 {
		return errorx.New(errorx.ErrPtzNotSupported)
	}
	return nil
}

func (s *ptzService) ZoomControl(ctx context.Context, channelID uint64, action string, speed int) error {
	channel, err := s.daoProvider.ChannelDAO().GetByID(ctx, channelID)
	if err != nil || channel == nil {
		return errorx.New(errorx.ErrChannelNotFound)
	}
	if channel.PTZEnabled != 1 {
		return errorx.NewWithMsg(400, "该通道不支持云台控制")
	}
	return nil
}

func (s *ptzService) FocusControl(ctx context.Context, channelID uint64, action string, speed int) error {
	channel, err := s.daoProvider.ChannelDAO().GetByID(ctx, channelID)
	if err != nil || channel == nil {
		return errorx.New(errorx.ErrChannelNotFound)
	}
	if channel.PTZEnabled != 1 {
		return errorx.NewWithMsg(400, "该通道不支持云台控制")
	}
	return nil
}

func (s *ptzService) SetPreset(ctx context.Context, channelID uint64, presetNo int, presetName string) error {
	channel, err := s.daoProvider.ChannelDAO().GetByID(ctx, channelID)
	if err != nil || channel == nil {
		return errorx.New(errorx.ErrChannelNotFound)
	}
	if channel.PTZEnabled != 1 {
		return errorx.NewWithMsg(400, "该通道不支持云台控制")
	}
	return nil
}

func (s *ptzService) CallPreset(ctx context.Context, channelID uint64, presetNo int) error {
	channel, err := s.daoProvider.ChannelDAO().GetByID(ctx, channelID)
	if err != nil || channel == nil {
		return errorx.New(errorx.ErrChannelNotFound)
	}
	if channel.PTZEnabled != 1 {
		return errorx.NewWithMsg(400, "该通道不支持云台控制")
	}
	return nil
}

func (s *ptzService) DeletePreset(ctx context.Context, channelID uint64, presetNo int) error {
	channel, err := s.daoProvider.ChannelDAO().GetByID(ctx, channelID)
	if err != nil || channel == nil {
		return errorx.New(errorx.ErrChannelNotFound)
	}
	if channel.PTZEnabled != 1 {
		return errorx.NewWithMsg(400, "该通道不支持云台控制")
	}
	return nil
}

func (s *ptzService) GetPresets(ctx context.Context, channelID uint64) ([]dto.PresetResponse, error) {
	_, err := s.daoProvider.ChannelDAO().GetByID(ctx, channelID)
	if err != nil {
		return nil, errorx.New(errorx.ErrChannelNotFound)
	}
	return []dto.PresetResponse{
		{PresetNo: 1, PresetName: "大门"},
		{PresetNo: 2, PresetName: "停车场"},
	}, nil
}
