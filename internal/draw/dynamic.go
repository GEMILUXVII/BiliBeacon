package draw

import (
	"bytes"
	"fmt"
	"image/color"
	"image/png"
	"sort"
	"time"

	"github.com/GEMILUXVII/BiliBeacon/assets"
)

// DynamicCardData 动态卡片数据
type DynamicCardData struct {
	// 用户信息
	UID     int64
	Name    string
	FaceURL string
	// 认证信息
	Official int  // -1无 0个人 1机构
	IsVIP    bool // 大会员
	// 动态信息
	DynamicID   string
	DynamicType string // 视频/图文/文字/转发等
	Content     string
	Images      []string // 图片 URL 列表
	Timestamp   time.Time
	// 视频信息 (如果是视频动态)
	VideoTitle    string
	VideoCover    string
	VideoDuration int // 秒
	VideoPlay     int
	VideoDanmaku  int
}

// DrawDynamicCard 绘制动态卡片
func DrawDynamicCard(data *DynamicCardData, theme *Theme) ([]byte, error) {
	if theme == nil {
		theme = DefaultTheme
	}

	// 计算高度
	baseHeight := 200
	contentHeight := calculateContentHeight(data.Content, 700)
	imageHeight := calculateImageAreaHeight(len(data.Images), 700)

	height := baseHeight + contentHeight + imageHeight

	width := 800
	canvas := NewCanvas(width, height, theme)

	// 加载嵌入字体
	if err := canvas.LoadEmbeddedFontToCanvas(assets.FontNormal); err != nil {
		// fallback: 继续使用系统字体
	}

	canvas.DrawGradientBackground()

	// 主卡片
	cardX := theme.CardMargin
	cardY := theme.CardMargin
	cardW := float64(width) - theme.CardMargin*2
	cardH := float64(height) - theme.CardMargin*2

	canvas.DrawCard(cardX, cardY, cardW, cardH)

	// 头像 (带默认头像 fallback)
	faceImg, err := loadImageFromURL(data.FaceURL)
	if err != nil || faceImg == nil {
		faceImg, _ = assets.GetDefaultFace()
	}
	if faceImg != nil {
		canvas.DrawCircleImage(faceImg, cardX+theme.CardPadding, cardY+theme.CardPadding, 60)
	}

	// 用户名
	nameX := cardX + theme.CardPadding + 75
	canvas.SetFontSize(22)
	canvas.DrawText(data.Name, nameX, cardY+theme.CardPadding+20)

	// 认证和VIP图标 (名字后面)
	nameWidth, _ := canvas.MeasureString(data.Name)
	iconX := nameX + nameWidth + 6
	iconY := cardY + theme.CardPadding + 6
	iconSize := 18.0

	if data.Official >= 0 {
		if icon, err := assets.GetOfficialIcon(data.Official); err == nil {
			canvas.DrawImageFit(icon, iconX, iconY, iconSize, iconSize)
			iconX += iconSize + 4
		}
	}
	if data.IsVIP {
		_ = canvas.DrawIconScaled(assets.IconVIP, iconX, iconY, iconSize)
	}

	// 时间
	canvas.SetFontSize(14)
	timeStr := formatRelativeTime(data.Timestamp)
	canvas.DrawSecondaryText(timeStr, cardX+theme.CardPadding+75, cardY+theme.CardPadding+45)

	// 动态类型标签
	typeColor := getDynamicTypeColor(data.DynamicType)
	canvas.DrawBadge(data.DynamicType, cardX+cardW-theme.CardPadding-80, cardY+theme.CardPadding, typeColor)

	// 内容
	contentY := cardY + theme.CardPadding + 80
	canvas.SetFontSize(18)
	canvas.ctx.SetColor(theme.TextColor)

	// 简单文本换行
	lines := wrapText(data.Content, 60)
	for i, line := range lines {
		if i >= 10 { // 最多显示10行
			canvas.DrawText("...", cardX+theme.CardPadding, contentY+float64(i)*25)
			break
		}
		canvas.DrawText(line, cardX+theme.CardPadding, contentY+float64(i)*25)
	}

	return encodePNG(canvas.Image())
}

// calculateContentHeight 计算内容区域高度
func calculateContentHeight(content string, maxWidth int) int {
	if content == "" {
		return 0
	}
	lines := len(wrapText(content, 60))
	if lines > 10 {
		lines = 10
	}
	return lines * 25
}

