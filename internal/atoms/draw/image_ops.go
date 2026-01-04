package draw

import (
	"image"
	"image/color"
	"math"

	"github.com/GEMILUXVII/BiliBeacon/assets"
	"github.com/fogleman/gg"
	"golang.org/x/image/draw"
)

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
	mask := gg.NewContext(int(size), int(size))
	mask.DrawCircle(size/2, size/2, size/2)
	mask.Clip()

	bounds := img.Bounds()
	scale := size / math.Max(float64(bounds.Dx()), float64(bounds.Dy()))

	mask.Scale(scale, scale)
	mask.DrawImageAnchored(img, int(size/2/scale), int(size/2/scale), 0.5, 0.5)

	c.ctx.DrawImage(mask.Image(), int(x), int(y))

	c.ctx.SetColor(c.theme.BorderColor)
	c.ctx.SetLineWidth(2)
	c.ctx.DrawCircle(x+size/2, y+size/2, size/2)
	c.ctx.Stroke()
}

// DrawCircleImageSimple 绘制圆形图片 (无边框无阴影)
func (c *Canvas) DrawCircleImageSimple(img image.Image, x, y, size float64) {
	mask := gg.NewContext(int(size), int(size))
	mask.DrawCircle(size/2, size/2, size/2)
	mask.Clip()

	bounds := img.Bounds()
	scale := size / math.Max(float64(bounds.Dx()), float64(bounds.Dy()))

	mask.Scale(scale, scale)
	mask.DrawImageAnchored(img, int(size/2/scale), int(size/2/scale), 0.5, 0.5)

	c.ctx.DrawImage(mask.Image(), int(x), int(y))
}

// DrawImageFit 绘制图片并适应指定区域 (保持比例)
func (c *Canvas) DrawImageFit(img image.Image, x, y, w, h float64) {
	bounds := img.Bounds()
	imgW := float64(bounds.Dx())
	imgH := float64(bounds.Dy())

	scale := math.Min(w/imgW, h/imgH)

	newW := imgW * scale
	newH := imgH * scale

	offsetX := x + (w-newW)/2
	offsetY := y + (h-newH)/2

	tmp := gg.NewContext(int(newW), int(newH))
	tmp.Scale(scale, scale)
	tmp.DrawImage(img, 0, 0)

	c.ctx.DrawImage(tmp.Image(), int(offsetX), int(offsetY))
}

// DrawImageWithShadow 绘制带阴影的图片
func (c *Canvas) DrawImageWithShadow(img image.Image, x, y, w, h, radius, shadowBlur, shadowOffsetY float64) {
	c.ctx.SetColor(color.RGBA{0, 0, 0, 100})
	c.ctx.DrawRoundedRectangle(x+shadowOffsetY/2, y+shadowOffsetY, w, h, radius)
	c.ctx.Fill()

	c.ctx.Push()
	c.ctx.DrawRoundedRectangle(x, y, w, h, radius)
	c.ctx.Clip()

	c.DrawImageCover(img, x, y, w, h)

	c.ctx.Pop()
}

// DrawImageCover 在指定区域内绘制图片 (Cover模式)
func (c *Canvas) DrawImageCover(img image.Image, x, y, w, h float64) {
	bounds := img.Bounds()
	cw, ch := float64(bounds.Dx()), float64(bounds.Dy())

	scale := math.Max(w/cw, h/ch)

	c.ctx.Push()
	c.ctx.Translate(x+w/2, y+h/2)
	c.ctx.Scale(scale, scale)
	c.ctx.DrawImageAnchored(img, 0, 0, 0.5, 0.5)
	c.ctx.Pop()
}

// BlurImage 生成模糊背景
func (c *Canvas) BlurImage(img image.Image, blurFactor float64) image.Image {
	if img == nil {
		return nil
	}
	bounds := img.Bounds()
	w, h := bounds.Dx(), bounds.Dy()

	smallW := int(float64(w) / blurFactor)
	smallH := int(float64(h) / blurFactor)
	if smallW < 1 {
		smallW = 1
	}
	if smallH < 1 {
		smallH = 1
	}

	smallDst := image.NewRGBA(image.Rect(0, 0, smallW, smallH))
	draw.BiLinear.Scale(smallDst, smallDst.Bounds(), img, bounds, draw.Over, nil)

	dst := image.NewRGBA(bounds)
	draw.BiLinear.Scale(dst, dst.Bounds(), smallDst, smallDst.Bounds(), draw.Over, nil)

	return dst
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
