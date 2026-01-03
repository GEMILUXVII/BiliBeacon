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

// DrawLiveStartCard 绘制开播通知卡片 (完全模仿 bilibili-dynamic-mirai-plugin-tc 风格)
func DrawLiveStartCard(data *LiveCardData, theme *Theme) ([]byte, error) {
	if theme == nil {
		theme = DefaultTheme
	}

	// 卡片尺寸 (参照示例图片的比例)
	width := 700
	height := 580
	cardMargin := 16.0
	cardPadding := 20.0

	canvas := NewCanvas(width, height, theme)

	// 加载字体
	_ = canvas.LoadEmbeddedFontToCanvas(assets.FontNormal)

	// 1. 绘制渐变背景 (浅蓝到浅粉)
	canvas.DrawGradientBackground()

	// 2. 绘制主卡片 (白色圆角卡片)
	cardX := cardMargin
	cardY := cardMargin
	cardW := float64(width) - cardMargin*2
	cardH := float64(height) - cardMargin*2

	// 卡片阴影
	canvas.DrawSoftShadow(cardX, cardY, cardW, cardH, 16, 10)

	// 卡片背景
	canvas.ctx.SetColor(color.White)
	canvas.DrawRoundedRect(cardX, cardY, cardW, cardH, 16, true)

	// 内容区域
	contentX := cardX + cardPadding
	contentY := cardY + cardPadding

	// 3. 顶部 "直播" 徽章 (带 LIVE 图标)
	_ = canvas.LoadEmbeddedFontToCanvas(assets.FontBold)

	// 徽章背景 (浅紫色)
	badgeW := 85.0
	badgeH := 34.0
	canvas.ctx.SetColor(hexColor("#E8E4F8"))
	canvas.ctx.DrawRoundedRectangle(contentX, contentY, badgeW, badgeH, 8)
	canvas.ctx.Fill()

	// LIVE 图标 (三条竖线)
	iconSize := 18.0
	iconX := contentX + 12
	iconY := contentY + (badgeH-iconSize)/2
	canvas.DrawLiveIcon(iconX, iconY, iconSize, hexColor("#00CBFF"))

	// "直播" 文字
	canvas.SetFontSize(15)
	canvas.ctx.SetColor(hexColor("#6B5CE7"))
	canvas.ctx.DrawString("直播", iconX+22, contentY+badgeH/2+5)

	contentY += badgeH + 20

	// 4. 主播信息区域 (头像 + 标题 + 时间)
	faceImg, err := loadImageFromURL(data.FaceURL)
	if err != nil || faceImg == nil {
		faceImg, _ = assets.GetDefaultFace()
	}

	avatarSize := 70.0
	if faceImg != nil {
		canvas.DrawCircleImagePremium(faceImg, contentX, contentY, avatarSize)
	}

	// 文本区域
	textX := contentX + avatarSize + 18
	textY := contentY + 28

	// 标题 (大字粗体) - 直播间标题
	_ = canvas.LoadEmbeddedFontToCanvas(assets.FontBold)
	canvas.SetFontSize(24)
	canvas.ctx.SetColor(theme.TextColor)

	title := data.Title
	if title == "" {
		title = data.Name + " 开播了"
	}
	// 标题过长截断
	if len([]rune(title)) > 16 {
		title = string([]rune(title)[:16]) + "..."
	}
	canvas.ctx.DrawString(title, textX, textY)

	// 主播名 + 日期时间
	_ = canvas.LoadEmbeddedFontToCanvas(assets.FontNormal)
	canvas.SetFontSize(14)
	canvas.ctx.SetColor(theme.SecondaryTextColor)
	infoText := fmt.Sprintf("%s  %s", data.Name, data.StartTime.Format("2006年01月02日 15:04:05"))
	canvas.ctx.DrawString(infoText, textX, textY+28)

	contentY += avatarSize + 24

	// 5. 封面图片 (全宽，贴近卡片边缘)
	coverImg := loadCoverImage(data.CoverURL)

	// 封面区域：左右贴卡片边缘，底部贴边
	coverX := cardX
	coverY := contentY
	coverW := cardW
	coverH := cardY + cardH - coverY

	// 绘制封面 (底部圆角)
	canvas.ctx.Push()

	// 创建底部圆角的裁剪区域
	radius := 16.0
	canvas.ctx.MoveTo(coverX, coverY)
	canvas.ctx.LineTo(coverX+coverW, coverY)
	canvas.ctx.LineTo(coverX+coverW, coverY+coverH-radius)
	canvas.ctx.QuadraticTo(coverX+coverW, coverY+coverH, coverX+coverW-radius, coverY+coverH)
	canvas.ctx.LineTo(coverX+radius, coverY+coverH)
	canvas.ctx.QuadraticTo(coverX, coverY+coverH, coverX, coverY+coverH-radius)
	canvas.ctx.LineTo(coverX, coverY)
	canvas.ctx.ClosePath()
	canvas.ctx.Clip()

	// 绘制封面图片
	canvas.DrawImageCover(coverImg, coverX, coverY, coverW, coverH)

	canvas.ctx.Pop()

	return encodePNG(canvas.Image())
}

