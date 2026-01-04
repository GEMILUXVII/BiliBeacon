package draw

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
