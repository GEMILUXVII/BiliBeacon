package monitor

import (
	"context"
	"fmt"
	"log"
	"math/rand"
	"sync"
	"time"

	"github.com/GEMILUXVII/BiliBeacon/internal/atoms/api"
	"github.com/GEMILUXVII/BiliBeacon/internal/atoms/config"
	"github.com/GEMILUXVII/BiliBeacon/internal/atoms/danmaku"
	"github.com/GEMILUXVII/BiliBeacon/internal/atoms/pusher"
)

// Manager 监控管理器
type Manager struct {
	cfg        *config.Config
	apiClient  *api.Client
	pusher     pusher.Pusher
	rooms      map[int64]*RoomMonitor
	mu         sync.RWMutex
	closing    sync.WaitGroup
	running    bool
	currentUID int64
}

// NewManager 创建监控管理器
func NewManager(cfg *config.Config, apiClient *api.Client, p pusher.Pusher) *Manager {
	return &Manager{
		cfg:       cfg,
		apiClient: apiClient,
		pusher:    p,
		rooms:     make(map[int64]*RoomMonitor),
	}
}

// Start starts one connection per UID that has a live feature enabled.
func (m *Manager) Start() error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.running {
		return nil
	}
	if uid, err := m.apiClient.GetSelfUID(); err != nil {
		log.Printf("获取当前登录UID失败，将以匿名身份连接弹幕: %v", err)
	} else {
		m.currentUID = uid
	}
	m.running = true
	for _, sub := range m.cfg.SubscriptionSnapshot() {
		m.upsertLocked(sub)
	}
	log.Printf("直播监控已启动，共 %d 个房间", len(m.rooms))
	return nil
}

func (m *Manager) Stop() {
	m.mu.Lock()
	defer m.mu.Unlock()
	if !m.running {
		return
	}
	m.running = false
	for uid := range m.rooms {
		m.removeLocked(uid)
	}
	m.closing.Wait()
	if m.pusher != nil {
		m.pusher.Close()
	}
}

// ApplySubscriptions reconciles only configured UIDs. Unrelated transient API
// rooms remain active and edits to recipients preserve the ongoing live report.
func (m *Manager) ApplySubscriptions(previous, next []config.Subscription) {
	m.mu.Lock()
	defer m.mu.Unlock()
	wanted := make(map[int64]bool, len(next))
	for _, sub := range next {
		wanted[sub.UID] = true
		m.upsertLocked(sub)
	}
	for _, sub := range previous {
		if !wanted[sub.UID] {
			m.removeLocked(sub.UID)
		}
	}
}

func (m *Manager) upsertLocked(sub config.Subscription) {
	f := sub.Features
	if !f.LiveStart && !f.LiveEnd && !f.LiveReport {
		m.removeLocked(sub.UID)
		return
	}
	if current := m.rooms[sub.UID]; current != nil {
		current.mu.Lock()
		current.Subscription = sub
		current.mu.Unlock()
		return
	}
	room := &RoomMonitor{Subscription: sub, stats: newLiveStats()}
	m.rooms[sub.UID] = room
	if m.running {
		m.startRoomMonitor(room)
	}
}

func (m *Manager) removeLocked(uid int64) {
	room := m.rooms[uid]
	if room == nil {
		return
	}
	delete(m.rooms, uid)
	room.mu.Lock()
	room.removed = true
	room.mu.Unlock()
	if room.cancel != nil {
		room.cancel()
		m.closing.Add(1)
		go func() {
			defer m.closing.Done()
			room.conn.Close()
		}()
	}
}

// Registration, cancellation and the connection pointer are set while holding
// m.mu. The reconnect loop handles the first lookup as well as subsequent ones.
func (m *Manager) startRoomMonitor(monitor *RoomMonitor) {
	ctx, cancel := context.WithCancel(context.Background())
	monitor.cancel = cancel
	uid := monitor.UID
	randSrc := rand.New(rand.NewSource(time.Now().UnixNano()))
	refreshConn := func() (int64, string, string, int64, error) {
		roomInfo, err := m.apiClient.GetRoomInfoByUID(uid)
		if err != nil {
			return 0, "", "", 0, err
		}
		if ctx.Err() != nil {
			return 0, "", "", 0, ctx.Err()
		}
		if roomInfo.RoomID <= 0 {
			return 0, "", "", 0, fmt.Errorf("UID=%d 没有可用直播间", uid)
		}
		monitor.mu.Lock()
		monitor.RoomID = roomInfo.RoomID
		monitor.title = roomInfo.Title
		if roomInfo.LiveStatus == 1 && !monitor.isLive {
			monitor.stats.Reset()
			monitor.stats.StartTime = time.Now().Unix()
		}
		monitor.isLive = roomInfo.LiveStatus == 1
		monitor.mu.Unlock()

		serverInfo, err := m.apiClient.GetDanmakuServer(roomInfo.RoomID)
		if err != nil {
			return 0, "", "", 0, err
		}
		if len(serverInfo.HostList) == 0 {
			return 0, "", "", 0, fmt.Errorf("弹幕服务器列表为空")
		}
		hostInfo := serverInfo.HostList[randSrc.Intn(len(serverInfo.HostList))]
		wsHost := hostInfo.Host
		if hostInfo.WSSPort > 0 {
			wsHost = fmt.Sprintf("%s:%d", hostInfo.Host, hostInfo.WSSPort)
		} else if hostInfo.Port > 0 {
			wsHost = fmt.Sprintf("%s:%d", hostInfo.Host, hostInfo.Port)
		}
		return roomInfo.RoomID, serverInfo.Token, wsHost, m.currentUID, nil
	}

	conn := danmaku.NewReconnectingConnection(0, "", "", m.currentUID, m.apiClient.DanmakuCredentials, nil)
	monitor.conn = conn
	conn.SetRefreshFunc(refreshConn)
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
	if err := conn.Connect(ctx); err != nil {
		log.Printf("启动直播间连接失败 UID=%d: %v", uid, err)
	}
}

// GetRooms 获取所有监控房间状态
func (m *Manager) GetRooms() []*RoomStatus {
	m.mu.RLock()
	defer m.mu.RUnlock()

	rooms := make([]*RoomStatus, 0, len(m.rooms))
	for _, monitor := range m.rooms {
		monitor.mu.Lock()
		rooms = append(rooms, &RoomStatus{
			UID:       monitor.UID,
			RoomID:    monitor.RoomID,
			Name:      monitor.Name,
			IsLive:    monitor.isLive,
			Connected: monitor.conn != nil && monitor.conn.IsConnected(),
		})
		monitor.mu.Unlock()
	}
	return rooms
}

// AddRoom and RemoveRoom retain the legacy temporary API behavior.
func (m *Manager) AddRoom(uid int64, name string, targets []config.PushTarget, features config.FeatureConfig) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, exists := m.rooms[uid]; exists {
		return fmt.Errorf("房间已存在: UID=%d", uid)
	}
	if features == (config.FeatureConfig{}) {
		features = defaultFeatureConfig()
	}
	room := &RoomMonitor{Subscription: config.Subscription{UID: uid, Name: name, Targets: targets, Features: features}, stats: newLiveStats()}
	m.rooms[uid] = room
	if m.running {
		m.startRoomMonitor(room)
	}
	return nil
}

func (m *Manager) RemoveRoom(uid int64) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.rooms[uid] == nil {
		return fmt.Errorf("房间不存在: UID=%d", uid)
	}
	m.removeLocked(uid)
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
