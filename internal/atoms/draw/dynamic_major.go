package draw

import (
	"fmt"
	"image"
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
			return drawMajorArchive(canvas, major.Archive, x, y, maxWidth, isNested)
		}
	case MajorTypeDraw:
		if len(major.Draw) > 0 {
			return drawMajorDraw(canvas, major.Draw, x, y, maxWidth, isNested)
		}
	case MajorTypeArticle:
		if major.Article != nil {
			return drawMajorArticle(canvas, major.Article, x, y, maxWidth, isNested)
		}
	case MajorTypeMusic:
		if major.Music != nil {
			return drawMajorMusic(canvas, major.Music, x, y, maxWidth)
		}
	case MajorTypeLive, MajorTypeLiveRcmd:
		if major.Live != nil {
			return drawMajorLive(canvas, major.Live, x, y, maxWidth)
		}
	case MajorTypePgc:
		if major.Pgc != nil {
			return drawMajorPgc(canvas, major.Pgc, x, y, maxWidth)
		}
	case MajorTypeCommon:
		if major.Common != nil {
			return drawMajorCommon(canvas, major.Common, x, y, maxWidth)
		}
	case MajorTypeBlocked:
		return drawMajorBlocked(canvas, x, y, maxWidth)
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
			return archiveLayout(major.Archive, maxWidth, isNested).height
		}
	case MajorTypeDraw:
		if len(major.Draw) > 0 {
			return calcDrawHeight(major.Draw, maxWidth, isNested)
		}
	case MajorTypeArticle:
		if major.Article != nil {
			return articleLayout(major.Article, maxWidth, isNested).height
		}
	case MajorTypeMusic:
		if major.Music != nil {
			return smallCardHeight
		}
	case MajorTypeLive, MajorTypeLiveRcmd:
		if major.Live != nil {
			return smallCardHeight
		}
	case MajorTypePgc:
		if major.Pgc != nil {
			return smallCardHeight
		}
	case MajorTypeCommon:
		if major.Common != nil {
			return smallCardHeight
		}
	case MajorTypeBlocked:
		return blockedHeight
	}

	return 0
}

// 标题测量与实际绘制使用相同的字重、行数和宽度。
type mediaLayout struct {
	height, coverH float64
	lines          []string
	stats          string
}

func mediaTitle(title string, width float64) []string {
	measure := NewCanvas(1, 1, nil)
	measure.useFont(assets.FontBold, 28)
	return measure.wrapLines(title, width, 2)
}

func archiveLayout(info *ArchiveInfo, width float64, nested bool) mediaLayout {
	if nested {
		return mediaLayout{height: 150, coverH: 150}
	}
	var layout mediaLayout
	if info.Cover != "" {
		layout.coverH = math.Round(width * 9 / 16)
	}
	layout.height = layout.coverH
	layout.lines = mediaTitle(info.Title, width)
	if len(layout.lines) > 0 {
		layout.height += 14 + float64(len(layout.lines))*40
	}
	if info.PlayCount > 0 || info.DanmakuCount > 0 {
		layout.stats = fmt.Sprintf("%s 播放    ·    %s 弹幕", formatCount(info.PlayCount), formatCount(info.DanmakuCount))
		layout.height += 36
	}
	return layout
}

func drawMajorArchive(c *Canvas, info *ArchiveInfo, x, y, width float64, nested bool) (float64, error) {
	layout := archiveLayout(info, width, nested)
	coverW := width
	if nested {
		coverW = math.Min(width*0.4, layout.coverH*16/9)
	}
	duration := info.DurationText
	if duration == "" && info.Duration > 0 {
		duration = fmt.Sprintf("%d:%02d", info.Duration/60, info.Duration%60)
	}
	if layout.coverH > 0 && info.Cover != "" {
		img, _ := loadImageFromURL(info.Cover)
		drawPhoto(c, img, x, y, coverW, layout.coverH, false)
		if duration != "" {
			drawMediaTag(c, duration, x+coverW-14, y+layout.coverH-50)
		}
		if info.Badge != "" {
			drawMediaTag(c, info.Badge, x+coverW-14, y+14)
		}
	}
	if nested {
		textX := x
		if info.Cover != "" {
			textX += coverW + 24
		}
		space := x + width - textX
		c.useFont(assets.FontBold, 24)
		lines := c.wrapLines(info.Title, space, 2)
		rows := len(lines)
		if info.Desc != "" {
			rows++
		}
		baseline := y + (layout.height-float64(rows)*36)/2 + 26
		for _, line := range lines {
			c.DrawText(line, textX, baseline)
			baseline += 36
		}
		if info.Desc != "" {
			c.useFont(assets.FontNormal, 20)
			c.DrawSecondaryText(c.fitText(info.Desc, space), textX, baseline)
		}
	} else {
		drawMediaTitle(c, layout, x, y)
		if layout.stats != "" {
			c.useFont(assets.FontNormal, 22)
			c.DrawSecondaryText(layout.stats, x, y+layout.height-5)
		}
	}
	return layout.height, nil
}

