package draw

import (
	"encoding/hex"
	"image/color"
	"strings"
)

func parseHexColor(value string) (color.RGBA, bool) {
	value = strings.TrimPrefix(strings.TrimSpace(value), "#")
	if len(value) == 3 {
		value = string([]byte{value[0], value[0], value[1], value[1], value[2], value[2]})
	}
	if len(value) != 6 {
		return color.RGBA{}, false
	}
	rgb, err := hex.DecodeString(value)
	if err != nil {
		return color.RGBA{}, false
	}
	return color.RGBA{R: rgb[0], G: rgb[1], B: rgb[2], A: 255}, true
}

func hexColor(value string) color.Color {
	if col, ok := parseHexColor(value); ok {
		return col
	}
	return color.Black
}

// hexColorWithAlpha 解析 HEX 颜色并设置透明度
func hexColorWithAlpha(hex string, alpha uint8) color.Color {
	c := hexColor(hex)
	if rgba, ok := c.(color.RGBA); ok {
		return color.NRGBA{R: rgba.R, G: rgba.G, B: rgba.B, A: alpha}
	}
	return c
}
