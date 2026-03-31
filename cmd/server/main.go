package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"github.com/go-virtualbox-web/internal/api"
	"github.com/go-virtualbox-web/internal/auth"
	"github.com/go-virtualbox-web/internal/config"
	"github.com/go-virtualbox-web/internal/vbox"
)

var (
	version   = "dev"
	buildTime = "unknown"
	gitCommit = "unknown"
)

func main() {
	// 命令行参数
	configPath := flag.String("config", "config.yaml", "配置文件路径")
	showVersion := flag.Bool("version", false, "显示版本信息")
	flag.Parse()

	if *showVersion {
		fmt.Printf("Go VirtualBox Web %s\n", version)
		fmt.Printf("Build: %s\n", buildTime)
		fmt.Printf("Commit: %s\n", gitCommit)
		os.Exit(0)
	}

	// 初始化日志
	logger, _ := zap.NewProduction()
	defer logger.Sync()

	// 加载配置
	cfg, err := config.Load(*configPath)
	if err != nil {
		logger.Fatal("加载配置失败", zap.Error(err))
	}

	// 初始化认证模块
	authManager, err := auth.NewManager(cfg.Auth, logger)
	if err != nil {
		logger.Fatal("初始化认证模块失败", zap.Error(err))
	}

	// 初始化 VirtualBox 连接器
	vboxConn, err := vbox.NewConnector(cfg.VBox, logger)
	if err != nil {
		logger.Fatal("初始化 VirtualBox 连接器失败", zap.Error(err))
	}
	defer vboxConn.Close()

	// 创建 Gin 引擎
	gin.SetMode(cfg.Server.Mode)
	r := gin.New()
	r.Use(gin.Recovery())
	r.Use(gin.Logger())

	// 注册 API 路由
	api.RegisterRoutes(r, authManager, vboxConn, logger)

	// 提供静态文件
	r.Static("/assets", "./web/dist/assets")
	r.StaticFile("/", "./web/dist/index.html")

	// 创建 HTTP 服务器
	srv := &http.Server{
		Addr:         fmt.Sprintf(":%d", cfg.Server.Port),
		Handler:      r,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// 优雅关闭
	go func() {
		sigChan := make(chan os.Signal, 1)
		signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
		<-sigChan

		logger.Info("正在关闭服务器...")
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		if err := srv.Shutdown(ctx); err != nil {
			logger.Error("服务器关闭失败", zap.Error(err))
		}
	}()

	logger.Info("服务器启动",
		zap.Int("port", cfg.Server.Port),
		zap.String("version", version))

	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		logger.Fatal("服务器启动失败", zap.Error(err))
	}

	log.Println("服务器已关闭")
}
