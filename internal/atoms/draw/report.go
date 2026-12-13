package draw

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"sort"
	"time"

	"github.com/GEMILUXVII/BiliBeacon/assets"
)

// LiveReportData 直播报告数据
type LiveReportData struct {
	// 主播信息
	UID     int64
	Name    string
	FaceURL string
	RoomID  int64
	// 直播信息
	Title     string
	StartTime time.Time
	EndTime   time.Time
	// 统计数据
	DanmakuCount int
	DanmakuRank  []RankItem // 弹幕排行
	GiftValue    float64
	GiftRank     []RankItem // 礼物排行
	SCCount      int
	SCValue      float64
	GuardCount   map[int]int     // level -> count (用于统计显示)
	GuardList    []GuardListItem // 大航海详细列表
	// 词云数据
	WordCloudImg []byte
	// 互动曲线图数据
	DanmakuDiagram *TimeSeriesData // 弹幕互动曲线
	GiftDiagram    *TimeSeriesData // 礼物互动曲线
	SCDiagram      *TimeSeriesData // SC互动曲线
}

// RankItem 排行榜项
type RankItem struct {
	UID   int64
	Name  string
	Face  string
	Value interface{} // 数量或金额
}

// GuardListItem 大航海列表项
type GuardListItem struct {
	UID        int64
	Name       string
	GuardLevel int // 1=总督, 2=提督, 3=舰长
	Num        int // 开通月数
}

// DrawLiveReport 只为有效内容分配高度，图表直接绘制到最终画布。
func DrawLiveReport(data *LiveReportData, theme *Theme) ([]byte, error) {
	if theme == nil {
		theme = DefaultTheme
	}
	const (
		width   = 1000
		headerH = 232
		statsH  = 156
		chartH  = 308
	)
	pad := theme.CardMargin
	contentW := width - 2*pad
	colW := contentW/2 - 30
	rankRows := min(5, max(len(data.DanmakuRank), len(data.GiftRank)))
	rankH := 0
	if rankRows > 0 {
		rankH = 108 + rankRows*52
	}
	guardH := 0
	if len(data.GuardList) > 0 {
		guardH = 108 + ((len(data.GuardList)+1)/2)*48
	}
	var cloud image.Image
	cloudH := 0
	if len(data.WordCloudImg) > 0 {
		if img, err := png.Decode(bytes.NewReader(data.WordCloudImg)); err == nil {
			cloud = img
			cloudH = 402
		}
	}
	type diagram struct {
		title, unit string
		data        *TimeSeriesData
		ink, fill   string
	}
	var charts []diagram
	for _, d := range []diagram{
		{"弹幕量", "条", data.DanmakuDiagram, "#14665F", "#78B5AB"},
		{"礼物金额", "元", data.GiftDiagram, "#A35031", "#DFAB86"},
		{"醒目留言", "元", data.SCDiagram, "#395D85", "#8FAECC"},
	} {
		if d.data != nil && len(d.data.Points) > 0 && d.data.EndTime > d.data.StartTime {
			charts = append(charts, d)
		}
	}
	height := headerH + statsH + rankH + guardH + cloudH + len(charts)*chartH
	c := NewCanvas(width, height, theme)
	c.ctx.SetColor(theme.CardColor)
	c.ctx.Clear()
	drawReportHeader(c, data, headerH)
	drawReportTotals(c, data, headerH, statsH)

	y := float64(headerH + statsH)
	if rankRows > 0 {
		c.drawRule(pad, y, width-pad, y)
		drawReportRank(c, pad, y, colW, "弹幕榜", data.DanmakuRank, false)
		drawReportRank(c, width/2+30, y, colW, "礼物榜", data.GiftRank, true)
		c.drawRule(width/2, y+40, width/2, y+float64(rankH)-40)
		y += float64(rankH)
	}
	if guardH > 0 {
		drawReportGuards(c, data.GuardList, y, colW)
		y += float64(guardH)
	}
	if cloud != nil {
		c.drawRule(pad, y, width-pad, y)
		c.useFont(assets.FontBold, 28)
		c.DrawText("弹幕热词", pad, y+58)
		c.DrawImageFit(cloud, pad, y+60, contentW, float64(cloudH)-70)
		y += float64(cloudH)
	}
	cfg := *DefaultChartConfig
	cfg.Width = int(contentW) - chartMarginLeft - chartMarginRight
	cfg.Height = chartH - 100 - chartMarginTop - chartMarginBottom
	for _, d := range charts {
		c.drawRule(pad, y, width-pad, y)
		c.useFont(assets.FontBold, 28)
		c.DrawText(d.title+"（"+d.unit+"）", pad, y+56)
		cfg.LineColor = hexColor(d.ink)
		cfg.FillColor = hexColor(d.fill)
		peak := c.drawTimeSeries(d.data, &cfg, pad, y+73, true)
		label := fmt.Sprintf("时段峰值  %v %s", peak, d.unit)
		if d.unit == "元" {
			label = fmt.Sprintf("时段峰值  %.2f 元", peak)
		}
		c.useFont(assets.FontBold, 22)
		c.ctx.SetColor(cfg.LineColor)
		c.ctx.DrawString(label, width-pad-c.MeasureStringWidth(label), y+56)
		y += chartH
	}
	return c.encodeCard()
}

