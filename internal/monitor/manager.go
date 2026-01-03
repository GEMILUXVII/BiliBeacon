package monitor

import (
	"context"
	"fmt"
	"log"
	"math/rand"
	"strings"
	"sync"
	"time"

	"github.com/GEMILUXVII/BiliBeacon/internal/api"
	"github.com/GEMILUXVII/BiliBeacon/internal/config"
	"github.com/GEMILUXVII/BiliBeacon/internal/danmaku"
	"github.com/GEMILUXVII/BiliBeacon/internal/draw"
	"github.com/GEMILUXVII/BiliBeacon/internal/pusher"
)

// Manager 监控管理器
type Manager struct {
	cfg          *config.Config
	apiClient    *api.Client
	pusher       pusher.Pusher
	rooms        map[int64]*RoomMonitor // uid -> monitor
	mu           sync.RWMutex
	stopCh       chan struct{}
	running      bool
	currentUID   int64
	buvid        string
	cookieHeader string
}

// RoomMonitor 直播间监控器
type RoomMonitor struct {
	UID      int64
	RoomID   int64
	Name     string
	Targets  []config.PushTarget
	Features config.FeatureConfig
	conn     *danmaku.ReconnectingConnection // 使用带重连的连接
	cancel   context.CancelFunc              // 取消拨号/重连的上下文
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
func NewManager(cfg *config.Config, apiClient *api.Client, p pusher.Pusher) *Manager {
	return &Manager{
		cfg:          cfg,
		apiClient:    apiClient,
		pusher:       p,
		rooms:        make(map[int64]*RoomMonitor),
		stopCh:       make(chan struct{}),
		buvid:        cfg.Account.Buvid3,
		cookieHeader: buildCookieHeader(cfg.Account),
	}
}

// Start 启动监控
func (m *Manager) Start() error {
	if m.currentUID == 0 {
		if uid, err := m.apiClient.GetSelfUID(); err != nil {
			log.Printf("获取当前登录UID失败，将以匿名身份连接弹幕: %v", err)
		} else {
			m.mu.Lock()
			m.currentUID = uid
			m.mu.Unlock()
		}
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	if m.running {
		return nil
	}

	// stopCh 在 Stop 后会被关闭，这里重新创建以支持重启
	if m.stopCh == nil {
		m.stopCh = make(chan struct{})
	} else {
		select {
		case <-m.stopCh:
			m.stopCh = make(chan struct{})
		default:
		}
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
		if monitor.cancel != nil {
			monitor.cancel()
		}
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

	ctx, cancel := context.WithCancel(context.Background())
	monitor.mu.Lock()
	monitor.cancel = cancel
	monitor.mu.Unlock()

	backoff := time.Second
	maxBackoff := 60 * time.Second
	randSrc := rand.New(rand.NewSource(time.Now().UnixNano()))

	refreshConn := func() (int64, string, string, int64, error) {
		roomInfo, err := m.apiClient.GetRoomInfoByUID(monitor.UID)
		if err != nil {
			return 0, "", "", 0, err
		}
		monitor.mu.Lock()
		monitor.RoomID = roomInfo.RoomID
		monitor.isLive = roomInfo.LiveStatus == 1
		monitor.mu.Unlock()

		serverInfo, err := m.apiClient.GetDanmakuServer(monitor.RoomID)
		if err != nil {
			return 0, "", "", 0, err
		}
		if len(serverInfo.HostList) == 0 {
			return 0, "", "", 0, fmt.Errorf("弹幕服务器列表为空 (RoomID=%d)", monitor.RoomID)
		}
		hostInfo := serverInfo.HostList[randSrc.Intn(len(serverInfo.HostList))]
		wsHost := hostInfo.Host
		if hostInfo.WSSPort > 0 {
			wsHost = fmt.Sprintf("%s:%d", hostInfo.Host, hostInfo.WSSPort)
		} else if hostInfo.Port > 0 {
			wsHost = fmt.Sprintf("%s:%d", hostInfo.Host, hostInfo.Port)
		}
		return monitor.RoomID, serverInfo.Token, wsHost, m.currentUID, nil
	}

	for {
		select {
		case <-m.stopCh:
			return
		case <-ctx.Done():
			return
		default:
		}

		roomID, token, wsHost, _, err := refreshConn()
		if err != nil {
			jitter := jitterDuration(backoff, randSrc)
			log.Printf("获取直播间连接信息失败 (UID=%d): %v，%s 后重试", monitor.UID, err, jitter)
			select {
			case <-m.stopCh:
				cancel()
				return
			case <-ctx.Done():
				return
			case <-time.After(jitter):
			}
			if backoff < maxBackoff {
				backoff *= 2
				if backoff > maxBackoff {
					backoff = maxBackoff
				}
			}
			continue
		}

		monitor.mu.Lock()
		roomIDSnapshot := monitor.RoomID
		isLiveSnapshot := monitor.isLive
		monitor.mu.Unlock()
		log.Printf("直播间信息: UID=%d, RoomID=%d, 直播状态=%v, 弹幕服务器=%s", monitor.UID, roomIDSnapshot, isLiveSnapshot, wsHost)

		// 建立 WebSocket 连接 (带自动重连，重连前刷新 token/host)
		conn := danmaku.NewReconnectingConnection(roomID, token, wsHost, m.currentUID, m.buvid, m.cookieHeader, nil)
		conn.SetRefreshFunc(refreshConn)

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

		// 连接 (带自动重连)
		if err := conn.Connect(ctx); err != nil {
			jitter := jitterDuration(backoff, randSrc)
			log.Printf("启动直播间连接失败 (RoomID=%d): %v，%s 后重试", monitor.RoomID, err, jitter)
			select {
			case <-m.stopCh:
				cancel()
				return
			case <-ctx.Done():
				return
			case <-time.After(jitter):
			}
			if backoff < maxBackoff {
				backoff *= 2
				if backoff > maxBackoff {
					backoff = maxBackoff
				}
			}
			continue
		}

		monitor.mu.Lock()
		monitor.conn = conn
		roomIDSnapshot = monitor.RoomID
		nameSnapshot := monitor.Name
		monitor.mu.Unlock()
		log.Printf("已启动直播间监控: UID=%d, RoomID=%d, Name=%s (带自动重连)", monitor.UID, roomIDSnapshot, nameSnapshot)
		return
	}
}

// handleDanmaku 处理弹幕事件
func (m *Manager) handleDanmaku(monitor *RoomMonitor, event *danmaku.DanmakuEvent) {
	monitor.mu.Lock()
	defer monitor.mu.Unlock()

	monitor.stats.DanmakuCount++
	monitor.stats.DanmakuUsers[event.UID]++

	// 限制弹幕文本数量，防止内存泄漏
	const maxDanmakuTexts = 10000
	if len(monitor.stats.DanmakuTexts) >= maxDanmakuTexts {
		// 保留后半部分，丢弃旧数据
		monitor.stats.DanmakuTexts = monitor.stats.DanmakuTexts[maxDanmakuTexts/2:]
	}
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
	monitor.mu.Lock()
	if monitor.isLive {
		monitor.mu.Unlock()
		return // 已标记开播，避免重复推送
	}
	monitor.isLive = true
	monitor.stats.Reset()
	monitor.stats.StartTime = time.Now().Unix()
	monitor.mu.Unlock()

	log.Printf("开播: UID=%d, RoomID=%d", monitor.UID, monitor.RoomID)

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
	stats := copyLiveStats(monitor.stats)
	featuresLiveEnd := monitor.Features.LiveEnd
	featuresLiveReport := monitor.Features.LiveReport
	monitor.mu.Unlock()

	log.Printf("下播通知检查: UID=%d, Features.LiveEnd=%v, Features.LiveReport=%v, DanmakuCount=%d",
		monitor.UID, featuresLiveEnd, featuresLiveReport, stats.DanmakuCount)

	// 发送下播通知
	if featuresLiveEnd {
		log.Printf("正在发送下播通知: UID=%d", monitor.UID)
		m.sendLiveEndNotification(monitor, event)
	} else {
		log.Printf("下播通知已禁用: UID=%d", monitor.UID)
	}

	// 生成直播报告
	if featuresLiveReport && stats.DanmakuCount > 0 {
		log.Printf("正在生成直播报告: UID=%d, DanmakuCount=%d", monitor.UID, stats.DanmakuCount)
		m.sendLiveReport(monitor, &stats)
	} else if featuresLiveReport {
		log.Printf("直播报告跳过(无弹幕): UID=%d", monitor.UID)
	}
}

// sendLiveStartNotification 发送开播通知
func (m *Manager) sendLiveStartNotification(monitor *RoomMonitor, event *danmaku.LiveStartEvent) {
	// 如果 LIVE 消息没有携带完整信息，通过 API 获取
	title := event.Title
	cover := event.Cover
	areaName := event.AreaName

	// LIVE 消息通常不携带封面和标题，需要通过 API 获取
	if cover == "" || title == "" {
		if roomInfo, err := m.apiClient.GetRoomInfo(monitor.RoomID); err == nil {
			if title == "" {
				title = roomInfo.Title
			}
			if cover == "" {
				cover = roomInfo.Cover
			}
			if areaName == "" {
				areaName = roomInfo.AreaName
			}
			log.Printf("从 API 获取直播间信息: RoomID=%d, Title=%s, Cover=%s", monitor.RoomID, title, cover)
		} else {
			log.Printf("获取直播间信息失败: %v", err)
		}
	}

	// 生成开播卡片
	cardData := &draw.LiveCardData{
		UID:       monitor.UID,
		Name:      monitor.Name,
		RoomID:    monitor.RoomID,
		Title:     title,
		CoverURL:  cover,
		AreaName:  areaName,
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
			monitor.Name, title, monitor.RoomID)
		for _, target := range monitor.Targets {
			t := pusher.Target{Type: target.Type, ID: target.ID}
			if err := m.pusher.SendText(t, text); err != nil {
				log.Printf("发送开播文本通知失败: %v", err)
			}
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

	log.Printf("sendLiveEndNotification: UID=%d, Targets=%d", monitor.UID, len(monitor.Targets))

	for _, target := range monitor.Targets {
		t := pusher.Target{Type: target.Type, ID: target.ID}
		if err := m.pusher.SendText(t, text); err != nil {
			log.Printf("发送下播通知失败: Target=%s:%d, Error=%v", target.Type, target.ID, err)
		} else {
			log.Printf("发送下播通知成功: Target=%s:%d", target.Type, target.ID)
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
		wcCfg := &draw.WordCloudConfig{FontPath: m.cfg.Image.FontPath}
		var err error
		wordCloudImg, err = draw.GenerateWordCloudFromTexts(stats.DanmakuTexts, wcCfg)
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
			if err := m.pusher.SendText(t, text); err != nil {
				log.Printf("发送直播报告文本失败: %v", err)
			}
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

// copyLiveStats 深拷贝统计数据，避免并发修改导致的脏读
func copyLiveStats(src *LiveStats) LiveStats {
	out := LiveStats{
		StartTime:    src.StartTime,
		EndTime:      src.EndTime,
		DanmakuCount: src.DanmakuCount,
		GiftValue:    src.GiftValue,
		SCCount:      src.SCCount,
		SCValue:      src.SCValue,
	}

	if len(src.DanmakuUsers) > 0 {
		out.DanmakuUsers = make(map[int64]int, len(src.DanmakuUsers))
		for k, v := range src.DanmakuUsers {
			out.DanmakuUsers[k] = v
		}
	} else {
		out.DanmakuUsers = make(map[int64]int)
	}

	if len(src.DanmakuTexts) > 0 {
		out.DanmakuTexts = append([]string(nil), src.DanmakuTexts...)
	} else {
		out.DanmakuTexts = make([]string, 0)
	}

	if len(src.GiftUsers) > 0 {
		out.GiftUsers = make(map[int64]float64, len(src.GiftUsers))
		for k, v := range src.GiftUsers {
			out.GiftUsers[k] = v
		}
	} else {
		out.GiftUsers = make(map[int64]float64)
	}

	if len(src.GuardCount) > 0 {
		out.GuardCount = make(map[int]int, len(src.GuardCount))
		for k, v := range src.GuardCount {
			out.GuardCount[k] = v
		}
	} else {
		out.GuardCount = make(map[int]int)
	}

	return out
}

func jitterDuration(base time.Duration, r *rand.Rand) time.Duration {
	if base <= 0 {
		return base
	}
	// ±20% 抖动，避免集中重试
	span := float64(base) * 0.2
	jitter := (r.Float64()*2 - 1) * span
	out := time.Duration(float64(base) + jitter)
	if out < time.Second {
		return time.Second
	}
	return out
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

// RoomStatus 房间状态 (用于 API 返回)
type RoomStatus struct {
	UID       int64
	RoomID    int64
	Name      string
	IsLive    bool
	Connected bool
}

// GetRooms 获取所有监控房间状态
func (m *Manager) GetRooms() []*RoomStatus {
	m.mu.RLock()
	defer m.mu.RUnlock()

	rooms := make([]*RoomStatus, 0, len(m.rooms))
	for _, monitor := range m.rooms {
		monitor.mu.Lock()
		isLive := monitor.isLive
		roomID := monitor.RoomID
		name := monitor.Name
		connected := monitor.conn != nil && monitor.conn.IsConnected()
		uid := monitor.UID
		monitor.mu.Unlock()

		rooms = append(rooms, &RoomStatus{
			UID:       uid,
			RoomID:    roomID,
			Name:      name,
			IsLive:    isLive,
			Connected: connected,
		})
	}
	return rooms
}

// AddRoom 动态添加监控房间
func (m *Manager) AddRoom(uid int64, name string, targets []config.PushTarget, features config.FeatureConfig) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if _, exists := m.rooms[uid]; exists {
		return fmt.Errorf("房间已存在: UID=%d", uid)
	}

	// 如果未显式提供功能开关，则沿用默认值
	if features == (config.FeatureConfig{}) {
		features = defaultFeatureConfig()
	}

	monitor := &RoomMonitor{
		UID:      uid,
		Name:     name,
		Targets:  targets,
		stats:    newLiveStats(),
		Features: features,
	}
	m.rooms[uid] = monitor

	// 异步启动连接
	go m.startRoomMonitor(monitor)

	return nil
}

// RemoveRoom 动态移除监控房间
func (m *Manager) RemoveRoom(uid int64) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	monitor, exists := m.rooms[uid]
	if !exists {
		return fmt.Errorf("房间不存在: UID=%d", uid)
	}

	if monitor.cancel != nil {
		monitor.cancel()
	}
	if monitor.conn != nil {
		monitor.conn.Close()
	}
	delete(m.rooms, uid)

	return nil
}

func defaultFeatureConfig() config.FeatureConfig {
	return config.FeatureConfig{
		LiveStart:  true,
		LiveEnd:    true,
		LiveReport: true,
		Dynamic:    true,
		AtAll:      false,
	}
}

func buildCookieHeader(acc config.AccountConfig) string {
	var parts []string
	if acc.SESSDATA != "" {
		parts = append(parts, "SESSDATA="+acc.SESSDATA)
	}
	if acc.BiliJct != "" {
		parts = append(parts, "bili_jct="+acc.BiliJct)
	}
	if acc.Buvid3 != "" {
		parts = append(parts, "buvid3="+acc.Buvid3)
	}
	if acc.Buvid4 != "" {
		parts = append(parts, "buvid4="+acc.Buvid4)
	}
	if len(parts) == 0 {
		return ""
	}
	return strings.Join(parts, "; ")
}
