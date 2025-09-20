package main

import (
	"context"
	"flag"
	"hertz-auth-system/config"
	"hertz-auth-system/dao"
	"hertz-auth-system/router"
	"hertz-auth-system/utils"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/cloudwego/hertz/pkg/app/server"
)

func main() {
	// 定义命令行参数
	configPath := flag.String("config", "config/application.yaml", "配置文件路径")
	migrate := flag.Bool("migrate", false, "执行数据库迁移")
	createAdmin := flag.Bool("create-admin", false, "创建管理员用户")
	showHelp := flag.Bool("help", false, "显示帮助信息")
	initSystem := flag.Bool("init", false, "初始化系统（数据库迁移 + 创建管理员）")
	
	// 解析命令行参数
	flag.Parse()

	// 显示帮助信息
	if *showHelp {
		utils.ShowHelp()
		return
	}

	// 加载配置
	if err := config.LoadConfigFromFile(*configPath); err != nil {
		log.Fatalf("加载配置失败: %v", err)
	}
	cfg := config.GetConfig()

	// 初始化数据库连接
	if err := dao.InitDB(); err != nil {
		log.Fatalf("初始化数据库失败: %v", err)
	}
	defer func() {
		if err := dao.CloseDB(); err != nil {
			log.Printf("关闭数据库连接失败: %v", err)
		}
	}()

	// 初始化Redis连接
	if err := dao.InitRedis(); err != nil {
		log.Fatalf("初始化Redis失败: %v", err)
	}
	defer func() {
		if err := dao.CloseRedis(); err != nil {
			log.Printf("关闭Redis连接失败: %v", err)
		}
	}()

	// 处理CLI命令
	if *initSystem {
		if err := utils.InitializeSystem(); err != nil {
			log.Fatalf("系统初始化失败: %v", err)
		}
		return
	}

	if *migrate {
		if err := utils.MigrateDatabase(); err != nil {
			log.Fatalf("数据库迁移失败: %v", err)
		}
		return
	}

	if *createAdmin {
		if err := utils.CreateAdminUser(); err != nil {
			log.Fatalf("创建管理员用户失败: %v", err)
		}
		return
	}

	// 默认情况下不进行数据库迁移，只有在明确指定时才执行
	log.Println("启动服务器模式（跳过数据库迁移）")

	// 创建Hertz服务器
	h := server.Default(
		server.WithHostPorts(cfg.GetServerAddr()),
	)

	// 设置路由
	router.SetupRoutes(h)

	// 创建上下文用于优雅关闭
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// 启动服务器
	go func() {
		log.Printf("服务器启动在 %s", cfg.GetServerAddr())
		log.Printf("健康检查: http://%s/health", cfg.GetServerAddr())
		log.Printf("API文档: http://%s/api/v1", cfg.GetServerAddr())

		if err := h.Run(); err != nil {
			log.Fatalf("服务器启动失败: %v", err)
		}
	}()

	// 等待中断信号
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("正在关闭服务器...")

	// 优雅关闭服务器
	shutdownCtx, shutdownCancel := context.WithTimeout(ctx, 10*time.Second)
	defer shutdownCancel()

	if err := h.Shutdown(shutdownCtx); err != nil {
		log.Printf("服务器关闭失败: %v", err)
	} else {
		log.Println("服务器已优雅关闭")
	}
}
