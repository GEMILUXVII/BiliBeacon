package draw

import (
	"fmt"
	"image/color"
	"strings"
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
	Major         *MajorContent
	// 转发的原动态 (如果是转发动态)
	OrigDynamic *DynamicCardData
}

// DrawDynamicCard 绘制动态卡片 (统一风格 + 转发嵌套)
func DrawDynamicCard(data *DynamicCardData, theme *Theme) ([]byte, error) {
	return drawDynamicCardInternal(data, theme, false)
}

// drawDynamicCardInternal 内部绘制函数，支持嵌套层级
func drawDynamicCardInternal(data *DynamicCardData, theme *Theme, isNested bool) ([]byte, error) {
	if theme == nil {
		theme = DefaultTheme
	}

	// HD 尺寸配置 (与 live_start_card 统一)
	width := 1000
	cardMargin := 28.0
	cardPadding := 32.0
	cardArc := 20.0
	badgeHeight := 42.0
	badgeArc := 10.0

	// 嵌套卡片使用较小的尺寸
	if isNested {
		cardMargin = 16.0
		cardPadding = 24.0
		cardArc = 16.0
		badgeHeight = 0 // 嵌套卡片无徽章
	}
	cardW := float64(width) - cardMargin*2
	contentW := cardW - cardPadding*2

	// 计算各区域高度
	avatarAreaH := 100.0
	if isNested {
		avatarAreaH = 80.0
	}

	// 内容高度
	maxChars := 45
	if isNested {
		maxChars = 40
	}
	contentLines := wrapText(data.Content, maxChars)
	lineHeight := 32.0
	if isNested {
		lineHeight = 28.0
	}
	maxLines := 15
	if isNested {
		maxLines = 8
	}
	if len(contentLines) > maxLines {
		contentLines = contentLines[:maxLines]
		contentLines[maxLines-1] = contentLines[maxLines-1] + "..."
	}
	contentHeight := float64(len(contentLines)) * lineHeight
	if contentHeight < 50 {
		contentHeight = 50
	}

	// 媒体区域高度
	mediaHeight := calculateMediaHeight(data, contentW, isNested)

	// 转发的原动态高度
	origHeight := 0.0
	if data.OrigDynamic != nil && !isNested {
		origHeight = calculateNestedDynamicHeight(data.OrigDynamic, contentW) + 20
	}

	// 总卡片高度
	cardH := avatarAreaH + contentHeight + cardPadding
	if mediaHeight > 0 {
		cardH += 20 + mediaHeight
	}
	if origHeight > 0 {
		cardH += origHeight
	}

	height := int(badgeHeight + cardH + cardMargin*2)

	canvas := NewCanvas(width, height, theme)
	_ = canvas.LoadEmbeddedFontToCanvas(assets.FontNormal)

	// 1. 渐变背景 (仅主卡片)
	if !isNested {
		canvas.DrawGradientBackground()
	}

	// 卡片位置
	cardX := cardMargin
	cardY := cardMargin + badgeHeight

	// 2. 绘制卡片主体
	if isNested {
		// 嵌套卡片使用较浅阴影和略灰背景
		canvas.DrawSoftShadow(cardX, cardY, cardW, cardH, cardArc, 6)
		canvas.ctx.SetColor(hexColor("#F5F5F5"))
	} else {
		canvas.DrawSoftShadow(cardX, cardY, cardW, cardH, cardArc, 12)
		canvas.ctx.SetColor(color.White)
	}
	canvas.DrawRoundedRect(cardX, cardY, cardW, cardH, cardArc, true)

	// 3. 徽章 (仅主卡片)
	if !isNested {
		drawDynamicBadges(canvas, data, cardX, cardY, cardW, badgeHeight, badgeArc, cardArc)
	}

	// 4. 头像区域
	contentX := cardX + cardPadding
	avatarSize := 64.0
	if isNested {
		avatarSize = 48.0
	}
	avatarY := cardY + (avatarAreaH-avatarSize)/2

	faceImg, err := loadImageFromURL(data.FaceURL)
	if err != nil || faceImg == nil {
		faceImg, _ = assets.GetDefaultFace()
	}

	if faceImg != nil {
		canvas.DrawCircleImageSimple(faceImg, contentX, avatarY, avatarSize)
	}

	// 5. 名字和时间
	textX := contentX + avatarSize + 16
	drawDynamicAuthorInfo(canvas, data, theme, textX, avatarY, avatarSize, isNested)

	// 6. 文本内容
	textY := cardY + avatarAreaH
	fontSize := 20.0
	if isNested {
		fontSize = 18.0
	}
	_ = canvas.LoadEmbeddedFontToCanvas(assets.FontNormal)
	canvas.SetFontSize(fontSize)
	canvas.ctx.SetColor(theme.TextColor)

	for _, line := range contentLines {
		canvas.ctx.DrawString(canvas.fitText(line, contentW), contentX, textY+20)
		textY += lineHeight
	}

	// 7. 媒体内容
	mediaY := textY + 10
	drawDynamicMedia(canvas, data, theme, contentX, mediaY, contentW, isNested)

	// 8. 转发原动态 (嵌套卡片)
	if data.OrigDynamic != nil && !isNested {
		origY := mediaY
		if mediaHeight > 0 {
			origY += mediaHeight + 10
		}
		drawNestedDynamic(canvas, data.OrigDynamic, theme, cardX+cardPadding, origY, cardW-cardPadding*2)
	}

	return encodePNG(canvas.Image())
}

