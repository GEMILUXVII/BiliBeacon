package api

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"
)

// DynamicType 动态类型
type DynamicType string

const (
	DynamicTypeForward   DynamicType = "DYNAMIC_TYPE_FORWARD"       // 转发
	DynamicTypeWord      DynamicType = "DYNAMIC_TYPE_WORD"          // 文字
	DynamicTypeDraw      DynamicType = "DYNAMIC_TYPE_DRAW"          // 图文
	DynamicTypeVideo     DynamicType = "DYNAMIC_TYPE_AV"            // 视频
	DynamicTypeArticle   DynamicType = "DYNAMIC_TYPE_ARTICLE"       // 专栏
	DynamicTypeMusic     DynamicType = "DYNAMIC_TYPE_MUSIC"         // 音乐
	DynamicTypeLive      DynamicType = "DYNAMIC_TYPE_LIVE_RCMD"     // 直播推荐
	DynamicTypeLiveRoom  DynamicType = "DYNAMIC_TYPE_LIVE"          // 直播
	DynamicTypePGC       DynamicType = "DYNAMIC_TYPE_PGC"           // 番剧/电影/纪录片
	DynamicTypePGCUnion  DynamicType = "DYNAMIC_TYPE_PGC_UNION"     // 番剧合集
	DynamicTypeUGCSeason DynamicType = "DYNAMIC_TYPE_UGC_SEASON"    // UP主合集
	DynamicTypeCourse    DynamicType = "DYNAMIC_TYPE_COURSES"       // 课程
	DynamicTypeCommon    DynamicType = "DYNAMIC_TYPE_COMMON_SQUARE" // 通用卡片
	DynamicTypeMediaList DynamicType = "DYNAMIC_TYPE_MEDIALIST"     // 收藏夹
	DynamicTypeNone      DynamicType = "DYNAMIC_TYPE_NONE"          // 无效/已删除
)

// DynamicItem 动态项
type DynamicItem struct {
	IDStr   string      `json:"id_str"`
	Type    DynamicType `json:"type"`
	Visible bool        `json:"visible"`
	Basic   struct {
		CommentIDStr string `json:"comment_id_str"`
		CommentType  int    `json:"comment_type"`
		RidStr       string `json:"rid_str"`
	} `json:"basic"`
	Modules struct {
		ModuleAuthor struct {
			Mid      int64       `json:"mid"`
			Name     string      `json:"name"`
			Face     string      `json:"face"`
			PubTime  string      `json:"pub_time"`
			PubTs    FlexibleInt `json:"pub_ts"`
			Official struct {
				Type int `json:"type"`
			} `json:"official_verify"`
			Vip struct {
				Status int `json:"status"`
				Type   int `json:"type"`
			} `json:"vip"`
		} `json:"module_author"`
		ModuleDynamic struct {
			Desc struct {
				Text string `json:"text"`
			} `json:"desc"`
			Major struct {
				Type    string `json:"type"`
				Archive struct {
					Title    string `json:"title"`
					Cover    string `json:"cover"`
					Desc     string `json:"desc"`
					Duration string `json:"duration_text"`
					Stat     struct {
						Play    FlexibleInt `json:"play"`
						Danmaku FlexibleInt `json:"danmaku"`
					} `json:"stat"`
					BVID string `json:"bvid"`
				} `json:"archive"`
				Draw struct {
					Items []struct {
						Src string `json:"src"`
					} `json:"items"`
				} `json:"draw"`
				Article struct {
					Title  string   `json:"title"`
					Covers []string `json:"covers"`
					ID     int64    `json:"id"`
				} `json:"article"`
			} `json:"major"`
		} `json:"module_dynamic"`
	} `json:"modules"`
	Orig *DynamicItem `json:"orig"` // 转发的原动态
}

// DynamicListResponse 动态列表响应
type DynamicListResponse struct {
	HasMore        bool          `json:"has_more"`
	Offset         string        `json:"offset"`
	UpdateBaseline string        `json:"update_baseline"`
	UpdateNum      FlexibleInt   `json:"update_num"`
	Items          []DynamicItem `json:"items"`
}

// FlexibleInt 兼容 B站接口返回的 int 或 string (如 "123", "1.2万")
type FlexibleInt int64

// UnmarshalJSON 支持 string/int 混合及格式化字符串
func (i *FlexibleInt) UnmarshalJSON(b []byte) error {
	if len(b) == 0 {
		return nil
	}

	// 尝试直接解析为数字
	var asInt int64
	if err := json.Unmarshal(b, &asInt); err == nil {
		*i = FlexibleInt(asInt)
		return nil
	}

	// 尝试解析为字符串
	var asStr string
	if err := json.Unmarshal(b, &asStr); err == nil {
		if asStr == "" {
			*i = 0
			return nil
		}

		// 处理 "1.2万" 等格式
		if strings.Contains(asStr, "万") {
			asStr = strings.TrimSuffix(asStr, "万")
			if n, err := strconv.ParseFloat(asStr, 64); err == nil {
				*i = FlexibleInt(n * 10000)
				return nil
			}
		}

		// 普通数字字符串
		if n, err := strconv.ParseInt(asStr, 10, 64); err == nil {
			*i = FlexibleInt(n)
			return nil
		}
	}

	// 如果实在解析不了，不报错，回退到 0 以保证整体可用性
	*i = 0
	return nil
}

