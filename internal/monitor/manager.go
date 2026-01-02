package monitor

import (
	"context"
	"fmt"
	"log"
	"sync"
	"time"

	"github.com/gemiclub/bililive-go/internal/api"
	"github.com/gemiclub/bililive-go/internal/config"
	"github.com/gemiclub/bililive-go/internal/danmaku"
	"github.com/gemiclub/bililive-go/internal/draw"
	"github.com/gemiclub/bililive-go/internal/pusher"
)

// Manager 监控管理器
type Manager struct {
	cfg       *config.Config
	apiClient *api.Client
	pusher    pusher.Pusher
	rooms     map[int64]*RoomMonitor // uid -> monitor
	mu        sync.RWMutex
	stopCh    chan struct{}
	running   bool
}

// RoomMonitor 直播间监控器
type RoomMonitor struct {
	UID      int64
	RoomID   int64
	Name     string
	Targets  []config.PushTarget
	Features config.FeatureConfig
	conn     *danmaku.Connection
	isLive   bool
	stats    *LiveStats
	mu       sync.Mutex
}

// LiveStats 直播统计数据
type LiveStats struct {
	StartTime    int64
	EndTime      int64
	DanmakuCount int
	DanmakuUsers map[int64]int
	DanmakuTexts []string
	GiftValue    float64
	GiftUsers    map[int64]float64
	SCCount      int
	SCValue      float64
	GuardCount   map[int]int
}

// NewManager 创建监控管理器
func NewManager(cfg *config.Config) *Manager {
	// 创建 API 客户端
	apiClient := api.NewClient(cfg.Account.SESSDATA, cfg.Account.BiliJct, cfg.Account.Buvid3)

	// 创建推送器
	var p pusher.Pusher
	switch cfg.Push.Type {
	case "onebot":
		p = pusher.NewOneBotPusher(cfg.Push.OneBot.HTTPEndpoint, cfg.Push.OneBot.AccessToken)
	default:
		log.Printf("警告: 未知的推送类型 %s, 使用 OneBot", cfg.Push.Type)
		p = pusher.NewOneBotPusher(cfg.Push.OneBot.HTTPEndpoint, cfg.Push.OneBot.AccessToken)
	}

	return &Manager{
		cfg:       cfg,
		apiClient: apiClient,
		pusher:    p,
		rooms:     make(map[int64]*RoomMonitor),
		stopCh:    make(chan struct{}),
	}
}

// Start 启动监控
func (m *Manager) Start() error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.running {
		return nil
	}

	// 为每个订阅创建监控器
	for _, sub := range m.cfg.Subscriptions {
		monitor := &RoomMonitor{
			UID:      sub.UID,
			Name:     sub.Name,
			Targets:  sub.Targets,
			Features: sub.Features,
			stats:    newLiveStats(),
		}
		m.rooms[sub.UID] = monitor

		// 启动直播间连接
		go m.startRoomMonitor(monitor)
	}

	m.running = true
	log.Printf("监控管理器已启动，共 %d 个订阅", len(m.cfg.Subscriptions))
	return nil
}

// Stop 停止监控
func (m *Manager) Stop() {
	m.mu.Lock()
	defer m.mu.Unlock()

	if !m.running {
		return
	}

	close(m.stopCh)

	// 断开所有连接
	for _, monitor := range m.rooms {
		if monitor.conn != nil {
			monitor.conn.Close()
		}
	}

	// 关闭推送器
	if m.pusher != nil {
		m.pusher.Close()
	}

	m.running = false
	log.Println("监控管理器已停止")
}

// startRoomMonitor 启动单个直播间监控
func (m *Manager) startRoomMonitor(monitor *RoomMonitor) {
	log.Printf("正在连接直播间: UID=%d, Name=%s", monitor.UID, monitor.Name)

	// 1. 获取直播间房间号
	roomInfo, err := m.apiClient.GetRoomInfoByUID(monitor.UID)
	if err != nil {
		log.Printf("获取直播间信息失败 (UID=%d): %v", monitor.UID, err)
		return
	}
	monitor.RoomID = roomInfo.RoomID
	monitor.isLive = roomInfo.LiveStatus == 1

	log.Printf("直播间信息: UID=%d, RoomID=%d, 直播状态=%d", monitor.UID, monitor.RoomID, roomInfo.LiveStatus)

	// 2. 获取弹幕服务器配置
	serverInfo, err := m.apiClient.GetDanmakuServer(monitor.RoomID)
	if err != nil {
		log.Printf("获取弹幕服务器失败 (RoomID=%d): %v", monitor.RoomID, err)
		return
	}

	if len(serverInfo.HostList) == 0 {
		log.Printf("弹幕服务器列表为空 (RoomID=%d)", monitor.RoomID)
		return
	}

	// 3. 建立 WebSocket 连接
	wsHost := serverInfo.HostList[0].Host
	conn := danmaku.NewConnection(monitor.RoomID, serverInfo.Token, wsHost, 0)

	// 注册事件处理器
	conn.On(danmaku.EventDanmaku, func(event interface{}) {
		m.handleDanmaku(monitor, event.(*danmaku.DanmakuEvent))
	})
	conn.On(danmaku.EventGift, func(event interface{}) {
		m.handleGift(monitor, event.(*danmaku.GiftEvent))
	})
	conn.On(danmaku.EventSuperChat, func(event interface{}) {
		m.handleSuperChat(monitor, event.(*danmaku.SuperChatEvent))
	})
	conn.On(danmaku.EventGuard, func(event interface{}) {
		m.handleGuard(monitor, event.(*danmaku.GuardEvent))
	})
	conn.On(danmaku.EventLiveStart, func(event interface{}) {
		m.handleLiveStart(monitor, event.(*danmaku.LiveStartEvent))
	})
	conn.On(danmaku.EventLiveEnd, func(event interface{}) {
		m.handleLiveEnd(monitor, event.(*danmaku.LiveEndEvent))
	})

	// 连接
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := conn.Connect(ctx); err != nil {
		log.Printf("连接直播间失败 (RoomID=%d): %v", monitor.RoomID, err)
		return
	}

	monitor.conn = conn
	log.Printf("已连接直播间: UID=%d, RoomID=%d, Name=%s", monitor.UID, monitor.RoomID, monitor.Name)
}

