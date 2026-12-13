package draw

import (
	"image/color"

	"github.com/GEMILUXVII/BiliBeacon/assets"
)

// DrawAdditionalCard 绘制附加卡片
func DrawAdditionalCard(canvas *Canvas, additional *AdditionalCard, theme *Theme, x, y, maxWidth float64) (float64, error) {
	if additional == nil || additional.Type == AdditionalTypeNone {
		return 0, nil
	}

	switch additional.Type {
	case AdditionalTypeReserve:
		return drawAdditionalReserve(canvas, additional, theme, x, y, maxWidth)
	case AdditionalTypeVote:
		return drawAdditionalVote(canvas, additional, theme, x, y, maxWidth)
	case AdditionalTypeGoods:
		return drawAdditionalGoods(canvas, additional, theme, x, y, maxWidth)
	case AdditionalTypeUGC:
		return drawAdditionalUGC(canvas, additional, theme, x, y, maxWidth)
	case AdditionalTypeCommon:
		return drawAdditionalCommon(canvas, additional, theme, x, y, maxWidth)
	case AdditionalTypeUpowerLottery:
		return drawAdditionalLottery(canvas, additional, theme, x, y, maxWidth)
	}

	return 0, nil
}

// CalcAdditionalCardHeight 计算附加卡片高度
func CalcAdditionalCardHeight(additional *AdditionalCard) float64 {
	if additional == nil || additional.Type == AdditionalTypeNone {
		return 0
	}

	switch additional.Type {
	case AdditionalTypeReserve:
		return 70.0
	case AdditionalTypeVote:
		return 80.0
	case AdditionalTypeGoods:
		return 80.0
	case AdditionalTypeUGC:
		return 70.0
	case AdditionalTypeCommon:
		return 60.0
	case AdditionalTypeUpowerLottery:
		return 60.0
	}

	return 0
}

// ============ 预约 (RESERVE) ============

func drawAdditionalReserve(canvas *Canvas, info *AdditionalCard, theme *Theme, x, y, maxWidth float64) (float64, error) {
	cardH := 60.0
	cardArc := 10.0
	padding := 14.0

	// 卡片背景
	canvas.ctx.SetColor(hexColor("#F8F9FA"))
	canvas.DrawRoundedRect(x, y, maxWidth, cardH, cardArc, true)

	// 左侧边框
	canvas.ctx.SetColor(hexColor("#00AEEC"))
	canvas.ctx.DrawRoundedRectangle(x, y, 4, cardH, 2)
	canvas.ctx.Fill()

	// 头部文字 (如 "视频预约")
	if info.HeadText != "" {
		_ = canvas.LoadEmbeddedFontToCanvas(assets.FontNormal)
		canvas.SetFontSize(12)
		canvas.ctx.SetColor(hexColor("#00AEEC"))
		canvas.ctx.DrawString(canvas.fitText(info.HeadText, maxWidth-2*padding), x+padding, y+16)
	}

	// 标题
	_ = canvas.LoadEmbeddedFontToCanvas(assets.FontBold)
	canvas.SetFontSize(14)
	canvas.ctx.SetColor(theme.TextColor)

	titleY := y + 16
	if info.HeadText != "" {
		titleY = y + 32
	}
	canvas.ctx.DrawString(canvas.fitText(info.Title, maxWidth-2*padding-80), x+padding, titleY)

	// 描述
	if info.Desc1 != "" {
		_ = canvas.LoadEmbeddedFontToCanvas(assets.FontNormal)
		canvas.SetFontSize(11)
		canvas.ctx.SetColor(theme.SecondaryTextColor)
		canvas.ctx.DrawString(canvas.fitText(info.Desc1, maxWidth-2*padding-80), x+padding, titleY+18)
	}

	// 按钮
	if info.Button != "" {
		drawAdditionalButton(canvas, info.Button, x+maxWidth-80, y+(cardH-26)/2)
	}

	return cardH + 8, nil
}

// ============ 投票 (VOTE) ============

