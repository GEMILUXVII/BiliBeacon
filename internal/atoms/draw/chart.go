package draw

import (
	"fmt"
	"image/color"
	"math"
	"time"

	"github.com/GEMILUXVII/BiliBeacon/assets"
)

// TimePoint 时间点数据
type TimePoint struct {
	Timestamp int64   // Unix 时间戳
	Weight    float64 // 权重 (弹幕=1, 礼物=价值, SC=价值)
}

// TimeSeriesData 时间序列数据
type TimeSeriesData struct {
	Points    []TimePoint
	StartTime int64
	EndTime   int64
}

// ChartConfig 折线图配置
type ChartConfig struct {
	Width       int
	Height      int
	LineColor   color.Color
	FillColor   color.Color // 填充色 (带透明度)
	GridColor   color.Color
	AxisColor   color.Color
	LabelColor  color.Color
	BucketCount int  // 时间分桶数量
	ShowGrid    bool // 是否显示网格
	Smooth      bool // 是否平滑曲线
}

// DefaultChartConfig 默认折线图配置
var DefaultChartConfig = &ChartConfig{
	Width:       900,
	Height:      300,
	LineColor:   hexColor("#FB7299"),           // B站粉
	FillColor:   color.RGBA{251, 114, 153, 80}, // 半透明粉色
	GridColor:   hexColor("#E8E8E8"),
	AxisColor:   hexColor("#666666"),
	LabelColor:  hexColor("#999999"),
	BucketCount: 20,
	ShowGrid:    true,
	Smooth:      true,
}

// DrawLineChart 绘制折线图
func DrawLineChart(data *TimeSeriesData, cfg *ChartConfig, theme *Theme) ([]byte, error) {
	if cfg == nil {
		cfg = DefaultChartConfig
	}
	if theme == nil {
		theme = DefaultTheme
	}

	// 检查数据有效性
	if data == nil || len(data.Points) == 0 || data.EndTime <= data.StartTime {
		return nil, fmt.Errorf("无效的时间序列数据")
	}

	// 创建画布 (增加边距用于标签)
	marginLeft := 60.0
	marginRight := 30.0
	marginTop := 20.0
	marginBottom := 40.0

	totalWidth := cfg.Width + int(marginLeft+marginRight)
	totalHeight := cfg.Height + int(marginTop+marginBottom)

	canvas := NewCanvas(totalWidth, totalHeight, theme)
	if err := canvas.LoadEmbeddedFontToCanvas(assets.FontNormal); err != nil {
		return nil, err
	}

	// 绘制白色背景
	canvas.ctx.SetColor(color.White)
	canvas.ctx.Clear()

	// 计算直方图数据
	bucketValues, bucketTimes := calcHistogram(data, cfg.BucketCount)

	// 找到Y轴最大值
	maxY := 0.0
	for _, v := range bucketValues {
		if v > maxY {
			maxY = v
		}
	}
	if maxY == 0 {
		maxY = 1 // 避免除零
	}

	// 计算Y轴刻度
	yTickInterval := calcNiceTickInterval(maxY)
	yMax := math.Ceil(maxY/yTickInterval) * yTickInterval

	chartX := marginLeft
	chartY := marginTop
	chartW := float64(cfg.Width)
	chartH := float64(cfg.Height)

	// 绘制网格和Y轴
	if cfg.ShowGrid {
		canvas.ctx.SetColor(cfg.GridColor)
		canvas.ctx.SetLineWidth(1)

		// 水平网格线
		numYTicks := int(yMax / yTickInterval)
		for i := 0; i <= numYTicks; i++ {
			y := chartY + chartH - (float64(i)*yTickInterval/yMax)*chartH
			canvas.ctx.DrawLine(chartX, y, chartX+chartW, y)
			canvas.ctx.Stroke()
		}

		// 垂直网格线 (每4个分桶一条)
		for i := 0; i <= cfg.BucketCount; i += 4 {
			x := chartX + float64(i)/float64(cfg.BucketCount)*chartW
			canvas.ctx.DrawLine(x, chartY, x, chartY+chartH)
			canvas.ctx.Stroke()
		}
	}

	// 绘制Y轴标签
	canvas.ctx.SetColor(cfg.LabelColor)
	canvas.SetFontSize(12)
	numYTicks := int(yMax / yTickInterval)
	for i := 0; i <= numYTicks; i++ {
		val := float64(i) * yTickInterval
		y := chartY + chartH - (val/yMax)*chartH
		label := formatAxisLabel(val)
		canvas.ctx.DrawStringAnchored(label, chartX-8, y, 1.0, 0.5)
	}

	// 绘制X轴时间标签
	canvas.SetFontSize(11)
	numXLabels := 5
	for i := 0; i <= numXLabels; i++ {
		idx := i * cfg.BucketCount / numXLabels
		if idx >= len(bucketTimes) {
			idx = len(bucketTimes) - 1
		}
		x := chartX + float64(idx)/float64(cfg.BucketCount)*chartW
		t := time.Unix(bucketTimes[idx], 0)
		label := t.Format("15:04")
		canvas.ctx.DrawStringAnchored(label, x, chartY+chartH+20, 0.5, 0.5)
	}

	// 应用平滑（如果启用）
	var smoothedValues []float64
	if cfg.Smooth && len(bucketValues) > 3 {
		smoothedValues = smoothData(bucketValues, 3)
	} else {
		smoothedValues = bucketValues
	}

	// 绘制填充区域
	canvas.ctx.SetColor(cfg.FillColor)
	canvas.ctx.MoveTo(chartX, chartY+chartH)
	for i, v := range smoothedValues {
		x := chartX + float64(i)/float64(len(smoothedValues)-1)*chartW
		y := chartY + chartH - (v/yMax)*chartH
		canvas.ctx.LineTo(x, y)
	}
	canvas.ctx.LineTo(chartX+chartW, chartY+chartH)
	canvas.ctx.ClosePath()
	canvas.ctx.Fill()

	// 绘制折线
	canvas.ctx.SetColor(cfg.LineColor)
	canvas.ctx.SetLineWidth(2.5)
	for i, v := range smoothedValues {
		x := chartX + float64(i)/float64(len(smoothedValues)-1)*chartW
		y := chartY + chartH - (v/yMax)*chartH
		if i == 0 {
			canvas.ctx.MoveTo(x, y)
		} else {
			canvas.ctx.LineTo(x, y)
		}
	}
	canvas.ctx.Stroke()

	// 绘制坐标轴
	canvas.ctx.SetColor(cfg.AxisColor)
	canvas.ctx.SetLineWidth(1.5)
	// Y轴
	canvas.ctx.DrawLine(chartX, chartY, chartX, chartY+chartH)
	canvas.ctx.Stroke()
	// X轴
	canvas.ctx.DrawLine(chartX, chartY+chartH, chartX+chartW, chartY+chartH)
	canvas.ctx.Stroke()

	return canvas.EncodePNG()
}