func drawMediaTitle(c *Canvas, layout mediaLayout, x, y float64) {
	c.useFont(assets.FontBold, 28)
	for i, line := range layout.lines {
		c.DrawText(line, x, y+layout.coverH+45+float64(i)*40)
	}
}

func drawMediaTag(c *Canvas, text string, right, y float64) {
	c.useFont(assets.FontBold, 19)
	text = c.fitText(text, 180)
	w := c.MeasureStringWidth(text) + 24
	c.ctx.SetColor(hexColorWithAlpha("#102526", 220))
	c.DrawRoundedRect(right-w, y, w, 36, 7, true)
	c.ctx.SetColor(color.White)
	c.ctx.DrawString(text, right-w+12, y+25)
}

// 图集的末行也铺满可用宽度，例如 7 张图排成 3、2、2。
func galleryRows(count int) []int {
	switch count {
	case 0:
		return nil
	case 1, 2, 3:
		return []int{count}
	case 4:
		return []int{2, 2}
	case 5, 6:
		return []int{3, count - 3}
	case 7:
		return []int{3, 2, 2}
	default:
		return []int{3, 3, min(count-6, 3)}
	}
}

const photoGap = 10

func singlePhotoHeight(img image.Image, width float64, nested bool) float64 {
	if img == nil {
		return 116
	}
	bounds := img.Bounds()
	return photoHeight(bounds.Dx(), bounds.Dy(), width, nested)
}

func photoHeight(w, h int, width float64, nested bool) float64 {
	if w <= 0 || h <= 0 {
		return math.Round(width * 9 / 16)
	}
	maxH := width * 1.25
	if nested {
		maxH = width * 0.8
	}
	return math.Round(min(maxH, width*float64(h)/float64(w)))
}

func calcDrawHeight(items []DrawItem, width float64, nested bool) float64 {
	if len(items) == 1 {
		return photoHeight(items[0].Width, items[0].Height, width, nested)
	}
	rows := galleryRows(len(items))
	if len(rows) == 0 {
		return 0
	}
	rowH := math.Round((width+photoGap)/float64(rows[0])) - photoGap
	return float64(len(rows))*(rowH+photoGap) - photoGap
}

func drawMajorDraw(c *Canvas, items []DrawItem, x, y, width float64, nested bool) (float64, error) {
	rows := galleryRows(len(items))
	if len(rows) == 0 {
		return 0, nil
	}
	height := calcDrawHeight(items, width, nested)
	rowH := (height+photoGap)/float64(len(rows)) - photoGap
	index := 0
	for row, cols := range rows {
		step := (width + photoGap) / float64(cols)
		for col := 0; col < cols; col++ {
			left := math.Round(float64(col) * step)
			right := math.Round(float64(col+1)*step) - photoGap
			img, _ := loadImageFromURL(items[index].Src)
			drawPhoto(c, img, x+left, y+float64(row)*(rowH+photoGap), right-left, rowH, len(items) == 1)
			index++
		}
	}
	return height, nil
}

func drawPhoto(c *Canvas, img image.Image, x, y, w, h float64, fit bool) {
	if img == nil {
		c.ctx.SetColor(c.theme.BackgroundColor)
		c.DrawRoundedRect(x, y, w, h, c.theme.BorderRadius, true)
		c.useFont(assets.FontNormal, 20)
		c.DrawSecondaryTextCentered("图片加载失败", x+w/2, y+h/2)
		return
	}
	if fit {
		b := img.Bounds()
		scale := min(w/float64(b.Dx()), h/float64(b.Dy()))
		imgW, imgH := float64(b.Dx())*scale, float64(b.Dy())*scale
		x, y = x+(w-imgW)/2, y+(h-imgH)/2
		w, h = imgW, imgH
	}
	radius := min(c.theme.BorderRadius, w/2, h/2)
	c.DrawImageWithRoundedCorners(img, x, y, w, h, radius, true, true, true, true)
}