// calculateImageAreaHeight 计算图片区域高度
func calculateImageAreaHeight(imageCount, maxWidth int) int {
	if imageCount == 0 {
		return 0
	}
	// 简化计算：每行3张图
	rows := (imageCount + 2) / 3
	return rows * 200
}

// formatRelativeTime 格式化相对时间
func formatRelativeTime(t time.Time) string {
	diff := time.Since(t)
	if diff < time.Minute {
		return "刚刚"
	} else if diff < time.Hour {
		return fmt.Sprintf("%d分钟前", int(diff.Minutes()))
	} else if diff < 24*time.Hour {
		return fmt.Sprintf("%d小时前", int(diff.Hours()))
	} else if diff < 7*24*time.Hour {
		return fmt.Sprintf("%d天前", int(diff.Hours()/24))
	}
	return t.Format("01-02 15:04")
}

// getDynamicTypeColor 获取动态类型对应的颜色
func getDynamicTypeColor(dynamicType string) color.Color {
	colors := map[string]string{
		"视频": "#00A1D6",
		"图文": "#8BC34A",
		"文字": "#9C27B0",
		"转发": "#FF9800",
		"专栏": "#E91E63",
		"直播": "#FF6B6B",
	}
	if hex, ok := colors[dynamicType]; ok {
		return hexColor(hex)
	}
	return hexColor("#666666")
}

// wrapText 简单文本换行
func wrapText(text string, maxChars int) []string {
	if text == "" {
		return nil
	}

	var lines []string
	runes := []rune(text)

	for len(runes) > 0 {
		if len(runes) <= maxChars {
			lines = append(lines, string(runes))
			break
		}

		// 查找换行符
		cutAt := maxChars
		for i := 0; i < cutAt && i < len(runes); i++ {
			if runes[i] == '\n' {
				lines = append(lines, string(runes[:i]))
				runes = runes[i+1:]
				cutAt = -1
				break
			}
		}

		if cutAt > 0 {
			lines = append(lines, string(runes[:cutAt]))
			runes = runes[cutAt:]
		}
	}

	return lines
}

// LiveReportData 直播报告数据
type LiveReportData struct {
	// 主播信息
	UID     int64
	Name    string
	FaceURL string
	RoomID  int64
	// 直播信息
	Title     string
	StartTime time.Time
	EndTime   time.Time
	// 统计数据
	DanmakuCount int
	DanmakuRank  []RankItem // 弹幕排行
	GiftValue    float64
	GiftRank     []RankItem // 礼物排行
	SCCount      int
	SCValue      float64
	GuardCount   map[int]int // level -> count
	// 词云数据
	WordCloudImg []byte
}

// RankItem 排行榜项
type RankItem struct {
	UID   int64
	Name  string
	Face  string
	Value interface{} // 数量或金额
}