func drawAdditionalVote(canvas *Canvas, info *AdditionalCard, theme *Theme, x, y, maxWidth float64) (float64, error) {
	cardH := 70.0
	cardArc := 10.0
	padding := 14.0

	// 卡片背景
	canvas.ctx.SetColor(hexColor("#F8F9FA"))
	canvas.DrawRoundedRect(x, y, maxWidth, cardH, cardArc, true)

	// 投票图标
	if voteIcon, err := assets.LoadSVG("RICH_TEXT_NODE_TYPE_VOTE.svg", 32, 32); err == nil {
		canvas.DrawImageFit(voteIcon, x+padding, y+(cardH-24)/2, 24, 24)
	}

	// 标题
	textX := x + padding + 32
	_ = canvas.LoadEmbeddedFontToCanvas(assets.FontBold)
	canvas.SetFontSize(14)
	canvas.ctx.SetColor(theme.TextColor)
	canvas.ctx.DrawString(canvas.fitText(info.Title, x+maxWidth-textX-80), textX, y+28)

	// 描述
	if info.Desc1 != "" {
		_ = canvas.LoadEmbeddedFontToCanvas(assets.FontNormal)
		canvas.SetFontSize(11)
		canvas.ctx.SetColor(theme.SecondaryTextColor)
		canvas.ctx.DrawString(canvas.fitText(info.Desc1, x+maxWidth-textX-80), textX, y+46)
	}

	// 按钮
	if info.Button != "" {
		drawAdditionalButton(canvas, info.Button, x+maxWidth-70, y+(cardH-26)/2)
	}

	return cardH + 8, nil
}

// ============ 商品 (GOODS) ============

func drawAdditionalGoods(canvas *Canvas, info *AdditionalCard, theme *Theme, x, y, maxWidth float64) (float64, error) {
	cardH := 70.0
	cardArc := 10.0
	padding := 12.0
	coverSize := 56.0

	// 卡片背景
	canvas.ctx.SetColor(hexColor("#FFF8E1"))
	canvas.DrawRoundedRect(x, y, maxWidth, cardH, cardArc, true)

	// 商品封面
	if info.Cover != "" {
		coverImg, _ := loadImageFromURL(info.Cover)
		if coverImg != nil {
			canvas.DrawImageWithRoundedCorners(coverImg, x+padding, y+(cardH-coverSize)/2, coverSize, coverSize, 6, true, true, true, true)
		}
	}

	// 标题
	textX := x + padding + coverSize + 10
	_ = canvas.LoadEmbeddedFontToCanvas(assets.FontBold)
	canvas.SetFontSize(13)
	canvas.ctx.SetColor(theme.TextColor)

	canvas.ctx.DrawString(canvas.fitText(info.Title, maxWidth-coverSize-2*padding-86), textX, y+26)

	// 价格/描述
	if info.Desc1 != "" {
		_ = canvas.LoadEmbeddedFontToCanvas(assets.FontNormal)
		canvas.SetFontSize(12)
		canvas.ctx.SetColor(hexColor("#FF6D00"))
		canvas.ctx.DrawString(canvas.fitText(info.Desc1, x+maxWidth-textX-80), textX, y+46)
	}

	// 购买按钮
	drawAdditionalButton(canvas, "去看看", x+maxWidth-70, y+(cardH-26)/2)

	return cardH + 8, nil
}

// ============ 视频引用 (UGC) ============

func drawAdditionalUGC(canvas *Canvas, info *AdditionalCard, theme *Theme, x, y, maxWidth float64) (float64, error) {
	cardH := 60.0
	cardArc := 10.0
	padding := 12.0
	coverW := 100.0
	coverH := 56.0

	// 卡片背景
	canvas.ctx.SetColor(hexColor("#F8F9FA"))
	canvas.DrawRoundedRect(x, y, maxWidth, cardH, cardArc, true)

	// 视频封面
	if info.Cover != "" {
		coverImg, _ := loadImageFromURL(info.Cover)
		if coverImg != nil {
			canvas.DrawImageWithRoundedCorners(coverImg, x+padding, y+(cardH-coverH)/2, coverW, coverH, 6, true, true, true, true)
		}
	}

	// 标题
	textX := x + padding + coverW + 10
	_ = canvas.LoadEmbeddedFontToCanvas(assets.FontBold)
	canvas.SetFontSize(13)
	canvas.ctx.SetColor(theme.TextColor)

	titleLines := canvas.wrapLines(info.Title, x+maxWidth-padding-textX, 2)
	textY := y + 20
	for _, line := range titleLines {
		canvas.ctx.DrawString(line, textX, textY)
		textY += 18
	}

	return cardH + 8, nil
}

// ============ 通用附加 (COMMON) ============

