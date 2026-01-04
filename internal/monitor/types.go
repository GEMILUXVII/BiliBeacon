package monitor

import (
	"context"
	"sync"

	"github.com/GEMILUXVII/BiliBeacon/internal/atoms/config"
	"github.com/GEMILUXVII/BiliBeacon/internal/atoms/danmaku"
)

// RoomMonitor 直播间监控器
type RoomMonitor struct {
	UID      int64
	RoomID   int64
	Name     string
	Targets  []config.PushTarget
	Features config.FeatureConfig
	conn     *danmaku.ReconnectingConnection
	cancel   context.CancelFunc
	isLive   bool
	stats    *LiveStats
	mu       sync.Mutex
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

	// 时间序列数据（用于互动曲线图）
	DanmakuTimes []TimePoint // 弹幕时间点
	GiftTimes    []TimePoint // 礼物时间点（权重=价值）
	SCTimes      []TimePoint // SC时间点（权重=价值）
}
