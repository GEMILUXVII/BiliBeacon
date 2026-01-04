package draw

import "image/color"

// Theme 主题配置
type Theme struct {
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
