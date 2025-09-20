package service

import (
	"context"
	"errors"
	"hertz-auth-system/dao"
	"hertz-auth-system/models"
	"hertz-auth-system/utils"
	"log"

	"gorm.io/gorm"
)

// UserService 用户服务
type UserService struct {
	userDAO *dao.UserDAO
}

// NewUserService 创建用户服务实例
func NewUserService() *UserService {
	return &UserService{
		userDAO: dao.NewUserDAO(),
	}
}

// Register 用户注册
func (s *UserService) Register(ctx context.Context, req *models.UserRegisterRequest) (*models.UserResponse, error) {
	// 验证用户名是否已存在
	exists, err := s.userDAO.IsUsernameExists(ctx, req.Username)
	if err != nil {
		log.Printf("检查用户名是否存在失败: %v", err)
		return nil, errors.New("系统错误")
	}
	if exists {
		return nil, errors.New("用户名已存在")
	}

	// 验证邮箱是否已存在
	exists, err = s.userDAO.IsEmailExists(ctx, req.Email)
	if err != nil {
		log.Printf("检查邮箱是否存在失败: %v", err)
		return nil, errors.New("系统错误")
	}
	if exists {
		return nil, errors.New("邮箱已存在")
	}

	// 验证手机号是否已存在（如果提供了手机号）
	if req.Phone != "" {
		exists, err = s.userDAO.IsPhoneExists(ctx, req.Phone)
		if err != nil {
			log.Printf("检查手机号是否存在失败: %v", err)
			return nil, errors.New("系统错误")
		}
		if exists {
			return nil, errors.New("手机号已存在")
		}
	}

	// 验证密码强度
	if err := utils.ValidatePasswordStrength(req.Password); err != nil {
		return nil, err
	}

	// 加密密码
	hashedPassword, err := utils.HashPassword(req.Password)
	if err != nil {
		log.Printf("密码加密失败: %v", err)
		return nil, errors.New("系统错误")
	}

	// 创建用户
	user := &models.User{
		Username: req.Username,
		Email:    req.Email,
		Phone:    req.Phone,
		Password: hashedPassword,
		Nickname: req.Nickname,
		Status:   1, // 默认正常状态
	}

	if err := s.userDAO.CreateUser(ctx, user); err != nil {
		log.Printf("创建用户失败: %v", err)
		return nil, errors.New("注册失败")
	}

	return user.ToResponse(), nil
}

// Login 用户登录
func (s *UserService) Login(ctx context.Context, req *models.UserLoginRequest, clientIP string) (string, *models.UserResponse, error) {
	// 根据账号查找用户
	user, err := s.userDAO.GetUserByAccount(ctx, req.Account)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return "", nil, errors.New("用户不存在")
		}
		log.Printf("查找用户失败: %v", err)
		return "", nil, errors.New("系统错误")
	}

	// 检查用户状态
	if user.Status != 1 {
		return "", nil, errors.New("账号已被禁用")
	}

	// 验证密码
	valid, err := utils.VerifyPassword(req.Password, user.Password)
	if err != nil {
		log.Printf("密码验证失败: %v", err)
		return "", nil, errors.New("系统错误")
	}
	if !valid {
		return "", nil, errors.New("密码错误")
	}

	// 生成JWT token
	token, err := utils.GenerateToken(user.ID, user.Username)
	if err != nil {
		log.Printf("生成token失败: %v", err)
		return "", nil, errors.New("系统错误")
	}

	// 更新最后登录时间和IP
	if err := s.userDAO.UpdateLastLogin(ctx, user.ID, clientIP); err != nil {
		log.Printf("更新最后登录时间失败: %v", err)
		// 不影响登录流程，只记录日志
	}

	return token, user.ToResponse(), nil
}

// GetProfile 获取用户资料
func (s *UserService) GetProfile(ctx context.Context, userID uint) (*models.UserResponse, error) {
	user, err := s.userDAO.GetUserByID(ctx, userID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("用户不存在")
		}
		log.Printf("获取用户资料失败: %v", err)
		return nil, errors.New("系统错误")
	}

	return user.ToResponse(), nil
}

