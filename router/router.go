package router

import (
	"context"
	"hertz-auth-system/handler"
	"hertz-auth-system/middleware"

	"github.com/cloudwego/hertz/pkg/app"
	"github.com/cloudwego/hertz/pkg/app/server"
)

// SetupRoutes 设置路由
func SetupRoutes(h *server.Hertz) {
	// 创建处理器实例
	userHandler := handler.NewUserHandler()
	healthHandler := handler.NewHealthHandler()

	// 全局中间件
	h.Use(middleware.CORS())
	h.Use(middleware.Logger())

	// 健康检查路由（无需认证）
	h.GET("/health", healthHandler.Health)
	h.GET("/ping", healthHandler.Ping)
	h.GET("/ready", healthHandler.Ready)
	h.GET("/live", healthHandler.Live)

	// API路由组
	api := h.Group("/api")
	{
		// v1版本路由组
		v1 := api.Group("/v1")
		{
			// 用户相关路由
			userGroup := v1.Group("/users")
			{
				// 无需认证的路由
				userGroup.POST("/register", userHandler.Register)
				userGroup.POST("/login", userHandler.Login)
				userGroup.POST("/refresh-token", userHandler.RefreshToken)

				// 需要认证的路由
				authGroup := userGroup.Group("", middleware.JWTAuth())
				{
					authGroup.GET("/profile", userHandler.GetProfile)
					authGroup.PUT("/profile", userHandler.UpdateProfile)
					authGroup.POST("/change-password", userHandler.ChangePassword)
					authGroup.POST("/logout", userHandler.Logout)
				}

				// 管理员路由（需要认证，这里简化处理）
				adminGroup := userGroup.Group("/admin", middleware.JWTAuth())
				{
					adminGroup.GET("/list", userHandler.GetUserList)
					adminGroup.GET("/search", userHandler.SearchUsers)
				}
			}
		}
	}

	// 404处理
	h.NoRoute(func(ctx context.Context, c *app.RequestContext) {
		c.JSON(404, map[string]interface{}{
			"code":    404,
			"message": "接口不存在",
		})
	})

	// 405处理
	h.NoMethod(func(ctx context.Context, c *app.RequestContext) {
		c.JSON(405, map[string]interface{}{
			"code":    405,
			"message": "请求方法不允许",
		})
	})
}