// calcHistogram 将时间点聚合为直方图数据
func calcHistogram(data *TimeSeriesData, buckets int) ([]float64, []int64) {
	if buckets <= 0 {
		buckets = 20
	}

	duration := data.EndTime - data.StartTime
	bucketDuration := duration / int64(buckets)
	if bucketDuration <= 0 {
		bucketDuration = 1
	}

	values := make([]float64, buckets+1)
	times := make([]int64, buckets+1)

	// 初始化时间标签
	for i := 0; i <= buckets; i++ {
		times[i] = data.StartTime + int64(i)*bucketDuration
	}

	// 聚合数据
	for _, pt := range data.Points {
		if pt.Timestamp < data.StartTime || pt.Timestamp > data.EndTime {
			continue
		}
		idx := int((pt.Timestamp - data.StartTime) / bucketDuration)
		if idx >= buckets {
			idx = buckets - 1
		}
		if idx < 0 {
			idx = 0
		}
		values[idx] += pt.Weight
	}

	return values, times
}

// smoothData 使用简单移动平均平滑数据
func smoothData(ys []float64, windowSize int) []float64 {
	if windowSize <= 1 || len(ys) <= windowSize {
		return ys
	}

	result := make([]float64, len(ys))
	halfWindow := windowSize / 2

	for i := range ys {
		sum := 0.0
		count := 0
		for j := i - halfWindow; j <= i+halfWindow; j++ {
			if j >= 0 && j < len(ys) {
				sum += ys[j]
				count++
			}
		}
		result[i] = sum / float64(count)
	}

	return result
}

// calcNiceTickInterval 计算美观的刻度间隔
func calcNiceTickInterval(maxVal float64) float64 {
	if maxVal <= 0 {
		return 1
	}

	// 目标约5个刻度
	rawInterval := maxVal / 5.0

	// 找到最近的 "美观" 数字
	magnitude := math.Pow(10, math.Floor(math.Log10(rawInterval)))
	residual := rawInterval / magnitude

	var niceResidual float64
	switch {
	case residual <= 1:
		niceResidual = 1
	case residual <= 2:
		niceResidual = 2
	case residual <= 5:
		niceResidual = 5
	default:
		niceResidual = 10
	}

	return niceResidual * magnitude
}

// formatAxisLabel 格式化轴标签
func formatAxisLabel(val float64) string {
	if val >= 10000 {
		return fmt.Sprintf("%.1fw", val/10000)
	} else if val >= 1000 {
		return fmt.Sprintf("%.1fk", val/1000)
	} else if val == float64(int(val)) {
		return fmt.Sprintf("%d", int(val))
	}
	return fmt.Sprintf("%.1f", val)
}

// DrawInteractionChart 绘制互动曲线图 (便捷函数)
func DrawInteractionChart(title string, data *TimeSeriesData, theme *Theme) ([]byte, error) {
	cfg := *DefaultChartConfig
	return DrawLineChart(data, &cfg, theme)
}
