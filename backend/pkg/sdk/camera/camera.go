package camera

import (
	"context"
)

// CameraSDK 摄像头SDK接口
type CameraSDK interface {
	Connect(ctx context.Context, config DeviceConfig) error
	Disconnect() error
	GetStreamURL(ctx context.Context, channelNo int, protocol string) (string, error)
	PTZControl(ctx context.Context, channelNo int, cmd PTZCommand) error
	StartVoiceTalk(ctx context.Context, channelNo int) error
	StopVoiceTalk(ctx context.Context) error
	SendVoiceData(data []byte) error
}

// DeviceConfig 设备配置
type DeviceConfig struct {
	ID           uint64 `json:"id"`
	DeviceCode   string `json:"device_code"`
	DeviceName   string `json:"device_name"`
	IPAddress    string `json:"ip_address"`
	Port         int    `json:"port"`
	Username     string `json:"username"`
	Password     string `json:"password"`
	Manufacturer string `json:"manufacturer"`
	Model        string `json:"model"`
	SerialNumber string `json:"serial_number"`
}

// PTZCommand 云台命令
type PTZCommand struct {
	Action   string  `json:"action"` // direction, zoom, focus, preset_call, preset_set, preset_del
	Direction string  `json:"direction,omitempty"` // up, down, left, right, leftup, leftdown, rightup, rightdown
	Speed     int     `json:"speed,omitempty"`
	Duration  int     `json:"duration,omitempty"` // ms, 0 = continuous
	PresetNo  int     `json:"preset_no,omitempty"`
	PresetName string `json:"preset_name,omitempty"`
}

// SDKFactory SDK工厂
type SDKFactory interface {
	Create(manufacturer string) (CameraSDK, error)
}
