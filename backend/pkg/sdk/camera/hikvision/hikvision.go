package hikvision

import (
	"context"
	"eagleeye/pkg/sdk/camera"
	"eagleeye/pkg/sdk/camera/onvif"
)

type HikvisionSDK struct {
	client camera.CameraSDK
	config camera.DeviceConfig
	handle int64
}

func NewHikvisionSDK() camera.CameraSDK {
	return &HikvisionSDK{}
}

func (h *HikvisionSDK) Connect(ctx context.Context, config camera.DeviceConfig) error {
	h.config = config
	h.client = camera.NewPTZClient(config)
	return h.client.Connect(ctx, config)
}

func (h *HikvisionSDK) Disconnect() error {
	if h.client != nil {
		return h.client.Disconnect()
	}
	return nil
}

func (h *HikvisionSDK) GetStreamURL(ctx context.Context, channelNo int, protocol string) (string, error) {
	if h.client == nil {
		_ = h.Connect(ctx, h.config)
	}
	if h.client != nil {
		return h.client.GetStreamURL(ctx, channelNo, protocol)
	}

	defaultURL := camera.NewPTZClient(h.config)
	return defaultURL.GetStreamURL(ctx, channelNo, protocol)
}

func (h *HikvisionSDK) PTZControl(ctx context.Context, channelNo int, cmd camera.PTZCommand) error {
	if h.client == nil {
		_ = h.Connect(ctx, h.config)
	}
	if h.client != nil {
		return h.client.PTZControl(ctx, channelNo, cmd)
	}
	return nil
}

func (h *HikvisionSDK) StartVoiceTalk(ctx context.Context, channelNo int) error {
	return nil
}

func (h *HikvisionSDK) StopVoiceTalk(ctx context.Context) error {
	return nil
}

func (h *HikvisionSDK) SendVoiceData(data []byte) error {
	return nil
}

func (h *HikvisionSDK) GetRawClient() *onvif.Client {
	if h.client != nil {
		return h.client.GetRawClient()
	}
	return nil
}

func (h *HikvisionSDK) Config() camera.DeviceConfig {
	return h.config
}
