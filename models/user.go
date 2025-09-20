package models

import (
	"time"

	"gorm.io/gorm"
)

// User 用户模型
type User struct {
	ID        uint           `gorm:"primarykey" json:"id"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
	
	// 基本信息
	Username string `gorm:"uniqueIndex;size:50;not null" json:"username" binding:"required,min=3,max=50"`
	Email    string `gorm:"uniqueIndex;size:100;not null" json:"email" binding:"required,email"`
	Phone    string `gorm:"uniqueIndex;size:20" json:"phone" binding:"omitempty,len=11"`
	Password string `gorm:"size:255;not null" json:"-"` // 不返回密码
	
	// 个人信息
	Nickname string `gorm:"size:50" json:"nickname"`
	Avatar   string `gorm:"size:255" json:"avatar"`
	Gender   int    `gorm:"default:0" json:"gender"` // 0:未知 1:男 2:女
	Birthday *time.Time `json:"birthday"`
	
	// 状态信息
	Status    int       `gorm:"default:1" json:"status"`     // 0:禁用 1:正常
	LastLogin *time.Time `json:"last_login"`
	LoginIP   string    `gorm:"size:45" json:"login_ip"`
	
	// 验证信息
	EmailVerified bool `gorm:"default:false" json:"email_verified"`
	PhoneVerified bool `gorm:"default:false" json:"phone_verified"`
}

// TableName 指定表名
func (User) TableName() string {
	return "users"
}

// BeforeCreate GORM钩子：创建前
func (u *User) BeforeCreate(tx *gorm.DB) error {
	// 设置默认昵称
	if u.Nickname == "" {
		u.Nickname = u.Username
	}
	return nil
}

// UserRegisterRequest 用户注册请求
type UserRegisterRequest struct {
	Username        string `json:"username" binding:"required,min=3,max=50"`
	Email           string `json:"email" binding:"required,email"`
	Phone           string `json:"phone" binding:"omitempty,len=11"`
	Password        string `json:"password" binding:"required,min=6,max=50"`
	ConfirmPassword string `json:"confirm_password" binding:"required,eqfield=Password"`
	Nickname        string `json:"nickname" binding:"omitempty,max=50"`
}

// UserLoginRequest 用户登录请求
type UserLoginRequest struct {
	Account  string `json:"account" binding:"required"`  // 用户名、邮箱或手机号
	Password string `json:"password" binding:"required"`
}

// UserResponse 用户响应数据
type UserResponse struct {
	ID            uint       `json:"id"`
	Username      string     `json:"username"`
	Email         string     `json:"email"`
	Phone         string     `json:"phone"`
	Nickname      string     `json:"nickname"`
	Avatar        string     `json:"avatar"`
	Gender        int        `json:"gender"`
	Birthday      *time.Time `json:"birthday"`
	Status        int        `json:"status"`
	LastLogin     *time.Time `json:"last_login"`
	EmailVerified bool       `json:"email_verified"`
	PhoneVerified bool       `json:"phone_verified"`
	CreatedAt     time.Time  `json:"created_at"`
	UpdatedAt     time.Time  `json:"updated_at"`
}

// ToResponse 转换为响应数据
func (u *User) ToResponse() *UserResponse {
	return &UserResponse{
		ID:            u.ID,
		Username:      u.Username,
		Email:         u.Email,
		Phone:         u.Phone,
		Nickname:      u.Nickname,
		Avatar:        u.Avatar,
		Gender:        u.Gender,
		Birthday:      u.Birthday,
		Status:        u.Status,
		LastLogin:     u.LastLogin,
		EmailVerified: u.EmailVerified,
		PhoneVerified: u.PhoneVerified,
		CreatedAt:     u.CreatedAt,
		UpdatedAt:     u.UpdatedAt,
	}
}

// UserUpdateRequest 用户更新请求
type UserUpdateRequest struct {
	Nickname string     `json:"nickname" binding:"omitempty,max=50"`
	Avatar   string     `json:"avatar" binding:"omitempty,url"`
	Gender   int        `json:"gender" binding:"omitempty,oneof=0 1 2"`
	Birthday *time.Time `json:"birthday"`
}

// ChangePasswordRequest 修改密码请求
type ChangePasswordRequest struct {
	OldPassword     string `json:"old_password" binding:"required"`
	NewPassword     string `json:"new_password" binding:"required,min=6,max=50"`
	ConfirmPassword string `json:"confirm_password" binding:"required,eqfield=NewPassword"`
}