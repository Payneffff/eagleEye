package errorx

// 错误码规范: 6位数字
// 第1位: 服务标识 (1-通用, 2-用户, 3-设备, 4-AI, 5-告警, 9-系统)
// 第2-3位: 模块标识
// 第4-6位: 具体错误

const (
	// 通用错误 (100xxx)
	ErrSuccess       = 200
	ErrInternal      = 100001 // 内部错误
	ErrInvalidParam  = 100002 // 参数错误
	ErrUnauthorized  = 100003 // 未授权
	ErrForbidden     = 100004 // 禁止访问
	ErrNotFound      = 100005 // 资源不存在
	ErrAlreadyExists = 100006 // 资源已存在
	ErrTooManyRequests = 100007 // 请求过于频繁

	// 用户模块错误 (200xxx)
	ErrUserNotFound     = 200001 // 用户不存在
	ErrPasswordWrong    = 200002 // 密码错误
	ErrUserDisabled     = 200003 // 用户已禁用
	ErrTokenExpired     = 200004 // Token过期
	ErrTokenInvalid     = 200005 // Token无效
	ErrPermissionDenied = 200006 // 权限不足
	ErrOldPasswordWrong = 200007 // 原密码错误
	ErrPasswordNotMatch = 200008 // 密码不匹配

	// 设备模块错误 (300xxx)
	ErrDeviceNotFound   = 300001 // 设备不存在
	ErrDeviceOffline    = 300002 // 设备离线
	ErrChannelNotFound  = 300003 // 通道不存在
	ErrPtzFailed        = 300004 // 云台控制失败
	ErrStreamFailed     = 300005 // 视频流获取失败
	ErrVoiceTalkFailed  = 300006 // 语音对讲失败
	ErrPresetFailed     = 300007 // 预置位操作失败

	// AI模块错误 (400xxx)
	ErrAIConfigNotFound = 400001 // AI配置不存在
	ErrAIInference      = 400002 // AI推理失败
	ErrModelNotLoaded   = 400003 // 模型未加载
	ErrROIInvalid       = 400004 // ROI配置无效

	// 告警模块错误 (500xxx)
	ErrAlertRuleNotFound = 500001 // 告警规则不存在
	ErrAlertNotFound     = 500002 // 告警记录不存在
	ErrAlertRuleInvalid  = 500003 // 告警规则无效

	// 系统模块错误 (900xxx)
	ErrDatabaseError    = 900001 // 数据库错误
	ErrRedisError       = 900002 // Redis错误
	ErrInfluxDBError    = 900003 // InfluxDB错误
	ErrMinIOError       = 900004 // MinIO错误
)

// 错误信息映射
var errorMessages = map[int]string{
	ErrInternal:        "服务器内部错误",
	ErrInvalidParam:    "请求参数错误",
	ErrUnauthorized:    "未登录或登录已过期",
	ErrForbidden:       "无权限访问",
	ErrNotFound:        "资源不存在",
	ErrAlreadyExists:   "资源已存在",
	ErrTooManyRequests: "请求过于频繁，请稍后再试",

	ErrUserNotFound:     "用户不存在",
	ErrPasswordWrong:    "用户名或密码错误",
	ErrUserDisabled:     "用户已被禁用",
	ErrTokenExpired:     "登录已过期，请重新登录",
	ErrTokenInvalid:     "登录信息无效",
	ErrPermissionDenied: "权限不足",
	ErrOldPasswordWrong: "原密码错误",
	ErrPasswordNotMatch: "两次输入的密码不一致",

	ErrDeviceNotFound:  "设备不存在",
	ErrDeviceOffline:   "设备离线",
	ErrChannelNotFound: "通道不存在",
	ErrPtzFailed:       "云台控制失败",
	ErrStreamFailed:    "视频流获取失败",
	ErrVoiceTalkFailed: "语音对讲失败",
	ErrPresetFailed:    "预置位操作失败",

	ErrAIConfigNotFound: "AI配置不存在",
	ErrAIInference:      "AI推理失败",
	ErrModelNotLoaded:   "AI模型未加载",
	ErrROIInvalid:       "ROI配置无效",

	ErrAlertRuleNotFound: "告警规则不存在",
	ErrAlertNotFound:     "告警记录不存在",
	ErrAlertRuleInvalid:  "告警规则无效",

	ErrDatabaseError: "数据库操作失败",
	ErrRedisError:    "缓存操作失败",
	ErrInfluxDBError: "时序数据库操作失败",
	ErrMinIOError:    "对象存储操作失败",
}

// GetErrorMessage 获取错误信息
func GetErrorMessage(code int) string {
	if msg, ok := errorMessages[code]; ok {
		return msg
	}
	return "未知错误"
}
