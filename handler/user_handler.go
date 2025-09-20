package handler

import (
	"context"
	"hertz-auth-system/models"
	"hertz-auth-system/service"
	"hertz-auth-system/utils"
	"strconv"

	"github.com/cloudwego/hertz/pkg/app"
)

// UserHandler 用户处理器
type UserHandler struct {
	userService *service.UserService
}

// NewUserHandler 创建用户处理器实例
func NewUserHandler() *UserHandler {
	return &UserHandler{
		userService: service.NewUserService(),
	}
}

// Register 用户注册
func (h *UserHandler) Register(ctx context.Context, c *app.RequestContext) {
	var req models.UserRegisterRequest
	if err := utils.BindAndValidate(c, &req); err != nil {
		return
	}

	user, err := h.userService.Register(ctx, &req)
	if err != nil {
		utils.BadRequest(c, err.Error())
		return
	}

	utils.SuccessWithMessage(c, "注册成功", user)
}

// Login 用户登录
func (h *UserHandler) Login(ctx context.Context, c *app.RequestContext) {
	var req models.UserLoginRequest
	if err := utils.BindAndValidate(c, &req); err != nil {
		return
	}

	clientIP := utils.GetClientIP(c)
	token, user, err := h.userService.Login(ctx, &req, clientIP)
	if err != nil {
		utils.BadRequest(c, err.Error())
		return
	}

	utils.SuccessWithMessage(c, "登录成功", map[string]interface{}{
		"token": token,
		"user":  user,
	})
}

// GetProfile 获取用户信息
func (h *UserHandler) GetProfile(ctx context.Context, c *app.RequestContext) {
	userID, exists := c.Get("userID")
	if !exists {
		utils.Unauthorized(c, "用户未登录")
		return
	}

	user, err := h.userService.GetProfile(ctx, userID.(uint))
	if err != nil {
		utils.BadRequest(c, err.Error())
		return
	}

	utils.Success(c, user)
}

// UpdateProfile 更新用户信息
func (h *UserHandler) UpdateProfile(ctx context.Context, c *app.RequestContext) {
	userID, exists := c.Get("userID")
	if !exists {
		utils.Unauthorized(c, "用户未登录")
		return
	}

	var req models.UserUpdateRequest
	if err := utils.BindAndValidate(c, &req); err != nil {
		return
	}

	user, err := h.userService.UpdateProfile(ctx, userID.(uint), &req)
	if err != nil {
		utils.BadRequest(c, err.Error())
		return
	}

	utils.SuccessWithMessage(c, "更新成功", user)
}

// ChangePassword 修改密码
func (h *UserHandler) ChangePassword(ctx context.Context, c *app.RequestContext) {
	userID, exists := c.Get("userID")
	if !exists {
		utils.Unauthorized(c, "用户未登录")
		return
	}

	var req models.ChangePasswordRequest
	if err := utils.BindAndValidate(c, &req); err != nil {
		return
	}

	if err := h.userService.ChangePassword(ctx, userID.(uint), &req); err != nil {
		utils.BadRequest(c, err.Error())
		return
	}

	utils.SuccessWithMessage(c, "密码修改成功", nil)
}

// RefreshToken 刷新令牌
func (h *UserHandler) RefreshToken(ctx context.Context, c *app.RequestContext) {
	var req struct {
		Token string `json:"token" binding:"required"`
	}
	if err := utils.BindAndValidate(c, &req); err != nil {
		return
	}

	newToken, err := h.userService.RefreshToken(ctx, req.Token)
	if err != nil {
		utils.Unauthorized(c, err.Error())
		return
	}

	utils.SuccessWithMessage(c, "token刷新成功", map[string]interface{}{
		"token": newToken,
	})
}

// GetUserList 获取用户列表（管理员功能）
func (h *UserHandler) GetUserList(ctx context.Context, c *app.RequestContext) {
	// 检查管理员权限
	userRole, exists := c.Get("userRole")
	if !exists || userRole != "admin" {
		utils.Forbidden(c, "权限不足")
		return
	}

	// 获取分页参数
	page, _ := strconv.Atoi(c.Query("page"))
	pageSize, _ := strconv.Atoi(c.Query("pageSize"))
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 10
	}

	users, total, err := h.userService.GetUserList(ctx, page, pageSize)
	if err != nil {
		utils.ServerError(c, err.Error())
		return
	}

	utils.PageSuccess(c, users, total, page, pageSize)
}

// SearchUsers 搜索用户（管理员功能）
func (h *UserHandler) SearchUsers(ctx context.Context, c *app.RequestContext) {
	// 检查管理员权限
	userRole, exists := c.Get("userRole")
	if !exists || userRole != "admin" {
		utils.Forbidden(c, "权限不足")
		return
	}

	keyword := c.Query("keyword")
	if keyword == "" {
		utils.BadRequest(c, "搜索关键词不能为空")
		return
	}

	// 获取分页参数
	page, _ := strconv.Atoi(c.Query("page"))
	pageSize, _ := strconv.Atoi(c.Query("pageSize"))
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 10
	}

	users, total, err := h.userService.SearchUsers(ctx, keyword, page, pageSize)
	if err != nil {
		utils.ServerError(c, err.Error())
		return
	}

	utils.PageSuccess(c, users, total, page, pageSize)
}

// Logout 用户登出
func (h *UserHandler) Logout(ctx context.Context, c *app.RequestContext) {
	utils.SuccessWithMessage(c, "登出成功", nil)
}