// calculateMediaHeight 计算媒体区域高度
func calculateMediaHeight(data *DynamicCardData, maxWidth float64, isNested bool) float64 {
	if height := CalcMajorContentHeight(data.Major, maxWidth, isNested); height > 0 {
		return height
	}
	if data.VideoCover != "" {
		if isNested {
			return 160.0
		}
		return 220.0
	}
	if len(data.Images) > 0 {
		imgSize := 200.0
		gap := 12.0
		if isNested {
			imgSize = 150.0
			gap = 8.0
		}
		count := len(data.Images)
		if count > 9 {
			count = 9
		}
		cols := 3
		if count == 1 {
			imgSize = 350.0
			if isNested {
				imgSize = 250.0
			}
			cols = 1
		} else if count == 2 || count == 4 {
			cols = 2
		}
		rows := (count + cols - 1) / cols
		return float64(rows)*imgSize + float64(rows-1)*gap
	}
	return 0
}

// calculateNestedDynamicHeight 计算嵌套动态高度
func calculateNestedDynamicHeight(data *DynamicCardData, maxWidth float64) float64 {
	badgeHeight := 32.0
	avatarAreaH := 70.0
	nestedPadding := 20.0

	contentLines := wrapText(data.Content, 36)
	if len(contentLines) > 6 {
		contentLines = contentLines[:6]
	}
	contentHeight := float64(len(contentLines)) * 26.0
	if contentHeight < 30 {
		contentHeight = 30
	}

	mediaHeight := calculateMediaHeight(data, maxWidth-nestedPadding*2, true)

	nestedH := badgeHeight + avatarAreaH + contentHeight + nestedPadding
	if mediaHeight > 0 {
		nestedH += 16 + mediaHeight
	}
	return nestedH
}

// drawDynamicBadges 绘制动态徽章
func drawDynamicBadges(canvas *Canvas, data *DynamicCardData, cardX, cardY, cardW, badgeHeight, badgeArc, cardArc float64) {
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

	// 徽章颜色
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

	// B站 Logo (使用 PNG 图标避免 SVG 渲染问题)
	iconX := leftBadgeX + badgePadW
	iconY := leftBadgeY + (badgeHeight-float64(iconSize))/2
	if tvIcon, err := assets.LoadIcon(assets.IconTV); err == nil {
		canvas.DrawImageFit(tvIcon, iconX, iconY, float64(iconSize), float64(iconSize))
	} else {
		// Fallback: 使用文字
		canvas.ctx.SetColor(hexColor(textColor))
		canvas.ctx.DrawCircle(iconX+float64(iconSize)/2, iconY+float64(iconSize)/2, float64(iconSize)/2-2)
		canvas.ctx.Fill()
		canvas.ctx.SetColor(color.White)
		canvas.SetFontSize(14)
		canvas.ctx.DrawStringAnchored("B", iconX+float64(iconSize)/2, iconY+float64(iconSize)/2, 0.5, 0.35)
	}

	// 徽章文字
	canvas.SetFontSize(18)
	canvas.ctx.SetColor(hexColor(textColor))
	canvas.ctx.DrawString(badgeText, iconX+float64(iconSize)+8, leftBadgeY+badgeHeight/2+6)

	// 右上角徽章 (动态 ID)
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
}

// drawDynamicAuthorInfo 绘制作者信息
func drawDynamicAuthorInfo(canvas *Canvas, data *DynamicCardData, theme *Theme, textX, avatarY, avatarSize float64, isNested bool) {
	textBlockH := 24.0 + 8.0 + 16.0
	if isNested {
		textBlockH = 20.0 + 6.0 + 14.0
	}
	textStartY := avatarY + (avatarSize-textBlockH)/2

	_ = canvas.LoadEmbeddedFontToCanvas(assets.FontBold)
	fontSize := 24.0
	if isNested {
		fontSize = 20.0
	}
	canvas.SetFontSize(fontSize)
	canvas.ctx.SetColor(theme.TextColor)

	nameY := textStartY + fontSize
	canvas.ctx.DrawString(data.Name, textX, nameY)

	// 认证徽章
	if !isNested {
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
	}

	// 时间
	_ = canvas.LoadEmbeddedFontToCanvas(assets.FontNormal)
	timeFontSize := 14.0
	if isNested {
		timeFontSize = 12.0
	}
	canvas.SetFontSize(timeFontSize)
	canvas.ctx.SetColor(theme.SecondaryTextColor)
	timeStr := formatRelativeTime(data.Timestamp)
	canvas.ctx.DrawString(timeStr, textX, nameY+20)
}