// loadCoverImage 加载封面，失败时返回占位图
func loadCoverImage(urlStr string) image.Image {
	if urlStr != "" {
		if img, err := loadImageFromURL(urlStr); err == nil && img != nil {
			return img
		}
	}
	// 生成简单渐变占位
	pl := image.NewRGBA(image.Rect(0, 0, 640, 360))
	start := hexColor("#d3edfa").(color.RGBA)
	end := hexColor("#fde8ed").(color.RGBA)
	for y := 0; y < pl.Bounds().Dy(); y++ {
		alpha := float64(y) / float64(pl.Bounds().Dy()-1)
		r := uint8(float64(start.R)*(1-alpha) + float64(end.R)*alpha)
		g := uint8(float64(start.G)*(1-alpha) + float64(end.G)*alpha)
		b := uint8(float64(start.B)*(1-alpha) + float64(end.B)*alpha)
		for x := 0; x < pl.Bounds().Dx(); x++ {
			pl.Set(x, y, color.RGBA{R: r, G: g, B: b, A: 255})
		}
	}
	return pl
}

// DrawLiveEndCard 绘制下播总结卡片 (Premium 版本)
func DrawLiveEndCard(data *LiveEndCardData, theme *Theme) ([]byte, error) {
	if theme == nil {
		theme = DefaultTheme
	}

	// 卡片尺寸
	width := 780
	height := 520
	cardMargin := 24.0
	cardPadding := 26.0

	canvas := NewCanvas(width, height, theme)

	// 加载字体
	_ = canvas.LoadEmbeddedFontToCanvas(assets.FontNormal)

	// 1. 绘制渐变背景
	canvas.DrawGradientBackground()

	// 2. 绘制高级卡片
	cardX := cardMargin
	cardY := cardMargin
	cardW := float64(width) - cardMargin*2
	cardH := float64(height) - cardMargin*2
	canvas.DrawCardPremium(cardX, cardY, cardW, cardH, true)

	// 内容起始位置
	contentX := cardX + cardPadding
	contentY := cardY + cardPadding + 6

	// 3. 顶部徽标行
	_ = canvas.LoadEmbeddedFontToCanvas(assets.FontBold)

	// 直播结束徽标 (灰色渐变)
	canvas.DrawGradientBadge("📺 直播结束", contentX, contentY, []color.Color{
		hexColor("#9e9e9e"),
		hexColor("#bdbdbd"),
	})

	// 房间号徽标 - 右侧
	canvas.DrawGradientBadge(fmt.Sprintf("NO. %d", data.RoomID), cardX+cardW-cardPadding-100, contentY, []color.Color{
		hexColor("#21a1e7"),
		hexColor("#48c7f0"),
	})

	contentY += 44

	// 4. 主播信息行 (居中布局)
	centerX := cardX + cardW/2

	// 头像
	faceImg, err := loadImageFromURL(data.FaceURL)
	if err != nil || faceImg == nil {
		faceImg, _ = assets.GetDefaultFace()
	}
	avatarSize := 76.0
	if faceImg != nil {
		canvas.DrawCircleImagePremium(faceImg, centerX-avatarSize/2, contentY, avatarSize)
	}

	contentY += avatarSize + 12

	// 主播名
	_ = canvas.LoadEmbeddedFontToCanvas(assets.FontBold)
	canvas.SetFontSize(24)
	canvas.ctx.SetColor(theme.TextColor)
	canvas.ctx.DrawStringAnchored(data.Name, centerX, contentY, 0.5, 0.5)

	contentY += 28

	// 标题
	_ = canvas.LoadEmbeddedFontToCanvas(assets.FontNormal)
	canvas.SetFontSize(16)
	canvas.ctx.SetColor(theme.SecondaryTextColor)
	titleText := data.Title
	if len([]rune(titleText)) > 30 {
		titleText = string([]rune(titleText)[:30]) + "..."
	}
	canvas.ctx.DrawStringAnchored(titleText, centerX, contentY, 0.5, 0.5)

	contentY += 30

	// 5. 数据面板
	panelW := cardW - cardPadding*2
	panelH := 200.0
	panelX := contentX
	panelY := contentY

	// 面板背景 (半透明)
	canvas.ctx.SetColor(color.RGBA{0, 0, 0, 25})
	canvas.DrawRoundedRect(panelX, panelY, panelW, panelH, 18, true)

	// 时长标签
	_ = canvas.LoadEmbeddedFontToCanvas(assets.FontNormal)
	canvas.SetFontSize(14)
	canvas.ctx.SetColor(theme.SecondaryTextColor)
	canvas.ctx.DrawStringAnchored("本次直播时长", centerX, panelY+30, 0.5, 0.5)

	// 时长数值 (大号金色)
	_ = canvas.LoadEmbeddedFontToCanvas(assets.FontBold)
	canvas.SetFontSize(42)
	canvas.ctx.SetColor(hexColor("#ffb300"))
	hours := int(data.Duration.Hours())
	minutes := int(data.Duration.Minutes()) % 60
	seconds := int(data.Duration.Seconds()) % 60
	timeStr := fmt.Sprintf("%02d:%02d:%02d", hours, minutes, seconds)
	canvas.ctx.DrawStringAnchored(timeStr, centerX, panelY+70, 0.5, 0.5)

	// 分隔线
	lineY := panelY + 100
	canvas.ctx.SetColor(color.RGBA{0, 0, 0, 30})
	canvas.ctx.SetLineWidth(1)
	canvas.ctx.DrawLine(panelX+20, lineY, panelX+panelW-20, lineY)
	canvas.ctx.Stroke()

	// 统计数据 (4列)
	statsY := lineY + 55
	type statItem struct {
		label string
		val   string
		color string
	}

	stats := []statItem{
		{"弹幕数", fmt.Sprintf("%d", data.DanmakuCount), "#4FC3F7"},
		{"礼物(元)", fmt.Sprintf("%.0f", data.GiftValue), "#FF8A65"},
		{"SC(元)", fmt.Sprintf("%.0f", data.SCValue), "#FFD54F"},
		{"新增舰长", fmt.Sprintf("%d", data.GuardCount), "#9575CD"},
	}

	colW := panelW / 4

	for i, item := range stats {
		itemCenterX := panelX + colW*float64(i) + colW/2

		// 数值
		_ = canvas.LoadEmbeddedFontToCanvas(assets.FontBold)
		canvas.SetFontSize(26)
		canvas.ctx.SetColor(hexColor(item.color))
		canvas.ctx.DrawStringAnchored(item.val, itemCenterX, statsY, 0.5, 0.5)

		// 标签
		_ = canvas.LoadEmbeddedFontToCanvas(assets.FontNormal)
		canvas.SetFontSize(13)
		canvas.ctx.SetColor(theme.SecondaryTextColor)
		canvas.ctx.DrawStringAnchored(item.label, itemCenterX, statsY+26, 0.5, 0.5)
	}

	// 6. 底部信息
	_ = canvas.LoadEmbeddedFontToCanvas(assets.FontNormal)
	canvas.SetFontSize(12)
	canvas.ctx.SetColor(hexColor("#7e8696"))
	footerY := cardY + cardH - cardPadding
	canvas.ctx.DrawString(fmt.Sprintf("UID: %d", data.UID), contentX, footerY)
	canvas.ctx.DrawStringAnchored(fmt.Sprintf("Room: %d", data.RoomID), cardX+cardW-cardPadding, footerY, 1, 0)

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
