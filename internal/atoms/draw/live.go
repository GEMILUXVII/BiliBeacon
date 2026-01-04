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

	// 尺寸配置 (高清版本)
	width := 1000
	cardMargin := 28.0
	cardPadding := 32.0
	cardArc := 20.0
	badgeHeight := 42.0
	badgeArc := 10.0

	// 头像区域高度
	avatarAreaH := 120.0
	// 封面高度 (16:9)
	coverW := float64(width) - cardMargin*2
	coverH := coverW * 9 / 16

	// 总卡片高度
	cardH := avatarAreaH + coverH
	height := int(badgeHeight + cardH + cardMargin*2)

	canvas := NewCanvas(width, height, theme)
	_ = canvas.LoadEmbeddedFontToCanvas(assets.FontNormal)

	// 1. 渐变背景
	canvas.DrawGradientBackground()

	// 卡片位置
	cardX := cardMargin
	cardY := cardMargin + badgeHeight // 徽章高度 + 间距
	cardW := float64(width) - cardMargin*2

	// 2. 先绘制卡片主体（带阴影）
	canvas.DrawSoftShadow(cardX, cardY, cardW, cardH, cardArc, 12)
	canvas.ctx.SetColor(color.White)
	canvas.DrawRoundedRect(cardX, cardY, cardW, cardH, cardArc, true)

	// 3. 左上角徽章 (与卡片顶部对齐)
	_ = canvas.LoadEmbeddedFontToCanvas(assets.FontBold)
	canvas.SetFontSize(18) // 高清版本

	badgeText := "直播"
	textW, _ := canvas.ctx.MeasureString(badgeText)
	iconSize := 22 // 高清版本
	badgePadW := 18.0
	leftBadgeW := float64(iconSize) + textW + badgePadW*2.5

	leftBadgeX := cardX
	leftBadgeY := cardY - badgeHeight

	// 徽章只有顶部圆角
	canvas.ctx.SetColor(hexColor("#E8DEF8"))
	canvas.ctx.DrawRoundedRectangle(leftBadgeX, leftBadgeY, leftBadgeW, badgeHeight+cardArc, badgeArc)
	canvas.ctx.Fill()
	// 覆盖底部使其与卡片融合
	canvas.ctx.SetColor(color.White)
	canvas.ctx.DrawRectangle(leftBadgeX, cardY, leftBadgeW, cardArc)
	canvas.ctx.Fill()
	// 重绘徽章顶部
	canvas.ctx.SetColor(hexColor("#E8DEF8"))
	canvas.ctx.DrawRoundedRectangle(leftBadgeX, leftBadgeY, leftBadgeW, badgeHeight, badgeArc)
	canvas.ctx.Fill()

	// LIVE SVG 图标
	iconX := leftBadgeX + badgePadW
	iconY := leftBadgeY + (badgeHeight-float64(iconSize))/2
	if liveIcon, err := assets.GetLiveIcon(iconSize); err == nil {
		canvas.DrawImageFit(liveIcon, iconX, iconY, float64(iconSize), float64(iconSize))
	} else {
		canvas.DrawLiveIcon(iconX, iconY, float64(iconSize), hexColor("#00CBFF"))
	}

	// 徽章文字
	canvas.ctx.SetColor(hexColor("#6750A4"))
	canvas.ctx.DrawString(badgeText, iconX+float64(iconSize)+8, leftBadgeY+badgeHeight/2+6)

	// 4. 右上角徽章 (房间号)
	roomText := fmt.Sprintf("%d", data.RoomID)
	roomTextW, _ := canvas.ctx.MeasureString(roomText)
	rightBadgeW := roomTextW + badgePadW*2
	rightBadgeX := cardX + cardW - rightBadgeW
	rightBadgeY := cardY - badgeHeight

	// 徽章只有顶部圆角
	canvas.ctx.SetColor(hexColor("#48C7F0"))
	canvas.ctx.DrawRoundedRectangle(rightBadgeX, rightBadgeY, rightBadgeW, badgeHeight+cardArc, badgeArc)
	canvas.ctx.Fill()
	// 覆盖底部
	canvas.ctx.SetColor(color.White)
	canvas.ctx.DrawRectangle(rightBadgeX, cardY, rightBadgeW, cardArc)
	canvas.ctx.Fill()
	// 重绘徽章顶部
	canvas.ctx.SetColor(hexColor("#48C7F0"))
	canvas.ctx.DrawRoundedRectangle(rightBadgeX, rightBadgeY, rightBadgeW, badgeHeight, badgeArc)
	canvas.ctx.Fill()

	// 房间号文字
	canvas.ctx.SetColor(color.White)
	canvas.ctx.DrawStringAnchored(roomText, rightBadgeX+rightBadgeW/2, rightBadgeY+badgeHeight/2, 0.5, 0.35)

	// 5. 头像区域 - 垂直居中于 avatarAreaH
	contentX := cardX + cardPadding

	// 头像大小
	avatarSize := 76.0 // 高清版本

	// 计算头像在 avatarAreaH 中垂直居中的位置
	avatarY := cardY + (avatarAreaH-avatarSize)/2

	faceImg, err := loadImageFromURL(data.FaceURL)
	if err != nil || faceImg == nil {
		faceImg, _ = assets.GetDefaultFace()
	}

	if faceImg != nil {
		canvas.DrawCircleImageSimple(faceImg, contentX, avatarY, avatarSize)
	}

	// 标题和时间 - 垂直居中于头像
	textX := contentX + avatarSize + 20

	// 计算文字区域垂直居中位置
	// 两行文字：标题(26px) + 间距(10px) + 信息(16px) ≈ 52px
	textBlockH := 26.0 + 10.0 + 16.0
	textStartY := avatarY + (avatarSize-textBlockH)/2

	// 标题
	_ = canvas.LoadEmbeddedFontToCanvas(assets.FontBold)
	canvas.SetFontSize(26)
	canvas.ctx.SetColor(theme.TextColor)

	title := data.Title
	if title == "" {
		title = data.Name + " 开播了"
	}
	if len([]rune(title)) > 22 {
		title = string([]rune(title)[:22]) + "..."
	}
	titleY := textStartY + 26 // 基线位置
	canvas.ctx.DrawString(title, textX, titleY)

	// 主播名+时间
	_ = canvas.LoadEmbeddedFontToCanvas(assets.FontNormal)
	canvas.SetFontSize(16)
	canvas.ctx.SetColor(theme.SecondaryTextColor)
	infoText := fmt.Sprintf("%s  %s", data.Name, data.StartTime.Format("2006年01月02日 15:04:05"))
	canvas.ctx.DrawString(infoText, textX, titleY+26)

	// 6. 封面区域 (全宽，底部圆角)
	coverImg := loadCoverImage(data.CoverURL)
	coverX := cardX
	coverY := cardY + avatarAreaH
	actualCoverH := cardH - avatarAreaH

	// 绘制封面 (底部圆角)
	canvas.ctx.Push()
	canvas.ctx.MoveTo(coverX, coverY)
	canvas.ctx.LineTo(coverX+coverW, coverY)
	canvas.ctx.LineTo(coverX+coverW, coverY+actualCoverH-cardArc)
	canvas.ctx.QuadraticTo(coverX+coverW, coverY+actualCoverH, coverX+coverW-cardArc, coverY+actualCoverH)
	canvas.ctx.LineTo(coverX+cardArc, coverY+actualCoverH)
	canvas.ctx.QuadraticTo(coverX, coverY+actualCoverH, coverX, coverY+actualCoverH-cardArc)
	canvas.ctx.LineTo(coverX, coverY)
	canvas.ctx.ClosePath()
	canvas.ctx.Clip()

	canvas.DrawImageCover(coverImg, coverX, coverY, coverW, actualCoverH)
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

