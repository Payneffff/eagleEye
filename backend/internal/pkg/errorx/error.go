package errorx

import "fmt"

// BusinessError 业务错误
type BusinessError struct {
	Code    int    // 错误码
	Message string // 错误信息
	Err     error  // 原始错误
}

func (e *BusinessError) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("[%d] %s: %v", e.Code, e.Message, e.Err)
	}
	return fmt.Sprintf("[%d] %s", e.Code, e.Message)
}

func (e *BusinessError) Unwrap() error {
	return e.Err
}

// New 创建业务错误
func New(code int) *BusinessError {
	return &BusinessError{
		Code:    code,
		Message: GetErrorMessage(code),
	}
}

// NewWithMsg 创建带自定义消息的业务错误
func NewWithMsg(code int, msg string) *BusinessError {
	return &BusinessError{
		Code:    code,
		Message: msg,
	}
}

// Wrap 包装错误
func Wrap(code int, err error) *BusinessError {
	return &BusinessError{
		Code:    code,
		Message: GetErrorMessage(code),
		Err:     err,
	}
}

// WrapWithMsg 包装错误并自定义消息
func WrapWithMsg(code int, err error, msg string) *BusinessError {
	return &BusinessError{
		Code:    code,
		Message: msg,
		Err:     err,
	}
}

// IsBusinessError 判断是否为业务错误
func IsBusinessError(err error) (*BusinessError, bool) {
	if e, ok := err.(*BusinessError); ok {
		return e, true
	}
	return nil, false
}
