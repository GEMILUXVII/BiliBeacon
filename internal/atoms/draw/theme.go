package draw

import (
	"image/color"
	"math"
)

// Theme 主题配置
type Theme struct {
	AccentColor        color.Color
	PrimaryColors      []color.Color
	BackgroundColor    color.Color
	CardColor          color.Color
	TextColor          color.Color
	SecondaryTextColor color.Color
	BorderColor        color.Color
	BorderRadius       float64
	CardPadding        float64
	CardMargin         float64
}

// DefaultTheme 默认主题
var DefaultTheme = &Theme{

	AccentColor:        hexColor("#24746D"),
	PrimaryColors:      []color.Color{hexColor("#183D40")},
	BackgroundColor:    hexColor("#F1F5F4"),
	CardColor:          color.White,
	TextColor:          hexColor("#182D30"),
	SecondaryTextColor: hexColor("#596D70"),
	BorderColor:        hexColor("#D8E2E0"),
	BorderRadius:       12,
	CardPadding:        30,
	CardMargin:         44,
}

// 浅色主题保留色相、降低亮度，确保白色标题和浅底上的强调文字可读。
func headerInk(col color.Color) color.RGBA {
	rgb := color.NRGBAModel.Convert(col).(color.NRGBA)
	r, g, b := float64(rgb.R), float64(rgb.G), float64(rgb.B)
	brightness := math.Sqrt(0.2126*r*r + 0.7152*g*g + 0.0722*b*b)
	scale := 100 / max(100, brightness)
	return color.RGBA{R: uint8(r * scale), G: uint8(g * scale), B: uint8(b * scale), A: 255}
}

func (c *Canvas) accent() color.Color {
	if c.theme.AccentColor == nil {
		return c.theme.TextColor
	}
	return c.theme.AccentColor
}
