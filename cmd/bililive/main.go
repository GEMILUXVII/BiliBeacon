package main

import (
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/gemiclub/bililive-go/internal/config"
	"github.com/gemiclub/bililive-go/internal/monitor"
)

func main() {
	// 加载配置
	cfg, err := config.Load("configs/config.yaml")
	if err != nil {
		log.Fatalf("加载配置失败: %v", err)
	}

	// 创建监控管理器
	mgr := monitor.NewManager(cfg)

	// 启动监控
	if err := mgr.Start(); err != nil {
		log.Fatalf("启动监控失败: %v", err)
	}
	log.Println("BiliLive Go 已启动")

	// 等待退出信号
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	// 优雅关闭
	log.Println("正在关闭...")
	mgr.Stop()
	log.Println("已退出")
}
