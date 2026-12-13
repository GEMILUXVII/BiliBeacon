// Package coordinator provides the L2 Coordination Layer.
// It orchestrates molecular capabilities, manages data flow, and encapsulates external APIs.
package coordinator

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/GEMILUXVII/BiliBeacon/internal/atoms/api"
	"github.com/GEMILUXVII/BiliBeacon/internal/atoms/auth"
	"github.com/GEMILUXVII/BiliBeacon/internal/atoms/config"
	"github.com/GEMILUXVII/BiliBeacon/internal/atoms/pusher"
	"github.com/GEMILUXVII/BiliBeacon/internal/atoms/storage"
	"github.com/GEMILUXVII/BiliBeacon/internal/monitor"
	"github.com/GEMILUXVII/BiliBeacon/internal/server"
)

// App represents the application coordinator.
// It manages the lifecycle of all services and handles graceful shutdown.
type App struct {
	cfg         *config.Config
	configPath  string
	session     *auth.Manager
	stopSession context.CancelFunc
	sessionDone chan struct{}
	store       *storage.HybridStorage
	apiClient   *api.Client
	pusher      pusher.Pusher
	liveMgr     *monitor.Manager
	dynSched    *monitor.DynamicScheduler
	server      *server.Server
	startTime   time.Time
}

// NewApp creates a new application coordinator from the given configuration path.
func NewApp(configPath string, loginMode bool) (*App, error) {
	// Load configuration
	cfg, err := config.LoadWithoutValidation(configPath)
	if err != nil {
		return nil, err
	}

	session, err := auth.Open(configPath, auth.Cookies{
		SESSDATA: cfg.Account.SESSDATA, BiliJct: cfg.Account.BiliJct,
		Buvid3: cfg.Account.Buvid3, Buvid4: cfg.Account.Buvid4,
	}, loginMode)
	if err != nil {
		return nil, err
	}
	cookies := session.Cookies()
	cfg.Account.SESSDATA, cfg.Account.BiliJct = cookies.SESSDATA, cookies.BiliJct
	cfg.Account.Buvid3, cfg.Account.Buvid4 = cookies.Buvid3, cookies.Buvid4

	// Validate configuration
	if err := cfg.Validate(); err != nil {
		return nil, err
	}

	return &App{
		cfg:        cfg,
		configPath: configPath,
		session:    session,
		startTime:  time.Now(),
	}, nil
}

// Initialize initializes all components of the application.
func (a *App) Initialize() error {
	// Initialize storage
	storeCfg := &storage.HybridConfig{
		SQLitePath:    a.cfg.Storage.SQLitePath,
		ValkeyTimeout: time.Duration(a.cfg.Storage.Redis.TimeoutMs) * time.Millisecond,
	}
	if a.cfg.Storage.Type == "redis" || a.cfg.Storage.Type == "valkey" {
		storeCfg.ValkeyAddr = a.cfg.Storage.Redis.Addr
		storeCfg.ValkeyPassword = a.cfg.Storage.Redis.Password
		storeCfg.ValkeyDB = a.cfg.Storage.Redis.DB
	}
	store, err := storage.NewHybridStorage(storeCfg)
	if err != nil {
		return err
	}
	a.store = store

	// Create API client
	a.apiClient = api.NewClient(a.session)

	// Create pusher
	a.pusher = a.createPusher()

	// Create live monitor manager
	a.liveMgr = monitor.NewManager(a.cfg, a.apiClient, a.pusher)

	// Create dynamic scheduler
	a.dynSched = monitor.NewDynamicScheduler(a.cfg, a.apiClient, a.pusher, a.store)

	// Create HTTP server (if enabled)
	if a.cfg.Server.Enable {
		handlers := NewAPIHandlers(a.cfg, a.liveMgr, a.startTime, a.configPath)
		a.server = server.NewServer(a.cfg, handlers)
	}

	return nil
}

// Run starts all services and blocks until shutdown signal is received.
func (a *App) Run() error {
	ctx, cancel := context.WithCancel(context.Background())
	a.stopSession = cancel
	defer cancel()
	a.sessionDone = make(chan struct{})
	go func() {
		defer close(a.sessionDone)
		a.session.Run(ctx)
	}()

	// Start live monitor
	if err := a.liveMgr.Start(); err != nil {
		return err
	}

	// Start dynamic scheduler
	if err := a.dynSched.Start(); err != nil {
		return err
	}

	if a.server != nil {
		if err := a.server.Start(); err != nil {
			log.Printf("HTTP API 服务器启动失败: %v", err)
		}
	}

	log.Printf("BiliBeacon %s 已启动", Version)

	// Wait for shutdown signal
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	// Graceful shutdown
	a.Shutdown()
	return nil
}

// Shutdown performs graceful shutdown of all services.
func (a *App) Shutdown() {
	log.Println("正在关闭...")
	if a.server != nil {
		if err := a.server.Stop(); err != nil {
			log.Printf("HTTP API 服务器停止异常: %v", err)
		}
	}
	if a.stopSession != nil {
		a.stopSession()
		<-a.sessionDone
	}

	if a.dynSched != nil {
		a.dynSched.Stop()
	}

	if a.liveMgr != nil {
		a.liveMgr.Stop()
	}

	if a.store != nil {
		a.store.Close()
	}

	log.Println("已退出")
}

// createPusher creates the appropriate pusher based on configuration.
func (a *App) createPusher() pusher.Pusher {
	switch a.cfg.Push.Type {
	case "onebot":
		return pusher.NewOneBotPusher(a.cfg.Push.OneBot.HTTPEndpoint, a.cfg.Push.OneBot.AccessToken)
	case "qqofficial":
		return pusher.NewQQOfficialPusher(a.cfg.Push.QQOfficial.Credentials())
	case "webhook":
		return pusher.NewWebhookPusher(a.cfg.Push.Webhook.URL, a.cfg.Push.Webhook.Secret, a.cfg.Push.Webhook.Headers)
	default:
		return pusher.NewOneBotPusher(a.cfg.Push.OneBot.HTTPEndpoint, a.cfg.Push.OneBot.AccessToken)
	}
}

// Config returns the application configuration.
func (a *App) Config() *config.Config {
	return a.cfg
}

// LiveManager returns the live monitor manager.
func (a *App) LiveManager() *monitor.Manager {
	return a.liveMgr
}

// StartTime returns the application start time.
func (a *App) StartTime() time.Time {
	return a.startTime
}
