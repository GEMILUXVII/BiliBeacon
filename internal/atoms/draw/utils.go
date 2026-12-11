package draw

import (
	"image/color"
	"strings"
)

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

// hexColorWithAlpha 解析 HEX 颜色并设置透明度
func hexColorWithAlpha(hex string, alpha uint8) color.Color {
	c := hexColor(hex)
	if rgba, ok := c.(color.RGBA); ok {
		return color.NRGBA{R: rgba.R, G: rgba.G, B: rgba.B, A: alpha}
	}
	return c
}
