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

// getDynamicTypeBadgeColors 根据动态类型返回徽章背景色和文字颜色
func getDynamicTypeBadgeColors(dynamicType string) (badgeColor, textColor string) {
	switch dynamicType {
	case "视频":
		return "#BBDEFB", "#1976D2" // 蓝色
	case "转发":
		return "#C8E6C9", "#388E3C" // 绿色
	case "图文":
		return "#F8BBD9", "#C2185B" // 粉色
	case "文字":
		return "#E1BEE7", "#7B1FA2" // 紫色
	case "专栏":
		return "#FFE0B2", "#E65100" // 橙色
	case "音乐":
		return "#B2DFDB", "#00796B" // 青色
	case "直播":
		return "#FFCDD2", "#D32F2F" // 红色
	case "番剧":
		return "#D1C4E9", "#512DA8" // 深紫
	case "合集":
		return "#B3E5FC", "#0288D1" // 浅蓝
	case "课程":
		return "#DCEDC8", "#689F38" // 浅绿
	case "收藏夹":
		return "#CFD8DC", "#455A64" // 灰色
	case "活动":
		return "#FFECB3", "#FF8F00" // 金色
	case "已删除":
		return "#E0E0E0", "#757575" // 灰色
	default:
		return "#F8BBD9", "#C2185B" // 默认粉色
	}
}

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

