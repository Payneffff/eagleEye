package entity

import (
	"time"

	"gorm.io/gorm"
)

// AlertRecord 告警记录实体
type AlertRecord struct {
	ID            uint64         `gorm:"primaryKey;autoIncrement" json:"id"`
	AlertNo       string         `gorm:"size:64;not null;uniqueIndex" json:"alert_no"`
	RuleID        uint64         `gorm:"index" json:"rule_id"`
	ChannelID     uint64         `gorm:"index" json:"channel_id"`
	DeviceID      uint64         `gorm:"index" json:"device_id"`
	AlertType     string         `gorm:"size:32;index" json:"alert_type"`
	AlertLevel    int            `gorm:"default:2;comment:1-紧急,2-重要,3-一般" json:"alert_level"`
	AlertTitle    string         `gorm:"size:256" json:"alert_title"`
	AlertContent  string         `gorm:"type:text" json:"alert_content"`
	DetectResult  string         `gorm:"type:text" json:"detect_result"`
	Confidence    float64        `json:"confidence"`
	SnapshotURL   string         `gorm:"size:512" json:"snapshot_url"`
	VideoURL      string         `gorm:"size:512" json:"video_url"`
	Status        int            `gorm:"default:0;comment:0-未处理,1-处理中,2-已处理" json:"status"`
	HandlerID     uint64         `json:"handler_id"`
	HandlerName   string         `gorm:"size:64" json:"handler_name"`
	HandleRemark  string         `gorm:"size:512" json:"handle_remark"`
	HandledAt     *time.Time     `json:"handled_at"`
	Location      string         `gorm:"size:256" json:"location"`
	Longitude     float64        `json:"longitude"`
	Latitude      float64        `json:"latitude"`
	AlertTime     time.Time      `gorm:"index" json:"alert_time"`
	CreatedAt     time.Time      `json:"created_at"`
	UpdatedAt     time.Time      `json:"updated_at"`
	DeletedAt     gorm.DeletedAt `gorm:"index" json:"-"`
}

// TableName 表名
func (AlertRecord) TableName() string {
	return "alert_record"
}

// AlertRule 告警规则实体
type AlertRule struct {
	ID               uint64         `gorm:"primaryKey;autoIncrement" json:"id"`
	RuleName         string         `gorm:"size:128;not null" json:"rule_name"`
	DetectTypes      string         `gorm:"size:256" json:"detect_types"`
	ChannelIDs       string         `gorm:"size:512" json:"channel_ids"`
	ConfidenceMin    float64        `gorm:"default:0.5" json:"confidence_min"`
	TimeStart        *string        `gorm:"size:8" json:"time_start"`
	TimeEnd          *string        `gorm:"size:8" json:"time_end"`
	AlertLevel       int            `gorm:"default:2" json:"alert_level"`
	SuppressEnabled  int            `gorm:"default:1" json:"suppress_enabled"`
	SuppressDuration int            `gorm:"default:300" json:"suppress_duration"`
	SuppressScope    int            `gorm:"default:1;comment:1-通道,2-设备,3-全局" json:"suppress_scope"`
	NotifyInternal   int            `gorm:"default:1" json:"notify_internal"`
	NotifyWebsocket  int            `gorm:"default:1" json:"notify_websocket"`
	NotifyWebhook    int            `gorm:"default:0" json:"notify_webhook"`
	WebhookURL       string         `gorm:"size:512" json:"webhook_url"`
	NotifyEmail      int            `gorm:"default:0" json:"notify_email"`
	EmailRecipients  string         `gorm:"size:512" json:"email_recipients"`
	NotifySMS        int            `gorm:"default:0" json:"notify_sms"`
	SMSRecipients    string         `gorm:"size:512" json:"sms_recipients"`
	Status           int            `gorm:"default:1" json:"status"`
	CreatedAt        time.Time      `json:"created_at"`
	UpdatedAt        time.Time      `json:"updated_at"`
	DeletedAt        gorm.DeletedAt `gorm:"index" json:"-"`
}

// TableName 表名
func (AlertRule) TableName() string {
	return "alert_rule"
}

// OperationLog 操作日志实体
type OperationLog struct {
	ID          uint64         `gorm:"primaryKey;autoIncrement" json:"id"`
	UserID      uint64         `json:"user_id"`
	Username    string         `gorm:"size:64" json:"username"`
	Module      string         `gorm:"size:64" json:"module"`
	Operation   string         `gorm:"size:64" json:"operation"`
	Method      string         `gorm:"size:16" json:"method"`
	Path        string         `gorm:"size:256" json:"path"`
	RequestData string         `gorm:"type:text" json:"request_data"`
	ResponseData string        `gorm:"type:text" json:"response_data"`
	IP          string         `gorm:"size:64" json:"ip"`
	Duration    int64          `json:"duration"`
	Status      int            `json:"status"`
	ErrorMsg    string         `gorm:"size:512" json:"error_msg"`
	CreatedAt   time.Time      `json:"created_at"`
}

// TableName 表名
func (OperationLog) TableName() string {
	return "operation_log"
}

// DetectType 检测类型实体
type DetectType struct {
	ID          uint64         `gorm:"primaryKey;autoIncrement" json:"id"`
	Code        string         `gorm:"size:64;not null;uniqueIndex" json:"code"`
	Name        string         `gorm:"size:128;not null" json:"name"`
	Category    string         `gorm:"size:64;index" json:"category"`
	Icon        string         `gorm:"size:64" json:"icon"`
	Description string         `gorm:"size:512" json:"description"`
	Color       string         `gorm:"size:16;default:'#667eea'" json:"color"`
	IsBuiltin   int            `gorm:"default:0;comment:0-自定义,1-内置" json:"is_builtin"`
	SortOrder   int            `gorm:"default:0" json:"sort_order"`
	Status      int            `gorm:"default:1" json:"status"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"-"`
}

func (DetectType) TableName() string {
	return "detect_type"
}

// AIModel AI模型实体
type AIModel struct {
	ID           uint64         `gorm:"primaryKey;autoIncrement" json:"id"`
	ModelName    string         `gorm:"size:128;not null" json:"model_name"`
	ModelCode    string         `gorm:"size:64;not null;uniqueIndex" json:"model_code"`
	ModelType    string         `gorm:"size:32;not null;comment:detection/classification" json:"model_type"`
	Version      string         `gorm:"size:32" json:"version"`
	Framework    string         `gorm:"size:32;default:'tensorrt'" json:"framework"`
	FilePath     string         `gorm:"size:512" json:"file_path"`
	FileSize     int64          `json:"file_size"`
	InputShape   string         `gorm:"size:128" json:"input_shape"`
	Labels       string         `gorm:"type:text" json:"labels"`
	Accuracy     float64        `json:"accuracy"`
	LatencyMs    float64        `json:"latency_ms"`
	GPUMemoryMB  int            `json:"gpu_memory_mb"`
	IsDefault    int            `gorm:"default:0" json:"is_default"`
	Status       int            `gorm:"default:1;comment:0-禁用,1-启用" json:"status"`
	Remark       string         `gorm:"size:512" json:"remark"`
	CreatedAt    time.Time      `json:"created_at"`
	UpdatedAt    time.Time      `json:"updated_at"`
	DeletedAt    gorm.DeletedAt `gorm:"index" json:"-"`
}

func (AIModel) TableName() string {
	return "ai_model"
}
