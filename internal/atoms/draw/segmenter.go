package draw

import (
	"strings"
	"sync"

	"github.com/go-ego/gse"
)

// segmenter 全局分词器实例（延迟初始化，线程安全）
var (
	segmenter     gse.Segmenter
	segmenterOnce sync.Once
	segmenterErr  error
)

// initSegmenter 初始化分词器（只执行一次）
func initSegmenter() error {
	segmenterOnce.Do(func() {
		// 使用嵌入的默认词典
		// gse 会自动使用内置词典，无需指定路径
		segmenterErr = segmenter.LoadDict()
	})
	return segmenterErr
}

// SegmentText 使用 gse 进行中文分词
// 返回分词后的词语列表
func SegmentText(text string) []string {
	if text == "" {
		return nil
	}

	// 确保分词器已初始化
	if err := initSegmenter(); err != nil {
		// 如果初始化失败，回退到简单分词
		return simpleSegment(text)
	}

	// 使用搜索引擎模式分词（更细粒度）
	segments := segmenter.Cut(text, true)

	// 过滤结果
	var result []string
	for _, seg := range segments {
		word := strings.TrimSpace(seg)
		// 跳过空白和单个字符（除非是英文单词）
		if word == "" {
			continue
		}
		runeLen := len([]rune(word))
		// 保留：至少2个字符的中文词，或至少2个字符的英文/数字
		if runeLen >= 2 {
			result = append(result, word)
		}
	}

	return result
}

// SegmentTextForWordCloud 专门为词云优化的分词
// 移除停用词，只保留有意义的词
func SegmentTextForWordCloud(text string) []string {
	words := SegmentText(text)

	// 过滤停用词
	var result []string
	for _, word := range words {
		if !isStopWord(word) {
			result = append(result, word)
		}
	}
	return result
}

// 通用停用词表（弹幕场景常见无意义词）
var stopWords = map[string]bool{
	// 标点和符号
	"，": true, "。": true, "！": true, "？": true, "、": true,
	"：": true, "；": true, "（": true, "）": true,
	"【": true, "】": true, "《": true, "》": true,
	// 常见无意义词
	"的": true, "了": true, "是": true, "在": true, "我": true,
	"有": true, "和": true, "就": true, "不": true, "人": true,
	"都": true, "一": true, "一个": true, "上": true, "也": true,
	"很": true, "到": true, "说": true, "要": true, "去": true,
	"你": true, "会": true, "着": true, "没有": true, "看": true,
	"好": true, "自己": true, "这": true, "那": true, "他": true,
	"她": true, "它": true, "们": true, "这个": true, "那个": true,
	"什么": true, "怎么": true, "为什么": true, "哪": true, "哪个": true,
	"啊": true, "呢": true, "吧": true, "嘛": true, "哦": true,
	"哈": true, "嗯": true, "唉": true, "呀": true, "哎": true,
	// 弹幕常见词
	"233": true, "666": true, "哈哈": true, "哈哈哈": true, "2333": true,
	"www": true, "hhh": true, "emm": true,
}

// isStopWord 判断是否为停用词
func isStopWord(word string) bool {
	return stopWords[word]
}

// AddCustomStopWords 添加自定义停用词
func AddCustomStopWords(words []string) {
	for _, word := range words {
		stopWords[word] = true
	}
}

// simpleSegment 简单分词回退方案
// 当 gse 初始化失败时使用
func simpleSegment(text string) []string {
	var words []string
	var current strings.Builder

	for _, r := range text {
		if r >= 0x4e00 && r <= 0x9fff {
			// 中文字符
			if current.Len() > 0 {
				words = append(words, current.String())
				current.Reset()
			}
			words = append(words, string(r))
		} else if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') {
			current.WriteRune(r)
		} else {
			if current.Len() > 0 {
				words = append(words, current.String())
				current.Reset()
			}
		}
	}

	if current.Len() > 0 {
		words = append(words, current.String())
	}

	// 合并连续单字
	return mergeConsecutiveSingleChars(words)
}

// mergeConsecutiveSingleChars 合并连续的单个汉字
func mergeConsecutiveSingleChars(words []string) []string {
	if len(words) == 0 {
		return words
	}

	var result []string
	var current strings.Builder

	for _, word := range words {
		runes := []rune(word)
		if len(runes) == 1 && runes[0] >= 0x4e00 && runes[0] <= 0x9fff {
			current.WriteString(word)
			if len([]rune(current.String())) >= 2 {
				result = append(result, current.String())
				current.Reset()
			}
		} else {
			if current.Len() > 0 {
				result = append(result, current.String())
				current.Reset()
			}
			if len(runes) >= 2 {
				result = append(result, word)
			}
		}
	}

	if len([]rune(current.String())) >= 2 {
		result = append(result, current.String())
	}

	return result
}
