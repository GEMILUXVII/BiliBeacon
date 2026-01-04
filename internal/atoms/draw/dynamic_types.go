package draw

import "image"

// MajorType 动态主内容类型
type MajorType string

const (
	MajorTypeNone      MajorType = "MAJOR_TYPE_NONE"       // 纯文字
	MajorTypeArchive   MajorType = "MAJOR_TYPE_ARCHIVE"    // 视频
	MajorTypeDraw      MajorType = "MAJOR_TYPE_DRAW"       // 图文
	MajorTypeArticle   MajorType = "MAJOR_TYPE_ARTICLE"    // 专栏
	MajorTypeMusic     MajorType = "MAJOR_TYPE_MUSIC"      // 音乐
	MajorTypeLive      MajorType = "MAJOR_TYPE_LIVE"       // 直播
	MajorTypeLiveRcmd  MajorType = "MAJOR_TYPE_LIVE_RCMD"  // 直播推荐
	MajorTypePgc       MajorType = "MAJOR_TYPE_PGC"        // 番剧
	MajorTypeUgcSeason MajorType = "MAJOR_TYPE_UGC_SEASON" // 合集
	MajorTypeCommon    MajorType = "MAJOR_TYPE_COMMON"     // 通用卡片
	MajorTypeOpus      MajorType = "MAJOR_TYPE_OPUS"       // 长文
	MajorTypeBlocked   MajorType = "MAJOR_TYPE_BLOCKED"    // 充电专属
)

// AdditionalType 附加卡片类型
type AdditionalType string

const (
	AdditionalTypeNone          AdditionalType = ""
	AdditionalTypeReserve       AdditionalType = "ADDITIONAL_TYPE_RESERVE"        // 预约
	AdditionalTypeVote          AdditionalType = "ADDITIONAL_TYPE_VOTE"           // 投票
	AdditionalTypeGoods         AdditionalType = "ADDITIONAL_TYPE_GOODS"          // 商品
	AdditionalTypeUGC           AdditionalType = "ADDITIONAL_TYPE_UGC"            // 视频引用
	AdditionalTypeCommon        AdditionalType = "ADDITIONAL_TYPE_COMMON"         // 通用
	AdditionalTypeUpowerLottery AdditionalType = "ADDITIONAL_TYPE_UPOWER_LOTTERY" // 充电抽奖
)

// ArchiveInfo 视频信息
type ArchiveInfo struct {
	AID          int64  // av号
	BVID         string // BV号
	Title        string // 标题
	Desc         string // 描述
	Cover        string // 封面URL
	Duration     int    // 时长(秒)
	DurationText string // 时长文本 (如 "12:34")
	PlayCount    int64  // 播放量
	DanmakuCount int64  // 弹幕数
	Badge        string // 徽章文字 (如 "投稿视频")
	BadgeColor   string // 徽章颜色
}

// ArticleInfo 专栏信息
type ArticleInfo struct {
	ID     int64    // 专栏ID (cv号)
	Title  string   // 标题
	Desc   string   // 摘要
	Covers []string // 封面URLs (1-3张)
}

// MusicInfo 音乐信息
type MusicInfo struct {
	ID    int64  // 音乐ID (au号)
	Title string // 标题
	Label string // 标签
	Cover string // 封面URL
}

// LiveInfo 直播信息
type LiveInfo struct {
	RoomID         int64  // 房间号
	Title          string // 直播标题
	Cover          string // 封面URL
	AreaName       string // 分区名
	ParentAreaName string // 父分区名
	LiveStatus     int    // 0=未开播 1=直播中 2=轮播中
	WatchedShow    string // 观看人数显示
}

// PgcInfo 番剧信息
type PgcInfo struct {
	EpID         int64  // 剧集ID
	Title        string // 标题
	Cover        string // 封面URL
	Badge        string // 徽章 (如 "番剧", "国创")
	BadgeColor   string // 徽章颜色
	PlayCount    int64  // 播放量
	DanmakuCount int64  // 弹幕数
}

// CommonInfo 通用卡片信息
type CommonInfo struct {
	Title      string // 标题
	Desc       string // 描述
	Label      string // 标签
	Cover      string // 封面URL
	Badge      string // 徽章文字
	BadgeColor string // 徽章颜色
	JumpURL    string // 跳转链接
}

// AdditionalCard 附加卡片
type AdditionalCard struct {
	Type     AdditionalType // 类型
	Title    string         // 标题
	Desc1    string         // 描述1
	Desc2    string         // 描述2
	Cover    string         // 封面URL
	HeadText string         // 头部文字
	Button   string         // 按钮文字
}

// DrawItem 图片项
type DrawItem struct {
	Width  int    // 原始宽度
	Height int    // 原始高度
	Src    string // 图片URL
}

// MajorContent 主内容 (用于扩展 DynamicCardData)
type MajorContent struct {
	Type MajorType // 主内容类型

	// 各类型特有数据 (根据Type使用对应字段)
	Archive *ArchiveInfo // 视频
	Article *ArticleInfo // 专栏
	Music   *MusicInfo   // 音乐
	Live    *LiveInfo    // 直播
	Pgc     *PgcInfo     // 番剧
	Common  *CommonInfo  // 通用卡片
	Draw    []DrawItem   // 图片列表

	// 附加卡片
	Additional *AdditionalCard
}

// MajorRenderer 主内容渲染器接口
type MajorRenderer interface {
	// CalcHeight 计算渲染所需高度
	CalcHeight(width float64, isNested bool) float64
	// Draw 渲染到画布
	Draw(canvas *Canvas, theme *Theme, x, y, width float64, isNested bool) error
}

// 用于缓存已加载图片
type cachedImage struct {
	img image.Image
	err error
}