// DrawLiveReport 绘制直播报告
func DrawLiveReport(data *LiveReportData, theme *Theme) ([]byte, error) {
	if theme == nil {
		theme = DefaultTheme
	}

	width := 1000
	height := 1400 // 报告较长

	canvas := NewCanvas(width, height, theme)

	// 加载嵌入字体
	if err := canvas.LoadEmbeddedFontToCanvas(assets.FontNormal); err != nil {
		// fallback: 继续使用系统字体
	}

	canvas.DrawGradientBackground()

	// 头部卡片
	headerH := 150.0
	canvas.DrawCard(theme.CardMargin, theme.CardMargin, float64(width)-theme.CardMargin*2, headerH)

	// 头像 (带默认头像 fallback)
	faceImg, err := loadImageFromURL(data.FaceURL)
	if err != nil || faceImg == nil {
		faceImg, _ = assets.GetDefaultFace()
	}
	if faceImg != nil {
		canvas.DrawCircleImage(faceImg, theme.CardMargin+theme.CardPadding, theme.CardMargin+theme.CardPadding, 90)
	}

	// 标题
	canvas.SetFontSize(32)
	canvas.DrawText(data.Name+" 直播总结", theme.CardMargin+theme.CardPadding+110, theme.CardMargin+theme.CardPadding+35)

	// 时间
	canvas.SetFontSize(18)
	duration := data.EndTime.Sub(data.StartTime)
	hours := int(duration.Hours())
	minutes := int(duration.Minutes()) % 60
	timeStr := fmt.Sprintf("%s ~ %s (共%d小时%d分钟)",
		data.StartTime.Format("15:04"), data.EndTime.Format("15:04"), hours, minutes)
	canvas.DrawSecondaryText(timeStr, theme.CardMargin+theme.CardPadding+110, theme.CardMargin+theme.CardPadding+70)

	// 统计卡片
	statsY := theme.CardMargin + headerH + 20
	statsH := 120.0
	canvas.DrawCard(theme.CardMargin, statsY, float64(width)-theme.CardMargin*2, statsH)

	// 四列统计数据
	colW := (float64(width) - theme.CardMargin*2) / 4
	statsItems := []struct {
		label string
		value string
		color string
	}{
		{"弹幕", fmt.Sprintf("%d", data.DanmakuCount), "#00A1D6"},
		{"礼物", fmt.Sprintf("¥%.0f", data.GiftValue), "#FFD700"},
		{"SC", fmt.Sprintf("¥%.0f", data.SCValue), "#FF6B6B"},
		{"大航海", fmt.Sprintf("%d", sumGuards(data.GuardCount)), "#7B68EE"},
	}

	for i, item := range statsItems {
		x := theme.CardMargin + colW*float64(i) + colW/2

		canvas.SetFontSize(36)
		canvas.ctx.SetColor(hexColor(item.color))
		canvas.DrawTextCentered(item.value, x, statsY+50)

		canvas.SetFontSize(16)
		canvas.ctx.SetColor(theme.SecondaryTextColor)
		tw, _ := canvas.MeasureString(item.label)
		canvas.DrawSecondaryText(item.label, x-tw/2, statsY+85)
	}

	// 排行榜区域
	rankY := statsY + statsH + 20
	rankH := 300.0
	canvas.DrawCard(theme.CardMargin, rankY, float64(width)-theme.CardMargin*2, rankH)

	canvas.SetFontSize(22)
	canvas.DrawText("🏆 弹幕榜", theme.CardMargin+theme.CardPadding, rankY+theme.CardPadding+20)
	canvas.DrawText("💰 礼物榜", theme.CardMargin+float64(width)/2, rankY+theme.CardPadding+20)

	// 绘制排行 (简化)
	canvas.SetFontSize(18)
	for i, item := range data.DanmakuRank {
		if i >= 5 {
			break
		}
		y := rankY + theme.CardPadding + 55 + float64(i)*45
		canvas.DrawText(fmt.Sprintf("%d. %s", i+1, item.Name), theme.CardMargin+theme.CardPadding, y)
		canvas.DrawSecondaryText(fmt.Sprintf("%v条", item.Value), theme.CardMargin+theme.CardPadding+200, y)
	}

	for i, item := range data.GiftRank {
		if i >= 5 {
			break
		}
		y := rankY + theme.CardPadding + 55 + float64(i)*45
		canvas.DrawText(fmt.Sprintf("%d. %s", i+1, item.Name), theme.CardMargin+float64(width)/2, y)
		canvas.DrawSecondaryText(fmt.Sprintf("¥%v", item.Value), theme.CardMargin+float64(width)/2+200, y)
	}

	// 词云区域 (如果有)
	if len(data.WordCloudImg) > 0 {
		wordCloudY := rankY + rankH + 20
		wordCloudH := 400.0
		canvas.DrawCard(theme.CardMargin, wordCloudY, float64(width)-theme.CardMargin*2, wordCloudH)

		canvas.SetFontSize(22)
		canvas.DrawText("💬 弹幕词云", theme.CardMargin+theme.CardPadding, wordCloudY+theme.CardPadding+20)

		// 解码并绘制词云
		if img, err := png.Decode(bytes.NewReader(data.WordCloudImg)); err == nil {
			canvas.DrawImage(img, theme.CardMargin+theme.CardPadding, wordCloudY+theme.CardPadding+40)
		}
	}

	return encodePNG(canvas.Image())
}

// sumGuards 计算大航海总数
func sumGuards(guards map[int]int) int {
	total := 0
	for _, count := range guards {
		total += count
	}
	return total
}

// BuildRankFromMap 从 map 构建排行榜
func BuildRankFromMap(data map[int64]int, names map[int64]string, limit int) []RankItem {
	type kv struct {
		Key   int64
		Value int
	}

	var items []kv
	for k, v := range data {
		items = append(items, kv{k, v})
	}

	sort.Slice(items, func(i, j int) bool {
		return items[i].Value > items[j].Value
	})

	var result []RankItem
	for i, item := range items {
		if i >= limit {
			break
		}
		name := names[item.Key]
		if name == "" {
			name = fmt.Sprintf("用户%d", item.Key)
		}
		result = append(result, RankItem{
			UID:   item.Key,
			Name:  name,
			Value: item.Value,
		})
	}

	return result
}