// GetUserDynamics 获取用户动态列表 (使用 /feed/space，但可能触发风控)
func (c *Client) GetUserDynamics(uid int64, offset string) (*DynamicListResponse, error) {
	url := APIBaseURL + "/x/polymer/web-dynamic/v1/feed/space"
	params := map[string]string{
		"host_mid": strconv.FormatInt(uid, 10),
	}
	if offset != "" {
		params["offset"] = offset
	}

	resp, err := c.GetSigned(url, params)
	if err != nil {
		return nil, err
	}

	var result DynamicListResponse
	if err := json.Unmarshal(resp.Data, &result); err != nil {
		return nil, fmt.Errorf("解析动态列表失败: %w", err)
	}

	return &result, nil
}

// GetAllFollowedDynamics 获取关注用户的所有动态 (使用 /feed/all，风控更宽松)
// 返回的动态列表包含所有关注用户的最新动态，调用方需按 UID 筛选
func (c *Client) GetAllFollowedDynamics(offset string) (*DynamicListResponse, error) {
	url := APIBaseURL + "/x/polymer/web-dynamic/v1/feed/all"
	params := map[string]string{
		"type": "all", // 获取所有类型的动态
	}
	if offset != "" {
		params["offset"] = offset
	}

	resp, err := c.GetSigned(url, params)
	if err != nil {
		return nil, err
	}

	var result DynamicListResponse
	if err := json.Unmarshal(resp.Data, &result); err != nil {
		return nil, fmt.Errorf("解析动态列表失败: %w", err)
	}

	return &result, nil
}

// GetLatestDynamic 获取用户最新一条动态
func (c *Client) GetLatestDynamic(uid int64) (*DynamicItem, error) {
	result, err := c.GetUserDynamics(uid, "")
	if err != nil {
		return nil, err
	}

	if len(result.Items) == 0 {
		return nil, nil
	}

	return &result.Items[0], nil
}

// GetDynamicDetail 获取动态详情
func (c *Client) GetDynamicDetail(dynamicID string) (*DynamicItem, error) {
	url := APIBaseURL + "/x/polymer/web-dynamic/v1/detail"
	resp, err := c.GetSigned(url, map[string]string{
		"id": dynamicID,
	})
	if err != nil {
		return nil, err
	}

	var result struct {
		Item DynamicItem `json:"item"`
	}
	if err := json.Unmarshal(resp.Data, &result); err != nil {
		return nil, fmt.Errorf("解析动态详情失败: %w", err)
	}

	return &result.Item, nil
}

// ParseDynamicType 解析动态类型为中文
func ParseDynamicType(t DynamicType) string {
	switch t {
	case DynamicTypeForward:
		return "转发"
	case DynamicTypeWord:
		return "文字"
	case DynamicTypeDraw:
		return "图文"
	case DynamicTypeVideo:
		return "视频"
	case DynamicTypeArticle:
		return "专栏"
	case DynamicTypeMusic:
		return "音乐"
	case DynamicTypeLive, DynamicTypeLiveRoom:
		return "直播"
	case DynamicTypePGC, DynamicTypePGCUnion:
		return "番剧"
	case DynamicTypeUGCSeason:
		return "合集"
	case DynamicTypeCourse:
		return "课程"
	case DynamicTypeMediaList:
		return "收藏夹"
	case DynamicTypeCommon:
		return "活动"
	case DynamicTypeNone:
		return "已删除"
	default:
		return "动态"
	}
}

// GetDynamicContent 获取动态文本内容
func (d *DynamicItem) GetDynamicContent() string {
	return d.Modules.ModuleDynamic.Desc.Text
}

// GetDynamicImages 获取动态图片列表
func (d *DynamicItem) GetDynamicImages() []string {
	var images []string
	for _, item := range d.Modules.ModuleDynamic.Major.Draw.Items {
		images = append(images, item.Src)
	}
	return images
}

// GetTimestamp 获取动态发布时间
func (d *DynamicItem) GetTimestamp() time.Time {
	return time.Unix(int64(d.Modules.ModuleAuthor.PubTs), 0)
}

// GetVideoInfo 获取视频信息
func (d *DynamicItem) GetVideoInfo() (title, cover, bvid string) {
	archive := d.Modules.ModuleDynamic.Major.Archive
	return archive.Title, archive.Cover, archive.BVID
}