// DrawLiveEndCard 绘制下播总结卡片 (StarBot 风格长图)
func DrawLiveEndCard(data *LiveEndCardData, theme *Theme) ([]byte, error) {
	if theme == nil {
		theme = DefaultTheme
	}

	// 尺寸配置 (HD 版本)
	width := 1000
	cardMargin := 28.0
	cardPadding := 32.0
	cardArc := 20.0
	badgeHeight := 42.0
	badgeArc := 10.0

	// 各区域高度
	avatarAreaH := 120.0
	durationAreaH := 140.0
	statsAreaH := 120.0
	footerH := 50.0

	// 总卡片高度
	cardH := avatarAreaH + durationAreaH + statsAreaH + footerH
	height := int(badgeHeight + cardH + cardMargin*2)

	canvas := NewCanvas(width, height, theme)
	_ = canvas.LoadEmbeddedFontToCanvas(assets.FontNormal)

	// 1. 渐变背景
	canvas.DrawGradientBackground()

	// 卡片位置
	cardX := cardMargin
	cardY := cardMargin + badgeHeight
	cardW := float64(width) - cardMargin*2

	// 2. 先绘制卡片主体
	canvas.DrawSoftShadow(cardX, cardY, cardW, cardH, cardArc, 12)
	canvas.ctx.SetColor(color.White)
	canvas.DrawRoundedRect(cardX, cardY, cardW, cardH, cardArc, true)

	// 3. 左上角徽章 (下播 - 灰色)
	_ = canvas.LoadEmbeddedFontToCanvas(assets.FontBold)
	canvas.SetFontSize(18)

	badgeText := "下播"
	textW, _ := canvas.ctx.MeasureString(badgeText)
	iconSize := 22
	badgePadW := 18.0
	leftBadgeW := float64(iconSize) + textW + badgePadW*2.5

	leftBadgeX := cardX
	leftBadgeY := cardY - badgeHeight

	// 灰色徽章背景
	canvas.ctx.SetColor(hexColor("#E0E0E0"))
	canvas.ctx.DrawRoundedRectangle(leftBadgeX, leftBadgeY, leftBadgeW, badgeHeight+cardArc, badgeArc)
	canvas.ctx.Fill()
	canvas.ctx.SetColor(color.White)
	canvas.ctx.DrawRectangle(leftBadgeX, cardY, leftBadgeW, cardArc)
	canvas.ctx.Fill()
	canvas.ctx.SetColor(hexColor("#E0E0E0"))
	canvas.ctx.DrawRoundedRectangle(leftBadgeX, leftBadgeY, leftBadgeW, badgeHeight, badgeArc)
	canvas.ctx.Fill()

	// 下播图标 (简单圆形)
	iconX := leftBadgeX + badgePadW
	iconY := leftBadgeY + (badgeHeight-float64(iconSize))/2
	canvas.ctx.SetColor(hexColor("#9E9E9E"))
	canvas.ctx.DrawCircle(iconX+float64(iconSize)/2, iconY+float64(iconSize)/2, float64(iconSize)/2-2)
	canvas.ctx.Fill()
	// 中心方形 (停止符号)
	canvas.ctx.SetColor(color.White)
	rectSize := float64(iconSize) / 3
	canvas.ctx.DrawRectangle(iconX+float64(iconSize)/2-rectSize/2, iconY+float64(iconSize)/2-rectSize/2, rectSize, rectSize)
	canvas.ctx.Fill()

	// 徽章文字
	canvas.ctx.SetColor(hexColor("#616161"))
	canvas.ctx.DrawString(badgeText, iconX+float64(iconSize)+8, leftBadgeY+badgeHeight/2+6)

	// 4. 右上角徽章 (房间号)
	roomText := fmt.Sprintf("%d", data.RoomID)
	roomTextW, _ := canvas.ctx.MeasureString(roomText)
	rightBadgeW := roomTextW + badgePadW*2
	rightBadgeX := cardX + cardW - rightBadgeW
	rightBadgeY := cardY - badgeHeight

	canvas.ctx.SetColor(hexColor("#48C7F0"))
	canvas.ctx.DrawRoundedRectangle(rightBadgeX, rightBadgeY, rightBadgeW, badgeHeight+cardArc, badgeArc)
	canvas.ctx.Fill()
	canvas.ctx.SetColor(color.White)
	canvas.ctx.DrawRectangle(rightBadgeX, cardY, rightBadgeW, cardArc)
	canvas.ctx.Fill()
	canvas.ctx.SetColor(hexColor("#48C7F0"))
	canvas.ctx.DrawRoundedRectangle(rightBadgeX, rightBadgeY, rightBadgeW, badgeHeight, badgeArc)
	canvas.ctx.Fill()

	canvas.ctx.SetColor(color.White)
	canvas.ctx.DrawStringAnchored(roomText, rightBadgeX+rightBadgeW/2, rightBadgeY+badgeHeight/2, 0.5, 0.35)

	// 5. 头像区域 (与开播卡片一致)
	contentX := cardX + cardPadding
	avatarSize := 76.0
	avatarY := cardY + (avatarAreaH-avatarSize)/2

	faceImg, err := loadImageFromURL(data.FaceURL)
	if err != nil || faceImg == nil {
		faceImg, _ = assets.GetDefaultFace()
	}

	if faceImg != nil {
		canvas.DrawCircleImageSimple(faceImg, contentX, avatarY, avatarSize)
	}

	// 标题和时间
	textX := contentX + avatarSize + 20
	textBlockH := 26.0 + 10.0 + 16.0
	textStartY := avatarY + (avatarSize-textBlockH)/2

	_ = canvas.LoadEmbeddedFontToCanvas(assets.FontBold)
	canvas.SetFontSize(26)
	canvas.ctx.SetColor(theme.TextColor)

	title := data.Title
	if title == "" {
		title = data.Name + " 的直播"
	}
	if len([]rune(title)) > 22 {
		title = string([]rune(title)[:22]) + "..."
	}
	titleY := textStartY + 26
	canvas.ctx.DrawString(title, textX, titleY)

	_ = canvas.LoadEmbeddedFontToCanvas(assets.FontNormal)
	canvas.SetFontSize(16)
	canvas.ctx.SetColor(theme.SecondaryTextColor)
	infoText := fmt.Sprintf("%s  %s", data.Name, data.StartTime.Format("2006年01月02日 15:04:05"))
	canvas.ctx.DrawString(infoText, textX, titleY+26)

	// 6. 时长区域
	centerX := cardX + cardW/2
	durationY := cardY + avatarAreaH

	// 时长标签
	_ = canvas.LoadEmbeddedFontToCanvas(assets.FontNormal)
	canvas.SetFontSize(16)
	canvas.ctx.SetColor(theme.SecondaryTextColor)
	canvas.ctx.DrawStringAnchored("本次直播时长", centerX, durationY+30, 0.5, 0.5)

	// 时长数值 (大号金色)
	_ = canvas.LoadEmbeddedFontToCanvas(assets.FontBold)
	canvas.SetFontSize(52)
	canvas.ctx.SetColor(hexColor("#FFB300"))
	hours := int(data.Duration.Hours())
	minutes := int(data.Duration.Minutes()) % 60
	seconds := int(data.Duration.Seconds()) % 60
	timeStr := fmt.Sprintf("%02d:%02d:%02d", hours, minutes, seconds)
	canvas.ctx.DrawStringAnchored(timeStr, centerX, durationY+85, 0.5, 0.5)

	// 7. 统计区域 (4列)
	statsY := durationY + durationAreaH

	// 分隔线
	canvas.ctx.SetColor(hexColor("#E0E0E0"))
	canvas.ctx.SetLineWidth(1)
	canvas.ctx.DrawLine(contentX, statsY, cardX+cardW-cardPadding, statsY)
	canvas.ctx.Stroke()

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

	panelW := cardW - cardPadding*2
	colW := panelW / 4
	statsCenterY := statsY + statsAreaH/2

	for i, item := range stats {
		itemCenterX := contentX + colW*float64(i) + colW/2

		// 数值
		_ = canvas.LoadEmbeddedFontToCanvas(assets.FontBold)
		canvas.SetFontSize(32)
		canvas.ctx.SetColor(hexColor(item.color))
		canvas.ctx.DrawStringAnchored(item.val, itemCenterX, statsCenterY-10, 0.5, 0.5)

		// 标签
		_ = canvas.LoadEmbeddedFontToCanvas(assets.FontNormal)
		canvas.SetFontSize(14)
		canvas.ctx.SetColor(theme.SecondaryTextColor)
		canvas.ctx.DrawStringAnchored(item.label, itemCenterX, statsCenterY+25, 0.5, 0.5)
	}

	// 8. 底部版权
	_ = canvas.LoadEmbeddedFontToCanvas(assets.FontNormal)
	canvas.SetFontSize(12)
	canvas.ctx.SetColor(hexColor("#BDBDBD"))
	footerY := cardY + cardH - 20
	canvas.ctx.DrawStringAnchored("Powered by BiliBeacon", centerX, footerY, 0.5, 0.5)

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
