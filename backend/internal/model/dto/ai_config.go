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

// DetectTypeResponse 检测类型响应
type DetectTypeResponse struct {
	ID          uint64 `json:"id"`
	Code        string `json:"code"`
	Name        string `json:"name"`
	Category    string `json:"category"`
	Icon        string `json:"icon"`
	Description string `json:"description"`
	Color       string `json:"color"`
	IsBuiltin   int    `json:"is_builtin"`
	SortOrder   int    `json:"sort_order"`
	Status      int    `json:"status"`
}

// CreateDetectTypeRequest 创建检测类型请求
type CreateDetectTypeRequest struct {
	Code        string `json:"code" binding:"required"`
	Name        string `json:"name" binding:"required"`
	Category    string `json:"category"`
	Icon        string `json:"icon"`
	Description string `json:"description"`
	Color       string `json:"color"`
	SortOrder   int    `json:"sort_order"`
}

// UpdateDetectTypeRequest 更新检测类型请求
type UpdateDetectTypeRequest struct {
	Code        *string `json:"code"`
	Name        *string `json:"name"`
	Category    *string `json:"category"`
	Icon        *string `json:"icon"`
	Description *string `json:"description"`
	Color       *string `json:"color"`
	SortOrder   *int    `json:"sort_order"`
	Status      *int    `json:"status"`
}

// AIModelResponse AI模型响应
type AIModelResponse struct {
	ID          uint64  `json:"id"`
	ModelName   string  `json:"model_name"`
	ModelCode   string  `json:"model_code"`
	ModelType   string  `json:"model_type"`
	Version     string  `json:"version"`
	Framework   string  `json:"framework"`
	FilePath    string  `json:"file_path"`
	FileSize    int64   `json:"file_size"`
	InputShape  string  `json:"input_shape"`
	Labels      string  `json:"labels"`
	Accuracy    float64 `json:"accuracy"`
	LatencyMs   float64 `json:"latency_ms"`
	GPUMemoryMB int     `json:"gpu_memory_mb"`
	IsDefault   int     `json:"is_default"`
	Status      int     `json:"status"`
	Remark      string  `json:"remark"`
	CreatedAt   string  `json:"created_at"`
	UpdatedAt   string  `json:"updated_at"`
}

// CreateAIModelRequest 创建AI模型请求
type CreateAIModelRequest struct {
	ModelName   string  `json:"model_name" binding:"required"`
	ModelCode   string  `json:"model_code" binding:"required"`
	ModelType   string  `json:"model_type" binding:"required"`
	Version     string  `json:"version"`
	Framework   string  `json:"framework"`
	FilePath    string  `json:"file_path"`
	FileSize    int64   `json:"file_size"`
	InputShape  string  `json:"input_shape"`
	Labels      string  `json:"labels"`
	Accuracy    float64 `json:"accuracy"`
	LatencyMs   float64 `json:"latency_ms"`
	GPUMemoryMB int     `json:"gpu_memory_mb"`
	Remark      string  `json:"remark"`
}

// UpdateAIModelRequest 更新AI模型请求
type UpdateAIModelRequest struct {
	ModelName   *string  `json:"model_name"`
	Version     *string  `json:"version"`
	FilePath    *string  `json:"file_path"`
	Accuracy    *float64 `json:"accuracy"`
	LatencyMs   *float64 `json:"latency_ms"`
	GPUMemoryMB *int     `json:"gpu_memory_mb"`
	Status      *int     `json:"status"`
	Remark      *string  `json:"remark"`
}
