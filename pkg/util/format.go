package util

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// FormatDuration 格式化时长
func FormatDuration(d time.Duration) string {
	hours := int(d.Hours())
	minutes := int(d.Minutes()) % 60
	seconds := int(d.Seconds()) % 60

	if hours > 0 {
		return fmt.Sprintf("%d小时%d分钟", hours, minutes)
	}
	if minutes > 0 {
		return fmt.Sprintf("%d分钟%d秒", minutes, seconds)
	}
	return fmt.Sprintf("%d秒", seconds)
}

// FormatNumber 格式化数字 (万/亿)
func FormatNumber(n int64) string {
	if n >= 100000000 {
		return fmt.Sprintf("%.1f亿", float64(n)/100000000)
	}
	if n >= 10000 {
		return fmt.Sprintf("%.1f万", float64(n)/10000)
	}
	return strconv.FormatInt(n, 10)
}

// FormatMoney 格式化金额
func FormatMoney(amount float64) string {
	if amount >= 10000 {
		return fmt.Sprintf("%.2f万元", amount/10000)
	}
	if amount >= 1 {
		return fmt.Sprintf("%.2f元", amount)
	}
	return fmt.Sprintf("%.0f金瓜子", amount*1000)
}

// TruncateString 截断字符串
func TruncateString(s string, maxLen int) string {
	runes := []rune(s)
	if len(runes) <= maxLen {
		return s
	}
	return string(runes[:maxLen]) + "..."
}

// CleanText 清理文本 (移除特殊字符)
func CleanText(s string) string {
	// 移除表情包代码 [xxx]
	re := regexp.MustCompile(`\[.*?\]`)
	s = re.ReplaceAllString(s, "")

	// 移除控制字符
	s = strings.Map(func(r rune) rune {
		if r < 32 {
			return -1
		}
		return r
	}, s)

	return strings.TrimSpace(s)
}

// ParseBiliTime 解析 B站时间格式
func ParseBiliTime(s string) (time.Time, error) {
	// 尝试多种格式
	formats := []string{
		"2006-01-02 15:04:05",
		"2006-01-02 15:04",
		"01-02 15:04",
		time.RFC3339,
	}

	for _, format := range formats {
		if t, err := time.Parse(format, s); err == nil {
			// 如果没有年份，使用当前年份
			if t.Year() == 0 {
				t = t.AddDate(time.Now().Year(), 0, 0)
			}
			return t, nil
		}
	}

	return time.Time{}, fmt.Errorf("无法解析时间: %s", s)
}

// GuardLevelName 获取大航海等级名称
func GuardLevelName(level int) string {
	switch level {
	case 1:
		return "总督"
	case 2:
		return "提督"
	case 3:
		return "舰长"
	default:
		return "未知"
	}
}

// ContainsAny 检查字符串是否包含任意子串
func ContainsAny(s string, substrs []string) bool {
	for _, substr := range substrs {
		if strings.Contains(s, substr) {
			return true
		}
	}
	return false
}

// UniqueStrings 去重字符串切片
func UniqueStrings(strs []string) []string {
	seen := make(map[string]bool)
	result := make([]string, 0, len(strs))
	for _, s := range strs {
		if !seen[s] {
			seen[s] = true
			result = append(result, s)
		}
	}
	return result
}

// MinInt 返回较小值
func MinInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

// MaxInt 返回较大值
func MaxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}
