package draw

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/GEMILUXVII/BiliBeacon/assets"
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
	height := 450

	canvas := NewCanvas(width, height, theme)

	// 加载嵌入字体
	if err := canvas.LoadEmbeddedFontToCanvas(assets.FontNormal); err != nil {
		// fallback
	}

	// 1. 准备背景
	var coverImg image.Image
	if data.CoverURL != "" {
		img, err := loadImageFromURL(data.CoverURL)
		if err == nil && img != nil {
			coverImg = img
		}
	}

	if coverImg != nil {
		// 使用模糊封面作为背景
		blurred := canvas.BlurImage(coverImg, 50)
		canvas.DrawImageCover(blurred, 0, 0, float64(width), float64(height))
		canvas.DrawDimOverlay(0.5) // 50% 黑色遮罩
	} else {
		// 无封面时使用渐变背景
		canvas.DrawGradientBackground()
	}

	// 2. 顶部信息栏 (Avatar, Name, LIVE Badge)
	topY := 30.0
	padding := theme.CardPadding

	// 头像
	faceImg, err := loadImageFromURL(data.FaceURL)
	if err != nil || faceImg == nil {
		faceImg, _ = assets.GetDefaultFace()
	}
	if faceImg != nil {
		canvas.DrawCircleImage(faceImg, padding, topY, 70)
	}

	// 主播名 & 认证
	nameX := padding + 85.0
	nameY := topY + 25.0

	canvas.SetFontSize(24)
	if err := canvas.LoadEmbeddedFontToCanvas(assets.FontBold); err == nil {
		// Use Bold for Name
	}
	canvas.ctx.SetColor(color.White) // 背景较暗，使用白色文字
	canvas.ctx.DrawString(data.Name, nameX, nameY)

	// 恢复普通字体
	canvas.LoadEmbeddedFontToCanvas(assets.FontNormal)

	// 认证图标
	nameW, _ := canvas.MeasureString(data.Name)
	iconX := nameX + nameW + 10
	if data.Official >= 0 {
		if icon, err := assets.GetOfficialIcon(data.Official); err == nil {
			canvas.DrawImageFit(icon, iconX, nameY-20, 20, 20)
			iconX += 26
		}
	}
	if data.IsVIP {
		_ = canvas.DrawIconScaled(assets.IconVIP, iconX, nameY-20, 20)
	}

	// LIVE 标记 (右上角)
	canvas.DrawBadge("LIVE", float64(width)-padding-80, topY+10, hexColor("#FF4D4D"))

	// 3. 中间: 封面大图 (Featured Image)
	if coverImg != nil {
		// 16:9 ratio
		// width = 400?
		featW := 400.0
		featH := featW * 9 / 16
		featX := (float64(width) - featW) / 2
		featY := topY + 80

		canvas.DrawImageWithShadow(coverImg, featX, featY, featW, featH, 10, 20, 5)
	} else {
		// 只有文字时的布局调整?
		// 暂时保持空缺或显示 Logo?
	}

	// 4. 底部: 标题和信息
	canvas.ctx.SetColor(color.White)

	// 标题
	titleY := 340.0
	if coverImg == nil {
		titleY = 200.0 // 无封面居中
	}

	canvas.LoadEmbeddedFontToCanvas(assets.FontBold)
	canvas.SetFontSize(26)
	canvas.DrawTextCentered(data.Title, float64(width)/2, titleY)

	// 分区 & 时间
	canvas.LoadEmbeddedFontToCanvas(assets.FontNormal)
	canvas.SetFontSize(18)
	canvas.ctx.SetColor(hexColor("#DDDDDD")) // 稍灰

	timeStr := data.StartTime.Format("01-02 15:04")
	metaInfo := fmt.Sprintf("%s · %s", data.AreaName, timeStr)
	canvas.DrawTextCentered(metaInfo, float64(width)/2, titleY+35)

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

	// 加载嵌入字体
	if err := canvas.LoadEmbeddedFontToCanvas(assets.FontNormal); err != nil {
		// fallback
	}

	// 1. 背景处理 (模糊封面)
	var coverImg image.Image
	if data.CoverURL != "" {
		img, err := loadImageFromURL(data.CoverURL)
		if err == nil && img != nil {
			coverImg = img
		}
	}

	if coverImg != nil {
		// blurred := canvas.BlurImage(coverImg, 60)
		canvas.DrawImageCover(coverImg, 0, 0, float64(width), float64(height))
		canvas.DrawDimOverlay(0.6)
	} else {
		canvas.DrawGradientBackground()
	}

	// 2. 头部信息 (居中)
	centerX := float64(width) / 2
	topY := 40.0

	// 头像
	faceImg, err := loadImageFromURL(data.FaceURL)
	if err != nil || faceImg == nil {
		faceImg, _ = assets.GetDefaultFace()
	}
	if faceImg != nil {
		// 稍微大一点的头像 + 边框
		canvas.ctx.SetColor(color.White)
		canvas.ctx.DrawCircle(centerX, topY+40, 42)
		canvas.ctx.Fill()
		canvas.DrawCircleImage(faceImg, centerX-40, topY, 80)
	}

	// 主播名称
	canvas.ctx.SetColor(color.White)
	canvas.LoadEmbeddedFontToCanvas(assets.FontBold)
	canvas.SetFontSize(28)
	canvas.DrawTextCentered(data.Name, centerX, topY+100)

	// "直播结束"
	canvas.LoadEmbeddedFontToCanvas(assets.FontNormal)
	canvas.SetFontSize(18)
	canvas.ctx.SetColor(hexColor("#EEEEEE"))
	canvas.DrawTextCentered("直播已结束", centerX, topY+130)

	// 3. 数据容器面板
	panelY := topY + 160
	panelH := 260.0
	panelW := 700.0
	panelX := (float64(width) - panelW) / 2

	canvas.ctx.SetColor(color.RGBA{0, 0, 0, 80}) // 半透明黑底
	canvas.DrawRoundedRect(panelX, panelY, panelW, panelH, 20, true)

	// 标题 (截断)
	titleY := panelY + 40
	canvas.LoadEmbeddedFontToCanvas(assets.FontBold)
	canvas.SetFontSize(22)
	canvas.ctx.SetColor(color.White)
	canvas.DrawTextCentered(data.Title, centerX, titleY)

	// 直播时长
	canvas.LoadEmbeddedFontToCanvas(assets.FontNormal) // Ensure normal font
	canvas.SetFontSize(14)
	canvas.ctx.SetColor(hexColor("#DDDDDD"))
	canvas.DrawTextCentered("本次直播时长", centerX, titleY+35)

	canvas.SetFontSize(48)
	canvas.ctx.SetColor(hexColor("#FFD700")) // 金色时间
	hours := int(data.Duration.Hours())
	minutes := int(data.Duration.Minutes()) % 60
	seconds := int(data.Duration.Seconds()) % 60
	timeStr := fmt.Sprintf("%02d:%02d:%02d", hours, minutes, seconds)
	canvas.DrawTextCentered(timeStr, centerX, titleY+80)

	// 分隔线
	lineY := titleY + 110
	canvas.ctx.SetColor(color.RGBA{255, 255, 255, 50})
	canvas.ctx.DrawLine(panelX+20, lineY, panelX+panelW-20, lineY)
	canvas.ctx.Stroke()

	// 4. 统计数据 (Grid)
	statsY := lineY + 50

	// 定义统计项
	type statItem struct {
		label string
		val   string
		emoji string
		color string
	}

	stats := []statItem{
		{"弹幕数", fmt.Sprintf("%d", data.DanmakuCount), "💬", "#4FC3F7"},
		{"礼物(元)", fmt.Sprintf("%.0f", data.GiftValue), "🎁", "#FF8A65"},
		{"SC(元)", fmt.Sprintf("%.0f", data.SCValue), "¥", "#FFD54F"},
		{"新增舰长", fmt.Sprintf("%d", data.GuardCount), "⚓", "#9575CD"},
	}

	colW := panelW / 4

	for i, item := range stats {
		itemCenterX := panelX + colW*float64(i) + colW/2

		// Emoji / Icon
		// 尝试加载 Emoji 字体绘制图标
		// canvas.LoadEmbeddedFontToCanvas(assets.FontEmoji)
		canvas.LoadEmbeddedFontToCanvas(assets.FontNormal)
		canvas.SetFontSize(24)
		canvas.ctx.SetColor(color.White) // Emoji color usually ignored if bitmap, or white if vector
		canvas.DrawTextCentered(item.emoji, itemCenterX, statsY-30)

		// Value
		canvas.LoadEmbeddedFontToCanvas(assets.FontBold)
		canvas.SetFontSize(24)
		canvas.ctx.SetColor(hexColor(item.color))
		canvas.DrawTextCentered(item.val, itemCenterX, statsY+5)

		// Label
		canvas.LoadEmbeddedFontToCanvas(assets.FontNormal)
		canvas.SetFontSize(14)
		canvas.ctx.SetColor(hexColor("#CCCCCC"))
		canvas.DrawTextCentered(item.label, itemCenterX, statsY+30)
	}

	return encodePNG(canvas.Image())
}

