package camera

import (
	"context"
	"fmt"

	"eagleeye/pkg/sdk/camera/onvif"
)

type CameraSDK interface {
	Connect(ctx context.Context, config DeviceConfig) error
	Disconnect() error
	GetStreamURL(ctx context.Context, channelNo int, protocol string) (string, error)
	PTZControl(ctx context.Context, channelNo int, cmd PTZCommand) error
	StartVoiceTalk(ctx context.Context, channelNo int) error
	StopVoiceTalk(ctx context.Context) error
	SendVoiceData(data []byte) error
	GetRawClient() *onvif.Client
	Config() DeviceConfig
}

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

type PTZCommand struct {
	Action     string `json:"action"`
	Direction  string `json:"direction,omitempty"`
	Speed      int    `json:"speed,omitempty"`
	Duration   int    `json:"duration,omitempty"`
	PresetNo   int    `json:"preset_no,omitempty"`
	PresetName string `json:"preset_name,omitempty"`
}

type SDKFactory interface {
	Create(config DeviceConfig) (CameraSDK, error)
}

type ptzClient struct {
	config   DeviceConfig
	onvifCli *onvif.Client
}

func NewPTZClient(config DeviceConfig) CameraSDK {
	return &ptzClient{config: config}
}

func (p *ptzClient) Connect(ctx context.Context, config DeviceConfig) error {
	p.config = config
	onvifCfg := onvif.DeviceConfig{
		IPAddress: config.IPAddress,
		Port:      config.Port,
		Username:  config.Username,
		Password:  config.Password,
	}
	cli := onvif.NewClient(onvifCfg)
	if err := cli.Connect(ctx); err != nil {
		return err
	}
	p.onvifCli = cli
	return nil
}

func (p *ptzClient) Disconnect() error {
	return nil
}

func (p *ptzClient) GetStreamURL(ctx context.Context, channelNo int, protocol string) (string, error) {
	if p.onvifCli == nil {
		if err := p.connectOnvif(ctx); err != nil {
			return p.buildDefaultRTSPURL(), nil
		}
	}

	url, err := p.onvifCli.GetStreamURL(ctx, protocol)
	if err != nil || url == "" {
		return p.buildDefaultRTSPURL(), nil
	}
	return url, nil
}

func (p *ptzClient) PTZControl(ctx context.Context, channelNo int, cmd PTZCommand) error {
	if p.onvifCli == nil {
		if err := p.connectOnvif(ctx); err != nil {
			return err
		}
	}

	speed := float64(cmd.Speed) / 100.0
	if speed <= 0 {
		speed = 0.5
	}

	switch cmd.Action {
	case "direction":
		return p.ptzDirection(ctx, cmd.Direction, speed)
	case "zoom":
		return p.ptzZoom(ctx, cmd.Direction, speed)
	case "focus":
		return p.ptzFocus(ctx, cmd.Direction, speed)
	case "stop":
		return p.onvifCli.PTZStop(ctx)
	case "preset_set":
		_, err := p.onvifCli.SetPreset(ctx, cmd.PresetName)
		return err
	case "preset_call":
		return p.onvifCli.GotoPreset(ctx, fmt.Sprintf("%d", cmd.PresetNo))
	case "preset_del":
		return p.onvifCli.RemovePreset(ctx, fmt.Sprintf("%d", cmd.PresetNo))
	default:
		return nil
	}
}

func (p *ptzClient) StartVoiceTalk(ctx context.Context, channelNo int) error {
	return nil
}

func (p *ptzClient) StopVoiceTalk(ctx context.Context) error {
	return nil
}

func (p *ptzClient) SendVoiceData(data []byte) error {
	return nil
}

func (p *ptzClient) GetRawClient() *onvif.Client {
	return p.onvifCli
}

func (p *ptzClient) Config() DeviceConfig {
	return p.config
}

func (p *ptzClient) connectOnvif(ctx context.Context) error {
	return p.Connect(ctx, p.config)
}

func (p *ptzClient) ptzDirection(ctx context.Context, direction string, speed float64) error {
	var pan, tilt float64
	switch direction {
	case "up":
		pan, tilt = 0, speed
	case "down":
		pan, tilt = 0, -speed
	case "left":
		pan, tilt = -speed, 0
	case "right":
		pan, tilt = speed, 0
	case "leftup":
		pan, tilt = -speed, speed
	case "leftdown":
		pan, tilt = -speed, -speed
	case "rightup":
		pan, tilt = speed, speed
	case "rightdown":
		pan, tilt = speed, -speed
	default:
		return nil
	}

	if err := p.onvifCli.PTZContinuousMove(ctx, pan, tilt, 0); err != nil {
		return err
	}

	if p.config.Port == 0 {
		select {
		case <-ctx.Done():
			return ctx.Err()
		}
	}

	return nil
}

func (p *ptzClient) ptzZoom(ctx context.Context, action string, speed float64) error {
	switch action {
	case "in", "zoom_in", "tele":
		return p.onvifCli.PTZContinuousMove(ctx, 0, 0, speed)
	case "out", "zoom_out", "wide":
		return p.onvifCli.PTZContinuousMove(ctx, 0, 0, -speed)
	}
	return p.onvifCli.PTZStop(ctx)
}

func (p *ptzClient) ptzFocus(ctx context.Context, action string, speed float64) error {
	switch action {
	case "near":
		return p.onvifCli.PTZContinuousMove(ctx, 0, 0, speed*0.5)
	case "far":
		return p.onvifCli.PTZContinuousMove(ctx, 0, 0, -speed*0.5)
	}
	return p.onvifCli.PTZStop(ctx)
}

func (p *ptzClient) buildDefaultRTSPURL() string {
	host := p.config.IPAddress
	port := p.config.Port
	if port == 0 {
		port = 554
	}
	return fmt.Sprintf("rtsp://%s:%s@%s:%d/Streaming/Channels/101",
		p.config.Username, p.config.Password, host, port)
}
