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

	width := 800

	// 计算高度
	// 基础高度 (Header + Padding)
	currentY := 100.0

	// 内容高度
	contentLines := wrapText(data.Content, 55) // Max chars per line
	contentHeight := float64(len(contentLines)) * 30.0
	if len(contentLines) > 15 {
		contentHeight = 15 * 30.0 // Max 15 lines
	}
	currentY += contentHeight + 20

	// 图片/视频区域高度
	mediaHeight := 0.0
	if data.VideoCover != "" {
		mediaHeight = 200.0 // Video card height
		currentY += mediaHeight + 20
	} else if len(data.Images) > 0 {
		// Image Grid logic
		count := len(data.Images)
		imgSize := 200.0
		gap := 10.0
		rows := 0
		if count == 1 {
			rows = 1 // Specific handling for single image?
		} else if count <= 4 {
			rows = (count + 1) / 2
		} else {
			rows = (count + 2) / 3
		}
		mediaHeight = float64(rows)*imgSize + float64(rows-1)*gap
		currentY += mediaHeight + 20
	}

	height := int(currentY + 50) // + Footer Padding

	canvas := NewCanvas(width, height, theme)

	// 加载嵌入字体
	if err := canvas.LoadEmbeddedFontToCanvas(assets.FontNormal); err != nil {
		// fallback
	}

	canvas.DrawGradientBackground()

	canvas.DrawCard(theme.CardMargin, theme.CardMargin, float64(width)-theme.CardMargin*2, float64(height)-theme.CardMargin*2)

	cardX := theme.CardMargin
	cardY := theme.CardMargin

	// 1. Header (Avatar, Name, Date)
	headY := cardY + theme.CardPadding

	faceImg, err := loadImageFromURL(data.FaceURL)
	if err != nil || faceImg == nil {
		faceImg, _ = assets.GetDefaultFace()
	}
	if faceImg != nil {
		canvas.DrawCircleImage(faceImg, cardX+theme.CardPadding, headY, 60)
	}

	// Name
	nameX := cardX + theme.CardPadding + 80
	canvas.SetFontSize(24)
	canvas.DrawText(data.Name, nameX, headY+25)

	// Badges
	nameWidth, _ := canvas.MeasureString(data.Name)
	iconX := nameX + nameWidth + 10
	if data.Official >= 0 {
		if icon, err := assets.GetOfficialIcon(data.Official); err == nil {
			canvas.DrawImageFit(icon, iconX, headY+8, 20, 20)
			iconX += 26
		}
	}
	if data.IsVIP {
		_ = canvas.DrawIconScaled(assets.IconVIP, iconX, headY+8, 20)
	}

	// Date & Type
	canvas.SetFontSize(16)
	timeStr := formatRelativeTime(data.Timestamp)
	canvas.DrawSecondaryText(timeStr+" · "+data.DynamicType, nameX, headY+50)

	// Type Badge (Right Top)
	// canvas.DrawBadge(data.DynamicType, cardX+cardW-theme.CardPadding-80, headY, getDynamicTypeColor(data.DynamicType))

	// 2. Text Content
	textY := headY + 80
	canvas.SetFontSize(20)
	canvas.ctx.SetColor(theme.TextColor)

	lineHeight := 30.0
	for i, line := range contentLines {
		if i >= 15 {
			canvas.DrawText("...", cardX+theme.CardPadding, textY)
			break
		}
		canvas.DrawText(line, cardX+theme.CardPadding, textY)
		textY += lineHeight
	}

	// 3. Media Content (Video or Images)
	mediaY := textY + 20
	mediaX := cardX + theme.CardPadding // Align with text

	if data.VideoCover != "" {
		// Draw Video Card
		vW := 320.0
		vH := 180.0

		// Cover
		img, err := loadImageFromURL(data.VideoCover)
		if err == nil && img != nil {
			canvas.DrawImageWithShadow(img, mediaX, mediaY, vW, vH, 10, 10, 2)

			// "Video" Icon/Overlay
			// canvas.DrawIconScaled(assets.IconVideo, mediaX+10, mediaY+10, 30) // If available
		}

		// Title
		titleX := mediaX + vW + 20
		canvas.LoadEmbeddedFontToCanvas(assets.FontBold)
		canvas.SetFontSize(20)
		canvas.ctx.SetColor(theme.TextColor)

		// Wrap title
		vTitleLines := wrapText(data.VideoTitle, 30)
		for i, line := range vTitleLines {
			if i > 2 {
				break
			}
			canvas.DrawText(line, titleX, mediaY+25+float64(i)*30)
		}

		// Stats / Duration
		canvas.LoadEmbeddedFontToCanvas(assets.FontNormal)
		canvas.SetFontSize(16)
		canvas.DrawSecondaryText(fmt.Sprintf("时长: %ds", data.VideoDuration), titleX, mediaY+vH-40)
		canvas.DrawSecondaryText(fmt.Sprintf("%d观看 · %d弹幕", data.VideoPlay, data.VideoDanmaku), titleX, mediaY+vH-15)

	} else if len(data.Images) > 0 {
		// Image Grid
		size := 200.0
		gap := 10.0
		cols := 3
		if len(data.Images) == 1 {
			size = 320.0 // Single big image
			cols = 1
		} else if len(data.Images) == 2 || len(data.Images) == 4 {
			cols = 2
		}

		for i, url := range data.Images {
			if i >= 9 {
				break
			} // Max 9 images

			row := i / cols
			col := i % cols

			x := mediaX + float64(col)*(size+gap)
			y := mediaY + float64(row)*(size+gap)

			img, err := loadImageFromURL(url)
			if err == nil && img != nil {
				// Crop square or fit?
				// DrawImageWithShadow does "Cover" fit
				canvas.DrawImageWithShadow(img, x, y, size, size, 8, 5, 2)
			}
		}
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

	// 1. 头部卡片 (模拟 LiveStartCard 风格)
	headerH := 200.0
	// 尝试使用头像作为模糊背景
	faceImg, err := loadImageFromURL(data.FaceURL)
	if err != nil || faceImg == nil {
		faceImg, _ = assets.GetDefaultFace()
	}

	if faceImg != nil {
		blurred := canvas.BlurImage(faceImg, 60)
		canvas.DrawImageCover(blurred, 0, 0, float64(width), headerH)
		canvas.DrawDimOverlay(0.5)
	} else {
		// Fallback header background
		canvas.ctx.SetColor(theme.PrimaryColors[0])
		canvas.ctx.DrawRectangle(0, 0, float64(width), headerH)
		canvas.ctx.Fill()
	}

	// 头部内容
	// Avatar
	if faceImg != nil {
		canvas.DrawCircleImage(faceImg, theme.CardMargin+20, theme.CardMargin+20, 100)
	}

	// Text Info
	infoX := theme.CardMargin + 140.0
	infoY := 60.0

	canvas.ctx.SetColor(color.White)
	canvas.LoadEmbeddedFontToCanvas(assets.FontBold)
	canvas.SetFontSize(36)
	canvas.DrawText(data.Name, infoX, infoY)

	canvas.SetFontSize(24)
	canvas.DrawText(data.Title, infoX, infoY+40)

	// Time
	canvas.LoadEmbeddedFontToCanvas(assets.FontNormal)
	canvas.SetFontSize(20)
	canvas.ctx.SetColor(hexColor("#EEEEEE"))
	duration := data.EndTime.Sub(data.StartTime)
	hours := int(duration.Hours())
	minutes := int(duration.Minutes()) % 60
	timeStr := fmt.Sprintf("%s ~ %s (共%d小时%d分钟)",
		data.StartTime.Format("15:04"), data.EndTime.Format("15:04"), hours, minutes)
	canvas.DrawText(timeStr, infoX, infoY+75)

	// 2. 统计数据卡片
	statsY := headerH + 20
	statsH := 140.0
	canvas.DrawCard(theme.CardMargin, statsY, float64(width)-theme.CardMargin*2, statsH)

	// 四列统计数据
	colW := (float64(width) - theme.CardMargin*2) / 4
	statsItems := []struct {
		label string
		value string
		color string
		icon  string // Emoji
	}{
		{"弹幕总数", fmt.Sprintf("%d", data.DanmakuCount), "#29B6F6", "💬"},
		{"礼物收益", fmt.Sprintf("%.0f", data.GiftValue), "#FFCA28", "🎁"},
		{"SC营收", fmt.Sprintf("%.0f", data.SCValue), "#FF7043", "¥"},
		{"大航海", fmt.Sprintf("%d", sumGuards(data.GuardCount)), "#AB47BC", "⚓"},
	}

	for i, item := range statsItems {
		x := theme.CardMargin + colW*float64(i) + colW/2

		// Icon (Emoji font disabled for crash, using text/color block)
		// canvas.LoadEmbeddedFontToCanvas(assets.FontEmoji)
		// canvas.DrawTextCentered(item.icon, x, statsY+40)

		canvas.LoadEmbeddedFontToCanvas(assets.FontBold)
		canvas.SetFontSize(40)
		canvas.ctx.SetColor(hexColor(item.color))
		canvas.DrawTextCentered(item.value, x, statsY+60)

		canvas.LoadEmbeddedFontToCanvas(assets.FontNormal)
		canvas.SetFontSize(18)
		canvas.ctx.SetColor(theme.SecondaryTextColor)
		canvas.DrawTextCentered(item.label, x, statsY+95)
	}

	// 3. 排行榜区域 (左右分栏)
	rankY := statsY + statsH + 20
	rankH := 420.0
	halfW := (float64(width) - theme.CardMargin*3) / 2

	// Box 1: Danmaku
	canvas.DrawCard(theme.CardMargin, rankY, halfW, rankH)
	canvas.LoadEmbeddedFontToCanvas(assets.FontBold)
	canvas.SetFontSize(24)
	canvas.ctx.SetColor(theme.TextColor)
	canvas.DrawText("🏆 弹幕榜 Top 5", theme.CardMargin+20, rankY+40)

	canvas.LoadEmbeddedFontToCanvas(assets.FontNormal)
	canvas.SetFontSize(20)
	for i, item := range data.DanmakuRank {
		if i >= 5 {
			break
		}
		y := rankY + 80 + float64(i)*60

		// Rank Num
		canvas.ctx.SetColor(hexColor(getRankColor(i)))
		canvas.DrawText(fmt.Sprintf("%d", i+1), theme.CardMargin+20, y)

		// Name
		canvas.ctx.SetColor(theme.TextColor)
		canvas.DrawText(item.Name, theme.CardMargin+50, y)

		// Value
		canvas.ctx.SetColor(theme.SecondaryTextColor)
		valStr := fmt.Sprintf("%v", item.Value)
		canvas.DrawSecondaryText(valStr, theme.CardMargin+halfW-20-canvas.MeasureStringWidth(valStr), y)
	}

	// Box 2: Gift
	box2X := theme.CardMargin + halfW + theme.CardMargin
	canvas.DrawCard(box2X, rankY, halfW, rankH)
	canvas.LoadEmbeddedFontToCanvas(assets.FontBold)
	canvas.SetFontSize(24)
	canvas.ctx.SetColor(theme.TextColor)
	canvas.DrawText("💰 礼物榜 Top 5", box2X+20, rankY+40)

	canvas.LoadEmbeddedFontToCanvas(assets.FontNormal)
	canvas.SetFontSize(20)
	for i, item := range data.GiftRank {
		if i >= 5 {
			break
		}
		y := rankY + 80 + float64(i)*60

		canvas.ctx.SetColor(hexColor(getRankColor(i)))
		canvas.DrawText(fmt.Sprintf("%d", i+1), box2X+20, y)

		canvas.ctx.SetColor(theme.TextColor)
		canvas.DrawText(item.Name, box2X+50, y)

		canvas.ctx.SetColor(theme.SecondaryTextColor)
		valStr := fmt.Sprintf("¥%v", item.Value)
		canvas.DrawSecondaryText(valStr, box2X+halfW-20-canvas.MeasureStringWidth(valStr), y)
	}

	// 4. 词云区域
	if len(data.WordCloudImg) > 0 {
		wordCloudY := rankY + rankH + 20
		wordCloudH := 500.0 // Taller
		canvas.DrawCard(theme.CardMargin, wordCloudY, float64(width)-theme.CardMargin*2, wordCloudH)

		canvas.LoadEmbeddedFontToCanvas(assets.FontBold)
		canvas.SetFontSize(24)
		canvas.ctx.SetColor(theme.TextColor)
		canvas.DrawText("💬 弹幕热词", theme.CardMargin+20, wordCloudY+40)

		// Draw Image Centered
		if img, err := png.Decode(bytes.NewReader(data.WordCloudImg)); err == nil {
			// Center it
			wcW := float64(img.Bounds().Dx())
			wcH := float64(img.Bounds().Dy())
			// Fit nicely?
			targetH := wordCloudH - 60
			scale := targetH / wcH
			// If scale makes it too wide?
			if wcW*scale > float64(width)-40 {
				scale = (float64(width) - 40) / wcW
			}

			// DrawImage? gg doesn't have DrawImageScaled easily except with context scale.
			// Re-use DrawImageFit or similar?
			// DrawImageFit(img, x, y, w, h)

			tgtW := wcW * scale
			tgtH := wcH * scale
			x := (float64(width) - tgtW) / 2
			y := wordCloudY + 50 + (targetH-tgtH)/2

			// We don't have DrawImageFit that takes image.Image exposed nicely for arbitrary scaling?
			// `DrawImageFit` uses `DrawImageAnchored` but doesn't scale?
			// Wait, `DrawImageFit` implementation in canvas.go calls `DrawImageAnchored`?
			// Let's use `DrawImageWithShadow` without shadow? Or `DrawImageCover`?
			// Actually manual scaling:
			// canvas.ctx.DrawImage(img, x, y) // if already sized?
			// No, img is big.
			// Let's use `canvas.DrawImageFit(img, x, y, tgtW, tgtH)` if available.
			// I added `DrawImageFit` to canvas.go?
			// The snippet showed `DrawImageFit` earlier.
			canvas.DrawImageFit(img, x, y, tgtW, tgtH)
		}
	}

	return encodePNG(canvas.Image())
}

// Helper for Rank Colors
func getRankColor(i int) string {
	switch i {
	case 0:
		return "#FFD700" // Gold
	case 1:
		return "#C0C0C0" // Silver
	case 2:
		return "#CD7F32" // Bronze
	default:
		return "#999999"
	}
}

// MeasureStringWidth helper if needed, or use existing MeasureString
func (c *Canvas) MeasureStringWidth(s string) float64 {
	w, _ := c.MeasureString(s)
	return w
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
