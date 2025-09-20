package middleware

import (
	"context"
	"hertz-auth-system/utils"
	"strings"

	"github.com/cloudwego/hertz/pkg/app"
)

// JWTAuth JWT认证中间件
func JWTAuth() app.HandlerFunc {
	return func(ctx context.Context, c *app.RequestContext) {
		// 获取Authorization头
		authHeader := c.GetHeader("Authorization")
		if len(authHeader) == 0 {
			utils.Unauthorized(c, "缺少认证令牌")
			c.Abort()
			return
		}

		// 检查Bearer前缀
		authHeaderStr := string(authHeader)
		if !strings.HasPrefix(authHeaderStr, "Bearer ") {
			utils.Unauthorized(c, "认证令牌格式错误")
			c.Abort()
			return
		}

		// 提取token
		tokenString := strings.TrimPrefix(authHeaderStr, "Bearer ")
		if tokenString == "" {
			utils.Unauthorized(c, "认证令牌为空")
			c.Abort()
			return
		}

		// 解析token
		claims, err := utils.ParseToken(tokenString)
		if err != nil {
			utils.Unauthorized(c, "认证令牌无效: "+err.Error())
			c.Abort()
			return
		}

		// 将用户信息存储到上下文
		utils.SetUserID(c, claims.UserID)
		utils.SetUsername(c, claims.Username)

		c.Next(ctx)
	}
}

// OptionalAuth 可选认证中间件（不强制要求认证）
func OptionalAuth() app.HandlerFunc {
	return func(ctx context.Context, c *app.RequestContext) {
		// 获取Authorization头
		authHeader := c.GetHeader("Authorization")
		if len(authHeader) == 0 {
			c.Next(ctx)
			return
		}

		// 检查Bearer前缀
		authHeaderStr := string(authHeader)
		if !strings.HasPrefix(authHeaderStr, "Bearer ") {
			c.Next(ctx)
			return
		}

		// 提取token
		tokenString := strings.TrimPrefix(authHeaderStr, "Bearer ")
		if tokenString == "" {
			c.Next(ctx)
			return
		}

		// 解析token
		claims, err := utils.ParseToken(tokenString)
		if err != nil {
			c.Next(ctx)
			return
		}

		// 将用户信息存储到上下文
		utils.SetUserID(c, claims.UserID)
		utils.SetUsername(c, claims.Username)

		c.Next(ctx)
	}
}