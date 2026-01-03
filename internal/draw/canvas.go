package draw

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"io"
	"math"
	"os"
	"strings"

	"github.com/GEMILUXVII/BiliBeacon/assets"
	"github.com/fogleman/gg"
	"github.com/golang/freetype/truetype"
	"golang.org/x/image/draw"
	"golang.org/x/image/font"
)

// Theme 主题配置
type Theme struct {
	// 主题色 (支持渐变)
	PrimaryColors []color.Color
	// 背景色
	BackgroundColor color.Color
	// 卡片背景色
	CardColor color.Color
	// 文本颜色
	TextColor color.Color
	// 次要文本颜色
	SecondaryTextColor color.Color
	// 边框颜色
	BorderColor color.Color
	// 圆角半径
	BorderRadius float64
	// 卡片内边距
	CardPadding float64
	// 卡片外边距
	CardMargin float64
}

// DefaultTheme 默认主题
var DefaultTheme = &Theme{
	PrimaryColors:      []color.Color{hexColor("#d3edfa"), hexColor("#fde8ed")},
	BackgroundColor:    hexColor("#f5f5f5"),
	CardColor:          color.White,
	TextColor:          hexColor("#333333"),
	SecondaryTextColor: hexColor("#666666"),
	BorderColor:        hexColor("#e0e0e0"),
	BorderRadius:       15,
	CardPadding:        30,
	CardMargin:         30,
}

// Canvas 画布
type Canvas struct {
	ctx       *gg.Context
	width     int
	height    int
	theme     *Theme
	font      *truetype.Font
	fontFaces map[float64]font.Face // 缓存字体 Face
}

// NewCanvas 创建画布
func NewCanvas(width, height int, theme *Theme) *Canvas {
	if theme == nil {
		theme = DefaultTheme
	}

	ctx := gg.NewContext(width, height)

	return &Canvas{
		ctx:       ctx,
		width:     width,
		height:    height,
		theme:     theme,
		fontFaces: make(map[float64]font.Face),
	}
}

// LoadFont 加载字体
func (c *Canvas) LoadFont(path string) error {
	fontBytes, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	f, err := truetype.Parse(fontBytes)
	if err != nil {
		return err
	}
	c.font = f
	return nil
}

// LoadFontFromReader 从 Reader 加载字体
func (c *Canvas) LoadFontFromReader(r io.Reader) error {
	fontBytes, err := io.ReadAll(r)
	if err != nil {
		return err
	}
	f, err := truetype.Parse(fontBytes)
	if err != nil {
		return err
	}
	c.font = f
	return nil
}

// SetFontSize 设置字体大小 (使用缓存)
func (c *Canvas) SetFontSize(size float64) {
	if c.font == nil {
		return
	}

	// 检查缓存
	if face, ok := c.fontFaces[size]; ok {
		c.ctx.SetFontFace(face)
		return
	}

	// 创建新的字体 Face 并缓存
	face := truetype.NewFace(c.font, &truetype.Options{Size: size})
	c.fontFaces[size] = face
	c.ctx.SetFontFace(face)
}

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

	// 创建线性渐变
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
	// 阴影效果 (简化版)
	c.ctx.SetColor(color.RGBA{0, 0, 0, 20})
	c.DrawRoundedRect(x+2, y+2, w, h, c.theme.BorderRadius, true)

	// 卡片背景
	c.ctx.SetColor(c.theme.CardColor)
	c.DrawRoundedRect(x, y, w, h, c.theme.BorderRadius, true)

	// 边框
	c.ctx.SetColor(c.theme.BorderColor)
	c.ctx.SetLineWidth(1)
	c.DrawRoundedRect(x, y, w, h, c.theme.BorderRadius, false)
}

// DrawSoftShadow 绘制柔和阴影 (多层模拟 CSS box-shadow blur)
func (c *Canvas) DrawSoftShadow(x, y, w, h, radius, shadowSize float64) {
	layers := 5
	for i := layers; i >= 1; i-- {
		offset := float64(i) * shadowSize / float64(layers)
		alpha := uint8(10 + (layers-i)*8) // 渐变透明度
		c.ctx.SetColor(color.RGBA{0, 0, 0, alpha})
		c.ctx.DrawRoundedRectangle(x+offset/2, y+offset, w+offset, h+offset, radius+offset/2)
		c.ctx.Fill()
	}
}