// drawDynamicMedia 绘制媒体内容
func drawDynamicMedia(canvas *Canvas, data *DynamicCardData, theme *Theme, mediaX, mediaY, maxWidth float64, isNested bool) {
	if CalcMajorContentHeight(data.Major, maxWidth, isNested) > 0 {
		_, _ = DrawMajorContent(canvas, data.Major, theme, mediaX, mediaY, maxWidth, isNested)
		return
	}
	if data.VideoCover != "" {
		// 视频卡片
		vW := 380.0
		vH := 200.0
		if isNested {
			vW = 280.0
			vH = 150.0
		}

		img, err := loadImageFromURL(data.VideoCover)
		if err == nil && img != nil {
			canvas.DrawImageWithShadow(img, mediaX, mediaY, vW, vH, 12, 8, 2)
		}

		// 视频标题
		titleX := mediaX + vW + 24
		_ = canvas.LoadEmbeddedFontToCanvas(assets.FontBold)
		fontSize := 20.0
		if isNested {
			fontSize = 16.0
		}
		canvas.SetFontSize(fontSize)
		canvas.ctx.SetColor(theme.TextColor)

		maxChars := 28
		if isNested {
			maxChars = 20
		}
		vTitleLines := wrapText(data.VideoTitle, maxChars)
		for i, line := range vTitleLines {
			if i > 2 {
				break
			}
			canvas.ctx.DrawString(canvas.fitText(line, mediaX+maxWidth-titleX), titleX, mediaY+28+float64(i)*28)
		}

		// 视频统计
		_ = canvas.LoadEmbeddedFontToCanvas(assets.FontNormal)
		statsFontSize := 14.0
		if isNested {
			statsFontSize = 12.0
		}
		canvas.SetFontSize(statsFontSize)
		canvas.ctx.SetColor(theme.SecondaryTextColor)
		minutes := data.VideoDuration / 60
		seconds := data.VideoDuration % 60
		canvas.ctx.DrawString(fmt.Sprintf("时长: %d:%02d", minutes, seconds), titleX, mediaY+vH-50)
		canvas.ctx.DrawString(fmt.Sprintf("%d 播放 · %d 弹幕", data.VideoPlay, data.VideoDanmaku), titleX, mediaY+vH-25)

	} else if len(data.Images) > 0 {
		// 图片网格
		imgSize := 200.0
		gap := 12.0
		if isNested {
			imgSize = 150.0
			gap = 8.0
		}
		cols := 3

		if len(data.Images) == 1 {
			imgSize = 350.0
			if isNested {
				imgSize = 250.0
			}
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
				canvas.ctx.SetColor(hexColor("#E0E0E0"))
				canvas.DrawRoundedRect(x, y, imgSize, imgSize, 10, true)
				canvas.ctx.SetColor(hexColor("#9E9E9E"))
				canvas.SetFontSize(14)
				canvas.ctx.DrawStringAnchored("图片加载失败", x+imgSize/2, y+imgSize/2, 0.5, 0.5)
			}
		}
	}
}

