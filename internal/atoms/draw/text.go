package draw

import "strings"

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

// DrawSecondaryTextCentered 绘制居中的次要文本
func (c *Canvas) DrawSecondaryTextCentered(text string, x, y float64) {
	c.ctx.SetColor(c.theme.SecondaryTextColor)
	c.ctx.DrawStringAnchored(text, x, y, 0.5, 0.5)
}

// MeasureString 测量文本宽度
func (c *Canvas) MeasureString(text string) (float64, float64) {
	return c.ctx.MeasureString(text)
}

func (c *Canvas) fitText(text string, width float64) string {
	text = strings.ReplaceAll(text, "\n", " ")
	if c.MeasureStringWidth(text) <= width {
		return text
	}
	const ellipsis = "…"
	if c.MeasureStringWidth(ellipsis) > width {
		return ""
	}
	runes := []rune(text)
	low, high := 0, len(runes)
	for low < high {
		mid := (low + high + 1) / 2
		if c.MeasureStringWidth(string(runes[:mid])+ellipsis) <= width {
			low = mid
		} else {
			high = mid - 1
		}
	}
	return string(runes[:low]) + ellipsis
}
