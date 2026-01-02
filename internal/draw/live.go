package draw

import (
	"bytes"
	"fmt"
	"image"
	"image/png"
	"io"
	"net/http"
	"strings"
	"time"
)

const maxImageBytes = 5 * 1024 * 1024 // 5MB 防御性限制

// LiveCardData 直播卡片数据
type LiveCardData struct {
	// 主播信息
	UID     int64
	Name    string
	FaceURL string
	RoomID  int64
	// 直播信息
	Title     string
	CoverURL  string
	AreaName  string
	StartTime time.Time
	// 可选
	Official int  // 认证类型 -1无 0个人 1机构
	IsVIP    bool // 大会员
}

// LiveEndCardData 下播卡片数据
type LiveEndCardData struct {
	LiveCardData
	Duration     time.Duration
	DanmakuCount int
	GiftValue    float64
	SCValue      float64
	GuardCount   int
}

// DrawLiveStartCard 绘制开播通知卡片
func DrawLiveStartCard(data *LiveCardData, theme *Theme) ([]byte, error) {
	if theme == nil {
		theme = DefaultTheme
	}

	width := 800
	height := 400

	canvas := NewCanvas(width, height, theme)

	// 绘制渐变背景
	canvas.DrawGradientBackground()

	// 主卡片
	cardX := theme.CardMargin
	cardY := theme.CardMargin
	cardW := float64(width) - theme.CardMargin*2
	cardH := float64(height) - theme.CardMargin*2

	canvas.DrawCard(cardX, cardY, cardW, cardH)

	// 加载头像
	faceImg, err := loadImageFromURL(data.FaceURL)
	if err == nil && faceImg != nil {
		canvas.DrawCircleImage(faceImg, cardX+theme.CardPadding, cardY+theme.CardPadding, 80)
	}

	// 绘制 "直播中" 标签
	canvas.DrawBadge("LIVE", cardX+theme.CardPadding+90, cardY+theme.CardPadding, hexColor("#FF6B6B"))

	// 主播名称
	canvas.SetFontSize(28)
	canvas.DrawText(data.Name, cardX+theme.CardPadding+90, cardY+theme.CardPadding+50)

	// 分区
	canvas.SetFontSize(18)
	canvas.DrawSecondaryText(data.AreaName, cardX+theme.CardPadding+90, cardY+theme.CardPadding+75)

	// 直播标题
	canvas.SetFontSize(24)
	titleY := cardY + theme.CardPadding + 120
	canvas.DrawText(data.Title, cardX+theme.CardPadding, titleY)

	// 封面图
	if data.CoverURL != "" {
		coverImg, err := loadImageFromURL(data.CoverURL)
		if err == nil && coverImg != nil {
			// 封面区域
			coverX := cardX + theme.CardPadding
			coverY := titleY + 30
			coverW := cardW - theme.CardPadding*2
			coverH := 150.0

			// 简单绘制封面
			canvas.ctx.DrawImageAnchored(coverImg, int(coverX+coverW/2), int(coverY+coverH/2), 0.5, 0.5)
		}
	}

	// 底部信息
	canvas.SetFontSize(16)
	bottomY := cardY + cardH - theme.CardPadding
	timeStr := data.StartTime.Format("2006-01-02 15:04")
	canvas.DrawSecondaryText(fmt.Sprintf("开播时间: %s", timeStr), cardX+theme.CardPadding, bottomY)

	linkStr := fmt.Sprintf("https://live.bilibili.com/%d", data.RoomID)
	canvas.DrawSecondaryText(linkStr, cardX+cardW-theme.CardPadding-200, bottomY)

	return encodePNG(canvas.Image())
}

