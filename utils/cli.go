package utils

import (
	"bufio"
	"fmt"
	"hertz-auth-system/dao"
	"hertz-auth-system/models"
	"log"
	"os"
	"strings"
	"syscall"

	"golang.org/x/crypto/bcrypt"
	"golang.org/x/term"
)

// MigrateDatabase 执行数据库迁移
func MigrateDatabase() error {
	log.Println("开始数据库迁移...")
	
	db := dao.GetDB()
	if db == nil {
		return fmt.Errorf("数据库连接未初始化")
	}

	// 迁移所有模型
	if err := db.AutoMigrate(&models.User{}); err != nil {
		return fmt.Errorf("迁移User表失败: %v", err)
	}

	log.Println("数据库迁移完成")
	return nil
}

// CreateAdminUser 创建管理员用户
func CreateAdminUser() error {
	log.Println("开始创建管理员用户...")
	
	db := dao.GetDB()
	if db == nil {
		return fmt.Errorf("数据库连接未初始化")
	}

	reader := bufio.NewReader(os.Stdin)

	// 获取用户名
	fmt.Print("请输入管理员用户名: ")
	username, err := reader.ReadString('\n')
	if err != nil {
		return fmt.Errorf("读取用户名失败: %v", err)
	}
	username = strings.TrimSpace(username)
	if username == "" {
		return fmt.Errorf("用户名不能为空")
	}

	// 检查用户名是否已存在
	var existingUser models.User
	if err := db.Where("username = ?", username).First(&existingUser).Error; err == nil {
		return fmt.Errorf("用户名 '%s' 已存在", username)
	}

	// 获取邮箱
	fmt.Print("请输入管理员邮箱: ")
	email, err := reader.ReadString('\n')
	if err != nil {
		return fmt.Errorf("读取邮箱失败: %v", err)
	}
	email = strings.TrimSpace(email)
	if email == "" {
		return fmt.Errorf("邮箱不能为空")
	}

	// 检查邮箱是否已存在
	if err := db.Where("email = ?", email).First(&existingUser).Error; err == nil {
		return fmt.Errorf("邮箱 '%s' 已存在", email)
	}

	// 获取密码（隐藏输入）
	fmt.Print("请输入管理员密码: ")
	passwordBytes, err := term.ReadPassword(int(syscall.Stdin))
	if err != nil {
		return fmt.Errorf("读取密码失败: %v", err)
	}
	password := string(passwordBytes)
	fmt.Println() // 换行

	if len(password) < 6 {
		return fmt.Errorf("密码长度不能少于6位")
	}

	// 确认密码
	fmt.Print("请确认管理员密码: ")
	confirmPasswordBytes, err := term.ReadPassword(int(syscall.Stdin))
	if err != nil {
		return fmt.Errorf("读取确认密码失败: %v", err)
	}
	confirmPassword := string(confirmPasswordBytes)
	fmt.Println() // 换行

	if password != confirmPassword {
		return fmt.Errorf("两次输入的密码不一致")
	}

	// 加密密码
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return fmt.Errorf("密码加密失败: %v", err)
	}

	// 创建管理员用户
	adminUser := models.User{
		Username:      username,
		Email:         email,
		Password:      string(hashedPassword),
		Nickname:      username,
		Status:        1, // 正常状态
		EmailVerified: true,
	}

	if err := db.Create(&adminUser).Error; err != nil {
		return fmt.Errorf("创建管理员用户失败: %v", err)
	}

	log.Printf("管理员用户 '%s' 创建成功，ID: %d", username, adminUser.ID)
	return nil
}

// ShowHelp 显示帮助信息
func ShowHelp() {
	fmt.Println("Hertz Auth System - 命令行工具")
	fmt.Println()
	fmt.Println("用法:")
	fmt.Println("  hertz-auth-system [选项]")
	fmt.Println()
	fmt.Println("选项:")
	fmt.Println("  -config string")
	fmt.Println("        配置文件路径 (默认 \"config/application.yaml\")")
	fmt.Println("  -migrate")
	fmt.Println("        执行数据库迁移")
	fmt.Println("  -create-admin")
	fmt.Println("        创建管理员用户")
	fmt.Println("  -help")
	fmt.Println("        显示帮助信息")
	fmt.Println()
	fmt.Println("示例:")
	fmt.Println("  # 启动服务器")
	fmt.Println("  hertz-auth-system")
	fmt.Println()
	fmt.Println("  # 执行数据库迁移")
	fmt.Println("  hertz-auth-system -migrate")
	fmt.Println()
	fmt.Println("  # 创建管理员用户")
	fmt.Println("  hertz-auth-system -create-admin")
	fmt.Println()
	fmt.Println("  # 使用自定义配置文件")
	fmt.Println("  hertz-auth-system -config /path/to/config.yaml")
}

// InitializeSystem 初始化系统（数据库迁移 + 创建管理员）
func InitializeSystem() error {
	log.Println("开始系统初始化...")
	
	// 执行数据库迁移
	if err := MigrateDatabase(); err != nil {
		return fmt.Errorf("数据库迁移失败: %v", err)
	}

	// 创建管理员用户
	if err := CreateAdminUser(); err != nil {
		return fmt.Errorf("创建管理员用户失败: %v", err)
	}

	log.Println("系统初始化完成")
	return nil
}