package danmaku

import (
	"context"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

// Connection WebSocket 连接
type Connection struct {
	RoomID int64
	Token  string
	WSHost string
	UID    int64
	Buvid  string

	CookieHeader string

	conn     *websocket.Conn
	handlers map[EventType][]EventHandler
	mu       sync.RWMutex
	stopCh   chan struct{}
	doneCh   chan struct{}
	IsLive   bool

	eventCh      chan eventMessage
	dispatchWg   sync.WaitGroup
	dispatchOnce sync.Once
}

type eventMessage struct {
	eventType EventType
	event     interface{}
}

// NewConnection 创建新连接
func NewConnection(roomID int64, token string, wsHost string, uid int64, buvid string, cookieHeader string) *Connection {
	return &Connection{
		RoomID:       roomID,
		Token:        token,
		WSHost:       wsHost,
		UID:          uid,
		Buvid:        buvid,
		CookieHeader: cookieHeader,
		handlers:     make(map[EventType][]EventHandler),
		stopCh:       make(chan struct{}),
		doneCh:       make(chan struct{}),
		eventCh:      make(chan eventMessage, 1024),
	}
}

// On 注册事件处理器
func (c *Connection) On(eventType EventType, handler EventHandler) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.handlers[eventType] = append(c.handlers[eventType], handler)
}

// emit 触发事件
func (c *Connection) emit(eventType EventType, event interface{}) {
	select {
	case <-c.stopCh:
		return
	case c.eventCh <- eventMessage{eventType: eventType, event: event}:
	default:
		log.Printf("事件队列已满，丢弃事件: %v", eventType)
	}
}

// Connect 建立连接
func (c *Connection) Connect(ctx context.Context) error {
	wsURL := fmt.Sprintf("wss://%s/sub", c.WSHost)
	headers := http.Header{}
	headers.Set("Origin", "https://www.bilibili.com")
	headers.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36")
	if c.CookieHeader != "" {
		headers.Set("Cookie", c.CookieHeader)
	} else if c.Buvid != "" {
		headers.Set("Cookie", fmt.Sprintf("buvid3=%s", c.Buvid))
	}

	dialer := websocket.Dialer{
		HandshakeTimeout: 10 * time.Second,
	}

	conn, _, err := dialer.DialContext(ctx, wsURL, headers)
	if err != nil {
		return fmt.Errorf("连接WebSocket失败: %w", err)
	}
	c.conn = conn

	// 发送认证包
	authPacket := EncodeAuthPacket(c.RoomID, c.UID, c.Token, c.Buvid)
	if err := c.conn.WriteMessage(websocket.BinaryMessage, authPacket); err != nil {
		c.conn.Close()
		return fmt.Errorf("发送认证包失败: %w", err)
	}

	// 启动消息读取
	go c.readLoop()

	// 启动心跳
	go c.heartbeatLoop()

	// 启动事件分发（有界 worker）
	c.startDispatchers()

	return nil
}

func (c *Connection) startDispatchers() {
	c.dispatchOnce.Do(func() {
		const workerCount = 8
		for i := 0; i < workerCount; i++ {
			c.dispatchWg.Add(1)
			go func() {
				defer c.dispatchWg.Done()
				for {
					select {
					case <-c.stopCh:
						return
					case msg, ok := <-c.eventCh:
						if !ok {
							return
						}

						c.mu.RLock()
						handlers := c.handlers[msg.eventType]
						c.mu.RUnlock()

						for _, handler := range handlers {
							handler(msg.event)
						}
					}
				}
			}()
		}
	})
}

// Close 关闭连接
func (c *Connection) Close() {
	close(c.stopCh)
	if c.conn != nil {
		c.conn.Close()
	}
	close(c.eventCh)
	<-c.doneCh
	c.dispatchWg.Wait()
}

// readLoop 读取消息循环
func (c *Connection) readLoop() {
	defer close(c.doneCh)

	for {
		select {
		case <-c.stopCh:
			return
		default:
		}

		// 设置读取超时
		if err := c.conn.SetReadDeadline(time.Now().Add(60 * time.Second)); err != nil {
			log.Printf("设置读取超时失败 (房间 %d): %v", c.RoomID, err)
			return
		}

		_, data, err := c.conn.ReadMessage()
		if err != nil {
			log.Printf("读取消息失败 (房间 %d): %v", c.RoomID, err)
			return
		}

		// 解码数据包
		packets, err := DecodePackets(data)
		if err != nil {
			log.Printf("解码数据包失败: %v", err)
			continue
		}

		for _, packet := range packets {
			c.handlePacket(packet)
		}
	}
}

// heartbeatLoop 心跳循环
func (c *Connection) heartbeatLoop() {
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-c.stopCh:
			return
		case <-ticker.C:
			heartbeat := EncodeHeartbeatPacket()
			if err := c.conn.WriteMessage(websocket.BinaryMessage, heartbeat); err != nil {
				log.Printf("发送心跳失败 (房间 %d): %v", c.RoomID, err)
				return
			}
		}
	}
}

// handlePacket 处理单个数据包
func (c *Connection) handlePacket(packet *Packet) {
	switch packet.Operation {
	case OpAuthReply:
		log.Printf("认证成功 (房间 %d)", c.RoomID)
	case OpHeartbeatReply:
		// 人气值
		if len(packet.Body) >= 4 {
			popularity := binary.BigEndian.Uint32(packet.Body[:4])
			_ = popularity // 可用于显示
		}
	case OpMessage:
		c.handleMessage(packet.Body)
	}
}

