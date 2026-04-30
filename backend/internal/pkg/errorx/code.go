package errorx

const (
	ErrSuccess         = 200
	ErrInternal        = 100001
	ErrInvalidParam    = 100002
	ErrUnauthorized    = 100003
	ErrForbidden       = 100004
	ErrNotFound        = 100005
	ErrAlreadyExists   = 100006
	ErrTooManyRequests = 100007

	ErrUserNotFound     = 200001
	ErrPasswordWrong    = 200002
	ErrUserDisabled     = 200003
	ErrTokenExpired     = 200004
	ErrTokenInvalid     = 200005
	ErrPermissionDenied = 200006
	ErrOldPasswordWrong = 200007
	ErrPasswordNotMatch = 200008
	ErrDeptHasChildren  = 200100
	ErrDeptNotFound     = 200101

	ErrDeviceNotFound  = 300001
	ErrDeviceOffline   = 300002
	ErrChannelNotFound = 300003
	ErrPtzFailed       = 300004
	ErrStreamFailed    = 300005
	ErrVoiceTalkFailed = 300006
	ErrPresetFailed    = 300007
	ErrPtzNotSupported = 300008

	ErrAIConfigNotFound    = 400001
	ErrAIInference         = 400002
	ErrModelNotLoaded      = 400003
	ErrROIInvalid          = 400004
	ErrDetectTypeBuiltin   = 400100
	ErrDetectTypeNotFound  = 400101
	ErrModelBuiltin        = 400200
	ErrModelNotFound       = 400201
	ErrOpenAPIKeyInvalid   = 400300

	ErrAlertRuleNotFound = 500001
	ErrAlertNotFound     = 500002
	ErrAlertRuleInvalid  = 500003
	ErrAlertAlreadyDone  = 500100

	ErrDatabaseError = 900001
	ErrRedisError    = 900002
	ErrInfluxDBError = 900003
	ErrMinIOError    = 900004
)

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
	ErrDeptHasChildren:  "存在子部门，无法删除",
	ErrDeptNotFound:     "部门不存在",

	ErrDeviceNotFound:  "设备不存在",
	ErrDeviceOffline:   "设备离线",
	ErrChannelNotFound: "通道不存在",
	ErrPtzFailed:       "云台控制失败",
	ErrStreamFailed:    "视频流获取失败",
	ErrVoiceTalkFailed: "语音对讲失败",
	ErrPresetFailed:    "预置位操作失败",
	ErrPtzNotSupported: "该通道不支持云台控制",

	ErrAIConfigNotFound:   "AI配置不存在",
	ErrAIInference:        "AI推理失败",
	ErrModelNotLoaded:     "AI模型未加载",
	ErrROIInvalid:         "ROI配置无效",
	ErrDetectTypeBuiltin:  "内置检测类型不可操作",
	ErrDetectTypeNotFound: "检测类型不存在",
	ErrModelBuiltin:       "默认模型不可删除",
	ErrModelNotFound:      "模型不存在",
	ErrOpenAPIKeyInvalid:  "API密钥无效",

	ErrAlertRuleNotFound: "告警规则不存在",
	ErrAlertNotFound:     "告警记录不存在",
	ErrAlertRuleInvalid:  "告警规则无效",
	ErrAlertAlreadyDone:  "告警已确认或处理",

	ErrDatabaseError: "数据库操作失败",
	ErrRedisError:    "缓存操作失败",
	ErrInfluxDBError: "时序数据库操作失败",
	ErrMinIOError:    "对象存储操作失败",
}

func GetErrorMessage(code int) string {
	if msg, ok := errorMessages[code]; ok {
		return msg
	}
	return "未知错误"
}
