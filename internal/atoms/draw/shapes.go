package draw

import (
	"image"
	"image/color"

	"github.com/fogleman/gg"
)

// DrawGradientBackground 绘制渐变背景
func (c *Canvas) DrawGradientBackground() {
	colors := c.theme.PrimaryColors
	if len(colors) == 0 {
		c.ctx.SetColor(c.theme.BackgroundColor)
		c.ctx.Clear()
		return
	}

	if len(colors) == 1 {
		c.ctx.SetColor(colors[0])
		c.ctx.Clear()
		return
	}

	grad := gg.NewLinearGradient(0, 0, float64(c.width), float64(c.height))
	for i, col := range colors {
		stop := float64(i) / float64(len(colors)-1)
		grad.AddColorStop(stop, col)
	}

	c.ctx.SetFillStyle(grad)
	c.ctx.DrawRectangle(0, 0, float64(c.width), float64(c.height))
	c.ctx.Fill()
}

// DrawRoundedRect 绘制圆角矩形
func (c *Canvas) DrawRoundedRect(x, y, w, h, r float64, fill bool) {
	c.ctx.DrawRoundedRectangle(x, y, w, h, r)
	if fill {
		c.ctx.Fill()
	} else {
		c.ctx.Stroke()
	}
}

// DrawCard 绘制卡片
func (c *Canvas) DrawCard(x, y, w, h float64) {
	c.ctx.SetColor(color.RGBA{0, 0, 0, 20})
	c.DrawRoundedRect(x+2, y+2, w, h, c.theme.BorderRadius, true)

	c.ctx.SetColor(c.theme.CardColor)
	c.DrawRoundedRect(x, y, w, h, c.theme.BorderRadius, true)

	c.ctx.SetColor(c.theme.BorderColor)
	c.ctx.SetLineWidth(1)
	c.DrawRoundedRect(x, y, w, h, c.theme.BorderRadius, false)
}

// DrawSoftShadow 绘制柔和阴影
func (c *Canvas) DrawSoftShadow(x, y, w, h, radius, shadowSize float64) {
	layers := 5
	for i := layers; i >= 1; i-- {
		offset := float64(i) * shadowSize / float64(layers)
		alpha := uint8(10 + (layers-i)*8)
		c.ctx.SetColor(color.RGBA{0, 0, 0, alpha})
		c.ctx.DrawRoundedRectangle(x+offset/2, y+offset, w+offset, h+offset, radius+offset/2)
		c.ctx.Fill()
	}
}

// DrawCardPremium 绘制高级卡片
func (c *Canvas) DrawCardPremium(x, y, w, h float64, showTopBar bool) {
	c.DrawSoftShadow(x, y, w, h, c.theme.BorderRadius, 14)

	grad := gg.NewLinearGradient(x, y, x, y+h)
	grad.AddColorStop(0, color.White)
	grad.AddColorStop(1, hexColor("#f8fafc"))
	c.ctx.SetFillStyle(grad)
	c.ctx.DrawRoundedRectangle(x, y, w, h, c.theme.BorderRadius)
	c.ctx.Fill()

	if showTopBar {
		c.ctx.Push()
		c.ctx.DrawRoundedRectangle(x, y, w, h, c.theme.BorderRadius)
		c.ctx.Clip()
		c.DrawTopGradientBar(x, y, w, 6, []color.Color{
			hexColor("#fb7299"),
			hexColor("#1fa2ff"),
		})
		c.ctx.ResetClip()
		c.ctx.Pop()
	}

	c.ctx.SetColor(hexColor("#e8edf3"))
	c.ctx.SetLineWidth(1)
	c.DrawRoundedRect(x, y, w, h, c.theme.BorderRadius, false)
}

// DrawTopGradientBar 绘制顶部装饰渐变条
func (c *Canvas) DrawTopGradientBar(x, y, w, h float64, colors []color.Color) {
	grad := gg.NewLinearGradient(x, y, x+w, y)
	for i, col := range colors {
		stop := float64(i) / float64(len(colors)-1)
		grad.AddColorStop(stop, col)
	}
	c.ctx.SetFillStyle(grad)
	c.ctx.DrawRectangle(x, y, w, h)
	c.ctx.Fill()
}

// DrawGradientBadge 绘制渐变标签
func (c *Canvas) DrawGradientBadge(text string, x, y float64, colors []color.Color) {
	c.SetFontSize(13)
	tw, _ := c.ctx.MeasureString(text)
	paddingX := 14.0
	h := 28.0
	w := tw + paddingX*2
	radius := h / 2

	grad := gg.NewLinearGradient(x, y, x+w, y)
	for i, col := range colors {
		stop := float64(i) / float64(len(colors)-1)
		grad.AddColorStop(stop, col)
	}
	c.ctx.SetFillStyle(grad)
	c.ctx.DrawRoundedRectangle(x, y, w, h, radius)
	c.ctx.Fill()

	c.ctx.SetColor(color.RGBA{0, 0, 0, 40})
	c.ctx.DrawRoundedRectangle(x+1, y+2, w, h, radius)

	c.ctx.SetFillStyle(grad)
	c.ctx.DrawRoundedRectangle(x, y, w, h, radius)
	c.ctx.Fill()

	c.ctx.SetColor(color.White)
	c.ctx.DrawStringAnchored(text, x+w/2, y+h/2, 0.5, 0.35)
}