// DrawDynamicCard 绘制动态卡片 (bilibili-dynamic-mirai-plugin-tc 风格)
func DrawDynamicCard(data *DynamicCardData, theme *Theme) ([]byte, error) {
	if theme == nil {
		theme = DefaultTheme
	}

	// HD 尺寸配置
	width := 1000
	cardMargin := 28.0
	cardPadding := 32.0
	cardArc := 20.0
	badgeHeight := 42.0
	badgeArc := 10.0

	// 计算各区域高度
	avatarAreaH := 100.0 // 头像区域

	// 内容高度
	contentLines := wrapText(data.Content, 45)
	lineHeight := 32.0
	maxLines := 15
	if len(contentLines) > maxLines {
		contentLines = contentLines[:maxLines]
		contentLines[maxLines-1] = contentLines[maxLines-1] + "..."
	}
	contentHeight := float64(len(contentLines)) * lineHeight
	if contentHeight < 50 {
		contentHeight = 50
	}

	// 媒体区域高度
	mediaHeight := 0.0
	if data.VideoCover != "" {
		mediaHeight = 220.0
	} else if len(data.Images) > 0 {
		imgSize := 200.0
		gap := 12.0
		count := len(data.Images)
		if count > 9 {
			count = 9
		}
		cols := 3
		if count == 1 {
			imgSize = 350.0
			cols = 1
		} else if count == 2 || count == 4 {
			cols = 2
		}
		rows := (count + cols - 1) / cols
		mediaHeight = float64(rows)*imgSize + float64(rows-1)*gap
	}

	// 总卡片高度
	cardH := avatarAreaH + contentHeight + cardPadding*2
	if mediaHeight > 0 {
		cardH += 30 + mediaHeight // 内容与媒体间距 + 媒体高度
	}
	height := int(badgeHeight + cardH + cardMargin*2)

	canvas := NewCanvas(width, height, theme)
	_ = canvas.LoadEmbeddedFontToCanvas(assets.FontNormal)

	// 1. 渐变背景
	canvas.DrawGradientBackground()

	// 卡片位置
	cardX := cardMargin
	cardY := cardMargin + badgeHeight
	cardW := float64(width) - cardMargin*2

	// 2. 绘制卡片主体
	canvas.DrawSoftShadow(cardX, cardY, cardW, cardH, cardArc, 12)
	canvas.ctx.SetColor(color.White)
	canvas.DrawRoundedRect(cardX, cardY, cardW, cardH, cardArc, true)

	// 3. 左上角徽章 (动态类型)
	_ = canvas.LoadEmbeddedFontToCanvas(assets.FontBold)
	canvas.SetFontSize(18)

	badgeText := data.DynamicType
	if badgeText == "" {
		badgeText = "动态"
	}
	textW, _ := canvas.ctx.MeasureString(badgeText)
	iconSize := 22
	badgePadW := 18.0
	leftBadgeW := float64(iconSize) + textW + badgePadW*2.5

	leftBadgeX := cardX
	leftBadgeY := cardY - badgeHeight

	// 粉色徽章背景 (根据动态类型选择颜色)
	badgeColor, textColor := getDynamicTypeBadgeColors(data.DynamicType)

	canvas.ctx.SetColor(hexColor(badgeColor))
	canvas.ctx.DrawRoundedRectangle(leftBadgeX, leftBadgeY, leftBadgeW, badgeHeight+cardArc, badgeArc)
	canvas.ctx.Fill()
	canvas.ctx.SetColor(color.White)
	canvas.ctx.DrawRectangle(leftBadgeX, cardY, leftBadgeW, cardArc)
	canvas.ctx.Fill()
	canvas.ctx.SetColor(hexColor(badgeColor))
	canvas.ctx.DrawRoundedRectangle(leftBadgeX, leftBadgeY, leftBadgeW, badgeHeight, badgeArc)
	canvas.ctx.Fill()

	// B站 Logo (使用 SVG)
	iconX := leftBadgeX + badgePadW
	iconY := leftBadgeY + (badgeHeight-float64(iconSize))/2
	if logoImg, err := assets.LoadSVG(assets.SVGBilibiliLogo, iconSize, iconSize); err == nil {
		canvas.DrawImageFit(logoImg, iconX, iconY, float64(iconSize), float64(iconSize))
	} else {
		// 回退：绘制简单的 "B" 圆形图标
		canvas.ctx.SetColor(hexColor(textColor))
		canvas.ctx.DrawCircle(iconX+float64(iconSize)/2, iconY+float64(iconSize)/2, float64(iconSize)/2-2)
		canvas.ctx.Fill()
		canvas.ctx.SetColor(color.White)
		canvas.SetFontSize(14)
		canvas.ctx.DrawStringAnchored("B", iconX+float64(iconSize)/2, iconY+float64(iconSize)/2, 0.5, 0.35)
	}

	// 徽章文字
	canvas.ctx.SetColor(hexColor(textColor))
	canvas.ctx.DrawString(badgeText, iconX+float64(iconSize)+8, leftBadgeY+badgeHeight/2+6)

	// 4. 右上角徽章 (动态 ID)
	roomText := data.DynamicID
	if len(roomText) > 12 {
		roomText = roomText[:12] + "..."
	}
	roomTextW, _ := canvas.ctx.MeasureString(roomText)
	rightBadgeW := roomTextW + badgePadW*2
	rightBadgeX := cardX + cardW - rightBadgeW
	rightBadgeY := cardY - badgeHeight

	canvas.ctx.SetColor(hexColor("#90CAF9"))
	canvas.ctx.DrawRoundedRectangle(rightBadgeX, rightBadgeY, rightBadgeW, badgeHeight+cardArc, badgeArc)
	canvas.ctx.Fill()
	canvas.ctx.SetColor(color.White)
	canvas.ctx.DrawRectangle(rightBadgeX, cardY, rightBadgeW, cardArc)
	canvas.ctx.Fill()
	canvas.ctx.SetColor(hexColor("#90CAF9"))
	canvas.ctx.DrawRoundedRectangle(rightBadgeX, rightBadgeY, rightBadgeW, badgeHeight, badgeArc)
	canvas.ctx.Fill()

	canvas.ctx.SetColor(hexColor("#1565C0"))
	canvas.ctx.DrawStringAnchored(roomText, rightBadgeX+rightBadgeW/2, rightBadgeY+badgeHeight/2, 0.5, 0.35)

	// 5. 头像区域
	contentX := cardX + cardPadding
	avatarSize := 64.0
	avatarY := cardY + (avatarAreaH-avatarSize)/2

	faceImg, err := loadImageFromURL(data.FaceURL)
	if err != nil || faceImg == nil {
		faceImg, _ = assets.GetDefaultFace()
	}

	if faceImg != nil {
		canvas.DrawCircleImageSimple(faceImg, contentX, avatarY, avatarSize)
	}

	// 名字和时间
	textX := contentX + avatarSize + 20
	textBlockH := 28.0 + 8.0 + 18.0
	textStartY := avatarY + (avatarSize-textBlockH)/2

	_ = canvas.LoadEmbeddedFontToCanvas(assets.FontBold)
	canvas.SetFontSize(24)
	canvas.ctx.SetColor(theme.TextColor)

	nameY := textStartY + 24
	canvas.ctx.DrawString(data.Name, textX, nameY)

	// Badges after name
	nameWidth, _ := canvas.ctx.MeasureString(data.Name)
	badgeX := textX + nameWidth + 10
	if data.Official >= 0 {
		if icon, err := assets.GetOfficialIconSVG(data.Official, 22); err == nil {
			canvas.DrawImageFit(icon, badgeX, nameY-18, 22, 22)
			badgeX += 28
		}
	}
	if data.IsVIP {
		_ = canvas.DrawIconScaled(assets.IconVIP, badgeX, nameY-18, 22)
	}

	// 时间
	_ = canvas.LoadEmbeddedFontToCanvas(assets.FontNormal)
	canvas.SetFontSize(14)
	canvas.ctx.SetColor(theme.SecondaryTextColor)
	timeStr := formatRelativeTime(data.Timestamp)
	canvas.ctx.DrawString(timeStr, textX, nameY+22)

	// 6. 文本内容
	textY := cardY + avatarAreaH
	_ = canvas.LoadEmbeddedFontToCanvas(assets.FontNormal)
	canvas.SetFontSize(20)
	canvas.ctx.SetColor(theme.TextColor)

	for _, line := range contentLines {
		canvas.ctx.DrawString(line, contentX, textY+24)
		textY += lineHeight
	}

	// 7. 媒体内容
	mediaY := textY + 20
	mediaX := contentX

	if data.VideoCover != "" {
		// 视频卡片
		vW := 380.0
		vH := 200.0

		img, err := loadImageFromURL(data.VideoCover)
		if err == nil && img != nil {
			canvas.DrawImageWithShadow(img, mediaX, mediaY, vW, vH, 12, 8, 2)
		}

		// 视频标题
		titleX := mediaX + vW + 24
		_ = canvas.LoadEmbeddedFontToCanvas(assets.FontBold)
		canvas.SetFontSize(20)
		canvas.ctx.SetColor(theme.TextColor)

		vTitleLines := wrapText(data.VideoTitle, 28)
		for i, line := range vTitleLines {
			if i > 2 {
				break
			}
			canvas.ctx.DrawString(line, titleX, mediaY+28+float64(i)*28)
		}

		// 视频统计
		_ = canvas.LoadEmbeddedFontToCanvas(assets.FontNormal)
		canvas.SetFontSize(14)
		canvas.ctx.SetColor(theme.SecondaryTextColor)
		minutes := data.VideoDuration / 60
		seconds := data.VideoDuration % 60
		canvas.ctx.DrawString(fmt.Sprintf("时长: %d:%02d", minutes, seconds), titleX, mediaY+vH-50)
		canvas.ctx.DrawString(fmt.Sprintf("%d 播放 · %d 弹幕", data.VideoPlay, data.VideoDanmaku), titleX, mediaY+vH-25)

	} else if len(data.Images) > 0 {
		// 图片网格
		imgSize := 200.0
		gap := 12.0
		cols := 3

		if len(data.Images) == 1 {
			imgSize = 350.0
			cols = 1
		} else if len(data.Images) == 2 || len(data.Images) == 4 {
			cols = 2
		}

		for i, url := range data.Images {
			if i >= 9 {
				break
			}

			row := i / cols
			col := i % cols

			x := mediaX + float64(col)*(imgSize+gap)
			y := mediaY + float64(row)*(imgSize+gap)

			img, err := loadImageFromURL(url)
			if err == nil && img != nil {
				canvas.DrawImageWithShadow(img, x, y, imgSize, imgSize, 10, 6, 2)
			} else {
				// 加载失败时绘制占位符
				canvas.ctx.SetColor(hexColor("#E0E0E0"))
				canvas.DrawRoundedRect(x, y, imgSize, imgSize, 10, true)
				canvas.ctx.SetColor(hexColor("#9E9E9E"))
				canvas.SetFontSize(16)
				canvas.ctx.DrawStringAnchored("图片加载失败", x+imgSize/2, y+imgSize/2, 0.5, 0.5)
			}
		}
	}

	return encodePNG(canvas.Image())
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
	GuardCount   map[int]int     // level -> count (用于统计显示)
	GuardList    []GuardListItem // 大航海详细列表
	// 词云数据
	WordCloudImg []byte
	// 互动曲线图数据
	DanmakuDiagram *TimeSeriesData // 弹幕互动曲线
	GiftDiagram    *TimeSeriesData // 礼物互动曲线
	SCDiagram      *TimeSeriesData // SC互动曲线
}

