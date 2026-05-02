package camera

import (
	"context"
	"fmt"
	"strings"
	"sync"
)

type Manufacturer int

const (
	ManufacturerUnknown Manufacturer = iota
	ManufacturerHikvision
	ManufacturerDahua
	ManufacturerUniview
	ManufacturerTiandy
	ManufacturerGenericONVIF
)

var manuNames = map[Manufacturer]string{
	ManufacturerHikvision:    "海康威视",
	ManufacturerDahua:        "大华",
	ManufacturerUniview:      "宇视科技",
	ManufacturerTiandy:       "天地伟业",
	ManufacturerGenericONVIF: "通用ONVIF",
	ManufacturerUnknown:      "未知厂商",
}

func (m Manufacturer) String() string {
	if name, ok := manuNames[m]; ok {
		return name
	}
	return "未知厂商"
}

type DetectedDevice struct {
	IPAddress    string
	Manufacturer Manufacturer
	Model        string
	Firmware     string
	SerialNumber string
	MACAddress   string
	PTZEnabled   bool
	AudioEnabled bool
	Channels     []DetectedChannel
}

type DetectedChannel struct {
	No        int
	Name      string
	StreamURL string
}

type ManufacturerDetector struct {
	mu sync.Mutex
}

func NewManufacturerDetector() *ManufacturerDetector {
	return &ManufacturerDetector{}
}

func (d *ManufacturerDetector) Detect(ctx context.Context, ip string, port int, username, password string) (*DetectedDevice, error) {
	host := strings.TrimPrefix(ip, "http://")
	host = strings.TrimSuffix(host, "/")

	if port == 0 {
		port = 80
	}

	device := &DetectedDevice{
		IPAddress:    host,
		Manufacturer: ManufacturerUnknown,
	}

	if manu := tryONVIFDetection(ctx, host, port, username, password); manu != nil {
		device.Manufacturer = manu.Manufacturer
		device.Model = manu.Model
		device.Firmware = manu.Firmware
		device.SerialNumber = manu.SerialNumber
		device.PTZEnabled = manu.PTZEnabled
		device.Channels = manu.Channels
		return device, nil
	}

	if manu := tryISAPIDetection(ctx, host, port, username, password); manu != nil {
		device.Manufacturer = manu.Manufacturer
		device.Model = manu.Model
		device.Firmware = manu.Firmware
		device.PTZEnabled = manu.PTZEnabled
		return device, nil
	}

	if info := tryGenericDetection(ctx, host, port); info != nil {
		device.Manufacturer = info.Manufacturer
		device.Model = info.Model
		return device, nil
	}

	return device, nil
}

func (d *ManufacturerDetector) GetStreamURL(ctx context.Context, info DetectedDevice, channelNo int, protocol string) (string, error) {
	switch info.Manufacturer {
	case ManufacturerHikvision:
		return fmt.Sprintf("rtsp://%s/Streaming/Channels/%d01", info.IPAddress, channelNo), nil
	case ManufacturerDahua:
		return fmt.Sprintf("rtsp://%s/cam/realmonitor?channel=%d&subtype=0", info.IPAddress, channelNo), nil
	case ManufacturerUniview:
		return fmt.Sprintf("rtsp://%s/media/video%d", info.IPAddress, channelNo), nil
	case ManufacturerTiandy:
		return fmt.Sprintf("rtsp://%s/ch%d/main/av_stream", info.IPAddress, channelNo), nil
	default:
		return fmt.Sprintf("rtsp://%s/Streaming/Channels/%d01", info.IPAddress, channelNo), nil
	}
}

func (d *ManufacturerDetector) GetSnapshotURL(info DetectedDevice, channelNo int) string {
	switch info.Manufacturer {
	case ManufacturerHikvision:
		return fmt.Sprintf("http://%s/ISAPI/Streaming/channels/%d01/picture", info.IPAddress, channelNo)
	case ManufacturerDahua:
		return fmt.Sprintf("http://%s/cgi-bin/snapshot.cgi?channel=%d", info.IPAddress, channelNo)
	case ManufacturerUniview:
		return fmt.Sprintf("http://%s/snap.jpg?channel=%d", info.IPAddress, channelNo)
	case ManufacturerTiandy:
		return fmt.Sprintf("http://%s/cgi-bin/images_cgi?channel=%d", info.IPAddress, channelNo)
	default:
		return fmt.Sprintf("http://%s/ISAPI/Streaming/channels/%d01/picture", info.IPAddress, channelNo)
	}
}

func tryONVIFDetection(ctx context.Context, host string, port int, username, password string) *DetectedDevice {
	return nil
}

func tryISAPIDetection(ctx context.Context, host string, port int, username, password string) *DetectedDevice {
	return nil
}

func tryGenericDetection(ctx context.Context, host string, port int) *DetectedDevice {
	return nil
}

var SupportedManufacturers = []struct {
	Name        string
	ONVIF       bool
	RTSP        bool
	ISAPI       bool
	PTZ         bool
	SDKRequired bool
	SDKNote     string
}{
	{"海康威视 Hikvision", true, true, true, true, false, "ONVIF即可，ISAPI为增强协议"},
	{"大华 Dahua", true, true, false, true, false, "ONVIF即可"},
	{"宇视科技 Uniview", true, true, false, true, false, "ONVIF即可"},
	{"天地伟业 Tiandy", true, true, false, true, false, "ONVIF即可"},
	{"华为好望 Huawei HoloSens", true, true, false, true, false, "ONVIF即可"},
	{"科达 Kedacom", true, true, false, true, false, "ONVIF即可"},
	{"英飞拓 Infinova", true, true, false, true, false, "ONVIF即可"},
	{"蓝色星际 BlueStar", true, true, false, true, false, "ONVIF即可"},
	{"景阳 Sunell", true, true, false, true, false, "ONVIF即可"},
	{"同为数码 TVT", true, true, false, true, false, "ONVIF即可"},
	{"通用RTSP摄像头", false, true, false, false, false, "仅支持RTSP拉流，无PTZ"},
	{"RTMP/HTTP-FLV摄像头", false, false, false, false, false, "需直接配置流地址"},
	{"USB摄像头", false, false, false, false, false, "需通过ffmpeg转RTSP后接入"},
}
