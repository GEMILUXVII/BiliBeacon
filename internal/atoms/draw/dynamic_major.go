package draw

import (
	"fmt"
	"image/color"
	"math"

	"github.com/GEMILUXVII/BiliBeacon/assets"
)

// DrawMajorContent 绘制主内容区域
func DrawMajorContent(canvas *Canvas, major *MajorContent, theme *Theme, x, y, maxWidth float64, isNested bool) (float64, error) {
	if major == nil {
		return 0, nil
	}

	switch major.Type {
	case MajorTypeArchive:
		if major.Archive != nil {
			return drawMajorArchive(canvas, major.Archive, theme, x, y, maxWidth, isNested)
		}
	case MajorTypeDraw:
		if len(major.Draw) > 0 {
			return drawMajorDraw(canvas, major.Draw, theme, x, y, maxWidth, isNested)
		}
	case MajorTypeArticle:
		if major.Article != nil {
			return drawMajorArticle(canvas, major.Article, theme, x, y, maxWidth, isNested)
		}
	case MajorTypeMusic:
		if major.Music != nil {
			return drawMajorMusic(canvas, major.Music, theme, x, y, maxWidth, isNested)
		}
	case MajorTypeLive, MajorTypeLiveRcmd:
		if major.Live != nil {
			return drawMajorLive(canvas, major.Live, theme, x, y, maxWidth, isNested)
		}
	case MajorTypePgc:
		if major.Pgc != nil {
			return drawMajorPgc(canvas, major.Pgc, theme, x, y, maxWidth, isNested)
		}
	case MajorTypeCommon:
		if major.Common != nil {
			return drawMajorCommon(canvas, major.Common, theme, x, y, maxWidth, isNested)
		}
	case MajorTypeBlocked:
		return drawMajorBlocked(canvas, theme, x, y, maxWidth, isNested)
	}

	return 0, nil
}

// CalcMajorContentHeight 计算主内容高度
func CalcMajorContentHeight(major *MajorContent, maxWidth float64, isNested bool) float64 {
	if major == nil {
		return 0
	}

	switch major.Type {
	case MajorTypeArchive:
		if major.Archive != nil {
			return calcArchiveHeight(maxWidth, isNested)
		}
	case MajorTypeDraw:
		if len(major.Draw) > 0 {
			return calcDrawHeight(major.Draw, maxWidth, isNested)
		}
	case MajorTypeArticle:
		if major.Article != nil {
			return calcArticleHeight(maxWidth, isNested)
		}
	case MajorTypeMusic:
		if major.Music != nil {
			return calcMusicHeight(maxWidth, isNested)
		}
	case MajorTypeLive, MajorTypeLiveRcmd:
		if major.Live != nil {
			return calcLiveHeight(maxWidth, isNested)
		}
	case MajorTypePgc:
		if major.Pgc != nil {
			return calcPgcHeight(maxWidth, isNested)
		}
	case MajorTypeCommon:
		if major.Common != nil {
			return calcCommonHeight(maxWidth, isNested)
		}
	case MajorTypeBlocked:
		return calcBlockedHeight(maxWidth, isNested)
	}

	return 0
}

// ============ 视频卡片 (ARCHIVE) ============

func calcArchiveHeight(maxWidth float64, isNested bool) float64 {
	if isNested {
		return 120.0 // 小卡片模式
	}
	// 封面高度 + 标题 + 描述 + padding
	coverHeight := maxWidth * 0.5625 // 16:9
	return coverHeight + 80
}

