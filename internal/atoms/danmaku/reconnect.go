package danmaku

import (
	"context"
	"log"
	"sync"
	"time"
)

// ReconnectConfig 重连配置
type ReconnectConfig struct {
	MaxRetries    int           // 最大重试次数，0表示无限
	InitialDelay  time.Duration // 初始延迟
	MaxDelay      time.Duration // 最大延迟
	BackoffFactor float64       // 退避因子
}

// DefaultReconnectConfig 默认重连配置
var DefaultReconnectConfig = &ReconnectConfig{
	MaxRetries:    0, // 无限重试
	InitialDelay:  1 * time.Second,
	MaxDelay:      60 * time.Second,
	BackoffFactor: 2.0,
}

// ReconnectingConnection 带自动重连的连接
type ReconnectingConnection struct {
	RoomID      int64
	Token       string
	WSHost      string
	UID         int64
	credentials func() (string, string)
	Config      *ReconnectConfig

	refreshFn func() (int64, string, string, int64, error)

	conn      *Connection
	handlers  map[EventType][]EventHandler
	mu        sync.RWMutex
	stopCh    chan struct{}
	doneCh    chan struct{}
	connected bool
}

// NewReconnectingConnection 创建带重连的连接
func NewReconnectingConnection(roomID int64, token, wsHost string, uid int64, credentials func() (string, string), config *ReconnectConfig) *ReconnectingConnection {
	if config == nil {
		config = DefaultReconnectConfig
	}
	return &ReconnectingConnection{
		RoomID:      roomID,
		Token:       token,
		WSHost:      wsHost,
		UID:         uid,
		credentials: credentials,
		Config:      config,
		handlers:    make(map[EventType][]EventHandler),
		stopCh:      make(chan struct{}),
		doneCh:      make(chan struct{}),
	}
}

// SetRefreshFunc 设置重连前的刷新函数，用于获取最新的 token/host
func (rc *ReconnectingConnection) SetRefreshFunc(fn func() (int64, string, string, int64, error)) {
	rc.mu.Lock()
	defer rc.mu.Unlock()
	rc.refreshFn = fn
}

// On 注册事件处理器
func (rc *ReconnectingConnection) On(eventType EventType, handler EventHandler) {
	rc.mu.Lock()
	defer rc.mu.Unlock()
	rc.handlers[eventType] = append(rc.handlers[eventType], handler)
}

// Connect 建立连接 (带自动重连)
func (rc *ReconnectingConnection) Connect(ctx context.Context) error {
	rc.mu.Lock()
	if rc.connected {
		rc.mu.Unlock()
		return nil
	}
	rc.connected = true
	rc.mu.Unlock()

	go rc.connectionLoop(ctx)
	return nil
}

// closeConn 关闭当前连接并置空指针，避免重复关闭引发 panic。
func (rc *ReconnectingConnection) closeConn() {
	rc.mu.Lock()
	conn := rc.conn
	if conn != nil {
		rc.conn = nil
	}
	rc.mu.Unlock()

	if conn != nil {
		conn.Close()
	}
}

// connectionLoop 连接循环
func (rc *ReconnectingConnection) connectionLoop(ctx context.Context) {
	defer func() {
		rc.mu.Lock()
		rc.connected = false
		rc.mu.Unlock()
		// 使用统一的关闭函数保证只关闭一次
		rc.closeConn()
		close(rc.doneCh)
	}()

	retries := 0
	delay := rc.Config.InitialDelay

	for {
		select {
		case <-rc.stopCh:
			return
		case <-ctx.Done():
			return
		default:
		}

		// 每次尝试前刷新 token/host，确保重连使用最新配置
		rc.mu.RLock()
		refresh := rc.refreshFn
		rc.mu.RUnlock()
		if refresh != nil {
			roomID, token, wsHost, uid, err := refresh()
			if err != nil || token == "" || wsHost == "" {
				log.Printf("刷新弹幕连接配置失败 (房间 %d, 重试 %d): %v", rc.RoomID, retries, err)
				retries++
				if rc.Config.MaxRetries > 0 && retries >= rc.Config.MaxRetries {
					log.Printf("达到最大重试次数 (房间 %d)", rc.RoomID)
					return
				}
				select {
				case <-rc.stopCh:
					return
				case <-ctx.Done():
					return
				case <-time.After(delay):
				}
				delay = time.Duration(float64(delay) * rc.Config.BackoffFactor)
				if delay > rc.Config.MaxDelay {
					delay = rc.Config.MaxDelay
				}
				continue
			}
			rc.RoomID = roomID
			rc.Token = token
			rc.WSHost = wsHost
			rc.UID = uid
		}

		// 创建新连接
		buvid, cookieHeader := rc.credentials()
		conn := NewConnection(rc.RoomID, rc.Token, rc.WSHost, rc.UID, buvid, cookieHeader)

		// 注册事件处理器
		rc.mu.RLock()
		for eventType, handlers := range rc.handlers {
			for _, handler := range handlers {
				conn.On(eventType, handler)
			}
		}
		rc.mu.RUnlock()

		// 尝试连接
		connCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
		err := conn.Connect(connCtx)
		cancel()

		if err != nil {
			log.Printf("连接失败 (房间 %d, 重试 %d): %v", rc.RoomID, retries, err)
			retries++

			// 检查是否达到最大重试次数
			if rc.Config.MaxRetries > 0 && retries >= rc.Config.MaxRetries {
				log.Printf("达到最大重试次数 (房间 %d)", rc.RoomID)
				return
			}

			// 等待后重试
			select {
			case <-rc.stopCh:
				return
			case <-ctx.Done():
				return
			case <-time.After(delay):
			}

			// 增加延迟
			delay = time.Duration(float64(delay) * rc.Config.BackoffFactor)
			if delay > rc.Config.MaxDelay {
				delay = rc.Config.MaxDelay
			}
			continue
		}

		// 连接成功，重置重试计数
		log.Printf("连接成功 (房间 %d)", rc.RoomID)
		retries = 0
		delay = rc.Config.InitialDelay
		rc.mu.Lock()
		rc.conn = conn
		rc.mu.Unlock()

		// 等待连接断开
		select {
		case <-rc.stopCh:
			rc.closeConn()
			return
		case <-ctx.Done():
			rc.closeConn()
			return
		case <-conn.doneCh:
			// 主动关闭旧连接以释放事件队列和 goroutine
			rc.closeConn()
			log.Printf("连接断开 (房间 %d), 准备重连...", rc.RoomID)
		}
	}
}

// Close 关闭连接
func (rc *ReconnectingConnection) Close() {
	rc.mu.Lock()
	if !rc.connected {
		rc.mu.Unlock()
		return
	}
	rc.connected = false
	rc.mu.Unlock()

	close(rc.stopCh)
	<-rc.doneCh
}

// IsConnected 检查是否已连接
func (rc *ReconnectingConnection) IsConnected() bool {
	rc.mu.RLock()
	defer rc.mu.RUnlock()
	return rc.connected && rc.conn != nil
}

// IsLive 检查是否正在直播
func (rc *ReconnectingConnection) IsLive() bool {
	rc.mu.RLock()
	defer rc.mu.RUnlock()
	if rc.conn != nil {
		return rc.conn.IsLive
	}
	return false
}
