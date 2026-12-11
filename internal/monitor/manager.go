package monitor

import (
	"context"
	"fmt"
	"log"
	"math/rand"
	"strings"
	"sync"
	"time"

	"github.com/GEMILUXVII/BiliBeacon/internal/atoms/api"
	"github.com/GEMILUXVII/BiliBeacon/internal/atoms/config"
	"github.com/GEMILUXVII/BiliBeacon/internal/atoms/danmaku"
	"github.com/GEMILUXVII/BiliBeacon/internal/atoms/pusher"
)

// Manager 监控管理器
type Manager struct {
	cfg          *config.Config
	apiClient    *api.Client
	pusher       pusher.Pusher
	rooms        map[int64]*RoomMonitor
	mu           sync.RWMutex
	stopCh       chan struct{}
	running      bool
	currentUID   int64
	buvid        string
	cookieHeader string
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

	if m.stopCh == nil {
		m.stopCh = make(chan struct{})
	} else {
		select {
		case <-m.stopCh:
			m.stopCh = make(chan struct{})
		default:
		}
	}

	for _, sub := range m.cfg.Subscriptions {
		monitor := &RoomMonitor{
			UID:      sub.UID,
			Name:     sub.Name,
			Targets:  sub.Targets,
			Features: sub.Features,
			stats:    newLiveStats(),
		}
		m.rooms[sub.UID] = monitor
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

	for _, monitor := range m.rooms {
		if monitor.cancel != nil {
			monitor.cancel()
		}
		if monitor.conn != nil {
			monitor.conn.Close()
		}
	}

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
		monitor.title = roomInfo.Title
		if roomInfo.LiveStatus == 1 && !monitor.isLive {
			monitor.stats.Reset()
			monitor.stats.StartTime = time.Now().Unix()
		}
		monitor.isLive = roomInfo.LiveStatus == 1
		monitor.mu.Unlock()

		serverInfo, err := m.apiClient.GetDanmakuServer(monitor.RoomID)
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

		conn := danmaku.NewReconnectingConnection(roomID, token, wsHost, m.currentUID, m.buvid, m.cookieHeader, nil)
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
			jitter := jitterDuration(backoff, randSrc)
			log.Printf("启动直播间连接失败 (RoomID=%d): %v，%s 后重试", monitor.RoomID, err, jitter)
			select {
			case <-m.stopCh:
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
		monitor.mu.Unlock()
		log.Printf("已启动直播间监控: UID=%d, RoomID=%d (带自动重连)", monitor.UID, monitor.RoomID)
		return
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

// AddRoom 动态添加监控房间
func (m *Manager) AddRoom(uid int64, name string, targets []config.PushTarget, features config.FeatureConfig) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if _, exists := m.rooms[uid]; exists {
		return fmt.Errorf("房间已存在: UID=%d", uid)
	}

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

func jitterDuration(base time.Duration, r *rand.Rand) time.Duration {
	if base <= 0 {
		return base
	}
	span := float64(base) * 0.2
	jitter := (r.Float64()*2 - 1) * span
	out := time.Duration(float64(base) + jitter)
	if out < time.Second {
		return time.Second
	}
	return out
}
