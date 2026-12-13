package draw

import (
	"image"
	"image/color"
	"math"
	"math/rand"
	"slices"
	"sort"
	"strings"
	"unicode"

	"github.com/GEMILUXVII/BiliBeacon/assets"
	"github.com/fogleman/gg"
)

// WordCloudConfig 词云配置
type WordCloudConfig struct {
	Width       int
	Height      int
	MaxWords    int
	MinFontSize float64
	MaxFontSize float64
	FontPath    string
	Colors      []color.Color
}

// DefaultWordCloudConfig 默认词云配置
var DefaultWordCloudConfig = &WordCloudConfig{
	Width:       800,
	Height:      400,
	MaxWords:    100,
	MinFontSize: 14,
	MaxFontSize: 72,
	Colors: []color.Color{
		hexColor("#124D50"), hexColor("#147D76"), hexColor("#A75941"),
		hexColor("#43677F"), hexColor("#336D68"), hexColor("#617D78"),
	},
}

// WordItem 词项
type WordItem struct {
	Text   string
	Weight float64
}

// GenerateWordCloud 生成词云图片
func GenerateWordCloud(words []WordItem, cfg *WordCloudConfig) ([]byte, error) {
	cfg = normalizeConfig(cfg)

	if len(words) == 0 {
		return nil, nil
	}

	// 排序后再选前 N 个词，同频时保持输出稳定。
	words = slices.Clone(words)
	sortWords(words)
	if len(words) > cfg.MaxWords {
		words = words[:cfg.MaxWords]
	}

	// 归一化权重
	maxWeight := words[0].Weight
	if maxWeight == 0 {
		maxWeight = 1
	}

	canvas := NewCanvas(cfg.Width, cfg.Height, nil)
	if cfg.FontPath == "" || canvas.LoadFont(cfg.FontPath) != nil {
		if err := canvas.LoadEmbeddedFontToCanvas(assets.FontCloud); err != nil {
			return nil, err
		}
	}
	ctx := canvas.ctx
	ctx.SetColor(color.White)
	ctx.Clear()

	// 已放置的矩形区域
	var placed []image.Rectangle

	for i, word := range words {
		if word.Text == "" {
			continue
		}

		// 计算字体大小
		normalizedWeight := word.Weight / maxWeight
		fontSize := cfg.MinFontSize + (cfg.MaxFontSize-cfg.MinFontSize)*normalizedWeight

		// 选择颜色
		wordColor := cfg.Colors[i%len(cfg.Colors)]
		ctx.SetColor(wordColor)

		canvas.SetFontSize(fontSize)

		tw, th := ctx.MeasureString(word.Text)

		// 尝试多个位置
		placed = tryPlaceWord(ctx, word.Text, tw, th, cfg.Width, cfg.Height, placed)
	}

	return encodePNG(ctx.Image())
}

// tryPlaceWord 尝试放置词（使用椭圆形螺旋更好地填充矩形）
func tryPlaceWord(ctx *gg.Context, text string, tw, th float64, width, height int, placed []image.Rectangle) []image.Rectangle {
	centerX := float64(width) / 2
	centerY := float64(height) / 2

	// 根据宽高比计算椭圆系数
	aspectRatio := float64(width) / float64(height)

	// 使用椭圆形螺旋，根据宽高比拉伸
	maxRadius := math.Max(float64(width), float64(height)) / 2
	for r := 0.0; r < maxRadius; r += 4 {
		for angle := 0.0; angle < 2*math.Pi; angle += math.Pi / 16 {
			// 椭圆形螺旋：X方向按宽高比拉伸
			x := centerX + r*aspectRatio*math.Cos(angle) - tw/2
			y := centerY + r*math.Sin(angle) + th/2

			// 边界检查（留一些边距）
			margin := 5.0
			if x < margin || y-th < margin || x+tw > float64(width)-margin || y > float64(height)-margin {
				continue
			}

			// 碰撞检测
			rect := image.Rect(int(x), int(y-th), int(math.Ceil(x+tw)), int(math.Ceil(y))).Inset(-4)
			if !collides(rect, placed) {
				ctx.DrawString(text, x, y)
				return append(placed, rect)
			}
		}
	}

	return placed
}