func articleLayout(info *ArticleInfo, width float64, nested bool) mediaLayout {
	if nested {
		return mediaLayout{height: smallCardHeight}
	}
	var layout mediaLayout
	if len(info.Covers) > 0 {
		layout.coverH = math.Round(width * 0.35)
	}
	layout.lines = mediaTitle(info.Title, width)
	layout.height = layout.coverH
	if len(layout.lines) > 0 {
		layout.height += 14 + float64(len(layout.lines))*40
	}
	return layout
}

func drawMajorArticle(c *Canvas, info *ArticleInfo, x, y, width float64, nested bool) (float64, error) {
	if nested {
		cover := ""
		if len(info.Covers) > 0 {
			cover = info.Covers[0]
		}
		return drawSmallCard(c, x, y, width, "专栏", fmt.Sprintf("cv%d", info.ID), info.Title, info.Desc, cover)
	}
	layout := articleLayout(info, width, nested)
	count := min(3, len(info.Covers))
	for i, url := range info.Covers[:count] {
		step := (width + photoGap) / float64(count)
		img, _ := loadImageFromURL(url)
		drawPhoto(c, img, x+float64(i)*step, y, step-photoGap, layout.coverH, false)
	}
	drawMediaTitle(c, layout, x, y)
	return layout.height, nil
}

// ============ 音乐 (MUSIC) ============

func drawMajorMusic(canvas *Canvas, info *MusicInfo, x, y, maxWidth float64) (float64, error) {
	return drawSmallCard(canvas, x, y, maxWidth, "音乐", fmt.Sprintf("au%d", info.ID),
		info.Title, info.Label, info.Cover)
}

// ============ 直播 (LIVE) ============

func drawMajorLive(canvas *Canvas, info *LiveInfo, x, y, maxWidth float64) (float64, error) {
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
		if desc != "" {
			desc += " · "
		}
		desc += info.AreaName
	}

	return drawSmallCard(canvas, x, y, maxWidth, statusText, fmt.Sprintf("%d", info.RoomID),
		info.Title, desc, info.Cover)
}

// ============ 番剧 (PGC) ============

func drawMajorPgc(canvas *Canvas, info *PgcInfo, x, y, maxWidth float64) (float64, error) {
	badge := info.Badge
	if badge == "" {
		badge = "番剧"
	}
	desc := fmt.Sprintf("播放: %s  弹幕: %s", formatCount(info.PlayCount), formatCount(info.DanmakuCount))
	return drawSmallCard(canvas, x, y, maxWidth, badge, fmt.Sprintf("ep%d", info.EpID),
		info.Title, desc, info.Cover)
}

// ============ 通用卡片 (COMMON) ============

func drawMajorCommon(canvas *Canvas, info *CommonInfo, x, y, maxWidth float64) (float64, error) {
	badge := info.Badge
	if badge == "" {
		badge = "链接"
	}
	return drawSmallCard(canvas, x, y, maxWidth, badge, "",
		info.Title, info.Desc, info.Cover)
}

// ============ 充电专属 (BLOCKED) ============

const blockedHeight = 100

func drawMajorBlocked(canvas *Canvas, x, y, maxWidth float64) (float64, error) {
	canvas.ctx.SetColor(canvas.theme.BackgroundColor)
	canvas.DrawRoundedRect(x, y, maxWidth, blockedHeight, canvas.theme.BorderRadius, true)
	canvas.useFont(assets.FontNormal, 22)
	canvas.DrawSecondaryTextCentered("包月充电专属动态", x+maxWidth/2, y+blockedHeight/2)
	return blockedHeight, nil
}

// ============ 辅助函数 ============

const smallCardHeight = 116

func drawSmallCard(c *Canvas, x, y, width float64, label, id, title, desc, coverURL string) (float64, error) {
	textX := x
	if coverURL != "" {
		img, _ := loadImageFromURL(coverURL)
		drawPhoto(c, img, x, y, smallCardHeight, smallCardHeight, false)
		textX += smallCardHeight + 20
	}
	space := width - (textX - x)
	c.useFont(assets.FontNormal, 19)
	if id != "" {
		label += "   ·   " + id
	}
	c.DrawSecondaryText(c.fitText(label, space), textX, y+23)
	c.useFont(assets.FontBold, 25)
	c.DrawText(c.fitText(title, space), textX, y+63)
	c.useFont(assets.FontNormal, 20)
	c.DrawSecondaryText(c.fitText(desc, space), textX, y+99)
	return smallCardHeight, nil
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
