package apperr

import "net/http"

// Error 业务错误，携带 HTTP 状态码与可直接返回给调用方的中文提示
type Error struct {
	Status  int
	Message string
}

func (e *Error) Error() string {
	return e.Message
}

// BadRequest 参数或业务规则校验失败
func BadRequest(message string) *Error {
	return &Error{Status: http.StatusBadRequest, Message: message}
}

// Unauthorized 未登录或登录凭证无效
func Unauthorized(message string) *Error {
	return &Error{Status: http.StatusUnauthorized, Message: message}
}

// NotFound 资源不存在
func NotFound(message string) *Error {
	return &Error{Status: http.StatusNotFound, Message: message}
}

// Conflict 资源冲突（如账号重名）
func Conflict(message string) *Error {
	return &Error{Status: http.StatusConflict, Message: message}
}

// Internal 服务器内部错误
func Internal(message string) *Error {
	return &Error{Status: http.StatusInternalServerError, Message: message}
}
