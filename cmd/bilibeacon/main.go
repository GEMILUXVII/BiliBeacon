package main

import (
	"flag"
	"log"

	"github.com/GEMILUXVII/BiliBeacon/internal/coordinator"
)

const configPath = "configs/config.yaml"

func main() {
	// Parse command line flags
	loginMode := flag.Bool("login", false, "进入扫码登录模式")
	flag.Parse()

	// Create application coordinator
	app, err := coordinator.NewApp(configPath, *loginMode)
	if err != nil {
		log.Fatalf("初始化应用失败: %v", err)
	}

	// Initialize all components
	if err := app.Initialize(); err != nil {
		log.Fatalf("初始化组件失败: %v", err)
	}

	// Run the application (blocks until shutdown signal)
	if err := app.Run(); err != nil {
		log.Fatalf("运行错误: %v", err)
	}
}