// handleMessage 处理消息
func (c *Connection) handleMessage(body []byte) {
	var msg map[string]interface{}
	if err := json.Unmarshal(body, &msg); err != nil {
		return
	}

	cmd, ok := msg["cmd"].(string)
	if !ok {
		return
	}

	switch cmd {
	case "DANMU_MSG":
		c.handleDanmaku(msg)
	case "SEND_GIFT":
		c.handleGift(msg)
	case "SUPER_CHAT_MESSAGE":
		c.handleSuperChat(msg)
	case "GUARD_BUY":
		c.handleGuard(msg)
	case "LIVE":
		c.handleLiveStart(msg)
	case "PREPARING":
		c.handleLiveEnd(msg)
	case "INTERACT_WORD":
		// 互动消息 (进入/关注/分享)
	}
}

// handleDanmaku 处理弹幕
func (c *Connection) handleDanmaku(msg map[string]interface{}) {
	info, ok := msg["info"].([]interface{})
	if !ok || len(info) < 3 {
		return
	}

	// info[1] 是弹幕内容
	content, _ := info[1].(string)

	// info[2] 是用户信息 [uid, 昵称, ...]
	userInfo, ok := info[2].([]interface{})
	if !ok || len(userInfo) < 2 {
		return
	}
	uid, _ := userInfo[0].(float64)
	uname, _ := userInfo[1].(string)

	// 粉丝勋章
	var medalName string
	var medalLevel int
	if len(info) > 3 {
		if medalInfo, ok := info[3].([]interface{}); ok && len(medalInfo) >= 2 {
			if level, ok := medalInfo[0].(float64); ok {
				medalLevel = int(level)
			}
			medalName, _ = medalInfo[1].(string)
		}
	}

	event := &DanmakuEvent{
		UID:        int64(uid),
		Uname:      uname,
		Content:    content,
		Timestamp:  time.Now(),
		MedalName:  medalName,
		MedalLevel: medalLevel,
	}

	c.emit(EventDanmaku, event)
}

// handleGift 处理礼物
func (c *Connection) handleGift(msg map[string]interface{}) {
	data, ok := msg["data"].(map[string]interface{})
	if !ok {
		return
	}

	uid, _ := data["uid"].(float64)
	uname, _ := data["uname"].(string)
	giftID, _ := data["giftId"].(float64)
	giftName, _ := data["giftName"].(string)
	num, _ := data["num"].(float64)
	price, _ := data["price"].(float64) // 单价*1000
	totalCoin, _ := data["total_coin"].(float64)
	coinType, _ := data["coin_type"].(string)

	event := &GiftEvent{
		UID:       int64(uid),
		Uname:     uname,
		GiftID:    int(giftID),
		GiftName:  giftName,
		GiftNum:   int(num),
		Price:     price / 1000, // 转换为元
		TotalCoin: int64(totalCoin),
		CoinType:  coinType,
		Timestamp: time.Now(),
	}

	c.emit(EventGift, event)
}

// handleSuperChat 处理醒目留言
func (c *Connection) handleSuperChat(msg map[string]interface{}) {
	data, ok := msg["data"].(map[string]interface{})
	if !ok {
		return
	}

	uid, _ := data["uid"].(float64)
	userInfo, _ := data["user_info"].(map[string]interface{})
	uname, _ := userInfo["uname"].(string)
	message, _ := data["message"].(string)
	price, _ := data["price"].(float64)
	time_, _ := data["time"].(float64)

	event := &SuperChatEvent{
		UID:       int64(uid),
		Uname:     uname,
		Content:   message,
		Price:     price,
		Duration:  int(time_),
		Timestamp: time.Now(),
	}

	c.emit(EventSuperChat, event)
}

// handleGuard 处理大航海
func (c *Connection) handleGuard(msg map[string]interface{}) {
	data, ok := msg["data"].(map[string]interface{})
	if !ok {
		return
	}

	uid, _ := data["uid"].(float64)
	username, _ := data["username"].(string)
	guardLevel, _ := data["guard_level"].(float64)
	giftName, _ := data["gift_name"].(string)
	num, _ := data["num"].(float64)
	price, _ := data["price"].(float64)

	event := &GuardEvent{
		UID:        int64(uid),
		Uname:      username,
		GuardLevel: int(guardLevel),
		GiftName:   giftName,
		Num:        int(num),
		Price:      price / 1000,
		Timestamp:  time.Now(),
	}

	c.emit(EventGuard, event)
}

// handleLiveStart 处理开播
func (c *Connection) handleLiveStart(msg map[string]interface{}) {
	c.IsLive = true

	// LIVE 消息里通常携带标题/封面/分区信息，尽量解析出来以便下游渲染
	data, _ := msg["data"].(map[string]interface{})
	title, _ := data["title"].(string)
	cover, _ := data["cover"].(string)
	areaName, _ := data["area_name"].(string)

	event := &LiveStartEvent{
		RoomID:    c.RoomID,
		Title:     title,
		Cover:     cover,
		AreaName:  areaName,
		Timestamp: time.Now(),
	}

	c.emit(EventLiveStart, event)
}

// handleLiveEnd 处理下播
func (c *Connection) handleLiveEnd(msg map[string]interface{}) {
	c.IsLive = false

	event := &LiveEndEvent{
		RoomID:    c.RoomID,
		Timestamp: time.Now(),
	}

	c.emit(EventLiveEnd, event)
}
