package middleware

import (
	"context"
	"hertz-auth-system/utils"
	"log"
	"time"

	"github.com/cloudwego/hertz/pkg/app"
)

// Logger 日志中间件
func Logger() app.HandlerFunc {
	return func(ctx context.Context, c *app.RequestContext) {
		start := time.Now()
		path := string(c.URI().Path())
		method := string(c.Method())
		clientIP := utils.GetClientIP(c)

		// 处理请求
		c.Next(ctx)

		// 计算处理时间
		latency := time.Since(start)
		statusCode := c.Response.StatusCode()

		// 记录日志
		log.Printf("[%s] %s %s %d %v %s",
			method,
			path,
			clientIP,
			statusCode,
			latency,
			string(c.GetHeader("User-Agent")),
		)
	}
}

// LoggerWithConfig 带配置的日志中间件
func LoggerWithConfig(config LoggerConfig) app.HandlerFunc {
	return func(ctx context.Context, c *app.RequestContext) {
		// 检查是否跳过日志记录
		if config.SkipPaths != nil {
			path := string(c.URI().Path())
			for _, skipPath := range config.SkipPaths {
				if path == skipPath {
					c.Next(ctx)
					return
				}
			}
		}

		start := time.Now()
		path := string(c.URI().Path())
		method := string(c.Method())
		clientIP := utils.GetClientIP(c)
		userAgent := string(c.GetHeader("User-Agent"))

		// 获取用户信息（如果已认证）
		var userInfo string
		if userID, exists := utils.GetUserID(c); exists {
			if username, exists := utils.GetUsername(c); exists {
				userInfo = " user:" + username + "(" + string(rune(userID)) + ")"
			}
		}

		// 处理请求
		c.Next(ctx)

		// 计算处理时间
		latency := time.Since(start)
		statusCode := c.Response.StatusCode()

		// 构建日志消息
		logMsg := ""
		if config.CustomFormat != nil {
			logMsg = config.CustomFormat(LogEntry{
				Method:     method,
				Path:       path,
				ClientIP:   clientIP,
				UserAgent:  userAgent,
				StatusCode: statusCode,
				Latency:    latency,
				UserInfo:   userInfo,
			})
		} else {
			logMsg = defaultLogFormat(method, path, clientIP, statusCode, latency, userAgent, userInfo)
		}

		// 根据状态码选择日志级别
		if statusCode >= 500 {
			log.Printf("[ERROR] %s", logMsg)
		} else if statusCode >= 400 {
			log.Printf("[WARN] %s", logMsg)
		} else {
			log.Printf("[INFO] %s", logMsg)
		}
	}
}

// LoggerConfig 日志配置
type LoggerConfig struct {
	SkipPaths    []string
	CustomFormat func(LogEntry) string
}

// LogEntry 日志条目
type LogEntry struct {
	Method     string
	Path       string
	ClientIP   string
	UserAgent  string
	StatusCode int
	Latency    time.Duration
	UserInfo   string
}

// defaultLogFormat 默认日志格式
func defaultLogFormat(method, path, clientIP string, statusCode int, latency time.Duration, userAgent, userInfo string) string {
	return method + " " + path + " " + clientIP + " " + 
		   string(rune(statusCode)) + " " + latency.String() + 
		   " \"" + userAgent + "\"" + userInfo
}

// DefaultLoggerConfig 默认日志配置
func DefaultLoggerConfig() LoggerConfig {
	return LoggerConfig{
		SkipPaths: []string{"/health", "/ping"},
	}
}