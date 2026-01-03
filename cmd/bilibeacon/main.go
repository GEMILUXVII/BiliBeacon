package main

import (
	"flag"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/GEMILUXVII/BiliBeacon/internal/api"
	"github.com/GEMILUXVII/BiliBeacon/internal/auth"
	"github.com/GEMILUXVII/BiliBeacon/internal/config"
	"github.com/GEMILUXVII/BiliBeacon/internal/monitor"
	"github.com/GEMILUXVII/BiliBeacon/internal/pusher"
	"github.com/GEMILUXVII/BiliBeacon/internal/server"
	"github.com/GEMILUXVII/BiliBeacon/internal/storage"
)

var startTime = time.Now()

const configPath = "configs/config.yaml"

func main() {
	// 命令行参数
	loginMode := flag.Bool("login", false, "进入扫码登录模式")
	flag.Parse()

	// 加载配置（登录模式下允许配置文件不完整）
	cfg, err := config.LoadWithoutValidation(configPath)
	if err != nil {
		log.Fatalf("加载配置失败: %v", err)
	}

	// 登录模式
	if *loginMode {
		loginResult, err := auth.RunLogin()
		if err != nil {
			log.Fatalf("登录失败: %v", err)
		}

		// 使用登录获得的凭据
		cfg.Account.SESSDATA = loginResult.SESSDATA
		cfg.Account.BiliJct = loginResult.BiliJct

		log.Println("正在启动服务...")
	}

	// 校验配置
	if err := cfg.Validate(); err != nil {
		log.Fatalf("配置校验失败: %v", err)
	}

	// 初始化存储 (SQLite 必选，Valkey 可选)
	storeCfg := &storage.HybridConfig{SQLitePath: cfg.Storage.SQLitePath, ValkeyTimeout: time.Duration(cfg.Storage.Redis.TimeoutMs) * time.Millisecond}
	if cfg.Storage.Type == "redis" || cfg.Storage.Type == "valkey" {
		storeCfg.ValkeyAddr = cfg.Storage.Redis.Addr
		storeCfg.ValkeyPassword = cfg.Storage.Redis.Password
		storeCfg.ValkeyDB = cfg.Storage.Redis.DB
	}
	store, err := storage.NewHybridStorage(storeCfg)
	if err != nil {
		log.Fatalf("初始化存储失败: %v", err)
	}
	defer store.Close()

	// 创建 API 客户端
	apiClient := api.NewClient(cfg.Account.SESSDATA, cfg.Account.BiliJct, cfg.Account.Buvid3, cfg.Account.Buvid4)

	// 创建推送器
	var p pusher.Pusher
	switch cfg.Push.Type {
	case "onebot":
		p = pusher.NewOneBotPusher(cfg.Push.OneBot.HTTPEndpoint, cfg.Push.OneBot.AccessToken)
	case "webhook":
		p = pusher.NewWebhookPusher(cfg.Push.Webhook.URL, cfg.Push.Webhook.Secret, cfg.Push.Webhook.Headers)
	default:
		p = pusher.NewOneBotPusher(cfg.Push.OneBot.HTTPEndpoint, cfg.Push.OneBot.AccessToken)
	}

	// 创建监控管理器 (直播弹幕)
	mgr := monitor.NewManager(cfg, apiClient, p)

	// 创建动态检测调度器
	dynamicScheduler := monitor.NewDynamicScheduler(cfg, apiClient, p, store)

	// 启动 HTTP API 服务器 (如果启用)
	var apiServer *server.Server
	if cfg.Server.Enable {
		apiServer = server.NewServer(cfg, &APIAdapter{cfg: cfg, mgr: mgr, startTime: startTime})
		if err := apiServer.Start(); err != nil {
			log.Printf("HTTP API 服务器启动失败: %v", err)
		}
	}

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
	if apiServer != nil {
		if err := apiServer.Stop(); err != nil {
			log.Printf("HTTP API 服务器停止异常: %v", err)
		}
	}
	log.Println("已退出")
}

// APIAdapter 适配器，实现 server.APIHandlers 接口
type APIAdapter struct {
	cfg       *config.Config
	mgr       *monitor.Manager
	startTime time.Time
}

// GetStatus 返回服务状态
func (a *APIAdapter) GetStatus() *server.StatusResponse {
	rooms := a.mgr.GetRooms()
	liveCount := 0
	for _, room := range rooms {
		if room.IsLive {
			liveCount++
		}
	}

	dynamicSubs := 0
	if a.cfg != nil {
		for _, sub := range a.cfg.Subscriptions {
			if sub.Features.Dynamic {
				dynamicSubs++
			}
		}
	}

	return &server.StatusResponse{
		Version:     "1.0.0",
		Uptime:      int64(time.Since(a.startTime).Seconds()),
		StartTime:   a.startTime,
		RoomCount:   len(rooms),
		LiveCount:   liveCount,
		DynamicSubs: dynamicSubs,
	}
}

// GetRooms 返回房间列表
func (a *APIAdapter) GetRooms() []*server.RoomInfo {
	mgrRooms := a.mgr.GetRooms()
	rooms := make([]*server.RoomInfo, 0, len(mgrRooms))
	for _, r := range mgrRooms {
		rooms = append(rooms, &server.RoomInfo{
			UID:       r.UID,
			RoomID:    r.RoomID,
			Name:      r.Name,
			IsLive:    r.IsLive,
			Connected: r.Connected,
		})
	}
	return rooms
}

// AddRoom 添加房间
func (a *APIAdapter) AddRoom(uid int64, name string, targets []config.PushTarget, features config.FeatureConfig) error {
	return a.mgr.AddRoom(uid, name, targets, features)
}

// RemoveRoom 移除房间
func (a *APIAdapter) RemoveRoom(uid int64) error {
	return a.mgr.RemoveRoom(uid)
}