// handleDanmaku 处理弹幕事件
func (m *Manager) handleDanmaku(monitor *RoomMonitor, event *danmaku.DanmakuEvent) {
	monitor.mu.Lock()
	defer monitor.mu.Unlock()

	monitor.stats.DanmakuCount++
	monitor.stats.DanmakuUsers[event.UID]++
	monitor.stats.DanmakuTexts = append(monitor.stats.DanmakuTexts, event.Content)
}

// handleGift 处理礼物事件
func (m *Manager) handleGift(monitor *RoomMonitor, event *danmaku.GiftEvent) {
	if event.CoinType != "gold" {
		return // 只统计金瓜子礼物
	}

	monitor.mu.Lock()
	defer monitor.mu.Unlock()

	value := event.Price * float64(event.GiftNum)
	monitor.stats.GiftValue += value
	monitor.stats.GiftUsers[event.UID] += value
}

// handleSuperChat 处理醒目留言事件
func (m *Manager) handleSuperChat(monitor *RoomMonitor, event *danmaku.SuperChatEvent) {
	monitor.mu.Lock()
	defer monitor.mu.Unlock()

	monitor.stats.SCCount++
	monitor.stats.SCValue += event.Price
}

// handleGuard 处理大航海事件
func (m *Manager) handleGuard(monitor *RoomMonitor, event *danmaku.GuardEvent) {
	monitor.mu.Lock()
	defer monitor.mu.Unlock()

	monitor.stats.GuardCount[event.GuardLevel]++
}

// handleLiveStart 处理开播事件
func (m *Manager) handleLiveStart(monitor *RoomMonitor, event *danmaku.LiveStartEvent) {
	log.Printf("开播: UID=%d, RoomID=%d", monitor.UID, monitor.RoomID)

	monitor.mu.Lock()
	monitor.isLive = true
	monitor.stats.Reset()
	monitor.stats.StartTime = time.Now().Unix()
	monitor.mu.Unlock()

	// 发送开播通知
	if monitor.Features.LiveStart {
		m.sendLiveStartNotification(monitor, event)
	}
}

// handleLiveEnd 处理下播事件
func (m *Manager) handleLiveEnd(monitor *RoomMonitor, event *danmaku.LiveEndEvent) {
	log.Printf("下播: UID=%d, RoomID=%d", monitor.UID, monitor.RoomID)

	monitor.mu.Lock()
	monitor.isLive = false
	monitor.stats.EndTime = time.Now().Unix()
	stats := *monitor.stats // 复制统计数据
	monitor.mu.Unlock()

	// 发送下播通知
	if monitor.Features.LiveEnd {
		m.sendLiveEndNotification(monitor, event)
	}

	// 生成直播报告
	if monitor.Features.LiveReport && stats.DanmakuCount > 0 {
		m.sendLiveReport(monitor, &stats)
	}
}

// sendLiveStartNotification 发送开播通知
func (m *Manager) sendLiveStartNotification(monitor *RoomMonitor, event *danmaku.LiveStartEvent) {
	// 生成开播卡片
	cardData := &draw.LiveCardData{
		UID:       monitor.UID,
		Name:      monitor.Name,
		RoomID:    monitor.RoomID,
		Title:     event.Title,
		CoverURL:  event.Cover,
		AreaName:  event.AreaName,
		StartTime: event.Timestamp,
	}

	// 获取用户头像
	if userInfo, err := m.apiClient.GetUserInfo(monitor.UID); err == nil {
		cardData.FaceURL = userInfo.Face
	}

	// 绘制卡片
	imgBytes, err := draw.DrawLiveStartCard(cardData, nil)
	if err != nil {
		log.Printf("绘制开播卡片失败: %v", err)
		// 回退到文本通知
		text := fmt.Sprintf("🔴 %s 开播啦！\n标题: %s\n链接: https://live.bilibili.com/%d",
			monitor.Name, event.Title, monitor.RoomID)
		for _, target := range monitor.Targets {
			t := pusher.Target{Type: target.Type, ID: target.ID}
			m.pusher.SendText(t, text)
		}
		return
	}

	// 发送图片通知
	for _, target := range monitor.Targets {
		t := pusher.Target{Type: target.Type, ID: target.ID}

		var msgs []pusher.Message
		if monitor.Features.AtAll && target.Type == "group" {
			msgs = append(msgs, pusher.NewAtAllMessage())
		}
		msgs = append(msgs, pusher.NewImageMessage(imgBytes))
		msgs = append(msgs, pusher.NewTextMessage(fmt.Sprintf("https://live.bilibili.com/%d", monitor.RoomID)))

		if err := m.pusher.SendMessages(t, msgs); err != nil {
			log.Printf("发送开播通知失败: %v", err)
		}
	}
}

