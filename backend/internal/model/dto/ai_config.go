package dto

// UpdateChannelRequest 更新通道请求
type UpdateChannelRequest struct {
	ChannelName string `json:"channel_name"`
	AIEnabled   int    `json:"ai_enabled"`
	PTZEnabled  int    `json:"ptz_enabled"`
	Status      int    `json:"status"`
}

// AIConfigResponse AI配置响应
type AIConfigResponse struct {
	ID                   uint64          `json:"id"`
	ConfigName           string          `json:"config_name"`
	ChannelID            uint64          `json:"channel_id"`
	DetectPerson         int             `json:"detect_person"`
	DetectVehicle        int             `json:"detect_vehicle"`
	DetectHelmet         int             `json:"detect_helmet"`
	DetectVest           int             `json:"detect_vest"`
	DetectIntrusion      int             `json:"detect_intrusion"`
	DetectCrossline      int             `json:"detect_crossline"`
	DetectGather         int             `json:"detect_gather"`
	DetectLoiter         int             `json:"detect_loiter"`
	DetectFire           int             `json:"detect_fire"`
	DetectParking        int             `json:"detect_parking"`
	ConfidenceThreshold  float64         `json:"confidence_threshold"`
	DetectInterval       int             `json:"detect_interval"`
	ScheduleType         int             `json:"schedule_type"`
	ScheduleConfig       interface{}     `json:"schedule_config,omitempty"`
	SuppressDuration     int             `json:"suppress_duration"`
	ROIConfigs           []ROIConfigDTO  `json:"roi_configs,omitempty"`
	Status               int             `json:"status"`
	CreatedAt            string          `json:"created_at"`
	UpdatedAt            string          `json:"updated_at"`
}

// ROIConfigDTO ROI配置响应
type ROIConfigDTO struct {
	ID          uint64              `json:"id"`
	ConfigID    uint64              `json:"config_id"`
	ROIType     int                 `json:"roi_type"`
	ROIName     string              `json:"roi_name"`
	Coordinates []map[string]float64 `json:"coordinates"`
	Direction   int                 `json:"direction,omitempty"`
	Color       string              `json:"color"`
}

// CreateAIConfigRequest 创建AI配置请求
type CreateAIConfigRequest struct {
	ConfigName          string               `json:"config_name" binding:"required"`
	ChannelID           uint64               `json:"channel_id" binding:"required"`
	DetectPerson        int                  `json:"detect_person"`
	DetectVehicle       int                  `json:"detect_vehicle"`
	DetectHelmet        int                  `json:"detect_helmet"`
	DetectVest          int                  `json:"detect_vest"`
	DetectIntrusion     int                  `json:"detect_intrusion"`
	DetectCrossline     int                  `json:"detect_crossline"`
	DetectGather        int                  `json:"detect_gather"`
	DetectLoiter        int                  `json:"detect_loiter"`
	DetectFire          int                  `json:"detect_fire"`
	DetectParking       int                  `json:"detect_parking"`
	ConfidenceThreshold float64             `json:"confidence_threshold"`
	DetectInterval      int                  `json:"detect_interval"`
	ScheduleType        int                  `json:"schedule_type"`
	ScheduleConfig      interface{}          `json:"schedule_config,omitempty"`
	SuppressDuration    int                  `json:"suppress_duration"`
	ROIConfigs          []CreateROIConfigDTO `json:"roi_configs,omitempty"`
}

// CreateROIConfigDTO 创建ROI配置请求
type CreateROIConfigDTO struct {
	ROIType     int                 `json:"roi_type" binding:"required"`
	ROIName     string              `json:"roi_name" binding:"required"`
	Coordinates []map[string]float64 `json:"coordinates" binding:"required"`
	Direction   int                 `json:"direction,omitempty"`
	Color       string              `json:"color"`
}