// UpdateProfile 更新用户资料
func (s *UserService) UpdateProfile(ctx context.Context, userID uint, req *models.UserUpdateRequest) (*models.UserResponse, error) {
	// 获取用户
	user, err := s.userDAO.GetUserByID(ctx, userID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("用户不存在")
		}
		log.Printf("获取用户失败: %v", err)
		return nil, errors.New("系统错误")
	}

	// 更新字段
	if req.Nickname != "" {
		user.Nickname = req.Nickname
	}
	if req.Avatar != "" {
		user.Avatar = req.Avatar
	}
	if req.Gender >= 0 && req.Gender <= 2 {
		user.Gender = req.Gender
	}
	if req.Birthday != nil {
		user.Birthday = req.Birthday
	}

	// 保存更新
	if err := s.userDAO.UpdateUser(ctx, user); err != nil {
		log.Printf("更新用户资料失败: %v", err)
		return nil, errors.New("更新失败")
	}

	return user.ToResponse(), nil
}

// ChangePassword 修改密码
func (s *UserService) ChangePassword(ctx context.Context, userID uint, req *models.ChangePasswordRequest) error {
	// 获取用户
	user, err := s.userDAO.GetUserByID(ctx, userID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("用户不存在")
		}
		log.Printf("获取用户失败: %v", err)
		return errors.New("系统错误")
	}

	// 验证旧密码
	valid, err := utils.VerifyPassword(req.OldPassword, user.Password)
	if err != nil {
		log.Printf("验证旧密码失败: %v", err)
		return errors.New("系统错误")
	}
	if !valid {
		return errors.New("旧密码错误")
	}

	// 验证新密码强度
	if err := utils.ValidatePasswordStrength(req.NewPassword); err != nil {
		return err
	}

	// 加密新密码
	hashedPassword, err := utils.HashPassword(req.NewPassword)
	if err != nil {
		log.Printf("新密码加密失败: %v", err)
		return errors.New("系统错误")
	}

	// 更新密码
	if err := s.userDAO.UpdatePassword(ctx, userID, hashedPassword); err != nil {
		log.Printf("更新密码失败: %v", err)
		return errors.New("修改密码失败")
	}

	return nil
}

// RefreshToken 刷新token
func (s *UserService) RefreshToken(ctx context.Context, tokenString string) (string, error) {
	// 解析当前token
	claims, err := utils.ParseToken(tokenString)
	if err != nil {
		return "", errors.New("token无效")
	}

	// 检查用户是否存在且状态正常
	user, err := s.userDAO.GetUserByID(ctx, claims.UserID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return "", errors.New("用户不存在")
		}
		log.Printf("获取用户失败: %v", err)
		return "", errors.New("系统错误")
	}

	if user.Status != 1 {
		return "", errors.New("账号已被禁用")
	}

	// 生成新token
	newToken, err := utils.GenerateToken(user.ID, user.Username)
	if err != nil {
		log.Printf("生成新token失败: %v", err)
		return "", errors.New("系统错误")
	}

	return newToken, nil
}

// GetUserList 获取用户列表（管理员功能）
func (s *UserService) GetUserList(ctx context.Context, page, pageSize int) ([]*models.UserResponse, int64, error) {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 || pageSize > 100 {
		pageSize = 10
	}

	users, total, err := s.userDAO.GetUserList(ctx, page, pageSize)
	if err != nil {
		log.Printf("获取用户列表失败: %v", err)
		return nil, 0, errors.New("系统错误")
	}

	var responses []*models.UserResponse
	for _, user := range users {
		responses = append(responses, user.ToResponse())
	}

	return responses, total, nil
}

// SearchUsers 搜索用户
func (s *UserService) SearchUsers(ctx context.Context, keyword string, page, pageSize int) ([]*models.UserResponse, int64, error) {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 || pageSize > 100 {
		pageSize = 10
	}

	users, total, err := s.userDAO.SearchUsers(ctx, keyword, page, pageSize)
	if err != nil {
		log.Printf("搜索用户失败: %v", err)
		return nil, 0, errors.New("系统错误")
	}

	var responses []*models.UserResponse
	for _, user := range users {
		responses = append(responses, user.ToResponse())
	}

	return responses, total, nil
}