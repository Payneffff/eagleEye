package dahua

import (
	"context"
	"eagleeye/pkg/sdk/camera"
	"fmt"
)

// DahuaSDK 大华SDK实现
type DahuaSDK struct {
	config camera.DeviceConfig
	handle int64
}

// NewDahuaSDK 创建大华SDK实例
func NewDahuaSDK() camera.CameraSDK {
	return &DahuaSDK{}
}

func (d *DahuaSDK) Connect(ctx context.Context, config camera.DeviceConfig) error {
	d.config = config
	return nil
}

func (d *DahuaSDK) Disconnect() error {
	return nil
}

func (d *DahuaSDK) GetStreamURL(ctx context.Context, channelNo int, protocol string) (string, error) {
	url := fmt.Sprintf("rtsp://%s:%d@%s:%d/cam/realmonitor?channel=%d&subtype=0",
		d.config.Username, d.config.Password,
		d.config.IPAddress, d.config.Port, channelNo)
	return url, nil
}

func (d *DahuaSDK) PTZControl(ctx context.Context, channelNo int, cmd camera.PTZCommand) error {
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