// DrawGradientBadge 绘制渐变标签
func (c *Canvas) DrawGradientBadge(text string, x, y float64, colors []color.Color) {
	c.SetFontSize(13)
	tw, _ := c.ctx.MeasureString(text)
	paddingX := 14.0
	h := 28.0
	w := tw + paddingX*2
	radius := h / 2

	// 渐变背景
	grad := gg.NewLinearGradient(x, y, x+w, y)
	for i, col := range colors {
		stop := float64(i) / float64(len(colors)-1)
		grad.AddColorStop(stop, col)
	}
	c.ctx.SetFillStyle(grad)
	c.ctx.DrawRoundedRectangle(x, y, w, h, radius)
	c.ctx.Fill()

	// 阴影效果
	c.ctx.SetColor(color.RGBA{0, 0, 0, 40})
	c.ctx.DrawRoundedRectangle(x+1, y+2, w, h, radius)
	// Don't fill, just for layered effect below

	// 重新绘制渐变
	c.ctx.SetFillStyle(grad)
	c.ctx.DrawRoundedRectangle(x, y, w, h, radius)
	c.ctx.Fill()

	// 文本 (白色加粗)
	c.ctx.SetColor(color.White)
	c.ctx.DrawStringAnchored(text, x+w/2, y+h/2, 0.5, 0.35)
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

// DrawCardPremium 绘制高级卡片 (带柔和阴影和渐变背景)
func (c *Canvas) DrawCardPremium(x, y, w, h float64, showTopBar bool) {
	// 柔和阴影
	c.DrawSoftShadow(x, y, w, h, c.theme.BorderRadius, 14)

	// 卡片背景 (微渐变)
	grad := gg.NewLinearGradient(x, y, x, y+h)
	grad.AddColorStop(0, color.White)
	grad.AddColorStop(1, hexColor("#f8fafc"))
	c.ctx.SetFillStyle(grad)
	c.ctx.DrawRoundedRectangle(x, y, w, h, c.theme.BorderRadius)
	c.ctx.Fill()

	// 顶部装饰条
	if showTopBar {
		c.ctx.Push()
		c.ctx.DrawRoundedRectangle(x, y, w, h, c.theme.BorderRadius)
		c.ctx.Clip()
		c.DrawTopGradientBar(x, y, w, 6, []color.Color{
			hexColor("#fb7299"), // 粉色
			hexColor("#1fa2ff"), // 蓝色
		})
		c.ctx.Pop()
	}

	// 边框
	c.ctx.SetColor(hexColor("#e8edf3"))
	c.ctx.SetLineWidth(1)
	c.DrawRoundedRect(x, y, w, h, c.theme.BorderRadius, false)
}

// DrawCircleImagePremium 绘制高级圆形头像 (带白色边框环和阴影)
func (c *Canvas) DrawCircleImagePremium(img image.Image, x, y, size float64) {
	// 外圈阴影
	c.ctx.SetColor(color.RGBA{0, 0, 0, 30})
	c.ctx.DrawCircle(x+size/2+2, y+size/2+3, size/2+4)
	c.ctx.Fill()

	// 白色边框环
	c.ctx.SetColor(color.White)
	c.ctx.DrawCircle(x+size/2, y+size/2, size/2+3)
	c.ctx.Fill()

	// 创建圆形遮罩
	mask := gg.NewContext(int(size), int(size))
	mask.DrawCircle(size/2, size/2, size/2)
	mask.Clip()

	// 缩放图片
	bounds := img.Bounds()
	scale := size / math.Max(float64(bounds.Dx()), float64(bounds.Dy()))

	mask.Scale(scale, scale)
	mask.DrawImageAnchored(img, int(size/2/scale), int(size/2/scale), 0.5, 0.5)

	// 绘制到主画布
	c.ctx.DrawImage(mask.Image(), int(x), int(y))
}

// DrawSecondaryTextCentered 绘制居中的次要文本
func (c *Canvas) DrawSecondaryTextCentered(text string, x, y float64) {
	c.ctx.SetColor(c.theme.SecondaryTextColor)
	c.ctx.DrawStringAnchored(text, x, y, 0.5, 0.5)
}

// DrawText 绘制文本
func (c *Canvas) DrawText(text string, x, y float64) {
	c.ctx.SetColor(c.theme.TextColor)
	c.ctx.DrawString(text, x, y)
}

// DrawTextCentered 绘制居中文本
func (c *Canvas) DrawTextCentered(text string, x, y float64) {
	c.ctx.SetColor(c.theme.TextColor)
	c.ctx.DrawStringAnchored(text, x, y, 0.5, 0.5)
}

// DrawSecondaryText 绘制次要文本
func (c *Canvas) DrawSecondaryText(text string, x, y float64) {
	c.ctx.SetColor(c.theme.SecondaryTextColor)
	c.ctx.DrawString(text, x, y)
}

// DrawImage 绘制图片
func (c *Canvas) DrawImage(img image.Image, x, y float64) {
	c.ctx.DrawImage(img, int(x), int(y))
}

// DrawImageScaled 绘制缩放图片
func (c *Canvas) DrawImageScaled(img image.Image, x, y, w, h float64) {
	c.ctx.DrawImageAnchored(img, int(x+w/2), int(y+h/2), 0.5, 0.5)
}

// DrawCircleImage 绘制圆形图片 (头像)
func (c *Canvas) DrawCircleImage(img image.Image, x, y, size float64) {
	// 创建圆形遮罩
	mask := gg.NewContext(int(size), int(size))
	mask.DrawCircle(size/2, size/2, size/2)
	mask.Clip()

	// 缩放图片
	bounds := img.Bounds()
	scale := size / math.Max(float64(bounds.Dx()), float64(bounds.Dy()))

	mask.Scale(scale, scale)
	mask.DrawImageAnchored(img, int(size/2/scale), int(size/2/scale), 0.5, 0.5)

	// 绘制到主画布
	c.ctx.DrawImage(mask.Image(), int(x), int(y))

	// 绘制边框
	c.ctx.SetColor(c.theme.BorderColor)
	c.ctx.SetLineWidth(2)
	c.ctx.DrawCircle(x+size/2, y+size/2, size/2)
	c.ctx.Stroke()
}

// DrawCircleImageSimple 绘制圆形图片 (无边框无阴影)
func (c *Canvas) DrawCircleImageSimple(img image.Image, x, y, size float64) {
	// 创建圆形遮罩
	mask := gg.NewContext(int(size), int(size))
	mask.DrawCircle(size/2, size/2, size/2)
	mask.Clip()

	// 缩放图片
	bounds := img.Bounds()
	scale := size / math.Max(float64(bounds.Dx()), float64(bounds.Dy()))

	mask.Scale(scale, scale)
	mask.DrawImageAnchored(img, int(size/2/scale), int(size/2/scale), 0.5, 0.5)

	// 绘制到主画布
	c.ctx.DrawImage(mask.Image(), int(x), int(y))
}

// DrawBadge 绘制标签
func (c *Canvas) DrawBadge(text string, x, y float64, bgColor color.Color) {
	c.SetFontSize(20)
	tw, th := c.ctx.MeasureString(text)
	padding := 8.0

	// 背景
	c.ctx.SetColor(bgColor)
	c.DrawRoundedRect(x, y, tw+padding*2, th+padding*2, 5, true)

	// 文本
	c.ctx.SetColor(color.White)
	c.ctx.DrawString(text, x+padding, y+th+padding-2)
}

// DrawIcon 绘制内置图标 (原始大小)
func (c *Canvas) DrawIcon(name string, x, y float64) error {
	img, err := assets.LoadIcon(name)
	if err != nil {
		return err
	}
	c.ctx.DrawImage(img, int(x), int(y))
	return nil
}

// DrawIconScaled 绘制缩放图标
func (c *Canvas) DrawIconScaled(name string, x, y, size float64) error {
	img, err := assets.LoadIcon(name)
	if err != nil {
		return err
	}
	c.DrawImageFit(img, x, y, size, size)
	return nil
}

// DrawLiveIcon 绘制直播图标 (三条竖线，模仿 bilibili-dynamic-mirai-plugin-tc 的 LIVE.svg)
func (c *Canvas) DrawLiveIcon(x, y, size float64, col color.Color) {
	// 原始 SVG viewBox: 0 0 18 20
	// 三条圆角竖线，从左到右高度分别为: 12, 20, 15
	scale := size / 20.0 // 以最大高度 20 为基准
	barWidth := 4.0 * scale
	gap := 3.0 * scale
	radius := 2.0 * scale

	c.ctx.SetColor(col)

	// 第一条 (高度 12，从 y+8 开始)
	bar1H := 12.0 * scale
	bar1Y := y + (20.0-12.0)*scale // 底部对齐到 y+20
	c.ctx.DrawRoundedRectangle(x, bar1Y, barWidth, bar1H, radius)
	c.ctx.Fill()

	// 第二条 (高度 20，从 y+0 开始)
	bar2X := x + barWidth + gap
	bar2H := 20.0 * scale
	c.ctx.DrawRoundedRectangle(bar2X, y, barWidth, bar2H, radius)
	c.ctx.Fill()

	// 第三条 (高度 15，从 y+5 开始)
	bar3X := bar2X + barWidth + gap
	bar3H := 15.0 * scale
	bar3Y := y + (20.0-15.0)*scale
	c.ctx.DrawRoundedRectangle(bar3X, bar3Y, barWidth, bar3H, radius)
	c.ctx.Fill()
}

// DrawImageFit 绘制图片并适应指定区域 (保持比例)
func (c *Canvas) DrawImageFit(img image.Image, x, y, w, h float64) {
	bounds := img.Bounds()
	imgW := float64(bounds.Dx())
	imgH := float64(bounds.Dy())

	// 计算缩放比例
	scale := math.Min(w/imgW, h/imgH)

	// 创建缩放后的上下文
	newW := imgW * scale
	newH := imgH * scale

	// 居中绘制
	offsetX := x + (w-newW)/2
	offsetY := y + (h-newH)/2

	// 使用临时 context 进行缩放
	tmp := gg.NewContext(int(newW), int(newH))
	tmp.Scale(scale, scale)
	tmp.DrawImage(img, 0, 0)

	c.ctx.DrawImage(tmp.Image(), int(offsetX), int(offsetY))
}

// LoadEmbeddedFontToCanvas 加载嵌入字体到画布
func (c *Canvas) LoadEmbeddedFontToCanvas(name string) error {
	f, err := assets.LoadFont(name)
	if err != nil {
		return err
	}
	c.font = f
	c.fontFaces = make(map[float64]font.Face) // 清空缓存
	return nil
}

// MeasureString 测量文本宽度
func (c *Canvas) MeasureString(text string) (float64, float64) {
	return c.ctx.MeasureString(text)
}

// SavePNG 保存为 PNG
func (c *Canvas) SavePNG(path string) error {
	return c.ctx.SavePNG(path)
}

// Image 获取图片
func (c *Canvas) Image() image.Image {
	return c.ctx.Image()
}

// EncodePNG 编码为 PNG 字节
func (c *Canvas) EncodePNG() ([]byte, error) {
	buf := new(bytes.Buffer)
	if err := png.Encode(buf, c.ctx.Image()); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// hexColor 解析 HEX 颜色
func hexColor(hex string) color.Color {
	hex = strings.TrimPrefix(hex, "#")
	if len(hex) == 3 {
		hex = string([]byte{hex[0], hex[0], hex[1], hex[1], hex[2], hex[2]})
	}
	if len(hex) != 6 {
		return color.Black
	}

	var r, g, b uint8
	for i, c := range []byte{hex[0], hex[1], hex[2], hex[3], hex[4], hex[5]} {
		var v uint8
		if c >= '0' && c <= '9' {
			v = c - '0'
		} else if c >= 'a' && c <= 'f' {
			v = c - 'a' + 10
		} else if c >= 'A' && c <= 'F' {
			v = c - 'A' + 10
		}
		switch i {
		case 0:
			r = v << 4
		case 1:
			r |= v
		case 2:
			g = v << 4
		case 3:
			g |= v
		case 4:
			b = v << 4
		case 5:
			b |= v
		}
	}

	return color.RGBA{r, g, b, 255}
}

// GetFontFace 获取字体 Face
func (c *Canvas) GetFontFace(size float64) font.Face {
	if c.font == nil {
		return nil
	}
	return truetype.NewFace(c.font, &truetype.Options{Size: size})
}

// BlurImage 生成模糊背景 (通过缩小再放大)
func (c *Canvas) BlurImage(img image.Image, blurFactor float64) image.Image {
	if img == nil {
		return nil
	}
	bounds := img.Bounds()
	w, h := bounds.Dx(), bounds.Dy()

	// 缩小尺寸 (例如缩小到 1/50)
	smallW := int(float64(w) / blurFactor)
	smallH := int(float64(h) / blurFactor)
	if smallW < 1 {
		smallW = 1
	}
	if smallH < 1 {
		smallH = 1
	}

	// 缩小
	smallDst := image.NewRGBA(image.Rect(0, 0, smallW, smallH))
	draw.BiLinear.Scale(smallDst, smallDst.Bounds(), img, bounds, draw.Over, nil)

	// 放大回原尺寸 (使用 BiLinear 插值产生模糊效果)
	dst := image.NewRGBA(bounds)
	draw.BiLinear.Scale(dst, dst.Bounds(), smallDst, smallDst.Bounds(), draw.Over, nil)

	return dst
}

// DrawDimOverlay 绘制暗色遮罩
func (c *Canvas) DrawDimOverlay(opacity float64) {
	c.ctx.SetRGBA(0, 0, 0, opacity)
	c.ctx.DrawRectangle(0, 0, float64(c.width), float64(c.height))
	c.ctx.Fill()
}

// DrawImageWithShadow 绘制带阴影的图片
func (c *Canvas) DrawImageWithShadow(img image.Image, x, y, w, h, radius, shadowBlur, shadowOffsetY float64) {
	// 绘制阴影
	c.ctx.SetColor(color.RGBA{0, 0, 0, 100})
	c.ctx.DrawRoundedRectangle(x+shadowOffsetY/2, y+shadowOffsetY, w, h, radius)
	c.ctx.Fill()

	// 绘制圆角图片
	c.ctx.Push()
	c.ctx.DrawRoundedRectangle(x, y, w, h, radius)
	c.ctx.Clip()

	// 使用 Cover 模式绘制图片到指定区域
	c.DrawImageCover(img, x, y, w, h)

	c.ctx.Pop()
}

// DrawImageCover 在指定区域内绘制图片 (Cover模式)
func (c *Canvas) DrawImageCover(img image.Image, x, y, w, h float64) {
	bounds := img.Bounds()
	cw, ch := float64(bounds.Dx()), float64(bounds.Dy())

	scale := math.Max(w/cw, h/ch)

	// Center
	// Translate System:
	// 1. Move origin to center of target area (x+w/2, y+h/2)
	// 2. Scale
	// 3. Move origin back by half of source image size (-cw/2, -ch/2)

	c.ctx.Push()
	c.ctx.Translate(x+w/2, y+h/2)
	c.ctx.Scale(scale, scale)
	c.ctx.Translate(-cw/2, -ch/2) // Translate relative to scaled system?
	// Wait, gg transformation order:
	// Matrix multiplication.
	// To draw img centered at (0,0) scaled:
	// Translate(targetCenter) -> Scale -> Translate(-sourceCenter)

	// gg Scale applies to current matrix.
	// Let's use simpler logic: calculate draw position.

	// We need to scale the image itself or use the context scale.
	// Using context scale is tricky if we want to clip just this region.
	// We are already clipped.

	// Correct approach with gg:
	c.ctx.DrawImageAnchored(img, int(x+w/2), int(y+h/2), 0.5, 0.5)
	// BUT gg's DrawImageAnchored does NOT scale the image. It draws pixel-for-pixel.
	// So we HAVE TO scale the context.

	// Reset transform first? Push/Pop handles that.
	c.ctx.Identity() // No, Push handles it.

	// Let's retry transform logic:
	// We want the image to appear at (drawX, drawY) with size (finalW, finalH).
	// Image native size is (cw, ch).

	c.ctx.Translate(x+w/2, y+h/2)
	c.ctx.Scale(scale, scale)
	c.ctx.DrawImageAnchored(img, 0, 0, 0.5, 0.5)

	c.ctx.Pop()
}