func drawMajorArchive(canvas *Canvas, info *ArchiveInfo, theme *Theme, x, y, maxWidth float64, isNested bool) (float64, error) {
	cardArc := 12.0
	padding := 16.0

	if isNested {
		// 小卡片模式：左侧封面 + 右侧标题描述
		cardH := 100.0
		coverW := maxWidth * 0.4
		coverH := cardH

		// 卡片背景
		canvas.DrawSoftShadow(x, y, maxWidth, cardH, cardArc, 4)
		canvas.ctx.SetColor(color.White)
		canvas.DrawRoundedRect(x, y, maxWidth, cardH, cardArc, true)

		// 封面
		coverImg, err := loadImageFromURL(info.Cover)
		if err == nil && coverImg != nil {
			canvas.DrawImageWithRoundedCorners(coverImg, x, y, coverW, coverH, cardArc, true, false, true, false)
		}

		// 时长标签
		if info.DurationText != "" {
			drawDurationBadge(canvas, info.DurationText, x+coverW-60, y+coverH-24)
		}

		// 标题
		textX := x + coverW + padding
		textY := y + padding
		_ = canvas.LoadEmbeddedFontToCanvas(assets.FontBold)
		canvas.SetFontSize(16)
		canvas.ctx.SetColor(theme.TextColor)

		titleLines := wrapText(info.Title, 20)
		if len(titleLines) > 2 {
			titleLines = titleLines[:2]
			titleLines[1] = titleLines[1] + "..."
		}
		for _, line := range titleLines {
			canvas.ctx.DrawString(line, textX, textY+14)
			textY += 20
		}

		// 描述
		_ = canvas.LoadEmbeddedFontToCanvas(assets.FontNormal)
		canvas.SetFontSize(12)
		canvas.ctx.SetColor(theme.SecondaryTextColor)
		if info.Desc != "" {
			descLines := wrapText(info.Desc, 25)
			if len(descLines) > 1 {
				descLines = descLines[:1]
			}
			canvas.ctx.DrawString(descLines[0], textX, textY+14)
		}

		return cardH + 10, nil
	}

	// 大卡片模式：封面 + 标题 + 描述
	coverHeight := maxWidth * 0.5625
	cardH := coverHeight + 70

	// 卡片背景
	canvas.DrawSoftShadow(x, y, maxWidth, cardH, cardArc, 6)
	canvas.ctx.SetColor(color.White)
	canvas.DrawRoundedRect(x, y, maxWidth, cardH, cardArc, true)

	// 封面
	coverImg, err := loadImageFromURL(info.Cover)
	if err == nil && coverImg != nil {
		canvas.DrawImageWithRoundedCorners(coverImg, x, y, maxWidth, coverHeight, cardArc, true, true, false, false)

		// 底部渐变遮罩
		drawCoverGradientMask(canvas, x, y+coverHeight-40, maxWidth, 40)
	} else {
		canvas.ctx.SetColor(hexColor("#39455C"))
		canvas.drawSelectiveRoundedRect(x, y, maxWidth, coverHeight, cardArc, true, true, false, false)
		canvas.ctx.Fill()
	}

	// 时长标签
	if info.DurationText != "" {
		drawDurationBadge(canvas, info.DurationText, x+padding, y+coverHeight-28)
	}

	// 播放和弹幕统计
	if info.PlayCount > 0 || info.DanmakuCount > 0 {
		stats := fmt.Sprintf("%s 播放 · %s 弹幕", formatCount(info.PlayCount), formatCount(info.DanmakuCount))
		_ = canvas.LoadEmbeddedFontToCanvas(assets.FontNormal)
		canvas.SetFontSize(16)
		canvas.ctx.SetColor(color.White)
		canvas.ctx.DrawString(stats, x+padding+86, y+coverHeight-12)
	}

	// 徽章
	if info.Badge != "" {
		drawSmallBadge(canvas, info.Badge, info.BadgeColor, x+maxWidth-80, y+padding)
	}

	// 标题
	textY := y + coverHeight + padding
	_ = canvas.LoadEmbeddedFontToCanvas(assets.FontBold)
	canvas.SetFontSize(18)
	canvas.ctx.SetColor(theme.TextColor)

	titleLines := wrapText(info.Title, 35)
	if len(titleLines) > 2 {
		titleLines = titleLines[:2]
		titleLines[1] = titleLines[1] + "..."
	}
	for _, line := range titleLines {
		canvas.ctx.DrawString(line, x+padding, textY+16)
		textY += 24
	}

	return cardH + 10, nil
}

// ============ 图文 (DRAW) ============

func calcDrawHeight(items []DrawItem, maxWidth float64, isNested bool) float64 {
	count := len(items)
	if count > 9 {
		count = 9
	}

	imgSize := 200.0
	gap := 12.0
	if isNested {
		imgSize = 150.0
		gap = 8.0
	}

	cols := 3
	if count == 1 {
		// 单图根据宽高比
		if items[0].Width > 0 {
			imgSize = maxWidth * 0.6
			ratio := float64(items[0].Height) / float64(items[0].Width)
			if ratio > 2 {
				ratio = 2
			}
			return imgSize*ratio + 10
		}
		imgSize = 350.0
		if isNested {
			imgSize = 250.0
		}
		cols = 1
	} else if count == 2 || count == 4 {
		cols = 2
		imgSize = (maxWidth - gap) / 2
	} else {
		imgSize = (maxWidth - gap*2) / 3
	}

	rows := int(math.Ceil(float64(count) / float64(cols)))
	return float64(rows)*imgSize + float64(rows-1)*gap + 10
}

