package utils

import (
	"net/http"

	"github.com/cloudwego/hertz/pkg/app"
)

// Response 统一响应结构
type Response struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

// PageResponse 分页响应结构
type PageResponse struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
	Total   int64       `json:"total"`
	Page    int         `json:"page"`
	Size    int         `json:"size"`
}

// 响应状态码常量
const (
	CodeSuccess      = 200
	CodeBadRequest   = 400
	CodeUnauthorized = 401
	CodeForbidden    = 403
	CodeNotFound     = 404
	CodeServerError  = 500
)

// Success 成功响应
func Success(c *app.RequestContext, data interface{}) {
	c.JSON(http.StatusOK, Response{
		Code:    CodeSuccess,
		Message: "success",
		Data:    data,
	})
}

// SuccessWithMessage 带消息的成功响应
func SuccessWithMessage(c *app.RequestContext, message string, data interface{}) {
	c.JSON(http.StatusOK, Response{
		Code:    CodeSuccess,
		Message: message,
		Data:    data,
	})
}

// Error 错误响应
func Error(c *app.RequestContext, code int, message string) {
	c.JSON(http.StatusOK, Response{
		Code:    code,
		Message: message,
	})
}

// BadRequest 400错误响应
func BadRequest(c *app.RequestContext, message string) {
	Error(c, CodeBadRequest, message)
}

// Unauthorized 401错误响应
func Unauthorized(c *app.RequestContext, message string) {
	Error(c, CodeUnauthorized, message)
}

// Forbidden 403错误响应
func Forbidden(c *app.RequestContext, message string) {
	Error(c, CodeForbidden, message)
}

// NotFound 404错误响应
func NotFound(c *app.RequestContext, message string) {
	Error(c, CodeNotFound, message)
}

// ServerError 500错误响应
func ServerError(c *app.RequestContext, message string) {
	Error(c, CodeServerError, message)
}

// PageSuccess 分页成功响应
func PageSuccess(c *app.RequestContext, data interface{}, total int64, page, size int) {
	c.JSON(http.StatusOK, PageResponse{
		Code:    CodeSuccess,
		Message: "success",
		Data:    data,
		Total:   total,
		Page:    page,
		Size:    size,
	})
}

// BindAndValidate 绑定并验证请求参数
func BindAndValidate(c *app.RequestContext, req interface{}) error {
	if err := c.BindAndValidate(req); err != nil {
		BadRequest(c, "参数验证失败: "+err.Error())
		return err
	}
	return nil
}

// GetClientIP 获取客户端IP
func GetClientIP(c *app.RequestContext) string {
	// 优先从X-Forwarded-For获取
	if ip := c.GetHeader("X-Forwarded-For"); len(ip) > 0 {
		return string(ip)
	}
	
	// 从X-Real-IP获取
	if ip := c.GetHeader("X-Real-IP"); len(ip) > 0 {
		return string(ip)
	}
	
	// 从RemoteAddr获取
	return c.ClientIP()
}

// GetUserID 从上下文获取用户ID
func GetUserID(c *app.RequestContext) (uint, bool) {
	if userID, exists := c.Get("user_id"); exists {
		if id, ok := userID.(uint); ok {
			return id, true
		}
	}
	return 0, false
}

// SetUserID 设置用户ID到上下文
func SetUserID(c *app.RequestContext, userID uint) {
	c.Set("user_id", userID)
}

// GetUsername 从上下文获取用户名
func GetUsername(c *app.RequestContext) (string, bool) {
	if username, exists := c.Get("username"); exists {
		if name, ok := username.(string); ok {
			return name, true
		}
	}
	return "", false
}

// SetUsername 设置用户名到上下文
func SetUsername(c *app.RequestContext, username string) {
	c.Set("username", username)
}