// RankItem 排行榜项
type RankItem struct {
	UID   int64
	Name  string
	Face  string
	Value interface{} // 数量或金额
}

// GuardListItem 大航海列表项
type GuardListItem struct {
	UID        int64
	Name       string
	GuardLevel int // 1=总督, 2=提督, 3=舰长
	Num        int // 开通月数
}

// DrawLiveReport 绘制直播报告
func DrawLiveReport(data *LiveReportData, theme *Theme) ([]byte, error) {
	if theme == nil {
		theme = DefaultTheme
	}

	width := 1000

	// 动态计算高度
	headerH := 200.0
	statsH := 140.0
	rankH := 420.0
	wordCloudH := 0.0
	if len(data.WordCloudImg) > 0 {
		wordCloudH = 520.0 // 词云区域
	}
	chartH := 280.0 // 每个曲线图的高度
	chartCount := 0
	if data.DanmakuDiagram != nil && len(data.DanmakuDiagram.Points) > 0 {
		chartCount++
	}
	if data.GiftDiagram != nil && len(data.GiftDiagram.Points) > 0 {
		chartCount++
	}
	if data.SCDiagram != nil && len(data.SCDiagram.Points) > 0 {
		chartCount++
	}

	// 总高度 = 各区域高度 + 间距 + 底部边距
	height := int(headerH + 20 + statsH + 20 + rankH + 20 + wordCloudH + chartH*float64(chartCount) + 100)

	canvas := NewCanvas(width, height, theme)

	// 加载嵌入字体
	_ = canvas.LoadEmbeddedFontToCanvas(assets.FontNormal)

	canvas.DrawGradientBackground()

	// 1. 头部卡片 (模拟 LiveStartCard 风格)
	// headerH already defined in height calculation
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
	_ = canvas.LoadEmbeddedFontToCanvas(assets.FontBold)
	canvas.SetFontSize(36)
	canvas.DrawText(data.Name, infoX, infoY)

	canvas.SetFontSize(24)
	canvas.DrawText(data.Title, infoX, infoY+40)

	// Time
	_ = canvas.LoadEmbeddedFontToCanvas(assets.FontNormal)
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
	// statsH already defined in height calculation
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

		_ = canvas.LoadEmbeddedFontToCanvas(assets.FontBold)
		canvas.SetFontSize(40)
		canvas.ctx.SetColor(hexColor(item.color))
		canvas.DrawTextCentered(item.value, x, statsY+60)

		_ = canvas.LoadEmbeddedFontToCanvas(assets.FontNormal)
		canvas.SetFontSize(18)
		canvas.ctx.SetColor(theme.SecondaryTextColor)
		canvas.DrawTextCentered(item.label, x, statsY+95)
	}

	// 3. 排行榜区域 (左右分栏)
	rankY := statsY + statsH + 20
	// rankH already defined in height calculation
	halfW := (float64(width) - theme.CardMargin*3) / 2

	// Box 1: Danmaku
	canvas.DrawCard(theme.CardMargin, rankY, halfW, rankH)
	_ = canvas.LoadEmbeddedFontToCanvas(assets.FontBold)
	canvas.SetFontSize(24)
	canvas.ctx.SetColor(theme.TextColor)
	canvas.DrawText("🏆 弹幕榜 Top 5", theme.CardMargin+20, rankY+40)

	_ = canvas.LoadEmbeddedFontToCanvas(assets.FontNormal)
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
	_ = canvas.LoadEmbeddedFontToCanvas(assets.FontBold)
	canvas.SetFontSize(24)
	canvas.ctx.SetColor(theme.TextColor)
	canvas.DrawText("💰 礼物榜 Top 5", box2X+20, rankY+40)

	_ = canvas.LoadEmbeddedFontToCanvas(assets.FontNormal)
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
	currentY := rankY + rankH + 20
	if len(data.WordCloudImg) > 0 {
		wordCloudH := 500.0
		canvas.DrawCard(theme.CardMargin, currentY, float64(width)-theme.CardMargin*2, wordCloudH)

		_ = canvas.LoadEmbeddedFontToCanvas(assets.FontBold)
		canvas.SetFontSize(24)
		canvas.ctx.SetColor(theme.TextColor)
		canvas.DrawText("💬 弹幕热词", theme.CardMargin+20, currentY+40)

		if img, err := png.Decode(bytes.NewReader(data.WordCloudImg)); err == nil {
			wcW := float64(img.Bounds().Dx())
			wcH := float64(img.Bounds().Dy())
			targetH := wordCloudH - 60
			scale := targetH / wcH
			if wcW*scale > float64(width)-40 {
				scale = (float64(width) - 40) / wcW
			}
			tgtW := wcW * scale
			tgtH := wcH * scale
			x := (float64(width) - tgtW) / 2
			y := currentY + 50 + (targetH-tgtH)/2
			canvas.DrawImageFit(img, x, y, tgtW, tgtH)
		}
		currentY += wordCloudH + 20
	}

	// 5. 互动曲线图区域（如果有数据）
	chartCfg := DefaultChartConfig
	chartCfg.Width = width - int(theme.CardMargin*2) - 40
	chartCfg.Height = 200

	diagramData := []struct {
		title string
		data  *TimeSeriesData
		color string
	}{
		{"📈 弹幕互动曲线", data.DanmakuDiagram, "#FB7299"},
		{"🎁 礼物互动曲线", data.GiftDiagram, "#FFB74D"},
		{"💎 SC互动曲线", data.SCDiagram, "#64B5F6"},
	}

	for _, diagram := range diagramData {
		if diagram.data != nil && len(diagram.data.Points) > 0 {
			chartH := float64(chartCfg.Height) + 80
			// 注意：我们不能动态扩展画布，所以这里只是预估位置
			// 如果 currentY + chartH 超出画布高度，图表可能会被裁剪
			// 实际生产中需要预先计算总高度或使用动态画布

			canvas.DrawCard(theme.CardMargin, currentY, float64(width)-theme.CardMargin*2, chartH)

			_ = canvas.LoadEmbeddedFontToCanvas(assets.FontBold)
			canvas.SetFontSize(20)
			canvas.ctx.SetColor(theme.TextColor)
			canvas.DrawText(diagram.title, theme.CardMargin+20, currentY+35)

			// 绘制图表
			cfg := *chartCfg
			cfg.LineColor = hexColor(diagram.color)
			cfg.FillColor = hexColorWithAlpha(diagram.color, 80)

			if chartBytes, err := DrawLineChart(diagram.data, &cfg, theme); err == nil {
				if chartImg, err := png.Decode(bytes.NewReader(chartBytes)); err == nil {
					chartX := theme.CardMargin + 20
					chartY := currentY + 50
					canvas.DrawImageFit(chartImg, chartX, chartY, float64(cfg.Width), float64(cfg.Height))
				}
			}

			currentY += chartH + 20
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