// DrawLiveEndCard 绘制下播总结卡片
func DrawLiveEndCard(data *LiveEndCardData, theme *Theme) ([]byte, error) {
	if theme == nil {
		theme = DefaultTheme
	}

	width := 800
	height := 500

	canvas := NewCanvas(width, height, theme)
	canvas.DrawGradientBackground()

	// 主卡片
	cardX := theme.CardMargin
	cardY := theme.CardMargin
	cardW := float64(width) - theme.CardMargin*2
	cardH := float64(height) - theme.CardMargin*2

	canvas.DrawCard(cardX, cardY, cardW, cardH)

	// 头像
	faceImg, err := loadImageFromURL(data.FaceURL)
	if err == nil && faceImg != nil {
		canvas.DrawCircleImage(faceImg, cardX+theme.CardPadding, cardY+theme.CardPadding, 70)
	}

	// 主播名称
	canvas.SetFontSize(26)
	canvas.DrawText(data.Name+" 直播结束", cardX+theme.CardPadding+85, cardY+theme.CardPadding+25)

	// 时间信息
	canvas.SetFontSize(16)
	hours := int(data.Duration.Hours())
	minutes := int(data.Duration.Minutes()) % 60
	durationStr := fmt.Sprintf("直播时长: %d小时%d分钟", hours, minutes)
	canvas.DrawSecondaryText(durationStr, cardX+theme.CardPadding+85, cardY+theme.CardPadding+55)

	// 分隔线
	lineY := cardY + theme.CardPadding + 90
	canvas.ctx.SetColor(theme.BorderColor)
	canvas.ctx.SetLineWidth(1)
	canvas.ctx.DrawLine(cardX+theme.CardPadding, lineY, cardX+cardW-theme.CardPadding, lineY)
	canvas.ctx.Stroke()

	// 统计数据区域
	statsY := lineY + 30
	statsSpacing := 90.0

	// 弹幕统计
	canvas.SetFontSize(32)
	canvas.ctx.SetColor(theme.PrimaryColors[0])
	canvas.DrawTextCentered(fmt.Sprintf("%d", data.DanmakuCount), cardX+cardW/4, statsY+30)
	canvas.SetFontSize(16)
	canvas.DrawSecondaryText("弹幕数", cardX+cardW/4-20, statsY+60)

	// 礼物统计
	canvas.SetFontSize(32)
	canvas.ctx.SetColor(hexColor("#FFD700"))
	canvas.DrawTextCentered(fmt.Sprintf("%.0f", data.GiftValue), cardX+cardW/2, statsY+30)
	canvas.SetFontSize(16)
	canvas.DrawSecondaryText("礼物(元)", cardX+cardW/2-25, statsY+60)

	// SC 统计
	canvas.SetFontSize(32)
	canvas.ctx.SetColor(hexColor("#FF6B6B"))
	canvas.DrawTextCentered(fmt.Sprintf("%.0f", data.SCValue), cardX+cardW*3/4, statsY+30)
	canvas.SetFontSize(16)
	canvas.DrawSecondaryText("SC(元)", cardX+cardW*3/4-20, statsY+60)

	// 大航海统计
	if data.GuardCount > 0 {
		guardY := statsY + statsSpacing + 20
		canvas.SetFontSize(20)
		canvas.ctx.SetColor(theme.TextColor)
		canvas.DrawTextCentered(fmt.Sprintf("🚢 新增大航海: %d", data.GuardCount), cardX+cardW/2, guardY)
	}

	return encodePNG(canvas.Image())
}

// loadImageFromURL 从 URL 加载图片
func loadImageFromURL(url string) (image.Image, error) {
	if url == "" {
		return nil, fmt.Errorf("empty URL")
	}

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("HTTP %d", resp.StatusCode)
	}

	// 基本内容校验，避免非图片或过大的响应
	if ct := resp.Header.Get("Content-Type"); ct != "" && !strings.HasPrefix(strings.ToLower(ct), "image/") {
		return nil, fmt.Errorf("unsupported content type: %s", ct)
	}
	if clen := resp.ContentLength; clen > 0 && clen > maxImageBytes {
		return nil, fmt.Errorf("image too large: %d bytes", clen)
	}

	reader := io.Reader(resp.Body)
	reader = io.LimitReader(reader, maxImageBytes)

	return decodeImage(reader)
}

// decodeImage 解码图片
func decodeImage(r io.Reader) (image.Image, error) {
	img, _, err := image.Decode(r)
	return img, err
}

// encodePNG 编码为 PNG
func encodePNG(img image.Image) ([]byte, error) {
	buf := new(bytes.Buffer)
	if err := png.Encode(buf, img); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
