package assets

import (
	"bytes"
	"embed"
	"fmt"
	"image"
	"image/draw"
	"image/png"
	"sync"

	"github.com/golang/freetype/truetype"
	"github.com/srwiley/oksvg"
	"github.com/srwiley/rasterx"
)

//go:embed fonts/*.ttf
var fontsFS embed.FS

//go:embed icons/*.png
var iconsFS embed.FS

//go:embed icons/*.svg
var svgFS embed.FS

// 缓存已加载的资源
var (
	fontCache   = make(map[string]*truetype.Font)
	fontCacheMu sync.RWMutex
	iconCache   = make(map[string]image.Image)
	iconCacheMu sync.RWMutex
	svgCache    = make(map[string][]byte) // SVG 原始数据缓存
	svgCacheMu  sync.RWMutex
)

// FontName 字体名称常量
const (
	FontNormal = "normal.ttf"
	FontBold   = "bold.ttf"
	FontCloud  = "cloud.ttf"
	FontEmoji  = "emoji.ttf"
)

// IconName 图标名称常量 (PNG)
const (
	IconCaptain   = "captain.png"   // 舰长
	IconCommander = "commander.png" // 提督
	IconGovernor  = "governor.png"  // 总督
	IconPersonal  = "personal.png"  // 个人认证
	IconBusiness  = "business.png"  // 机构认证
	IconVIP       = "vip.png"       // 大会员
	IconTV        = "tv.png"        // B站TV
	IconTick      = "tick.png"      // 勾选
	IconTickBig   = "tick_big.png"  // 大勾选
	IconTime      = "time.png"      // 时间
	IconVideo     = "video.png"     // 视频
	IconLink      = "link.png"      // 链接
	IconBox       = "box.png"       // 盲盒
	IconMask      = "mask.png"      // 词云遮罩
	IconFace      = "face.png"      // 默认头像
	IconTB        = "tb.png"        // 淘宝
)

// SVG 图标名称常量 (来自 bilibili-dynamic-mirai-plugin-tc)
const (
	SVGLive                       = "LIVE.svg"                         // 直播图标
	SVGPersonalOfficialVerify     = "PERSONAL_OFFICIAL_VERIFY.svg"     // 个人认证
	SVGOrganizationOfficialVerify = "ORGANIZATION_OFFICIAL_VERIFY.svg" // 机构认证
	SVGBilibiliLogo               = "BILIBILI_LOGO.svg"                // B站Logo
	SVGForward                    = "FORWARD.svg"                      // 转发
	SVGTopic                      = "TOPIC.svg"                        // 话题
)

// LoadFont 加载嵌入的字体
func LoadFont(name string) (*truetype.Font, error) {
	// 检查缓存
	fontCacheMu.RLock()
	if f, ok := fontCache[name]; ok {
		fontCacheMu.RUnlock()
		return f, nil
	}
	fontCacheMu.RUnlock()

	// 加载字体文件
	data, err := fontsFS.ReadFile("fonts/" + name)
	if err != nil {
		return nil, fmt.Errorf("failed to read font %s: %w", name, err)
	}

	f, err := truetype.Parse(data)
	if err != nil {
		return nil, fmt.Errorf("failed to parse font %s: %w", name, err)
	}

	// 缓存
	fontCacheMu.Lock()
	fontCache[name] = f
	fontCacheMu.Unlock()

	return f, nil
}

// LoadIcon 加载嵌入的图标 (PNG)
func LoadIcon(name string) (image.Image, error) {
	// 检查缓存
	iconCacheMu.RLock()
	if img, ok := iconCache[name]; ok {
		iconCacheMu.RUnlock()
		return img, nil
	}
	iconCacheMu.RUnlock()

	// 加载图标文件
	data, err := iconsFS.ReadFile("icons/" + name)
	if err != nil {
		return nil, fmt.Errorf("failed to read icon %s: %w", name, err)
	}

	img, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("failed to decode icon %s: %w", name, err)
	}

	// 缓存
	iconCacheMu.Lock()
	iconCache[name] = img
	iconCacheMu.Unlock()

	return img, nil
}

