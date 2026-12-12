package httpx

import (
	"fmt"
	"net/http"
)

type AppError struct {
	Code       int    // 业务码
	Message    string // 返回信息
	HTTPStatus int    // HTTP 状态码
	Err        error  // 内部原因，不返回给用户
}

func (e *AppError) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("%s: %v", e.Message, e.Err)
	}
	return e.Message
}

func (e *AppError) Unwrap() error {
	return e.Err
}

func New(code int, message string, status int, err error) *AppError {
	return &AppError{Code: code, Message: message, HTTPStatus: status, Err: err}
}

var (
	ErrInvalidParam = New(40001, "参数不合法", http.StatusBadRequest, nil)
	ErrUnauthorized = New(40101, "未认证或登录已过期", http.StatusUnauthorized, nil)
	ErrForbidden    = New(40301, "无权访问", http.StatusForbidden, nil)
	ErrNotFound     = New(40401, "资源不存在", http.StatusNotFound, nil)
	ErrConflict     = New(40901, "资源冲突", http.StatusConflict, nil)
	ErrInternal     = New(50000, "服务内部错误", http.StatusInternalServerError, nil)
	ErrTimeout      = New(50401, "请求处理超时", http.StatusGatewayTimeout, nil)
)

func InvalidParam(message string, err error) *AppError {
	return New(40001, message, http.StatusBadRequest, err)
}