func drawMajorDraw(canvas *Canvas, items []DrawItem, theme *Theme, x, y, maxWidth float64, isNested bool) (float64, error) {
	count := len(items)
	if count > 9 {
		count = 9
	}

	imgSize := 200.0
	gap := 12.0
	if isNested {
		imgSize = 150.0
		gap = 8.0
	}

	cols := 3
	if count == 1 {
		if items[0].Width > 0 {
			imgSize = maxWidth * 0.6
		} else {
			imgSize = 350.0
			if isNested {
				imgSize = 250.0
			}
		}
		cols = 1
	} else if count == 2 || count == 4 {
		cols = 2
		imgSize = (maxWidth - gap) / 2
	} else {
		imgSize = (maxWidth - gap*2) / 3
	}

	startY := y
	for i := 0; i < count; i++ {
		row := i / cols
		col := i % cols

		imgX := x + float64(col)*(imgSize+gap)
		imgY := y + float64(row)*(imgSize+gap)

		img, err := loadImageFromURL(items[i].Src)
		if err == nil && img != nil {
			// 单图特殊处理
			if count == 1 && items[0].Width > 0 {
				ratio := float64(items[0].Height) / float64(items[0].Width)
				if ratio > 2 {
					ratio = 2
				}
				h := imgSize * ratio
				canvas.DrawImageWithShadow(img, imgX, imgY, imgSize, h, 10, 6, 2)
				return h + 10, nil
			}
			canvas.DrawImageWithShadow(img, imgX, imgY, imgSize, imgSize, 10, 6, 2)
		} else {
			// 占位符
			canvas.ctx.SetColor(hexColor("#E0E0E0"))
			canvas.DrawRoundedRect(imgX, imgY, imgSize, imgSize, 10, true)
		}
	}

	rows := int(math.Ceil(float64(count) / float64(cols)))
	totalHeight := float64(rows)*imgSize + float64(rows-1)*gap
	return totalHeight - startY + y + 10, nil
}

// ============ 专栏 (ARTICLE) ============

func calcArticleHeight(maxWidth float64, isNested bool) float64 {
	if isNested {
		return 100.0
	}
	coverHeight := maxWidth * 0.35
	return coverHeight + 80
}

func drawMajorArticle(canvas *Canvas, info *ArticleInfo, theme *Theme, x, y, maxWidth float64, isNested bool) (float64, error) {
	cardArc := 12.0
	padding := 16.0

	if isNested {
		coverURL := ""
		if len(info.Covers) > 0 {
			coverURL = info.Covers[0]
		}
		return drawSmallCard(canvas, theme, x, y, maxWidth, "专栏", fmt.Sprintf("cv%d", info.ID),
			info.Title, info.Desc, coverURL, "#FB7299")
	}

	coverHeight := maxWidth * 0.35
	cardH := coverHeight + 70

	// 卡片背景
	canvas.DrawSoftShadow(x, y, maxWidth, cardH, cardArc, 6)
	canvas.ctx.SetColor(color.White)
	canvas.DrawRoundedRect(x, y, maxWidth, cardH, cardArc, true)

	// 封面
	if len(info.Covers) == 1 {
		coverImg, _ := loadImageFromURL(info.Covers[0])
		if coverImg != nil {
			canvas.DrawImageWithRoundedCorners(coverImg, x, y, maxWidth, coverHeight, cardArc, true, true, false, false)
		}
	} else if len(info.Covers) >= 3 {
		// 三图并排
		imgW := (maxWidth - 8) / 3
		for i := 0; i < 3 && i < len(info.Covers); i++ {
			coverImg, _ := loadImageFromURL(info.Covers[i])
			if coverImg != nil {
				imgX := x + float64(i)*(imgW+4)
				canvas.DrawImageCover(coverImg, imgX, y, imgW, coverHeight)
			}
		}
	}

	// 徽章
	drawSmallBadge(canvas, "专栏", "#FB7299", x+maxWidth-60, y+padding)

	// 标题
	textY := y + coverHeight + padding
	_ = canvas.LoadEmbeddedFontToCanvas(assets.FontBold)
	canvas.SetFontSize(18)
	canvas.ctx.SetColor(theme.TextColor)

	titleLines := wrapText(info.Title, 35)
	if len(titleLines) > 2 {
		titleLines = titleLines[:2]
	}
	for _, line := range titleLines {
		canvas.ctx.DrawString(line, x+padding, textY+16)
		textY += 24
	}

	return cardH + 10, nil
}

