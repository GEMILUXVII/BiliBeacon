package assets

import (
	"bytes"
	"embed"
	"fmt"
	"image"
	"image/png"
	"sync"

	"github.com/golang/freetype/truetype"
)

//go:embed fonts/*.ttf
var fontsFS embed.FS

//go:embed icons/*.png
var iconsFS embed.FS

// 缓存已加载的资源
var (
	fontCache   = make(map[string]*truetype.Font)
	fontCacheMu sync.RWMutex
	iconCache   = make(map[string]image.Image)
	iconCacheMu sync.RWMutex
)

// FontName 字体名称常量
const (
	FontNormal = "normal.ttf"
	FontBold   = "bold.ttf"
	FontCloud  = "cloud.ttf"
	FontEmoji  = "emoji.ttf"
)

// IconName 图标名称常量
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

// LoadIcon 加载嵌入的图标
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

// GetOfficialIcon 根据认证类型获取图标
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

// GetDefaultFace 获取默认头像
func GetDefaultFace() (image.Image, error) {
	return LoadIcon(IconFace)
}
