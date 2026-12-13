package draw

import (
	"strings"
	"unicode"
)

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
	cut := wordBoundary(runes, c.fittingPrefix(runes, width, ellipsis))
	return strings.TrimRight(string(runes[:cut]), " ·") + ellipsis
}

func (c *Canvas) useFont(name string, size float64) {
	_ = c.LoadEmbeddedFontToCanvas(name)
	c.SetFontSize(size)
}

// wrapLines 按实际字宽换行，保留空段，超出行数时才添加省略号。
func (c *Canvas) wrapLines(text string, width float64, limit int) []string {
	if text == "" || limit <= 0 || width <= 0 {
		return nil
	}
	var lines []string
	for paragraph := range strings.SplitSeq(strings.ReplaceAll(text, "\r\n", "\n"), "\n") {
		rest := []rune(paragraph)
		for {
			if len(lines) == limit {
				lines[limit-1] = c.fitText(lines[limit-1]+"…", width)
				return lines
			}
			cut := c.fittingPrefix(rest, width, "")
			if cut < len(rest) {
				// 句末标点尽量和前一个字留在同一行。
				if cut > 1 && strings.ContainsRune("，。；：？！、）》」』】", rest[cut]) {
					cut--
				}
				cut = max(1, wordBoundary(rest, cut))
			}
			line := strings.TrimRightFunc(string(rest[:cut]), unicode.IsSpace)
			lines = append(lines, line)
			rest = rest[cut:]
			for len(rest) > 0 && unicode.IsSpace(rest[0]) {
				rest = rest[1:]
			}
			if len(rest) == 0 {
				break
			}
		}
	}
	return lines
}

// 从短前缀开始探测，避免每换一行都测量剩余全文。
func (c *Canvas) fittingPrefix(runes []rune, width float64, suffix string) int {
	fits := func(n int) bool {
		return c.MeasureStringWidth(string(runes[:n])+suffix) <= width
	}
	low, high := 0, min(32, len(runes))
	for fits(high) {
		if high == len(runes) {
			return high
		}
		low, high = high, min(high*2, len(runes))
	}
	for low+1 < high {
		mid := (low + high) / 2
		if fits(mid) {
			low = mid
		} else {
			high = mid
		}
	}
	return low
}

// 英文尽量整词换行，单个超长单词则按实际可用空间截断。
func wordBoundary(runes []rune, cut int) int {
	if cut < len(runes) && unicode.Is(unicode.Latin, runes[cut]) {
		start := cut
		for start > 0 && unicode.Is(unicode.Latin, runes[start-1]) {
			start--
		}
		if start > 0 {
			return start
		}
	}
	return cut
}

func (c *Canvas) MeasureStringWidth(s string) float64 {
	w, _ := c.MeasureString(s)
	return w
}