// ============ 音乐 (MUSIC) ============

func calcMusicHeight(maxWidth float64, isNested bool) float64 {
	return 90.0
}

func drawMajorMusic(canvas *Canvas, info *MusicInfo, theme *Theme, x, y, maxWidth float64, isNested bool) (float64, error) {
	return drawSmallCard(canvas, theme, x, y, maxWidth, "音乐", fmt.Sprintf("au%d", info.ID),
		info.Title, info.Label, info.Cover, "#00AEEC")
}

// ============ 直播 (LIVE) ============

func calcLiveHeight(maxWidth float64, isNested bool) float64 {
	return 90.0
}

func drawMajorLive(canvas *Canvas, info *LiveInfo, theme *Theme, x, y, maxWidth float64, isNested bool) (float64, error) {
	statusText := "直播"
	switch info.LiveStatus {
	case 0:
		statusText = "未开播"
	case 1:
		statusText = "直播中"
	case 2:
		statusText = "轮播中"
	}

	desc := info.ParentAreaName
	if info.AreaName != "" {
		desc += " · " + info.AreaName
	}

	return drawSmallCard(canvas, theme, x, y, maxWidth, statusText, fmt.Sprintf("%d", info.RoomID),
		info.Title, desc, info.Cover, "#00D1FF")
}

// ============ 番剧 (PGC) ============

func calcPgcHeight(maxWidth float64, isNested bool) float64 {
	return 90.0
}

func drawMajorPgc(canvas *Canvas, info *PgcInfo, theme *Theme, x, y, maxWidth float64, isNested bool) (float64, error) {
	badge := info.Badge
	if badge == "" {
		badge = "番剧"
	}
	desc := fmt.Sprintf("播放: %s  弹幕: %s", formatCount(info.PlayCount), formatCount(info.DanmakuCount))
	return drawSmallCard(canvas, theme, x, y, maxWidth, badge, fmt.Sprintf("ep%d", info.EpID),
		info.Title, desc, info.Cover, "#FFA726")
}

// ============ 通用卡片 (COMMON) ============

func calcCommonHeight(maxWidth float64, isNested bool) float64 {
	return 80.0
}

func drawMajorCommon(canvas *Canvas, info *CommonInfo, theme *Theme, x, y, maxWidth float64, isNested bool) (float64, error) {
	badge := info.Badge
	if badge == "" {
		badge = "链接"
	}
	return drawSmallCard(canvas, theme, x, y, maxWidth, badge, "",
		info.Title, info.Desc, info.Cover, info.BadgeColor)
}

// ============ 充电专属 (BLOCKED) ============

func calcBlockedHeight(maxWidth float64, isNested bool) float64 {
	return 120.0
}

func drawMajorBlocked(canvas *Canvas, theme *Theme, x, y, maxWidth float64, isNested bool) (float64, error) {
	cardH := 100.0
	cardArc := 12.0

	// 灰色背景卡片
	canvas.ctx.SetColor(hexColor("#F5F5F5"))
	canvas.DrawRoundedRect(x, y, maxWidth, cardH, cardArc, true)

	// 锁定提示
	_ = canvas.LoadEmbeddedFontToCanvas(assets.FontNormal)
	canvas.SetFontSize(16)
	canvas.ctx.SetColor(theme.SecondaryTextColor)
	canvas.ctx.DrawStringAnchored("🔒 包月充电专属动态", x+maxWidth/2, y+cardH/2, 0.5, 0.5)

	return cardH + 10, nil
}

// ============ 辅助函数 ============

