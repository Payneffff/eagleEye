package entity

import (
	"time"

	"gorm.io/gorm"
)

// Device 设备实体
type Device struct {
	ID             uint64         `gorm:"primaryKey;autoIncrement" json:"id"`
	DeviceCode     string         `gorm:"size:64;not null;uniqueIndex" json:"device_code"`
	DeviceName     string         `gorm:"size:128;not null" json:"device_name"`
	DeviceType     int            `gorm:"default:1;comment:1-IPC,2-NVR,3-DVR" json:"device_type"`
	Protocol       string         `gorm:"size:32;default:'RTSP'" json:"protocol"`
	Manufacturer   string         `gorm:"size:32" json:"manufacturer"`
	Model          string         `gorm:"size:64" json:"model"`
	SerialNumber   string         `gorm:"size:64" json:"serial_number"`
	IPAddress      string         `gorm:"size:64;column:ip_address" json:"ip_address"`
	Port           int            `gorm:"default:554" json:"port"`
	Username       string         `gorm:"size:64" json:"-"`
	Password       string         `gorm:"size:128" json:"-"`
	StreamURL      string         `gorm:"size:512" json:"stream_url"`
	GBDeviceID     string         `gorm:"size:64;column:gb_device_id" json:"gb_device_id"`
	GBPlatformID   string         `gorm:"size:64;column:gb_platform_id" json:"gb_platform_id"`
	ChannelCount   int            `gorm:"default:1" json:"channel_count"`
	OnlineStatus   int            `gorm:"default:0;comment:0-离线,1-在线" json:"online_status"`
	LastOnlineAt   *time.Time     `json:"last_online_at"`
	PTZEnabled     int            `gorm:"default:0" json:"ptz_enabled"`
	VoiceEnabled   int            `gorm:"default:0" json:"voice_enabled"`
	DeptID         uint64         `gorm:"index" json:"dept_id"`
	Location       string         `gorm:"size:256" json:"location"`
	Longitude      float64        `json:"longitude"`
	Latitude       float64        `json:"latitude"`
	Status         int            `gorm:"default:1" json:"status"`
	Remark         string         `gorm:"size:512" json:"remark"`
	CreatedAt      time.Time      `json:"created_at"`
	UpdatedAt      time.Time      `json:"updated_at"`
	DeletedAt      gorm.DeletedAt `gorm:"index" json:"-"`
}

// TableName 表名
func (Device) TableName() string {
	return "device"
}

// Channel 通道实体
type Channel struct {
	ID           uint64         `gorm:"primaryKey;autoIncrement" json:"id"`
	DeviceID     uint64         `gorm:"index;not null" json:"device_id"`
	ChannelNo    int            `gorm:"not null" json:"channel_no"`
	ChannelName  string         `gorm:"size:128" json:"channel_name"`
	StreamURL    string         `gorm:"size:512" json:"stream_url"`
	OnlineStatus int            `gorm:"default:0" json:"online_status"`
	AIEnabled    int            `gorm:"default:0" json:"ai_enabled"`
	AIConfigID   uint64         `json:"ai_config_id"`
	PTZEnabled   int            `gorm:"default:0" json:"ptz_enabled"`
	Status       int            `gorm:"default:1" json:"status"`
	CreatedAt    time.Time      `json:"created_at"`
	UpdatedAt    time.Time      `json:"updated_at"`
	DeletedAt    gorm.DeletedAt `gorm:"index" json:"-"`
}

// TableName 表名
func (Channel) TableName() string {
	return "channel"
}

// AIConfig AI配置实体
type AIConfig struct {
	ID                 uint64         `gorm:"primaryKey;autoIncrement" json:"id"`
	ConfigName         string         `gorm:"size:128;not null" json:"config_name"`
	ChannelID          uint64         `gorm:"index;not null" json:"channel_id"`
	DetectPerson       int            `gorm:"default:0" json:"detect_person"`
	DetectVehicle      int            `gorm:"default:0" json:"detect_vehicle"`
	DetectHelmet       int            `gorm:"default:0" json:"detect_helmet"`
	DetectVest         int            `gorm:"default:0" json:"detect_vest"`
	DetectIntrusion    int            `gorm:"default:0" json:"detect_intrusion"`
	DetectCrossline    int            `gorm:"default:0" json:"detect_crossline"`
	DetectGather       int            `gorm:"default:0" json:"detect_gather"`
	DetectLoiter       int            `gorm:"default:0" json:"detect_loiter"`
	DetectFire         int            `gorm:"default:0" json:"detect_fire"`
	DetectParking      int            `gorm:"default:0" json:"detect_parking"`
	ConfidenceThreshold float64       `gorm:"default:0.5" json:"confidence_threshold"`
	DetectInterval     int            `gorm:"default:1" json:"detect_interval"`
	ScheduleType       int            `gorm:"default:1;comment:1-全天,2-自定义" json:"schedule_type"`
	ScheduleConfig     string         `gorm:"type:text" json:"schedule_config"`
	SuppressDuration   int            `gorm:"default:60" json:"suppress_duration"`
	Status             int            `gorm:"default:1" json:"status"`
	CreatedAt          time.Time      `json:"created_at"`
	UpdatedAt          time.Time      `json:"updated_at"`
	DeletedAt          gorm.DeletedAt `gorm:"index" json:"-"`
}

// TableName 表名
func (AIConfig) TableName() string {
	return "ai_config"
}

// ROIConfig ROI配置实体
type ROIConfig struct {
	ID         uint64         `gorm:"primaryKey;autoIncrement" json:"id"`
	ConfigID   uint64         `gorm:"index;not null" json:"config_id"`
	ROIType    int            `gorm:"comment:1-检测区域,2-排除区域,3-越线检测" json:"roi_type"`
	ROIName    string         `gorm:"size:64" json:"roi_name"`
	Coordinates string        `gorm:"type:text" json:"coordinates"`
	Direction  int            `gorm:"comment:越线方向:1-A->B,2-B->A,3-双向" json:"direction"`
	Threshold  int            `gorm:"default:0;comment:聚集阈值" json:"threshold"`
	Duration   int            `gorm:"default:0;comment:徘徊时长(秒)" json:"duration"`
	Color      string         `gorm:"size:16;default:'#FF0000'" json:"color"`
	CreatedAt  time.Time      `json:"created_at"`
	UpdatedAt  time.Time      `json:"updated_at"`
	DeletedAt  gorm.DeletedAt `gorm:"index" json:"-"`
}

// TableName 表名
func (ROIConfig) TableName() string {
	return "roi_config"
}
