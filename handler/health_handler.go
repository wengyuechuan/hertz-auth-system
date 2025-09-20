package handler

import (
	"context"
	"hertz-auth-system/dao"
	"hertz-auth-system/utils"
	"time"

	"github.com/cloudwego/hertz/pkg/app"
)

// HealthHandler 健康检查处理器
type HealthHandler struct{}

// NewHealthHandler 创建健康检查处理器实例
func NewHealthHandler() *HealthHandler {
	return &HealthHandler{}
}

// Health 健康检查
func (h *HealthHandler) Health(ctx context.Context, c *app.RequestContext) {
	utils.Success(c, map[string]interface{}{
		"status":    "ok",
		"timestamp": time.Now().Unix(),
		"service":   "hertz-auth-system",
	})
}

// Ping 简单ping检查
func (h *HealthHandler) Ping(ctx context.Context, c *app.RequestContext) {
	utils.Success(c, "pong")
}

// Ready 就绪检查（检查依赖服务）
func (h *HealthHandler) Ready(ctx context.Context, c *app.RequestContext) {
	// 检查数据库和Redis连接
	if err := dao.IsHealthy(); err != nil {
		utils.ServerError(c, "服务未就绪: "+err.Error())
		return
	}

	utils.Success(c, map[string]interface{}{
		"status":    "ready",
		"timestamp": time.Now().Unix(),
		"checks": map[string]string{
			"database": "ok",
			"redis":    "ok",
		},
	})
}

// Live 存活检查
func (h *HealthHandler) Live(ctx context.Context, c *app.RequestContext) {
	utils.Success(c, map[string]interface{}{
		"status":    "alive",
		"timestamp": time.Now().Unix(),
	})
}