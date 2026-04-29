package request

// LoginRequest 登录请求
type LoginRequest struct {
	Username string `json:"username" form:"username" binding:"required"`
	Password string `json:"password" form:"password" binding:"required"`
	Captcha  string `json:"captcha" form:"captcha"`
}

// PageRequest 分页请求
type PageRequest struct {
	Page     int    `json:"page" form:"page,default=1"`
	PageSize int    `json:"page_size" form:"page_size,default=20"`
	Sort     string `json:"sort" form:"sort,default=id"`
	Order    string `json:"order" form:"order,default=desc"`
}

// UserListRequest 用户列表请求
type UserListRequest struct {
	PageRequest
	Keyword string `json:"keyword" form:"keyword"`
	DeptID  uint64 `json:"dept_id" form:"dept_id"`
	Status  int    `json:"status" form:"status,default=-1"`
}

// DeviceListRequest 设备列表请求
type DeviceListRequest struct {
	PageRequest
	Keyword      string `json:"keyword" form:"keyword"`
	Protocol     string `json:"protocol" form:"protocol"`
	OnlineStatus int    `json:"online_status" form:"online_status,default=-1"`
	DeptID       uint64 `json:"dept_id" form:"dept_id"`
}

// ChannelListRequest 通道列表请求
type ChannelListRequest struct {
	PageRequest
	DeviceID     uint64 `json:"device_id" form:"device_id"`
	OnlineStatus int    `json:"online_status" form:"online_status,default=-1"`
}

// AlertListRequest 告警列表请求
type AlertListRequest struct {
	PageRequest
	ChannelID  uint64 `json:"channel_id" form:"channel_id"`
	AlertType  string `json:"alert_type" form:"alert_type"`
	AlertLevel int    `json:"alert_level" form:"alert_level,default=-1"`
	Status     int    `json:"status" form:"status,default=-1"`
	StartTime  string `json:"start_time" form:"start_time"`
	EndTime    string `json:"end_time" form:"end_time"`
}

// UpdatePasswordRequest 修改密码请求
type UpdatePasswordRequest struct {
	OldPassword string `json:"old_password" binding:"required"`
	NewPassword string `json:"new_password" binding:"required,min=6,max=128"`
}
