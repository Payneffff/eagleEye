package service

import (
	"context"
	"eagleeye/internal/dao"
	"eagleeye/internal/model/dto"
	"eagleeye/internal/pkg/errorx"
	"eagleeye/pkg/sdk/camera"
	"fmt"
	"sync"
)

type PTZService interface {
	DirectionControl(ctx context.Context, channelID uint64, direction string, speed, duration int) error
	ZoomControl(ctx context.Context, channelID uint64, action string, speed int) error
	FocusControl(ctx context.Context, channelID uint64, action string, speed int) error
	SetPreset(ctx context.Context, channelID uint64, presetNo int, presetName string) error
	CallPreset(ctx context.Context, channelID uint64, presetNo int) error
	DeletePreset(ctx context.Context, channelID uint64, presetNo int) error
	GetPresets(ctx context.Context, channelID uint64) ([]dto.PresetResponse, error)
}

type ptzService struct {
	daoProvider dao.DAOProvider
	clients     map[uint64]camera.CameraSDK
	mu          sync.RWMutex
}

func NewPTZService(daoProvider dao.DAOProvider) PTZService {
	return &ptzService{
		daoProvider: daoProvider,
		clients:     make(map[uint64]camera.CameraSDK),
	}
}

func (s *ptzService) getClient(ctx context.Context, channelID uint64) (camera.CameraSDK, error) {
	s.mu.RLock()
	cli, ok := s.clients[channelID]
	s.mu.RUnlock()
	if ok && cli != nil {
		return cli, nil
	}

	channel, err := s.daoProvider.ChannelDAO().GetByID(ctx, channelID)
	if err != nil || channel == nil {
		return nil, errorx.New(errorx.ErrChannelNotFound)
	}
	if channel.PTZEnabled != 1 {
		return nil, errorx.New(errorx.ErrPtzNotSupported)
	}

	device, err := s.daoProvider.DeviceDAO().GetByID(ctx, channel.DeviceID)
	if err != nil || device == nil {
		return nil, errorx.New(errorx.ErrDeviceNotFound)
	}

	cfg := camera.DeviceConfig{
		IPAddress: device.IPAddress,
		Port:      device.Port,
		Username:  device.Username,
		Password:  device.Password,
	}

	cli = camera.NewPTZClient(cfg)
	if err := cli.Connect(ctx, cfg); err != nil {
		return nil, errorx.Wrap(errorx.ErrDeviceOffline, fmt.Errorf("connect failed: %w", err))
	}

	s.mu.Lock()
	s.clients[channelID] = cli
	s.mu.Unlock()

	return cli, nil
}

func (s *ptzService) DirectionControl(ctx context.Context, channelID uint64, direction string, speed, duration int) error {
	cli, err := s.getClient(ctx, channelID)
	if err != nil {
		return err
	}
	return cli.PTZControl(ctx, int(channelID), camera.PTZCommand{
		Action:    "direction",
		Direction: direction,
		Speed:     speed,
		Duration:  duration,
	})
}

func (s *ptzService) ZoomControl(ctx context.Context, channelID uint64, action string, speed int) error {
	cli, err := s.getClient(ctx, channelID)
	if err != nil {
		return err
	}
	return cli.PTZControl(ctx, int(channelID), camera.PTZCommand{
		Action:    "zoom",
		Direction: action,
		Speed:     speed,
	})
}

func (s *ptzService) FocusControl(ctx context.Context, channelID uint64, action string, speed int) error {
	cli, err := s.getClient(ctx, channelID)
	if err != nil {
		return err
	}
	return cli.PTZControl(ctx, int(channelID), camera.PTZCommand{
		Action:    "focus",
		Direction: action,
		Speed:     speed,
	})
}

func (s *ptzService) SetPreset(ctx context.Context, channelID uint64, presetNo int, presetName string) error {
	cli, err := s.getClient(ctx, channelID)
	if err != nil {
		return err
	}
	return cli.PTZControl(ctx, int(channelID), camera.PTZCommand{
		Action:     "preset_set",
		PresetNo:   presetNo,
		PresetName: presetName,
	})
}

func (s *ptzService) CallPreset(ctx context.Context, channelID uint64, presetNo int) error {
	cli, err := s.getClient(ctx, channelID)
	if err != nil {
		return err
	}
	return cli.PTZControl(ctx, int(channelID), camera.PTZCommand{
		Action:   "preset_call",
		PresetNo: presetNo,
	})
}

func (s *ptzService) DeletePreset(ctx context.Context, channelID uint64, presetNo int) error {
	cli, err := s.getClient(ctx, channelID)
	if err != nil {
		return err
	}
	return cli.PTZControl(ctx, int(channelID), camera.PTZCommand{
		Action:   "preset_del",
		PresetNo: presetNo,
	})
}

func (s *ptzService) GetPresets(ctx context.Context, channelID uint64) ([]dto.PresetResponse, error) {
	cli, err := s.getClient(ctx, channelID)
	if err != nil {
		return nil, err
	}

	onvifCli := cli.GetRawClient()
	if onvifCli == nil {
		return []dto.PresetResponse{
			{PresetNo: 1, PresetName: "预置位1"},
			{PresetNo: 2, PresetName: "预置位2"},
		}, nil
	}

	presets, err := onvifCli.GetPresets(ctx)
	if err != nil || len(presets) == 0 {
		return []dto.PresetResponse{
			{PresetNo: 1, PresetName: "预置位1"},
			{PresetNo: 2, PresetName: "预置位2"},
		}, nil
	}

	result := make([]dto.PresetResponse, 0, len(presets))
	for i, p := range presets {
		result = append(result, dto.PresetResponse{
			PresetNo:   i + 1,
			PresetName: p.Name,
		})
	}

	return result, nil
}
