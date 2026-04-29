package dto

// PresetResponse 预置位响应
type PresetResponse struct {
	PresetNo   int    `json:"preset_no"`
	PresetName string `json:"preset_name"`
}

// StreamURLResponse 视频流地址响应
type StreamURLResponse struct {
	ChannelID uint64 `json:"channel_id"`
	Protocol  string `json:"protocol"`
	PlayURL   string `json:"play_url"`
	ExpiresAt int64  `json:"expires_at"`
}

// SnapshotResponse 截图响应
type SnapshotResponse struct {
	SnapshotURL string `json:"snapshot_url"`
	Timestamp   string `json:"timestamp"`
}

// DashboardStatsResponse 首页统计响应
type DashboardStatsResponse struct {
	Devices DeviceStats `json:"devices"`
	Channels ChannelStats `json:"channels"`
	Alerts  AlertStats `json:"alerts"`
	Storage StorageStats `json:"storage"`
}

// DeviceStats 设备统计
type DeviceStats struct {
	Total      int     `json:"total"`
	Online     int     `json:"online"`
	Offline    int     `json:"offline"`
	OnlineRate float64 `json:"online_rate"`
}

// ChannelStats 通道统计
type ChannelStats struct {
	Total     int `json:"total"`
	AIEnabled int `json:"ai_enabled"`
}

// AlertStats 告警统计
type AlertStats struct {
	Today  int `json:"today"`
	Week   int `json:"week"`
	Month  int `json:"month"`
	Pending int `json:"pending"`
}

// StorageStats 存储统计
type StorageStats struct {
	Total     float64 `json:"total"`
	Used      float64 `json:"used"`
	Free      float64 `json:"free"`
	UsageRate float64 `json:"usage_rate"`
}

// SystemConfigResponse 系统配置响应
type SystemConfigResponse struct {
	SystemName string `json:"system_name"`
	Logo       string `json:"logo"`
	RecordPath string `json:"record_path"`
	SnapshotPath string `json:"snapshot_path"`
	RetainDays int    `json:"retain_days"`
}

// SystemConfigRequest 系统配置请求
type SystemConfigRequest struct {
	SystemName  string `json:"system_name"`
	Logo        string `json:"logo"`
	RecordPath  string `json:"record_path"`
	SnapshotPath string `json:"snapshot_path"`
	RetainDays  int    `json:"retain_days"`
}

// OperationLogResponse 操作日志响应
type OperationLogResponse struct {
	ID        uint64 `json:"id"`
	UserID    uint64 `json:"user_id"`
	Username  string `json:"username"`
	Module    string `json:"module"`
	Operation string `json:"operation"`
	Method    string `json:"method"`
	Path      string `json:"path"`
	Duration  int64  `json:"duration"`
	Status    int    `json:"status"`
}

// ServiceStatusItem 服务状态项
type ServiceStatusItem struct {
	Name        string  `json:"name"`
	Status      string  `json:"status"`
	Version     string  `json:"version"`
	Uptime      string  `json:"uptime"`
	CPUUsage    float64 `json:"cpu_usage"`
	MemoryUsage float64 `json:"memory_usage"`
}

// ServerResourcesResponse 服务器资源响应
type ServerResourcesResponse struct {
	CPU CPUInfo `json:"cpu"`
	Memory MemoryInfo `json:"memory"`
	Disk DiskInfo `json:"disk"`
	GPU GPUInfo `json:"gpu,omitempty"`
}

// CPUInfo CPU信息
type CPUInfo struct {
	Usage float64 `json:"usage"`
	Cores int     `json:"cores"`
}

// MemoryInfo 内存信息
type MemoryInfo struct {
	Total     float64 `json:"total"`
	Used      float64 `json:"used"`
	Free      float64 `json:"free"`
	UsageRate float64 `json:"usage_rate"`
}

// DiskInfo 磁盘信息
type DiskInfo struct {
	Total     float64 `json:"total"`
	Used      float64 `json:"used"`
	Free      float64 `json:"free"`
	UsageRate float64 `json:"usage_rate"`
}

// GPUInfo GPU信息
type GPUInfo struct {
	Name        string  `json:"name"`
	MemoryTotal float64 `json:"memory_total"`
	MemoryUsed  float64 `json:"memory_used"`
	Utilization float64 `json:"utilization"`
}
