package draw

import (
	"bytes"
	"fmt"
	"image"
	"image/png"
	"io"
	"math"
	"os"

	"github.com/GEMILUXVII/BiliBeacon/assets"
	"github.com/fogleman/gg"
	"github.com/golang/freetype/truetype"
	"golang.org/x/image/draw"
	"golang.org/x/image/font"
)

type fontKey struct {
	font *truetype.Font
	size float64
}

// Canvas 画布
type Canvas struct {
	ctx       *gg.Context
	width     int
	height    int
	theme     *Theme
	font      *truetype.Font
	fontFaces map[fontKey]font.Face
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
		fontFaces: make(map[fontKey]font.Face),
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

	key := fontKey{c.font, size}
	if face, ok := c.fontFaces[key]; ok {
		c.ctx.SetFontFace(face)
		return
	}

	face := truetype.NewFace(c.font, &truetype.Options{Size: size})
	c.fontFaces[key] = face
	c.ctx.SetFontFace(face)
}

// LoadEmbeddedFontToCanvas 加载嵌入字体到画布
func (c *Canvas) LoadEmbeddedFontToCanvas(name string) error {
	f, err := assets.LoadFont(name)
	if err != nil {
		return err
	}
	c.font = f
	return nil
}

// GetFontFace 获取字体 Face
func (c *Canvas) GetFontFace(size float64) font.Face {
	if c.font == nil {
		return nil
	}
	return truetype.NewFace(c.font, &truetype.Options{Size: size})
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

// 通知和报告使用同一套版式，按推送配置等比输出，避免更改字号和换行位置。
func (c *Canvas) encodeCard() ([]byte, error) {
	w := c.theme.OutputWidth
	if w <= 0 || w == c.width {
		return c.EncodePNG()
	}
	h := math.Round(float64(c.height) * float64(w) / float64(c.width))
	// 防止配置笔误让一次缩放分配数百 MB 内存。
	if h*float64(w) > 64<<20 {
		return nil, fmt.Errorf("图片输出尺寸过大: %d × %.0f", w, h)
	}
	dst := image.NewRGBA(image.Rect(0, 0, w, max(1, int(h))))
	draw.CatmullRom.Scale(dst, dst.Bounds(), c.Image(), c.Image().Bounds(), draw.Src, nil)
	return encodePNG(dst)
}
