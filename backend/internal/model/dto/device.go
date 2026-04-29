package dto

// CreateDeviceRequest 创建设备请求
type CreateDeviceRequest struct {
	DeviceCode   string  `json:"device_code" binding:"required"`
	DeviceName   string  `json:"device_name" binding:"required"`
	DeviceType   int     `json:"device_type"`
	Protocol     string  `json:"protocol"`
	Manufacturer string  `json:"manufacturer"`
	Model        string  `json:"model"`
	IPAddress    string  `json:"ip_address"`
	Port         int     `json:"port"`
	Username     string  `json:"username"`
	Password     string  `json:"password"`
	StreamURL    string  `json:"stream_url"`
	GBDeviceID   string  `json:"gb_device_id"`
	GBPlatformID string  `json:"gb_platform_id"`
	ChannelCount int     `json:"channel_count"`
	PTZEnabled   int     `json:"ptz_enabled"`
	VoiceEnabled int     `json:"voice_enabled"`
	DeptID       uint64  `json:"dept_id"`
	Location     string  `json:"location"`
	Longitude    float64 `json:"longitude"`
	Latitude     float64 `json:"latitude"`
	Remark       string  `json:"remark"`
}

// UpdateDeviceRequest 更新设备请求
type UpdateDeviceRequest struct {
	DeviceName   string  `json:"device_name"`
	IPAddress    string  `json:"ip_address"`
	Port         int     `json:"port"`
	Username     string  `json:"username"`
	Password     string  `json:"password"`
	StreamURL    string  `json:"stream_url"`
	GBDeviceID   string  `json:"gb_device_id"`
	GBPlatformID string  `json:"gb_platform_id"`
	DeptID       uint64  `json:"dept_id"`
	Location     string  `json:"location"`
	Longitude    float64 `json:"longitude"`
	Latitude     float64 `json:"latitude"`
	Status       int     `json:"status"`
	Remark       string  `json:"remark"`
}

// DeviceResponse 设备响应
type DeviceResponse struct {
	ID           uint64  `json:"id"`
	DeviceCode   string  `json:"device_code"`
	DeviceName   string  `json:"device_name"`
	DeviceType   int     `json:"device_type"`
	Protocol     string  `json:"protocol"`
	Manufacturer string  `json:"manufacturer"`
	Model        string  `json:"model"`
	IPAddress    string  `json:"ip_address"`
	Port         int     `json:"port"`
	StreamURL    string  `json:"stream_url"`
	GBDeviceID   string  `json:"gb_device_id"`
	GBPlatformID string  `json:"gb_platform_id"`
	ChannelCount int     `json:"channel_count"`
	OnlineStatus int     `json:"online_status"`
	PTZEnabled   int     `json:"ptz_enabled"`
	VoiceEnabled int     `json:"voice_enabled"`
	DeptID       uint64  `json:"dept_id"`
	Location     string  `json:"location"`
	Longitude    float64 `json:"longitude"`
	Latitude     float64 `json:"latitude"`
	Status       int     `json:"status"`
	Remark       string  `json:"remark"`
	CreatedAt    string  `json:"created_at"`
}

// ChannelResponse 通道响应
type ChannelResponse struct {
	ID           uint64 `json:"id"`
	DeviceID     uint64 `json:"device_id"`
	ChannelNo    int    `json:"channel_no"`
	ChannelName  string `json:"channel_name"`
	StreamURL    string `json:"stream_url"`
	OnlineStatus int    `json:"online_status"`
	AIEnabled    int    `json:"ai_enabled"`
	AIConfigID   uint64 `json:"ai_config_id"`
	PTZEnabled   int    `json:"ptz_enabled"`
	Status       int    `json:"status"`
}

// UpdateChannelRequest 更新通道请求
type UpdateChannelRequest struct {
	ChannelName string `json:"channel_name"`
	StreamURL   string `json:"stream_url"`
	AIEnabled   int    `json:"ai_enabled"`
	PTZEnabled  int    `json:"ptz_enabled"`
	Status      int    `json:"status"`
}
