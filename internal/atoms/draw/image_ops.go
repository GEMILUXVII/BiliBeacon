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

	c.DrawImageWithRoundedCorners(img, x, y, w, h, radius, true, true, true, true)
}

// DrawImageCover 在指定区域内绘制图片 (Cover模式)
func (c *Canvas) DrawImageCover(img image.Image, x, y, w, h float64) {
	c.DrawImageWithRoundedCorners(img, x, y, w, h, 0, false, false, false, false)
}

func (c *Canvas) drawImageCover(img image.Image, x, y, w, h float64) {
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

// DrawImageWithRoundedCorners 绘制带圆角的图片
// tl, tr, bl, br 分别控制 左上、右上、左下、右下 角是否圆角
func (c *Canvas) DrawImageWithRoundedCorners(img image.Image, x, y, w, h, radius float64, tl, tr, bl, br bool) {
	c.ctx.Push()

	// 创建带圆角的剪裁区域
	c.drawSelectiveRoundedRect(x, y, w, h, radius, tl, tr, bl, br)
	c.ctx.Clip()

	// 绘制图片 (Cover模式)
	c.drawImageCover(img, x, y, w, h)

	// gg.Push/Pop 不保存剪裁区域。
	c.ctx.ResetClip()
	c.ctx.Pop()
}

// drawSelectiveRoundedRect 绘制选择性圆角矩形路径
func (c *Canvas) drawSelectiveRoundedRect(x, y, w, h, r float64, tl, tr, bl, br bool) {
	c.ctx.NewSubPath()

	// 左上角
	if tl {
		c.ctx.MoveTo(x+r, y)
	} else {
		c.ctx.MoveTo(x, y)
	}

	// 上边 + 右上角
	if tr {
		c.ctx.LineTo(x+w-r, y)
		c.ctx.DrawArc(x+w-r, y+r, r, -math.Pi/2, 0)
	} else {
		c.ctx.LineTo(x+w, y)
	}

	// 右边 + 右下角
	if br {
		c.ctx.LineTo(x+w, y+h-r)
		c.ctx.DrawArc(x+w-r, y+h-r, r, 0, math.Pi/2)
	} else {
		c.ctx.LineTo(x+w, y+h)
	}

	// 下边 + 左下角
	if bl {
		c.ctx.LineTo(x+r, y+h)
		c.ctx.DrawArc(x+r, y+h-r, r, math.Pi/2, math.Pi)
	} else {
		c.ctx.LineTo(x, y+h)
	}

	// 左边 + 左上角
	if tl {
		c.ctx.LineTo(x, y+r)
		c.ctx.DrawArc(x+r, y+r, r, math.Pi, 3*math.Pi/2)
	} else {
		c.ctx.LineTo(x, y)
	}

	c.ctx.ClosePath()
}
