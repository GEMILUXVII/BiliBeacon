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

// DrawLiveStartCard 绘制开播通知。
func DrawLiveStartCard(data *LiveCardData, theme *Theme) ([]byte, error) {
	return drawLiveCard(data, nil, theme)
}

// DrawLiveEndCard 绘制下播通知。
func DrawLiveEndCard(data *LiveEndCardData, theme *Theme) ([]byte, error) {
	return drawLiveCard(&data.LiveCardData, &data.Duration, theme)
}

func drawLiveCard(data *LiveCardData, duration *time.Duration, theme *Theme) ([]byte, error) {
	const width = 1000
	if theme == nil {
		theme = DefaultTheme
	}
	cover, _ := loadImageFromURL(data.CoverURL)
	coverH := 562.0
	if cover == nil {
		coverH = 140
	}

	pad := theme.CardMargin
	textX := pad + 110
	right := float64(width) - pad
	measure := NewCanvas(1, 1, theme)
	room := ""
	if data.RoomID > 0 {
		room = fmt.Sprint(data.RoomID)
		measure.useFont(assets.FontBold, 26)
		right -= max(82, measure.MeasureStringWidth(room)) + 56
	}
	measure.useFont(assets.FontBold, 35)
	title, name := strings.TrimSpace(data.Title), data.Name
	if title == "" {
		title, name = name, ""
	}
	textW := right - textX
	lines := measure.wrapLines(title, textW, 2)
	footerH := 164 + float64(max(0, len(lines)-1))*46
	c := NewCanvas(width, int(coverH+footerH), theme)
	c.ctx.SetColor(theme.CardColor)
	c.ctx.Clear()
	if cover != nil {
		c.DrawImageCover(cover, 0, 0, width, coverH)
		if duration != nil {
			c.ctx.SetColor(hexColorWithAlpha("#142E34", 102))
			c.ctx.DrawRectangle(0, 0, width, coverH)
			c.ctx.Fill()
		}
	} else {
		c.drawBroadcastHeader(coverH)
	}

	label := "直播中"
	c.useFont(assets.FontBold, 23)
	if duration != nil {
		label = "已下播"
	}
	statusY := 56.0
	if cover == nil {
		statusY = coverH / 2
	} else {
		ink := c.headerColor()
		c.ctx.SetColor(color.NRGBA{R: ink.R, G: ink.G, B: ink.B, A: 225})
		c.DrawRoundedRect(32, statusY-25, 140, 50, 9, true)
	}
	if duration != nil {
		c.ctx.SetColor(hexColor("#D7E5E3"))
		c.DrawRoundedRect(54, statusY-8, 16, 16, 3, true)
	} else {
		c.drawSignal(50, statusY, hexColor("#FF857C"))
	}
	c.ctx.SetColor(color.White)
	c.ctx.DrawString(label, 85, statusY+8)

	mid := coverH + footerH/2
	c.drawAvatar(data.FaceURL, pad, mid-44, 88)
	c.useFont(assets.FontNormal, 22)
	when := ""
	if duration != nil {
		when = "直播时长 " + formatLiveDuration(*duration)
	} else if !data.StartTime.IsZero() {
		when = data.StartTime.Format("01月02日  15:04")
	}
	// 先预留时间，再给分区和昵称分配剩余空间。
	const separator = "   ·   "
	available := textW - c.MeasureStringWidth(when)
	if when != "" {
		available -= c.MeasureStringWidth(separator)
	}
	var meta []string
	if name != "" && data.AreaName != "" {
		available -= c.MeasureStringWidth(separator)
	}
	area := c.fitText(data.AreaName, available)
	if name != "" {
		area = c.fitText(data.AreaName, available-100)
		meta = append(meta, c.fitText(name, available-c.MeasureStringWidth(area)))
	}
	if area != "" {
		meta = append(meta, area)
	}
	if when != "" {
		meta = append(meta, when)
	}
	titleY := coverH + 74
	if len(meta) == 0 {
		titleY += 22
	} else {
		c.DrawSecondaryText(strings.Join(meta, separator), textX, coverH+footerH-46)
	}
	c.useFont(assets.FontBold, 35)
	for i, line := range lines {
		c.DrawText(line, textX, titleY+float64(i)*46)
	}
	if room != "" {
		c.drawRule(right+28, mid-32, right+28, mid+32)
		c.useFont(assets.FontNormal, 19)
		c.DrawSecondaryText("房间号", width-pad-c.MeasureStringWidth("房间号"), mid-10)
		c.useFont(assets.FontBold, 26)
		c.DrawText(room, width-pad-c.MeasureStringWidth(room), mid+26)
	}
	return c.encodeCard()
}

func formatLiveDuration(d time.Duration) string {
	if d < time.Minute {
		return fmt.Sprintf("%d秒", max(0, int(d.Seconds())))
	}
	if d < time.Hour {
		return fmt.Sprintf("%d分钟", int(d.Minutes()))
	}
	return fmt.Sprintf("%d小时%02d分", int(d.Hours()), int(d.Minutes())%60)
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