// loadImageFromURL 从 URL 加载图片
func loadImageFromURL(urlStr string) (image.Image, error) {
	if urlStr == "" {
		return nil, fmt.Errorf("empty URL")
	}

	parsed, err := url.Parse(urlStr)
	if err != nil {
		return nil, fmt.Errorf("invalid URL: %w", err)
	}
	if parsed.Scheme != "http" && parsed.Scheme != "https" {
		return nil, fmt.Errorf("unsupported scheme: %s", parsed.Scheme)
	}
	host := parsed.Hostname()
	if host == "" {
		return nil, fmt.Errorf("empty host")
	}
	if err := rejectPrivateHost(host); err != nil {
		return nil, err
	}

	client := &http.Client{
		Timeout: 10 * time.Second,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}
	resp, err := client.Get(urlStr)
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

// rejectPrivateHost 防止访问内网/本机地址，降低 SSRF 风险。
func rejectPrivateHost(host string) error {
	if ip := net.ParseIP(host); ip != nil {
		if isPrivateIP(ip) {
			return fmt.Errorf("blocked private address")
		}
		return nil
	}

	// 域名需要解析所有 IP 并校验
	ips, err := net.LookupIP(host)
	if err != nil {
		return fmt.Errorf("resolve host failed: %w", err)
	}
	for _, ip := range ips {
		if isPrivateIP(ip) {
			return fmt.Errorf("blocked private address")
		}
	}
	return nil
}

func isPrivateIP(ip net.IP) bool {
	if ip == nil {
		return true
	}
	return ip.IsPrivate() || ip.IsLoopback() || ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast()
}

// encodePNG 编码为 PNG
func encodePNG(img image.Image) ([]byte, error) {
	buf := new(bytes.Buffer)
	if err := png.Encode(buf, img); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