// drawSmallCard 绘制小型横向卡片 (用于音乐、直播、番剧等)
func drawSmallCard(canvas *Canvas, theme *Theme, x, y, maxWidth float64, leftBadge, rightBadge, title, desc, coverURL, badgeColor string) (float64, error) {
	cardH := 80.0
	cardArc := 12.0
	padding := 12.0
	coverSize := cardH

	// 卡片背景
	canvas.DrawSoftShadow(x, y, maxWidth, cardH, cardArc, 4)
	canvas.ctx.SetColor(color.White)
	canvas.DrawRoundedRect(x, y, maxWidth, cardH, cardArc, true)

	// 封面
	if coverURL != "" {
		coverImg, _ := loadImageFromURL(coverURL)
		if coverImg != nil {
			canvas.DrawImageWithRoundedCorners(coverImg, x, y, coverSize, coverSize, cardArc, true, false, true, false)
		}
	}

	// 左上徽章
	if leftBadge != "" && badgeColor != "" {
		drawSmallBadge(canvas, leftBadge, badgeColor, x+coverSize+padding, y+8)
	}

	// 标题
	textX := x + coverSize + padding
	textY := y + 30
	_ = canvas.LoadEmbeddedFontToCanvas(assets.FontBold)
	canvas.SetFontSize(15)
	canvas.ctx.SetColor(theme.TextColor)

	titleLines := wrapText(title, 25)
	if len(titleLines) > 1 {
		titleLines = titleLines[:1]
		titleLines[0] = titleLines[0][:min(len(titleLines[0]), 22)] + "..."
	}
	canvas.ctx.DrawString(titleLines[0], textX, textY)

	// 描述
	if desc != "" {
		_ = canvas.LoadEmbeddedFontToCanvas(assets.FontNormal)
		canvas.SetFontSize(12)
		canvas.ctx.SetColor(theme.SecondaryTextColor)
		canvas.ctx.DrawString(desc, textX, textY+22)
	}

	return cardH + 10, nil
}

// drawSmallBadge 绘制小徽章
func drawSmallBadge(canvas *Canvas, text, bgColor string, x, y float64) {
	_ = canvas.LoadEmbeddedFontToCanvas(assets.FontBold)
	canvas.SetFontSize(11)
	textW, _ := canvas.ctx.MeasureString(text)

	badgeW := textW + 12
	badgeH := 18.0
	badgeArc := 4.0

	if bgColor == "" {
		bgColor = "#00AEEC"
	}
	canvas.ctx.SetColor(hexColor(bgColor))
	canvas.ctx.DrawRoundedRectangle(x, y, badgeW, badgeH, badgeArc)
	canvas.ctx.Fill()

	canvas.ctx.SetColor(color.White)
	canvas.ctx.DrawStringAnchored(text, x+badgeW/2, y+badgeH/2, 0.5, 0.35)
}

// drawDurationBadge 绘制时长标签
func drawDurationBadge(canvas *Canvas, duration string, x, y float64) {
	_ = canvas.LoadEmbeddedFontToCanvas(assets.FontNormal)
	canvas.SetFontSize(11)
	textW, _ := canvas.ctx.MeasureString(duration)

	badgeW := textW + 10
	badgeH := 18.0
	badgeArc := 4.0

	canvas.ctx.SetColor(hexColorWithAlpha("#000000", 180))
	canvas.ctx.DrawRoundedRectangle(x, y, badgeW, badgeH, badgeArc)
	canvas.ctx.Fill()

	canvas.ctx.SetColor(color.White)
	canvas.ctx.DrawStringAnchored(duration, x+badgeW/2, y+badgeH/2, 0.5, 0.35)
}

// drawCoverGradientMask 绘制封面底部渐变遮罩
func drawCoverGradientMask(canvas *Canvas, x, y, w, h float64) {
	// 简化版本：绘制半透明黑色矩形
	canvas.ctx.SetColor(hexColorWithAlpha("#000000", 100))
	canvas.ctx.DrawRectangle(x, y, w, h)
	canvas.ctx.Fill()
}

// formatCount 格式化数字 (如 12345 -> "1.2万")
func formatCount(n int64) string {
	if n >= 100000000 {
		return fmt.Sprintf("%.1f亿", float64(n)/100000000)
	}
	if n >= 10000 {
		return fmt.Sprintf("%.1f万", float64(n)/10000)
	}
	return fmt.Sprintf("%d", n)
}