func drawAdditionalCommon(canvas *Canvas, info *AdditionalCard, theme *Theme, x, y, maxWidth float64) (float64, error) {
	cardH := 50.0
	cardArc := 8.0
	padding := 12.0

	// 卡片背景
	canvas.ctx.SetColor(hexColor("#F5F5F5"))
	canvas.DrawRoundedRect(x, y, maxWidth, cardH, cardArc, true)

	// 头部文字
	if info.HeadText != "" {
		_ = canvas.LoadEmbeddedFontToCanvas(assets.FontNormal)
		canvas.SetFontSize(11)
		canvas.ctx.SetColor(theme.SecondaryTextColor)
		canvas.ctx.DrawString(canvas.fitText(info.HeadText, maxWidth-2*padding), x+padding, y+18)
	}

	// 标题
	_ = canvas.LoadEmbeddedFontToCanvas(assets.FontNormal)
	canvas.SetFontSize(13)
	canvas.ctx.SetColor(theme.TextColor)

	titleY := y + 18
	if info.HeadText != "" {
		titleY = y + 34
	}

	canvas.ctx.DrawString(canvas.fitText(info.Title, maxWidth-2*padding), x+padding, titleY)

	return cardH + 8, nil
}

// ============ 充电抽奖 (UPOWER_LOTTERY) ============

func drawAdditionalLottery(canvas *Canvas, info *AdditionalCard, theme *Theme, x, y, maxWidth float64) (float64, error) {
	cardH := 50.0
	cardArc := 8.0
	padding := 12.0

	// 卡片背景 (紫色渐变风格)
	canvas.ctx.SetColor(hexColor("#F3E5F5"))
	canvas.DrawRoundedRect(x, y, maxWidth, cardH, cardArc, true)

	// 左侧边框
	canvas.ctx.SetColor(hexColor("#AB47BC"))
	canvas.ctx.DrawRoundedRectangle(x, y, 4, cardH, 2)
	canvas.ctx.Fill()

	// 抽奖图标
	if lotteryIcon, err := assets.LoadSVG("RICH_TEXT_NODE_TYPE_LOTTERY.svg", 32, 32); err == nil {
		canvas.DrawImageFit(lotteryIcon, x+padding, y+(cardH-20)/2, 20, 20)
	}

	// 标题
	_ = canvas.LoadEmbeddedFontToCanvas(assets.FontBold)
	canvas.SetFontSize(13)
	canvas.ctx.SetColor(hexColor("#7B1FA2"))
	canvas.ctx.DrawString(canvas.fitText(info.Title, maxWidth-padding-28-95), x+padding+28, y+cardH/2+4)

	// 按钮
	drawLotteryButton(canvas, "参与抽奖", x+maxWidth-85, y+(cardH-26)/2)

	return cardH + 8, nil
}

// ============ 辅助函数 ============

// drawAdditionalButton 绘制附加卡片按钮
func drawAdditionalButton(canvas *Canvas, text string, x, y float64) {
	btnW := 60.0
	btnH := 26.0
	btnArc := 13.0

	// 按钮背景
	canvas.ctx.SetColor(hexColor("#00AEEC"))
	canvas.ctx.DrawRoundedRectangle(x, y, btnW, btnH, btnArc)
	canvas.ctx.Fill()

	// 按钮文字
	_ = canvas.LoadEmbeddedFontToCanvas(assets.FontNormal)
	canvas.SetFontSize(12)
	canvas.ctx.SetColor(color.White)
	canvas.ctx.DrawStringAnchored(canvas.fitText(text, btnW-8), x+btnW/2, y+btnH/2, 0.5, 0.35)
}

// drawLotteryButton 绘制抽奖按钮 (紫色)
func drawLotteryButton(canvas *Canvas, text string, x, y float64) {
	btnW := 75.0
	btnH := 26.0
	btnArc := 13.0

	// 按钮背景
	canvas.ctx.SetColor(hexColor("#AB47BC"))
	canvas.ctx.DrawRoundedRectangle(x, y, btnW, btnH, btnArc)
	canvas.ctx.Fill()

	// 按钮文字
	_ = canvas.LoadEmbeddedFontToCanvas(assets.FontNormal)
	canvas.SetFontSize(12)
	canvas.ctx.SetColor(color.White)
	canvas.ctx.DrawStringAnchored(canvas.fitText(text, btnW-8), x+btnW/2, y+btnH/2, 0.5, 0.35)
}
