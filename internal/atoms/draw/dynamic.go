package draw

import (
	"fmt"
	"image"
	"math"
	"strings"
	"time"

	"github.com/GEMILUXVII/BiliBeacon/assets"
)

// DynamicCardData 动态卡片数据
type DynamicCardData struct {
	// 用户信息
	UID     int64
	Name    string
	FaceURL string
	// 认证信息
	Official int  // -1无 0个人 1机构
	IsVIP    bool // 大会员
	// 动态信息
	DynamicID   string
	DynamicType string // 视频/图文/文字/转发等
	Content     string
	Images      []string // 图片 URL 列表
	Timestamp   time.Time
	// 视频信息 (如果是视频动态)
	VideoTitle    string
	VideoCover    string
	VideoDuration int // 秒
	VideoPlay     int
	VideoDanmaku  int
	Major         *MajorContent
	// 转发的原动态 (如果是转发动态)
	OrigDynamic *DynamicCardData
}

// DrawDynamicCard 绘制正文和至多一层原动态。
func DrawDynamicCard(data *DynamicCardData, theme *Theme) ([]byte, error) {
	if theme == nil {
		theme = DefaultTheme
	}
	const width = 1000
	margin := theme.CardMargin
	w := width - 2*margin
	main := layoutPost(data, w, false)
	h := margin*2 + main.height
	const inset = 28
	var quoted postLayout
	if data.OrigDynamic != nil {
		quoted = layoutPost(data.OrigDynamic, w-2*inset, true)
		h += 28 + quoted.height + 2*inset
	}
	c := NewCanvas(width, int(math.Ceil(h)), theme)
	c.ctx.SetColor(theme.CardColor)
	c.ctx.Clear()
	main.draw(c, margin, margin)
	if data.OrigDynamic != nil {
		y := margin + main.height + 28
		c.ctx.SetColor(theme.BackgroundColor)
		c.DrawRoundedRect(margin, y, w, quoted.height+2*inset, theme.BorderRadius, true)
		quoted.draw(c, margin+inset, y+inset)
	}
	return c.encodeCard()
}

type postLayout struct {
	data                              *DynamicCardData
	nested                            bool
	width, height                     float64
	avatar, fontSize, lineHeight, gap float64
	lines                             []string
	media                             *MajorContent
	mediaHeight                       float64
	single                            image.Image
}

func layoutPost(data *DynamicCardData, width float64, nested bool) postLayout {
	p := postLayout{data: data, nested: nested, width: width, avatar: 78, fontSize: 28, lineHeight: 44, gap: 26}
	limit := 15
	if nested {
		p.avatar, p.fontSize, p.lineHeight, p.gap = 58, 24, 38, 20
		limit = 6
	}
	measure := NewCanvas(1, 1, nil)
	measure.useFont(assets.FontNormal, p.fontSize)
	p.lines = measure.wrapLines(strings.TrimSpace(data.Content), width, limit)
	p.height = p.avatar
	if len(p.lines) > 0 {
		p.height += p.gap + float64(len(p.lines))*p.lineHeight
	}

	p.media = data.Major
	p.mediaHeight = CalcMajorContentHeight(p.media, width, nested)
	if p.mediaHeight == 0 {
		switch {
		case data.VideoCover != "" || data.VideoTitle != "":
			p.media = &MajorContent{Type: MajorTypeArchive, Archive: &ArchiveInfo{
				Title: data.VideoTitle, Cover: data.VideoCover, Duration: data.VideoDuration,
				PlayCount: int64(data.VideoPlay), DanmakuCount: int64(data.VideoDanmaku),
			}}
		case len(data.Images) > 0:
			p.media = &MajorContent{Type: MajorTypeDraw}
			for _, url := range data.Images[:min(9, len(data.Images))] {
				p.media.Draw = append(p.media.Draw, DrawItem{Src: url})
			}
		}
		p.mediaHeight = CalcMajorContentHeight(p.media, width, nested)
	}
	// 单图按实际比例排版，解码一次，避免量高、绘制时重复下载。
	if p.media != nil && p.media.Type == MajorTypeDraw && len(p.media.Draw) == 1 {
		p.single, _ = loadImageFromURL(p.media.Draw[0].Src)
		p.mediaHeight = singlePhotoHeight(p.single, width, nested)
	}
	if p.mediaHeight > 0 {
		p.height += p.gap + p.mediaHeight
	}
	return p
}

