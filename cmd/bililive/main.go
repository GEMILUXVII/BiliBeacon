package main

import (
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/gemiclub/bililive-go/internal/api"
	"github.com/gemiclub/bililive-go/internal/config"
	"github.com/gemiclub/bililive-go/internal/monitor"
	"github.com/gemiclub/bililive-go/internal/pusher"
)

func main() {
	// 加载配置
	cfg, err := config.Load("configs/config.yaml")
	if err != nil {
		log.Fatalf("加载配置失败: %v", err)
	}

	// 创建 API 客户端
	apiClient := api.NewClient(cfg.Account.SESSDATA, cfg.Account.BiliJct, cfg.Account.Buvid3)

	// 创建推送器
	var p pusher.Pusher
	switch cfg.Push.Type {
	case "onebot":
		p = pusher.NewOneBotPusher(cfg.Push.OneBot.HTTPEndpoint, cfg.Push.OneBot.AccessToken)
	default:
		p = pusher.NewOneBotPusher(cfg.Push.OneBot.HTTPEndpoint, cfg.Push.OneBot.AccessToken)
	}

	// 创建监控管理器 (直播弹幕)
	mgr := monitor.NewManager(cfg)

	// 创建动态检测调度器
	dynamicScheduler := monitor.NewDynamicScheduler(cfg, apiClient, p)

	// 启动监控
	if err := mgr.Start(); err != nil {
		log.Fatalf("启动直播监控失败: %v", err)
	}

	// 启动动态检测
	if err := dynamicScheduler.Start(); err != nil {
		log.Fatalf("启动动态检测失败: %v", err)
	}

	log.Println("BiliLive Go 已启动")

	// 等待退出信号
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	// 优雅关闭
	log.Println("正在关闭...")
	dynamicScheduler.Stop()
	mgr.Stop()
	log.Println("已退出")
}
