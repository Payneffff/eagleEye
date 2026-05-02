package dahua

import (
	"context"
	"eagleeye/pkg/sdk/camera"
	"eagleeye/pkg/sdk/camera/onvif"
)

type DahuaSDK struct {
	client camera.CameraSDK
	config camera.DeviceConfig
	handle int64
}

func NewDahuaSDK() camera.CameraSDK {
	return &DahuaSDK{}
}

func (d *DahuaSDK) Connect(ctx context.Context, config camera.DeviceConfig) error {
	d.config = config
	d.client = camera.NewPTZClient(config)
	return d.client.Connect(ctx, config)
}

func (d *DahuaSDK) Disconnect() error {
	if d.client != nil {
		return d.client.Disconnect()
	}
	return nil
}

func (d *DahuaSDK) GetStreamURL(ctx context.Context, channelNo int, protocol string) (string, error) {
	if d.client == nil {
		_ = d.Connect(ctx, d.config)
	}
	if d.client != nil {
		return d.client.GetStreamURL(ctx, channelNo, protocol)
	}

	defaultURL := camera.NewPTZClient(d.config)
	return defaultURL.GetStreamURL(ctx, channelNo, protocol)
}

func (d *DahuaSDK) PTZControl(ctx context.Context, channelNo int, cmd camera.PTZCommand) error {
	if d.client == nil {
		_ = d.Connect(ctx, d.config)
	}
	if d.client != nil {
		return d.client.PTZControl(ctx, channelNo, cmd)
	}
	return nil
}

func (d *DahuaSDK) StartVoiceTalk(ctx context.Context, channelNo int) error {
	return nil
}

func (d *DahuaSDK) StopVoiceTalk(ctx context.Context) error {
	return nil
}

func (d *DahuaSDK) SendVoiceData(data []byte) error {
	return nil
}

func (d *DahuaSDK) GetRawClient() *onvif.Client {
	if d.client != nil {
		return d.client.GetRawClient()
	}
	return nil
}

func (d *DahuaSDK) Config() camera.DeviceConfig {
	return d.config
}
