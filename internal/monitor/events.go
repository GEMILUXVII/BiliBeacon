package monitor

import (
	"log"
	"time"

	"github.com/GEMILUXVII/BiliBeacon/internal/atoms/danmaku"
)

// handleDanmaku 处理弹幕事件
func (m *Manager) handleDanmaku(monitor *RoomMonitor, event *danmaku.DanmakuEvent) {
	monitor.mu.Lock()
	defer monitor.mu.Unlock()

	monitor.stats.DanmakuCount++
	monitor.stats.DanmakuUsers[event.UID]++
	if event.Uname != "" {
		monitor.stats.UserNames[event.UID] = event.Uname
	}

	// 记录时间点（用于互动曲线图）
	monitor.stats.DanmakuTimes = append(monitor.stats.DanmakuTimes, TimePoint{
		Timestamp: time.Now().Unix(),
		Weight:    1,
	})

	// 限制弹幕文本数量，防止内存泄漏
	const maxDanmakuTexts = 10000
	if len(monitor.stats.DanmakuTexts) >= maxDanmakuTexts {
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
	if event.Uname != "" {
		monitor.stats.UserNames[event.UID] = event.Uname
	}

	// 记录时间点（用于互动曲线图，权重=价值）
	monitor.stats.GiftTimes = append(monitor.stats.GiftTimes, TimePoint{
		Timestamp: time.Now().Unix(),
		Weight:    value,
	})
}

// handleSuperChat 处理醒目留言事件
func (m *Manager) handleSuperChat(monitor *RoomMonitor, event *danmaku.SuperChatEvent) {
	monitor.mu.Lock()
	defer monitor.mu.Unlock()

	monitor.stats.SCCount++
	monitor.stats.SCValue += event.Price

	// 记录时间点（用于互动曲线图，权重=价值）
	monitor.stats.SCTimes = append(monitor.stats.SCTimes, TimePoint{
		Timestamp: time.Now().Unix(),
		Weight:    event.Price,
	})
}

// handleGuard 处理大航海事件
func (m *Manager) handleGuard(monitor *RoomMonitor, event *danmaku.GuardEvent) {
	monitor.mu.Lock()
	defer monitor.mu.Unlock()

	// 更新计数（向后兼容）
	monitor.stats.GuardCount[event.GuardLevel]++

	// 添加详细信息到列表
	monitor.stats.GuardList = append(monitor.stats.GuardList, GuardInfo{
		UID:        event.UID,
		Uname:      event.Uname,
		GuardLevel: event.GuardLevel,
		Num:        event.Num,
	})
}

// handleLiveStart 处理开播事件
func (m *Manager) handleLiveStart(monitor *RoomMonitor, event *danmaku.LiveStartEvent) {
	monitor.mu.Lock()
	if monitor.isLive {
		monitor.mu.Unlock()
		return
	}
	monitor.isLive = true
	monitor.title = event.Title
	monitor.stats.Reset()
	start := event.Timestamp
	if start.IsZero() {
		start = time.Now()
	}
	monitor.stats.StartTime = start.Unix()
	monitor.mu.Unlock()

	log.Printf("开播: UID=%d, RoomID=%d", monitor.UID, monitor.RoomID)

	if monitor.Features.LiveStart {
		m.sendLiveStartNotification(monitor, event)
	}
}

// handleLiveEnd 处理下播事件
func (m *Manager) handleLiveEnd(monitor *RoomMonitor, event *danmaku.LiveEndEvent) {
	log.Printf("下播: UID=%d, RoomID=%d", monitor.UID, monitor.RoomID)

	monitor.mu.Lock()
	if monitor.stats.StartTime == 0 || monitor.stats.EndTime != 0 {
		monitor.isLive = false
		monitor.mu.Unlock()
		return
	}
	monitor.isLive = false
	monitor.stats.EndTime = time.Now().Unix()
	stats := copyLiveStats(monitor.stats)
	title := monitor.title
	featuresLiveEnd := monitor.Features.LiveEnd
	featuresLiveReport := monitor.Features.LiveReport
	monitor.mu.Unlock()

	log.Printf("下播通知检查: UID=%d, Features.LiveEnd=%v, Features.LiveReport=%v, DanmakuCount=%d",
		monitor.UID, featuresLiveEnd, featuresLiveReport, stats.DanmakuCount)

	if featuresLiveEnd {
		log.Printf("正在发送下播通知: UID=%d", monitor.UID)
		m.sendLiveEndNotification(monitor, event)
	}

	if featuresLiveReport && stats.hasActivity() {
		log.Printf("正在生成直播报告: UID=%d, DanmakuCount=%d", monitor.UID, stats.DanmakuCount)
		m.sendLiveReport(monitor, title, &stats)
	}
}