// DrawBadge 绘制标签
func (c *Canvas) DrawBadge(text string, x, y float64, bgColor color.Color) {
	c.SetFontSize(20)
	tw, th := c.ctx.MeasureString(text)
	padding := 8.0

	c.ctx.SetColor(bgColor)
	c.DrawRoundedRect(x, y, tw+padding*2, th+padding*2, 5, true)

	c.ctx.SetColor(color.White)
	c.ctx.DrawString(text, x+padding, y+th+padding-2)
}

// DrawLiveIcon 绘制直播图标
func (c *Canvas) DrawLiveIcon(x, y, size float64, col color.Color) {
	scale := size / 20.0
	barWidth := 4.0 * scale
	gap := 3.0 * scale
	radius := 2.0 * scale

	c.ctx.SetColor(col)

	bar1H := 12.0 * scale
	bar1Y := y + (20.0-12.0)*scale
	c.ctx.DrawRoundedRectangle(x, bar1Y, barWidth, bar1H, radius)
	c.ctx.Fill()

	bar2X := x + barWidth + gap
	bar2H := 20.0 * scale
	c.ctx.DrawRoundedRectangle(bar2X, y, barWidth, bar2H, radius)
	c.ctx.Fill()

	bar3X := bar2X + barWidth + gap
	bar3H := 15.0 * scale
	bar3Y := y + (20.0-15.0)*scale
	c.ctx.DrawRoundedRectangle(bar3X, bar3Y, barWidth, bar3H, radius)
	c.ctx.Fill()
}

// DrawDimOverlay 绘制暗色遮罩
func (c *Canvas) DrawDimOverlay(opacity float64) {
	c.ctx.SetRGBA(0, 0, 0, opacity)
	c.ctx.DrawRectangle(0, 0, float64(c.width), float64(c.height))
	c.ctx.Fill()
}

// DrawCircleImagePremium 绘制高级圆形头像
func (c *Canvas) DrawCircleImagePremium(img image.Image, x, y, size float64) {
	c.ctx.SetColor(color.RGBA{0, 0, 0, 30})
	c.ctx.DrawCircle(x+size/2+2, y+size/2+3, size/2+4)
	c.ctx.Fill()

	c.ctx.SetColor(color.White)
	c.ctx.DrawCircle(x+size/2, y+size/2, size/2+3)
	c.ctx.Fill()

	c.DrawCircleImageSimple(img, x, y, size)
}

func (c *Canvas) drawRule(x1, y1, x2, y2 float64) {
	c.ctx.SetColor(c.theme.BorderColor)
	c.ctx.SetLineWidth(1.5)
	c.ctx.DrawLine(x1, y1, x2, y2)
	c.ctx.Stroke()
}

func (c *Canvas) drawSignal(x, mid float64, ink color.Color) {
	c.ctx.SetColor(ink)
	for i, h := range []float64{11, 23, 16, 8} {
		c.DrawRoundedRect(x+float64(i)*6, mid-h/2, 3.5, h, 1.75, true)
	}
}

func (c *Canvas) headerColor() color.RGBA {
	if len(c.theme.PrimaryColors) == 0 {
		return headerInk(hexColor("#183D40"))
	}
	return headerInk(c.theme.PrimaryColors[0])
}

// 细线波形仅出现在报告页眉和缺少封面的通知中。
func (c *Canvas) drawBroadcastHeader(height float64) {
	w := float64(c.width)
	colors := c.theme.PrimaryColors
	if len(colors) > 1 {
		c.DrawTopGradientBar(0, 0, w, height, colors)
	} else {
		c.ctx.SetColor(c.headerColor())
		c.ctx.DrawRectangle(0, 0, w, height)
		c.ctx.Fill()
	}
	c.ctx.DrawRectangle(0, 0, w, height)
	c.ctx.Clip()
	defer c.ctx.ResetClip()
	c.ctx.SetColor(hexColorWithAlpha("#94D3C3", 52))
	c.ctx.SetLineWidth(1.35)
	for i := range 16 {
		t := float64(i) / 15
		c.ctx.MoveTo(w*0.38, height+2)
		c.ctx.CubicTo(w*0.57, height*(1.12-t*0.56), w*0.6, height*(0.36+t*0.53), w*0.78, height*(0.68+t*0.2))
		c.ctx.CubicTo(w*0.9, height*(0.91+t*0.06), w*0.94, height*(0.39+t*0.34), w+2, height*(0.36+t*0.38))
		c.ctx.Stroke()
	}
}
