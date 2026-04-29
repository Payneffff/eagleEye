package dto

// AlertItemResponse 告警列表项响应
type AlertItemResponse struct {
	ID           uint64  `json:"id"`
	AlertNo      string  `json:"alert_no"`
	ChannelID    uint64  `json:"channel_id"`
	ChannelName  string  `json:"channel_name"`
	DeviceName   string  `json:"device_name"`
	AlertType    string  `json:"alert_type"`
	AlertLevel   int     `json:"alert_level"`
	AlertTitle   string  `json:"alert_title"`
	AlertContent string  `json:"alert_content"`
	Confidence   float64 `json:"confidence"`
	SnapshotURL  string  `json:"snapshot_url"`
	Status       int     `json:"status"`
	Location     string  `json:"location"`
	AlertTime    string  `json:"alert_time"`
}

// AlertDetailResponse 告警详情响应
type AlertDetailResponse struct {
	ID           uint64  `json:"id"`
	AlertNo      string  `json:"alert_no"`
	ChannelID    uint64  `json:"channel_id"`
	ChannelName  string  `json:"channel_name"`
	DeviceName   string  `json:"device_name"`
	AlertType    string  `json:"alert_type"`
	AlertLevel   int     `json:"alert_level"`
	AlertTitle   string  `json:"alert_title"`
	AlertContent string  `json:"alert_content"`
	Confidence   float64 `json:"confidence"`
	SnapshotURL  string  `json:"snapshot_url"`
	VideoURL     string  `json:"video_url"`
	Status       int     `json:"status"`
	HandlerName  string  `json:"handler_name,omitempty"`
	HandleRemark string  `json:"handle_remark,omitempty"`
	HandledAt    string  `json:"handled_at,omitempty"`
	Location     string  `json:"location"`
	AlertTime    string  `json:"alert_time"`
	CreatedAt    string  `json:"created_at"`
}

// AlertListResponse 告警列表响应
type AlertListResponse struct {
	List     []*AlertItemResponse `json:"list"`
	Total    int64                `json:"total"`
	Page     int                  `json:"page"`
	PageSize int                  `json:"page_size"`
	Stats    map[string]interface{} `json:"stats,omitempty"`
}

// HandleAlertRequest 处理告警请求
type HandleAlertRequest struct {
	Status  int    `json:"status" binding:"required"`
	Remark  string `json:"remark"`
}

// CreateAlertRuleRequest 创建告警规则请求
type CreateAlertRuleRequest struct {
	RuleName         string   `json:"rule_name" binding:"required"`
	DetectTypes      []string `json:"detect_types" binding:"required"`
	DetectTypesStr   string   `json:"-"`
	ChannelIDs       []uint64 `json:"channel_ids"`
	ChannelIDsStr    string   `json:"-"`
	ConfidenceMin    float64  `json:"confidence_min"`
	TimeStart        *string  `json:"time_start"`
	TimeEnd          *string  `json:"time_end"`
	AlertLevel       int      `json:"alert_level"`
	SuppressEnabled  int      `json:"suppress_enabled"`
	SuppressDuration int      `json:"suppress_duration"`
	SuppressScope    int      `json:"suppress_scope"`
	NotifyInternal   int      `json:"notify_internal"`
	NotifyWebsocket  int      `json:"notify_websocket"`
	NotifyWebhook    int      `json:"notify_webhook"`
	WebhookURL       string   `json:"webhook_url"`
	NotifyEmail      int      `json:"notify_email"`
	EmailRecipients  string   `json:"email_recipients"`
	NotifySMS        int      `json:"notify_sms"`
	SMSRecipients    string   `json:"sms_recipients"`
}

// UpdateAlertRuleRequest 更新告警规则请求
type UpdateAlertRuleRequest struct {
	RuleName         string   `json:"rule_name" binding:"required"`
	DetectTypes      []string `json:"detect_types" binding:"required"`
	DetectTypesStr   string   `json:"-"`
	ChannelIDs       []uint64 `json:"channel_ids"`
	ChannelIDsStr    string   `json:"-"`
	ConfidenceMin    float64  `json:"confidence_min"`
	TimeStart        *string  `json:"time_start"`
	TimeEnd          *string  `json:"time_end"`
	AlertLevel       int      `json:"alert_level"`
	SuppressEnabled  int      `json:"suppress_enabled"`
	SuppressDuration int      `json:"suppress_duration"`
	SuppressScope    int      `json:"suppress_scope"`
	NotifyInternal   int      `json:"notify_internal"`
	NotifyWebsocket  int      `json:"notify_websocket"`
	NotifyWebhook    int      `json:"notify_webhook"`
	WebhookURL       string   `json:"webhook_url"`
	NotifyEmail      int      `json:"notify_email"`
	EmailRecipients  string   `json:"email_recipients"`
	NotifySMS        int      `json:"notify_sms"`
	SMSRecipients    string   `json:"sms_recipients"`
}