// sendLiveEndNotification 发送下播通知
func (m *Manager) sendLiveEndNotification(monitor *RoomMonitor, event *danmaku.LiveEndEvent) {
	text := fmt.Sprintf("⚫ %s 下播了", monitor.Name)

	for _, target := range monitor.Targets {
		t := pusher.Target{Type: target.Type, ID: target.ID}
		if err := m.pusher.SendText(t, text); err != nil {
			log.Printf("发送下播通知失败: %v", err)
		}
	}
}

// sendLiveReport 发送直播报告
func (m *Manager) sendLiveReport(monitor *RoomMonitor, stats *LiveStats) {
	duration := time.Duration(stats.EndTime-stats.StartTime) * time.Second
	hours := int(duration.Hours())
	minutes := int(duration.Minutes()) % 60

	// 生成词云
	var wordCloudImg []byte
	if len(stats.DanmakuTexts) > 0 && m.cfg.Image.EnableWordCloud {
		var err error
		wordCloudImg, err = draw.GenerateWordCloudFromTexts(stats.DanmakuTexts, nil)
		if err != nil {
			log.Printf("生成词云失败: %v", err)
		}
	}

	// 获取用户信息用于头像
	var faceURL string
	if userInfo, err := m.apiClient.GetUserInfo(monitor.UID); err == nil {
		faceURL = userInfo.Face
	}

	// 构建排行榜
	danmakuRank := draw.BuildRankFromMap(stats.DanmakuUsers, nil, 5)

	// 尝试生成图片报告
	reportData := &draw.LiveReportData{
		UID:          monitor.UID,
		Name:         monitor.Name,
		FaceURL:      faceURL,
		RoomID:       monitor.RoomID,
		StartTime:    time.Unix(stats.StartTime, 0),
		EndTime:      time.Unix(stats.EndTime, 0),
		DanmakuCount: stats.DanmakuCount,
		DanmakuRank:  danmakuRank,
		GiftValue:    stats.GiftValue,
		SCCount:      stats.SCCount,
		SCValue:      stats.SCValue,
		GuardCount:   stats.GuardCount,
		WordCloudImg: wordCloudImg,
	}

	imgBytes, err := draw.DrawLiveReport(reportData, nil)
	if err != nil {
		log.Printf("绘制直播报告失败: %v, 使用文本回退", err)
		// 回退到文本报告
		text := fmt.Sprintf("📊 %s 直播总结\n\n"+
			"⏱️ 时长: %d小时%d分钟\n"+
			"💬 弹幕数: %d\n"+
			"🎁 礼物价值: %.2f元\n"+
			"💎 SC数: %d (%.2f元)\n"+
			"🚢 大航海: 总督%d 提督%d 舰长%d",
			monitor.Name,
			hours, minutes,
			stats.DanmakuCount,
			stats.GiftValue,
			stats.SCCount, stats.SCValue,
			stats.GuardCount[1], stats.GuardCount[2], stats.GuardCount[3])

		for _, target := range monitor.Targets {
			t := pusher.Target{Type: target.Type, ID: target.ID}
			m.pusher.SendText(t, text)
		}
		return
	}

	// 发送图片报告
	for _, target := range monitor.Targets {
		t := pusher.Target{Type: target.Type, ID: target.ID}
		if err := m.pusher.SendImage(t, imgBytes); err != nil {
			log.Printf("发送直播报告图片失败: %v", err)
		}
	}
}

// newLiveStats 创建新的统计数据
func newLiveStats() *LiveStats {
	return &LiveStats{
		DanmakuUsers: make(map[int64]int),
		DanmakuTexts: make([]string, 0),
		GiftUsers:    make(map[int64]float64),
		GuardCount:   make(map[int]int),
	}
}

// Reset 重置统计数据
func (s *LiveStats) Reset() {
	s.StartTime = 0
	s.EndTime = 0
	s.DanmakuCount = 0
	s.DanmakuUsers = make(map[int64]int)
	s.DanmakuTexts = make([]string, 0)
	s.GiftValue = 0
	s.GiftUsers = make(map[int64]float64)
	s.SCCount = 0
	s.SCValue = 0
	s.GuardCount = make(map[int]int)
}
