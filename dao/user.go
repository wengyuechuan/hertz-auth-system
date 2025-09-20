package dao

import (
	"context"
	"hertz-auth-system/models"
	"time"

	"gorm.io/gorm"
)

// UserDAO 用户数据访问对象
type UserDAO struct {
	db *gorm.DB
}

// NewUserDAO 创建用户DAO实例
func NewUserDAO() *UserDAO {
	return &UserDAO{db: DB}
}

// CreateUser 创建用户
func (dao *UserDAO) CreateUser(ctx context.Context, user *models.User) error {
	return dao.db.WithContext(ctx).Create(user).Error
}

// GetUserByID 根据ID获取用户
func (dao *UserDAO) GetUserByID(ctx context.Context, id uint) (*models.User, error) {
	var user models.User
	err := dao.db.WithContext(ctx).First(&user, id).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

// GetUserByUsername 根据用户名获取用户
func (dao *UserDAO) GetUserByUsername(ctx context.Context, username string) (*models.User, error) {
	var user models.User
	err := dao.db.WithContext(ctx).Where("username = ?", username).First(&user).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

// GetUserByEmail 根据邮箱获取用户
func (dao *UserDAO) GetUserByEmail(ctx context.Context, email string) (*models.User, error) {
	var user models.User
	err := dao.db.WithContext(ctx).Where("email = ?", email).First(&user).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

// GetUserByPhone 根据手机号获取用户
func (dao *UserDAO) GetUserByPhone(ctx context.Context, phone string) (*models.User, error) {
	var user models.User
	err := dao.db.WithContext(ctx).Where("phone = ?", phone).First(&user).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

// GetUserByAccount 根据账号获取用户（用户名、邮箱或手机号）
func (dao *UserDAO) GetUserByAccount(ctx context.Context, account string) (*models.User, error) {
	var user models.User
	err := dao.db.WithContext(ctx).Where(
		"username = ? OR email = ? OR phone = ?", 
		account, account, account,
	).First(&user).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

// UpdateUser 更新用户信息
func (dao *UserDAO) UpdateUser(ctx context.Context, user *models.User) error {
	return dao.db.WithContext(ctx).Save(user).Error
}

// UpdateUserFields 更新用户指定字段
func (dao *UserDAO) UpdateUserFields(ctx context.Context, id uint, fields map[string]interface{}) error {
	return dao.db.WithContext(ctx).Model(&models.User{}).Where("id = ?", id).Updates(fields).Error
}

// DeleteUser 删除用户（软删除）
func (dao *UserDAO) DeleteUser(ctx context.Context, id uint) error {
	return dao.db.WithContext(ctx).Delete(&models.User{}, id).Error
}

// IsUsernameExists 检查用户名是否存在
func (dao *UserDAO) IsUsernameExists(ctx context.Context, username string) (bool, error) {
	var count int64
	err := dao.db.WithContext(ctx).Model(&models.User{}).Where("username = ?", username).Count(&count).Error
	return count > 0, err
}

// IsEmailExists 检查邮箱是否存在
func (dao *UserDAO) IsEmailExists(ctx context.Context, email string) (bool, error) {
	var count int64
	err := dao.db.WithContext(ctx).Model(&models.User{}).Where("email = ?", email).Count(&count).Error
	return count > 0, err
}

// IsPhoneExists 检查手机号是否存在
func (dao *UserDAO) IsPhoneExists(ctx context.Context, phone string) (bool, error) {
	if phone == "" {
		return false, nil
	}
	var count int64
	err := dao.db.WithContext(ctx).Model(&models.User{}).Where("phone = ?", phone).Count(&count).Error
	return count > 0, err
}

// UpdateLastLogin 更新最后登录时间和IP
func (dao *UserDAO) UpdateLastLogin(ctx context.Context, id uint, loginIP string) error {
	now := time.Now()
	return dao.db.WithContext(ctx).Model(&models.User{}).Where("id = ?", id).Updates(map[string]interface{}{
		"last_login": &now,
		"login_ip":   loginIP,
	}).Error
}

// UpdatePassword 更新密码
func (dao *UserDAO) UpdatePassword(ctx context.Context, id uint, hashedPassword string) error {
	return dao.db.WithContext(ctx).Model(&models.User{}).Where("id = ?", id).Update("password", hashedPassword).Error
}

// UpdateEmailVerified 更新邮箱验证状态
func (dao *UserDAO) UpdateEmailVerified(ctx context.Context, id uint, verified bool) error {
	return dao.db.WithContext(ctx).Model(&models.User{}).Where("id = ?", id).Update("email_verified", verified).Error
}

// UpdatePhoneVerified 更新手机验证状态
func (dao *UserDAO) UpdatePhoneVerified(ctx context.Context, id uint, verified bool) error {
	return dao.db.WithContext(ctx).Model(&models.User{}).Where("id = ?", id).Update("phone_verified", verified).Error
}

// UpdateUserStatus 更新用户状态
func (dao *UserDAO) UpdateUserStatus(ctx context.Context, id uint, status int) error {
	return dao.db.WithContext(ctx).Model(&models.User{}).Where("id = ?", id).Update("status", status).Error
}

// GetUserList 获取用户列表（分页）
func (dao *UserDAO) GetUserList(ctx context.Context, page, pageSize int) ([]*models.User, int64, error) {
	var users []*models.User
	var total int64

	// 获取总数
	if err := dao.db.WithContext(ctx).Model(&models.User{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// 获取分页数据
	offset := (page - 1) * pageSize
	err := dao.db.WithContext(ctx).Offset(offset).Limit(pageSize).Find(&users).Error
	if err != nil {
		return nil, 0, err
	}

	return users, total, nil
}

// SearchUsers 搜索用户
func (dao *UserDAO) SearchUsers(ctx context.Context, keyword string, page, pageSize int) ([]*models.User, int64, error) {
	var users []*models.User
	var total int64

	query := dao.db.WithContext(ctx).Model(&models.User{}).Where(
		"username LIKE ? OR email LIKE ? OR nickname LIKE ?",
		"%"+keyword+"%", "%"+keyword+"%", "%"+keyword+"%",
	)

	// 获取总数
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// 获取分页数据
	offset := (page - 1) * pageSize
	err := query.Offset(offset).Limit(pageSize).Find(&users).Error
	if err != nil {
		return nil, 0, err
	}

	return users, total, nil
}