package monitor

import (
	"fmt"
	"log"
	"time"

	"github.com/GEMILUXVII/BiliBeacon/internal/atoms/danmaku"
	"github.com/GEMILUXVII/BiliBeacon/internal/atoms/draw"
	"github.com/GEMILUXVII/BiliBeacon/internal/atoms/pusher"
)

// sendLiveStartNotification 发送开播通知
func (m *Manager) sendLiveStartNotification(monitor *RoomMonitor, event *danmaku.LiveStartEvent) {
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
		}
	}
	if title != "" {
		monitor.mu.Lock()
		monitor.title = title
		monitor.mu.Unlock()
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

	if userInfo, err := m.apiClient.GetUserInfo(monitor.UID); err == nil {
		cardData.FaceURL = userInfo.Face
	}

	imgBytes, err := draw.DrawLiveStartCard(cardData, draw.NewCardTheme(m.cfg.Image.Width, m.cfg.Image.ThemeColor))
	if err != nil {
		log.Printf("绘制开播卡片失败: %v", err)
		m.sendLiveStartText(monitor, title)
		return
	}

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

// sendLiveStartText 发送开播文本通知 (图片失败时的回退)
func (m *Manager) sendLiveStartText(monitor *RoomMonitor, title string) {
	text := fmt.Sprintf("🔴 %s 开播啦！\n标题: %s\n链接: https://live.bilibili.com/%d",
		monitor.Name, title, monitor.RoomID)
	for _, target := range monitor.Targets {
		t := pusher.Target{Type: target.Type, ID: target.ID}
		if err := m.pusher.SendText(t, text); err != nil {
			log.Printf("发送开播文本通知失败: %v", err)
		}
	}
}

// sendLiveEndNotification 发送下播通知
func (m *Manager) sendLiveEndNotification(monitor *RoomMonitor, event *danmaku.LiveEndEvent) {
	text := fmt.Sprintf("⚫ %s 下播了", monitor.Name)
	for _, target := range monitor.Targets {
		t := pusher.Target{Type: target.Type, ID: target.ID}
		if err := m.pusher.SendText(t, text); err != nil {
			log.Printf("发送下播通知失败: Target=%s:%d, Error=%v", target.Type, target.ID, err)
		}
	}
}

// sendLiveReport 发送直播报告
func (m *Manager) sendLiveReport(monitor *RoomMonitor, title string, stats *LiveStats) {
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

	var faceURL string
	if userInfo, err := m.apiClient.GetUserInfo(monitor.UID); err == nil {
		faceURL = userInfo.Face
	}

	danmakuRank := draw.BuildRankFromMap(stats.DanmakuUsers, stats.UserNames, 5)

	// 转换大航海列表
	guardList := convertToGuardListItems(stats.GuardList)

	reportData := &draw.LiveReportData{
		UID:          monitor.UID,
		Name:         monitor.Name,
		FaceURL:      faceURL,
		RoomID:       monitor.RoomID,
		Title:        title,
		StartTime:    time.Unix(stats.StartTime, 0),
		EndTime:      time.Unix(stats.EndTime, 0),
		DanmakuCount: stats.DanmakuCount,
		DanmakuRank:  danmakuRank,
		GiftValue:    stats.GiftValue,
		GiftRank:     draw.BuildRankFromMap(stats.GiftUsers, stats.UserNames, 5),
		SCCount:      stats.SCCount,
		SCValue:      stats.SCValue,
		GuardCount:   stats.GuardCount,
		GuardList:    guardList,
		WordCloudImg: wordCloudImg,
	}

	// 添加互动曲线图数据
	if len(stats.DanmakuTimes) > 0 {
		reportData.DanmakuDiagram = convertToTimeSeriesData(stats.DanmakuTimes, stats.StartTime, stats.EndTime)
	}
	if len(stats.GiftTimes) > 0 {
		reportData.GiftDiagram = convertToTimeSeriesData(stats.GiftTimes, stats.StartTime, stats.EndTime)
	}
	if len(stats.SCTimes) > 0 {
		reportData.SCDiagram = convertToTimeSeriesData(stats.SCTimes, stats.StartTime, stats.EndTime)
	}

	imgBytes, err := draw.DrawLiveReport(reportData, draw.NewCardTheme(m.cfg.Image.Width, m.cfg.Image.ThemeColor))
	if err != nil {
		log.Printf("绘制直播报告失败: %v, 使用文本回退", err)
		m.sendLiveReportText(monitor, stats, hours, minutes)
		return
	}

	for _, target := range monitor.Targets {
		t := pusher.Target{Type: target.Type, ID: target.ID}
		if err := m.pusher.SendImage(t, imgBytes); err != nil {
			log.Printf("发送直播报告图片失败: %v", err)
		}
	}
}

// sendLiveReportText 发送直播报告文本 (图片失败时的回退)
func (m *Manager) sendLiveReportText(monitor *RoomMonitor, stats *LiveStats, hours, minutes int) {
	text := fmt.Sprintf("📊 %s 直播总结\n\n"+
		"⏱️ 时长: %d小时%d分钟\n"+
		"💬 弹幕数: %d\n"+
		"🎁 礼物价值: %.2f元\n"+
		"💎 SC数: %d (%.2f元)\n"+
		"🚢 大航海: 总督%d 提督%d 舰长%d",
		monitor.Name, hours, minutes,
		stats.DanmakuCount, stats.GiftValue,
		stats.SCCount, stats.SCValue,
		stats.GuardCount[1], stats.GuardCount[2], stats.GuardCount[3])

	for _, target := range monitor.Targets {
		t := pusher.Target{Type: target.Type, ID: target.ID}
		if err := m.pusher.SendText(t, text); err != nil {
			log.Printf("发送直播报告文本失败: %v", err)
		}
	}
}

// convertToTimeSeriesData 将 monitor.TimePoint 切片转换为 draw.TimeSeriesData
func convertToTimeSeriesData(points []TimePoint, startTime, endTime int64) *draw.TimeSeriesData {
	if len(points) == 0 {
		return nil
	}

	drawPoints := make([]draw.TimePoint, len(points))
	for i, pt := range points {
		drawPoints[i] = draw.TimePoint{
			Timestamp: pt.Timestamp,
			Weight:    pt.Weight,
		}
	}

	return &draw.TimeSeriesData{
		Points:    drawPoints,
		StartTime: startTime,
		EndTime:   endTime,
	}
}

// convertToGuardListItems 将 monitor.GuardInfo 切片转换为 draw.GuardListItem
func convertToGuardListItems(guards []GuardInfo) []draw.GuardListItem {
	if len(guards) == 0 {
		return nil
	}

	items := make([]draw.GuardListItem, len(guards))
	for i, g := range guards {
		items[i] = draw.GuardListItem{
			UID:        g.UID,
			Name:       g.Uname,
			GuardLevel: g.GuardLevel,
			Num:        g.Num,
		}
	}
	return items
}
