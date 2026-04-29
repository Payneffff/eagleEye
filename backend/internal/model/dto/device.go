package dto

// CreateDeviceRequest 创建设备请求
type CreateDeviceRequest struct {
	DeviceCode   string  `json:"device_code" binding:"required"`
	DeviceName   string  `json:"device_name" binding:"required"`
	DeviceType   int     `json:"device_type"`
	Protocol     string  `json:"protocol"`
	Manufacturer string  `json:"manufacturer"`
	Model        string  `json:"model"`
	IPAddr       string  `json:"ip_addr"`
	Port         int     `json:"port"`
	Username     string  `json:"username"`
	Password     string  `json:"password"`
	ChannelCount int     `json:"channel_count"`
	PTZEnabled   int     `json:"ptz_enabled"`
	VoiceEnabled int     `json:"voice_enabled"`
	DeptID       uint64  `json:"dept_id"`
	Location     string  `json:"location"`
	Longitude    float64 `json:"longitude"`
	Latitude     float64 `json:"latitude"`
}

// UpdateDeviceRequest 更新设备请求
type UpdateDeviceRequest struct {
	DeviceName string  `json:"device_name"`
	IPAddr     string  `json:"ip_addr"`
	Port       int     `json:"port"`
	Username   string  `json:"username"`
	Password   string  `json:"password"`
	DeptID     uint64  `json:"dept_id"`
	Location   string  `json:"location"`
	Longitude  float64 `json:"longitude"`
	Latitude   float64 `json:"latitude"`
	Status     int     `json:"status"`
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
	IPAddr       string  `json:"ip_addr"`
	Port         int     `json:"port"`
	ChannelCount int     `json:"channel_count"`
	OnlineStatus int     `json:"online_status"`
	PTZEnabled   int     `json:"ptz_enabled"`
	VoiceEnabled int     `json:"voice_enabled"`
	DeptID       uint64  `json:"dept_id"`
	Location     string  `json:"location"`
	Status       int     `json:"status"`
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
