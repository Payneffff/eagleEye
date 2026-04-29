package hikvision

import (
	"context"
	"eagleeye/pkg/sdk/camera"
	"fmt"
)

// HikvisionSDK 海康威视SDK实现
type HikvisionSDK struct {
	config camera.DeviceConfig
	handle int64
}

// NewHikvisionSDK 创建海康SDK实例
func NewHikvisionSDK() camera.CameraSDK {
	return &HikvisionSDK{}
}

func (h *HikvisionSDK) Connect(ctx context.Context, config camera.DeviceConfig) error {
	h.config = config
	return nil
}

func (h *HikvisionSDK) Disconnect() error {
	return nil
}

func (h *HikvisionSDK) GetStreamURL(ctx context.Context, channelNo int, protocol string) (string, error) {
	url := fmt.Sprintf("rtsp://%s:%d@%s:%d/h264/ch%02d/main/av_stream",
		h.config.Username, h.config.Password,
		h.config.IPAddress, h.config.Port, channelNo)
	return url, nil
}

func (h *HikvisionSDK) PTZControl(ctx context.Context, channelNo int, cmd camera.PTZCommand) error {
	switch cmd.Action {
	case "direction":
	case "zoom":
	case "focus":
	case "preset_set":
	case "preset_call":
	case "preset_del":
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