func drawReportHeader(c *Canvas, data *LiveReportData, height float64) {
	pad := c.theme.CardMargin
	right := float64(c.width) - pad
	c.drawBroadcastHeader(height)
	c.drawSignal(pad, 46, hexColor("#99DFCA"))
	c.useFont(assets.FontBold, 23)
	c.ctx.SetColor(color.White)
	c.ctx.DrawString("直播报告", pad+36, 54)
	c.useFont(assets.FontNormal, 21)
	date := ""
	if !data.StartTime.IsZero() {
		date = data.StartTime.Format("2006.01.02")
	}
	if data.RoomID > 0 {
		if date != "" {
			date += "   ·   "
		}
		date += fmt.Sprintf("房间号 %d", data.RoomID)
	}
	c.ctx.SetColor(hexColor("#D2E8E6"))
	c.ctx.DrawString(date, right-c.MeasureStringWidth(date), 54)

	c.drawAvatar(data.FaceURL, pad, 97, 96)
	x := pad + 120
	c.ctx.SetColor(color.White)
	textW := right - x
	if !data.StartTime.IsZero() && !data.EndTime.Before(data.StartTime) {
		c.useFont(assets.FontBold, 30)
		duration := formatLiveDuration(data.EndTime.Sub(data.StartTime))
		c.ctx.DrawString(duration, right-c.MeasureStringWidth(duration), 125)
		c.useFont(assets.FontNormal, 22)
		span := data.StartTime.Format("15:04") + " – " + data.EndTime.Format("15:04")
		c.ctx.DrawString(span, right-c.MeasureStringWidth(span), 172)
		textW -= 248
	}
	nameY := 125.0
	if data.Title == "" {
		nameY = 158
	}
	c.useFont(assets.FontBold, 36)
	c.ctx.DrawString(c.fitText(data.Name, textW), x, nameY)
	c.useFont(assets.FontNormal, 24)
	c.ctx.DrawString(c.fitText(data.Title, textW), x, 173)
}

func drawReportTotals(c *Canvas, data *LiveReportData, y, h float64) {
	columns := []struct{ label, value string }{
		{"弹幕总数", fmt.Sprint(data.DanmakuCount)},
		{"礼物金额（元）", fmt.Sprintf("%.2f", data.GiftValue)},
		{"醒目留言（元）", fmt.Sprintf("%.2f", data.SCValue)},
		{"大航海", fmt.Sprint(sumGuards(data.GuardCount))},
	}
	colW := float64(c.width) / 4
	for i, item := range columns {
		left := colW * float64(i)
		if i > 0 {
			c.drawRule(left, y+44, left, y+h-44)
		}
		mid := left + colW/2
		c.useFont(assets.FontNormal, 21)
		c.DrawSecondaryText(item.label, mid-c.MeasureStringWidth(item.label)/2, y+57)
		c.useFont(assets.FontBold, 42)
		if w := c.MeasureStringWidth(item.value); w > colW-34 {
			c.SetFontSize(42 * (colW - 34) / w)
		}
		c.DrawText(item.value, mid-c.MeasureStringWidth(item.value)/2, y+112)
	}
}

func drawReportGuards(c *Canvas, list []GuardListItem, y, width float64) {
	pad := c.theme.CardMargin
	c.drawRule(pad, y, float64(c.width)-pad, y)
	c.useFont(assets.FontBold, 28)
	c.DrawText("大航海开通记录", pad, y+58)
	c.useFont(assets.FontNormal, 22)
	levels := map[int]string{1: "总督", 2: "提督", 3: "舰长"}
	for i, item := range list {
		x := pad + float64(i%2)*(width+60)
		rowY := y + 112 + float64(i/2)*48
		level := levels[item.GuardLevel]
		if level == "" {
			level = "大航海"
		}
		details := fmt.Sprintf("%s  ·  %d 个月", level, item.Num)
		valueX := x + width - c.MeasureStringWidth(details)
		c.DrawText(c.fitText(item.Name, valueX-x-16), x, rowY)
		c.DrawSecondaryText(details, valueX, rowY)
	}
}

func drawReportRank(c *Canvas, x, y, width float64, title string, items []RankItem, gift bool) {
	c.useFont(assets.FontBold, 28)
	c.DrawText(title, x, y+58)
	c.useFont(assets.FontNormal, 22)
	if len(items) == 0 {
		c.DrawSecondaryText("暂无记录", x, y+115)
	}
	for i, item := range items[:min(5, len(items))] {
		rowY := y + 115 + float64(i)*52
		value := fmt.Sprint(item.Value)
		if gift {
			if amount, ok := item.Value.(float64); ok {
				value = fmt.Sprintf("%.2f", amount)
			}
			value = "¥" + value
		}
		c.useFont(assets.FontBold, 21)
		c.ctx.SetColor(c.accent())
		c.ctx.DrawString(fmt.Sprintf("%02d", i+1), x, rowY)
		c.useFont(assets.FontNormal, 23)
		valueX := x + width - c.MeasureStringWidth(value)
		nameX := x + 44
		c.DrawText(c.fitText(item.Name, valueX-nameX-18), nameX, rowY)
		c.DrawSecondaryText(value, valueX, rowY)
	}
}

// sumGuards 计算大航海总数
func sumGuards(guards map[int]int) int {
	total := 0
	for _, count := range guards {
		total += count
	}
	return total
}

// BuildRankFromMap 从 map 构建排行榜
func BuildRankFromMap[T int | float64](data map[int64]T, names map[int64]string, limit int) []RankItem {
	type kv struct {
		Key   int64
		Value T
	}

	var items []kv
	for k, v := range data {
		items = append(items, kv{k, v})
	}

	sort.Slice(items, func(i, j int) bool {
		if items[i].Value == items[j].Value {
			return items[i].Key < items[j].Key
		}
		return items[i].Value > items[j].Value
	})

	var result []RankItem
	for i, item := range items {
		if i >= limit {
			break
		}
		name := names[item.Key]
		if name == "" {
			name = fmt.Sprintf("用户%d", item.Key)
		}
		result = append(result, RankItem{
			UID:   item.Key,
			Name:  name,
			Value: item.Value,
		})
	}

	return result
}