// collides 碰撞检测
func collides(r image.Rectangle, others []image.Rectangle) bool {
	for _, other := range others {
		if r.Overlaps(other) {
			return true
		}
	}
	return false
}

// CountWords 统计词频（使用 gse 专业分词）
func CountWords(texts []string) []WordItem {
	wordCount := make(map[string]int)

	for _, text := range texts {
		// 使用专业分词器（带停用词过滤）
		words := SegmentTextForWordCloud(text)
		for _, word := range words {
			wordCount[word]++
		}
	}

	// 转换为 WordItem 列表
	var items []WordItem
	for word, count := range wordCount {
		items = append(items, WordItem{
			Text:   word,
			Weight: float64(count),
		})
	}

	sortWords(items)
	return items
}

func sortWords(items []WordItem) {
	sort.Slice(items, func(i, j int) bool {
		if items[i].Weight == items[j].Weight {
			return items[i].Text < items[j].Text
		}
		return items[i].Weight > items[j].Weight
	})
}

// segmentText 简单中文分词
func segmentText(text string) []string {
	var words []string
	var current strings.Builder

	for _, r := range text {
		if unicode.Is(unicode.Han, r) {
			// 中文字符
			if current.Len() > 0 {
				words = append(words, current.String())
				current.Reset()
			}
			// 简单处理：每2-4个汉字作为一个词
			words = append(words, string(r))
		} else if unicode.IsLetter(r) || unicode.IsDigit(r) {
			// 英文/数字
			current.WriteRune(r)
		} else {
			// 分隔符
			if current.Len() > 0 {
				words = append(words, current.String())
				current.Reset()
			}
		}
	}

	if current.Len() > 0 {
		words = append(words, current.String())
	}

	// 合并连续的单个汉字为词组
	return mergeChineseChars(words)
}

// mergeChineseChars 合并连续的单个汉字
func mergeChineseChars(words []string) []string {
	if len(words) == 0 {
		return words
	}

	var result []string
	var current strings.Builder

	for _, word := range words {
		if len([]rune(word)) == 1 && isChinese(word) {
			current.WriteString(word)
			// 每2-3个字符输出一个词
			if current.Len() >= 6 { // 2个汉字 = 6字节
				result = append(result, current.String())
				current.Reset()
			}
		} else {
			if current.Len() > 0 {
				result = append(result, current.String())
				current.Reset()
			}
			result = append(result, word)
		}
	}

	if current.Len() > 0 {
		result = append(result, current.String())
	}

	return result
}

// isChinese 判断是否为中文字符串
func isChinese(s string) bool {
	for _, r := range s {
		if !unicode.Is(unicode.Han, r) {
			return false
		}
	}
	return true
}

// GenerateWordCloudFromTexts 从文本列表生成词云
func GenerateWordCloudFromTexts(texts []string, cfg *WordCloudConfig) ([]byte, error) {
	words := CountWords(texts)
	return GenerateWordCloud(words, cfg)
}

// ShuffleColors 随机打乱颜色顺序
func ShuffleColors(colors []color.Color) []color.Color {
	shuffled := make([]color.Color, len(colors))
	copy(shuffled, colors)
	rand.Shuffle(len(shuffled), func(i, j int) {
		shuffled[i], shuffled[j] = shuffled[j], shuffled[i]
	})
	return shuffled
}

// normalizeConfig 填充缺省配置
func normalizeConfig(cfg *WordCloudConfig) *WordCloudConfig {
	if cfg == nil {
		return DefaultWordCloudConfig
	}

	out := *cfg

	if out.Width == 0 {
		out.Width = DefaultWordCloudConfig.Width
	}
	if out.Height == 0 {
		out.Height = DefaultWordCloudConfig.Height
	}
	if out.MaxWords == 0 {
		out.MaxWords = DefaultWordCloudConfig.MaxWords
	}
	if out.MinFontSize == 0 {
		out.MinFontSize = DefaultWordCloudConfig.MinFontSize
	}
	if out.MaxFontSize == 0 {
		out.MaxFontSize = DefaultWordCloudConfig.MaxFontSize
	}
	if len(out.Colors) == 0 {
		out.Colors = DefaultWordCloudConfig.Colors
	}

	return &out
}
