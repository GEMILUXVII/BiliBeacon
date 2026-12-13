package monitor

import (
	"context"
	"sync"

	"github.com/GEMILUXVII/BiliBeacon/internal/atoms/config"
	"github.com/GEMILUXVII/BiliBeacon/internal/atoms/danmaku"
)

// RoomMonitor 直播间监控器
type RoomMonitor struct {
	config.Subscription
	RoomID  int64
	conn    *danmaku.ReconnectingConnection
	cancel  context.CancelFunc
	removed bool
	isLive  bool
	title   string
	stats   *LiveStats
	mu      sync.Mutex
}

// Notification recipients are fixed at the moment an event is accepted.
type liveNotification struct {
	config.Subscription
	RoomID int64
}

// RoomStatus 房间状态 (用于 API 返回)
type RoomStatus struct {
	UID       int64
	RoomID    int64
	Name      string
	IsLive    bool
	Connected bool
}

// TimePoint 时间点数据（用于互动曲线图）
type TimePoint struct {
	Timestamp int64   // Unix 时间戳
	Weight    float64 // 权重 (弹幕=1, 礼物=价值, SC=价值)
}

// GuardInfo 大航海详细信息
type GuardInfo struct {
	UID        int64  // 用户UID
	Uname      string // 用户名
	GuardLevel int    // 1=总督, 2=提督, 3=舰长
	Num        int    // 开通月数
}

// LiveStats 直播统计数据
type LiveStats struct {
	StartTime    int64
	EndTime      int64
	DanmakuCount int
	DanmakuUsers map[int64]int
	DanmakuTexts []string
	UserNames    map[int64]string
	GiftValue    float64
	GiftUsers    map[int64]float64
	SCCount      int
	SCValue      float64
	GuardCount   map[int]int // level -> count (保持向后兼容)
	GuardList    []GuardInfo // 大航海详细列表

	// 时间序列数据（用于互动曲线图）
	DanmakuTimes []TimePoint // 弹幕时间点
	GiftTimes    []TimePoint // 礼物时间点（权重=价值）
	SCTimes      []TimePoint // SC时间点（权重=价值）
}