func (p postLayout) draw(c *Canvas, x, y float64) {
	p.drawAuthor(c, x, y)
	row := y + p.avatar + p.gap
	c.useFont(assets.FontNormal, p.fontSize)
	for _, line := range p.lines {
		c.DrawText(line, x, row+p.fontSize+2)
		row += p.lineHeight
	}
	if p.mediaHeight == 0 {
		return
	}
	mediaY := y + p.height - p.mediaHeight
	if p.media.Type == MajorTypeDraw && len(p.media.Draw) == 1 {
		drawPhoto(c, p.single, x, mediaY, p.width, p.mediaHeight, true)
		return
	}
	_, _ = DrawMajorContent(c, p.media, c.theme, x, mediaY, p.width, p.nested)
}

func (p postLayout) drawAuthor(c *Canvas, x, y float64) {
	d := p.data
	c.drawAvatar(d.FaceURL, x, y, p.avatar)
	label := d.DynamicType
	if label == "" {
		label = "动态"
	}
	c.useFont(assets.FontBold, 22)
	label = c.fitText(label, p.width/4)
	labelX := x + p.width - c.MeasureStringWidth(label)
	mid := y + p.avatar/2
	c.ctx.SetColor(c.accent())
	c.ctx.DrawString(label, labelX, mid+8)
	drawPostIcon(c, label, labelX-39, mid)

	nameX := x + p.avatar + 20
	nameSize, timeSize := 31.0, 20.0
	if p.nested {
		nameSize, timeSize = 25, 18
	}
	c.useFont(assets.FontBold, nameSize)
	available := labelX - nameX - 66
	if d.Official >= 0 {
		available -= 32
	}
	if d.IsVIP {
		available -= 32
	}
	name := c.fitText(d.Name, available)
	baseline := mid - 4
	c.DrawText(name, nameX, baseline)
	badgeX := nameX + c.MeasureStringWidth(name) + 10
	if d.Official >= 0 {
		if icon, err := assets.GetOfficialIconSVG(d.Official, 48); err == nil {
			c.DrawImageFit(icon, badgeX, baseline-21, 24, 24)
			badgeX += 32
		}
	}
	if d.IsVIP {
		_ = c.DrawIconScaled(assets.IconVIP, badgeX, baseline-21, 24)
	}
	c.useFont(assets.FontNormal, timeSize)
	meta := formatRelativeTime(d.Timestamp)
	if !p.nested && d.DynamicID != "" {
		meta += "   ·   ID " + d.DynamicID
	}
	c.DrawSecondaryText(c.fitText(meta, labelX-nameX-66), nameX, mid+timeSize+8)
}

func drawPostIcon(c *Canvas, kind string, x, mid float64) {
	dc := c.ctx
	dc.Push()
	defer dc.Pop()
	dc.Translate(x, mid-12)
	dc.SetLineWidth(2.4)
	switch kind {
	case "转发":
		dc.MoveTo(3, 21)
		dc.QuadraticTo(3, 8, 16, 8)
		dc.LineTo(16, 2)
		dc.LineTo(26, 12)
		dc.LineTo(16, 21)
		dc.LineTo(16, 15)
		dc.QuadraticTo(8, 15, 3, 21)
		dc.ClosePath()
		dc.Stroke()
	case "视频", "番剧":
		dc.DrawRoundedRectangle(0, 2, 27, 20, 5)
		dc.Stroke()
		dc.MoveTo(11, 7)
		dc.LineTo(19, 12)
		dc.LineTo(11, 17)
		dc.ClosePath()
		dc.Fill()
	case "图文":
		dc.DrawRoundedRectangle(1, 1, 25, 22, 4)
		dc.Stroke()
		dc.DrawCircle(9, 8, 2)
		dc.Fill()
		dc.MoveTo(3, 20)
		dc.LineTo(10, 14)
		dc.LineTo(14, 17)
		dc.LineTo(20, 10)
		dc.LineTo(26, 16)
		dc.Stroke()
	default:
		dc.DrawLine(2, 4, 24, 4)
		dc.DrawLine(2, 12, 24, 12)
		dc.DrawLine(2, 20, 16, 20)
		dc.Stroke()
	}
}

// formatRelativeTime 格式化相对时间
func formatRelativeTime(t time.Time) string {
	diff := time.Since(t)
	if diff < time.Minute {
		return "刚刚"
	} else if diff < time.Hour {
		return fmt.Sprintf("%d分钟前", int(diff.Minutes()))
	} else if diff < 24*time.Hour {
		return fmt.Sprintf("%d小时前", int(diff.Hours()))
	} else if diff < 7*24*time.Hour {
		return fmt.Sprintf("%d天前", int(diff.Hours()/24))
	}
	return t.Format("01-02 15:04")
}
