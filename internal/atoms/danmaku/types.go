package danmaku

import (
	"time"
)

// EventType 事件类型
type EventType int

const (
	EventDanmaku   EventType = iota // 弹幕
	EventGift                       // 礼物
	EventSuperChat                  // 醒目留言
	EventGuard                      // 大航海
	EventLiveStart                  // 开播
	EventLiveEnd                    // 下播
	EventInteract                   // 互动 (进入/关注/分享)
)

// EventHandler 事件处理函数
type EventHandler func(event interface{})

// DanmakuEvent 弹幕事件
type DanmakuEvent struct {
	UID        int64     `json:"uid"`
	Uname      string    `json:"uname"`
	Content    string    `json:"content"`
	Timestamp  time.Time `json:"timestamp"`
	MedalName  string    `json:"medal_name"`
	MedalLevel int       `json:"medal_level"`
}

// GiftEvent 礼物事件
type GiftEvent struct {
	UID       int64     `json:"uid"`
	Uname     string    `json:"uname"`
	GiftID    int       `json:"gift_id"`
	GiftName  string    `json:"gift_name"`
	GiftNum   int       `json:"gift_num"`
	Price     float64   `json:"price"` // 单价 (元)
	TotalCoin int64     `json:"total_coin"`
	CoinType  string    `json:"coin_type"` // gold/silver
	Timestamp time.Time `json:"timestamp"`
}

// SuperChatEvent 醒目留言事件
type SuperChatEvent struct {
	UID       int64     `json:"uid"`
	Uname     string    `json:"uname"`
	Content   string    `json:"content"`
	Price     float64   `json:"price"`    // 元
	Duration  int       `json:"duration"` // 持续时间(秒)
	Timestamp time.Time `json:"timestamp"`
}

// GuardEvent 大航海事件
type GuardEvent struct {
	UID        int64     `json:"uid"`
	Uname      string    `json:"uname"`
	GuardLevel int       `json:"guard_level"` // 1=总督, 2=提督, 3=舰长
	GiftName   string    `json:"gift_name"`
	Num        int       `json:"num"`
	Price      float64   `json:"price"`
	Timestamp  time.Time `json:"timestamp"`
}

// LiveStartEvent 开播事件
type LiveStartEvent struct {
	RoomID    int64     `json:"room_id"`
	Title     string    `json:"title"`
	Cover     string    `json:"cover"`
	AreaName  string    `json:"area_name"`
	Timestamp time.Time `json:"timestamp"`
}

// LiveEndEvent 下播事件
type LiveEndEvent struct {
	RoomID    int64     `json:"room_id"`
	Timestamp time.Time `json:"timestamp"`
}