// drawNestedDynamic 绘制嵌套的原动态 (完整卡片风格)
func drawNestedDynamic(canvas *Canvas, data *DynamicCardData, theme *Theme, x, y, maxW float64) {
	nestedPadding := 20.0
	nestedArc := 16.0
	badgeHeight := 32.0
	badgeArc := 8.0

	// 计算嵌套卡片内容高度
	avatarAreaH := 70.0
	contentLines := wrapText(data.Content, 36)
	if len(contentLines) > 6 {
		contentLines = contentLines[:6]
		contentLines[5] = contentLines[5] + "..."
	}
	contentHeight := float64(len(contentLines)) * 26.0
	if contentHeight < 30 {
		contentHeight = 30
	}

	mediaWidth := maxW - nestedPadding*2
	mediaHeight := calculateMediaHeight(data, mediaWidth, true)

	nestedH := badgeHeight + avatarAreaH + contentHeight + nestedPadding
	if mediaHeight > 0 {
		nestedH += 16 + mediaHeight
	}

	// 卡片阴影和背景
	canvas.DrawSoftShadow(x, y+badgeHeight, maxW, nestedH-badgeHeight, nestedArc, 6)
	canvas.ctx.SetColor(hexColor("#FAFAFA"))
	canvas.DrawRoundedRect(x, y+badgeHeight, maxW, nestedH-badgeHeight, nestedArc, true)

	// 左上角徽章 (原动态类型)
	_ = canvas.LoadEmbeddedFontToCanvas(assets.FontBold)
	canvas.SetFontSize(14)

	badgeText := data.DynamicType
	if badgeText == "" {
		badgeText = "原动态"
	}
	textW, _ := canvas.ctx.MeasureString(badgeText)
	iconSize := 16
	badgePadW := 12.0
	leftBadgeW := float64(iconSize) + textW + badgePadW*2.5

	leftBadgeX := x
	leftBadgeY := y

	// 徽章颜色 (使用浅色版本)
	badgeColor, textColor := getDynamicTypeBadgeColors(data.DynamicType)

	canvas.ctx.SetColor(hexColor(badgeColor))
	canvas.ctx.DrawRoundedRectangle(leftBadgeX, leftBadgeY, leftBadgeW, badgeHeight+nestedArc, badgeArc)
	canvas.ctx.Fill()
	canvas.ctx.SetColor(hexColor("#FAFAFA"))
	canvas.ctx.DrawRectangle(leftBadgeX, y+badgeHeight, leftBadgeW, nestedArc)
	canvas.ctx.Fill()
	canvas.ctx.SetColor(hexColor(badgeColor))
	canvas.ctx.DrawRoundedRectangle(leftBadgeX, leftBadgeY, leftBadgeW, badgeHeight, badgeArc)
	canvas.ctx.Fill()

	// 徽章图标 (使用 FORWARD.svg，渲染 2x 尺寸)
	iconX := leftBadgeX + badgePadW
	iconY := leftBadgeY + (badgeHeight-float64(iconSize))/2
	renderSize := iconSize * 2
	if forwardIcon, err := assets.LoadSVG(assets.SVGForward, renderSize, renderSize); err == nil {
		canvas.DrawImageFit(forwardIcon, iconX, iconY, float64(iconSize), float64(iconSize))
	} else {
		// Fallback: 绘制简单的转发符号
		canvas.ctx.SetColor(hexColor(textColor))
		canvas.ctx.DrawCircle(iconX+float64(iconSize)/2, iconY+float64(iconSize)/2, float64(iconSize)/2-1)
		canvas.ctx.Fill()
	}

	// 徽章文字
	canvas.SetFontSize(14)
	canvas.ctx.SetColor(hexColor(textColor))
	canvas.ctx.DrawString(badgeText, iconX+float64(iconSize)+6, leftBadgeY+badgeHeight/2+5)

	// 头像区域
	contentX := x + nestedPadding
	avatarSize := 48.0
	avatarY := y + badgeHeight + (avatarAreaH-avatarSize)/2

	faceImg, _ := loadImageFromURL(data.FaceURL)
	if faceImg == nil {
		faceImg, _ = assets.GetDefaultFace()
	}
	if faceImg != nil {
		canvas.DrawCircleImageSimple(faceImg, contentX, avatarY, avatarSize)
	}

	// 名字和时间
	textX := contentX + avatarSize + 12
	_ = canvas.LoadEmbeddedFontToCanvas(assets.FontBold)
	canvas.SetFontSize(18)
	canvas.ctx.SetColor(theme.TextColor)
	nameY := avatarY + 18
	canvas.ctx.DrawString(data.Name, textX, nameY)

	_ = canvas.LoadEmbeddedFontToCanvas(assets.FontNormal)
	canvas.SetFontSize(12)
	canvas.ctx.SetColor(theme.SecondaryTextColor)
	canvas.ctx.DrawString(formatRelativeTime(data.Timestamp), textX, nameY+18)

	// 内容
	textY := y + badgeHeight + avatarAreaH
	canvas.SetFontSize(16)
	canvas.ctx.SetColor(theme.TextColor)
	for _, line := range contentLines {
		canvas.ctx.DrawString(line, contentX, textY+16)
		textY += 26
	}

	// 媒体内容
	if mediaHeight > 0 {
		mediaY := textY + 8
		drawDynamicMedia(canvas, data, theme, contentX, mediaY, mediaWidth, true)
	}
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
	for _, paragraph := range strings.Split(text, "\n") {
		runes := []rune(strings.TrimSuffix(paragraph, "\r"))
		for len(runes) > maxChars {
			lines = append(lines, string(runes[:maxChars]))
			runes = runes[maxChars:]
		}
		lines = append(lines, string(runes))
	}

	return lines
}