// LoadSVG 加载并渲染 SVG 图标到指定尺寸
func LoadSVG(name string, width, height int) (image.Image, error) {
	// 先检查 SVG 原始数据缓存
	svgCacheMu.RLock()
	data, ok := svgCache[name]
	svgCacheMu.RUnlock()

	if !ok {
		// 加载 SVG 文件
		var err error
		data, err = svgFS.ReadFile("icons/" + name)
		if err != nil {
			return nil, fmt.Errorf("failed to read SVG %s: %w", name, err)
		}

		// 缓存原始数据
		svgCacheMu.Lock()
		svgCache[name] = data
		svgCacheMu.Unlock()
	}

	// 渲染 SVG
	return RenderSVG(data, width, height)
}

// RenderSVG 将 SVG 数据渲染为指定尺寸的图片
func RenderSVG(data []byte, width, height int) (image.Image, error) {
	// 解析 SVG
	icon, err := oksvg.ReadIconStream(bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("failed to parse SVG: %w", err)
	}

	// 设置目标尺寸
	icon.SetTarget(0, 0, float64(width), float64(height))

	// 创建目标图片
	img := image.NewRGBA(image.Rect(0, 0, width, height))

	// 创建扫描器和光栅化器
	scanner := rasterx.NewScannerGV(width, height, img, img.Bounds())
	raster := rasterx.NewDasher(width, height, scanner)

	// 渲染
	icon.Draw(raster, 1.0)

	return img, nil
}

// MustLoadFont 加载嵌入的字体 (panic on error)
func MustLoadFont(name string) *truetype.Font {
	f, err := LoadFont(name)
	if err != nil {
		panic(err)
	}
	return f
}

// MustLoadIcon 加载嵌入的图标 (panic on error)
func MustLoadIcon(name string) image.Image {
	img, err := LoadIcon(name)
	if err != nil {
		panic(err)
	}
	return img
}

// MustLoadSVG 加载嵌入的 SVG 图标 (panic on error)
func MustLoadSVG(name string, width, height int) image.Image {
	img, err := LoadSVG(name, width, height)
	if err != nil {
		panic(err)
	}
	return img
}

// GetGuardIcon 根据等级获取大航海图标
// level: 1=总督, 2=提督, 3=舰长
func GetGuardIcon(level int) (image.Image, error) {
	switch level {
	case 1:
		return LoadIcon(IconGovernor)
	case 2:
		return LoadIcon(IconCommander)
	case 3:
		return LoadIcon(IconCaptain)
	default:
		return nil, fmt.Errorf("unknown guard level: %d", level)
	}
}

// GetOfficialIconSVG 根据认证类型获取 SVG 图标
// official: 0=个人认证, 1=机构认证
func GetOfficialIconSVG(official int, size int) (image.Image, error) {
	switch official {
	case 0:
		return LoadSVG(SVGPersonalOfficialVerify, size, size)
	case 1:
		return LoadSVG(SVGOrganizationOfficialVerify, size, size)
	default:
		return nil, fmt.Errorf("unknown official type: %d", official)
	}
}

// GetOfficialIcon 根据认证类型获取图标 (PNG 版本，向后兼容)
// official: 0=个人认证, 1=机构认证
func GetOfficialIcon(official int) (image.Image, error) {
	switch official {
	case 0:
		return LoadIcon(IconPersonal)
	case 1:
		return LoadIcon(IconBusiness)
	default:
		return nil, fmt.Errorf("unknown official type: %d", official)
	}
}

// GetLiveIcon 获取直播图标 (SVG)
func GetLiveIcon(size int) (image.Image, error) {
	return LoadSVG(SVGLive, size, size)
}

// GetDefaultFace 获取默认头像
func GetDefaultFace() (image.Image, error) {
	return LoadIcon(IconFace)
}

// CloneSVGImage 克隆 SVG 渲染的图片 (用于避免并发问题)
func CloneSVGImage(src image.Image) image.Image {
	bounds := src.Bounds()
	dst := image.NewRGBA(bounds)
	draw.Draw(dst, bounds, src, bounds.Min, draw.Src)
	return dst
}
