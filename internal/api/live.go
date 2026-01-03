package api

import (
	"encoding/json"
	"fmt"
	"strconv"
)

// LiveRoomInfo 直播间信息
type LiveRoomInfo struct {
	RoomID         int64  `json:"room_id"`          // 真实房间号
	ShortID        int    `json:"short_id"`         // 短号
	UID            int64  `json:"uid"`              // 主播 UID
	Title          string `json:"title"`            // 直播标题
	Cover          string `json:"cover"`            // 封面图
	LiveStatus     int    `json:"live_status"`      // 直播状态 0=未开播, 1=直播中, 2=轮播中
	AreaName       string `json:"area_name"`        // 分区名
	ParentAreaName string `json:"parent_area_name"` // 父分区名
	LiveTime       string `json:"live_time"`        // 开播时间
	OnlineNum      int    `json:"online"`           // 在线人数
}

// DanmakuServerInfo 弹幕服务器信息
type DanmakuServerInfo struct {
	Token    string `json:"token"` // 认证 token
	HostList []struct {
		Host    string `json:"host"`
		Port    int    `json:"port"`
		WSSPort int    `json:"wss_port"`
		WSPort  int    `json:"ws_port"`
	} `json:"host_list"`
}

// GetRoomInfo 获取直播间信息
func (c *Client) GetRoomInfo(roomID int64) (*LiveRoomInfo, error) {
	url := LiveAPIBaseURL + "/room/v1/Room/get_info"
	resp, err := c.GetSigned(url, map[string]string{
		"room_id": strconv.FormatInt(roomID, 10),
	})
	if err != nil {
		return nil, err
	}

	// API 返回的字段名与结构体不完全一致，需要手动解析
	var data struct {
		RoomID         int64  `json:"room_id"`
		ShortID        int    `json:"short_id"`
		UID            int64  `json:"uid"`
		Title          string `json:"title"`
		UserCover      string `json:"user_cover"` // 用户设置的封面
		Keyframe       string `json:"keyframe"`   // 直播关键帧 (正在直播时有效)
		LiveStatus     int    `json:"live_status"`
		AreaName       string `json:"area_name"`
		ParentAreaName string `json:"parent_area_name"`
		LiveTime       string `json:"live_time"`
		Online         int    `json:"online"`
	}
	if err := json.Unmarshal(resp.Data, &data); err != nil {
		return nil, fmt.Errorf("解析直播间信息失败: %w", err)
	}

	// 优先使用关键帧封面（正在直播时的实时画面），其次是用户设置的封面
	cover := data.Keyframe
	if cover == "" {
		cover = data.UserCover
	}

	return &LiveRoomInfo{
		RoomID:         data.RoomID,
		ShortID:        data.ShortID,
		UID:            data.UID,
		Title:          data.Title,
		Cover:          cover,
		LiveStatus:     data.LiveStatus,
		AreaName:       data.AreaName,
		ParentAreaName: data.ParentAreaName,
		LiveTime:       data.LiveTime,
		OnlineNum:      data.Online,
	}, nil
}

// GetRoomInfoByUID 通过 UID 获取直播间信息
func (c *Client) GetRoomInfoByUID(uid int64) (*LiveRoomInfo, error) {
	url := LiveAPIBaseURL + "/room/v1/Room/getRoomInfoOld"
	resp, err := c.GetSigned(url, map[string]string{
		"mid": strconv.FormatInt(uid, 10),
	})
	if err != nil {
		return nil, err
	}

	// 这个 API 返回的数据结构略有不同
	var data struct {
		RoomID         int64  `json:"roomid"`
		LiveStatus     int    `json:"liveStatus"`
		URL            string `json:"url"`
		Title          string `json:"title"`
		Cover          string `json:"cover"`
		AreaName       string `json:"area_v2_name"`
		ParentAreaName string `json:"area_v2_parent_name"`
	}
	if err := json.Unmarshal(resp.Data, &data); err != nil {
		return nil, fmt.Errorf("解析直播间信息失败: %w", err)
	}

	return &LiveRoomInfo{
		RoomID:         data.RoomID,
		UID:            uid,
		Title:          data.Title,
		Cover:          data.Cover,
		LiveStatus:     data.LiveStatus,
		AreaName:       data.AreaName,
		ParentAreaName: data.ParentAreaName,
	}, nil
}

// GetDanmakuServer 获取弹幕服务器信息
func (c *Client) GetDanmakuServer(roomID int64) (*DanmakuServerInfo, error) {
	url := LiveAPIBaseURL + "/xlive/web-room/v1/index/getDanmuInfo"
	resp, err := c.GetSigned(url, map[string]string{
		"id": strconv.FormatInt(roomID, 10),
	})
	if err != nil {
		return nil, err
	}

	var info DanmakuServerInfo
	if err := json.Unmarshal(resp.Data, &info); err != nil {
		return nil, fmt.Errorf("解析弹幕服务器信息失败: %w", err)
	}

	return &info, nil
}

// GetRoomPlayInfo 获取直播播放信息 (包含真实房间号)
func (c *Client) GetRoomPlayInfo(roomID int64) (*LiveRoomInfo, error) {
	url := LiveAPIBaseURL + "/xlive/web-room/v2/index/getRoomPlayInfo"
	resp, err := c.GetSigned(url, map[string]string{
		"room_id":  strconv.FormatInt(roomID, 10),
		"protocol": "0,1",
		"format":   "0,1,2",
		"codec":    "0,1",
	})
	if err != nil {
		return nil, err
	}

	var data struct {
		RoomID     int64 `json:"room_id"`
		ShortID    int   `json:"short_id"`
		UID        int64 `json:"uid"`
		LiveStatus int   `json:"live_status"`
	}
	if err := json.Unmarshal(resp.Data, &data); err != nil {
		return nil, fmt.Errorf("解析直播播放信息失败: %w", err)
	}

	return &LiveRoomInfo{
		RoomID:     data.RoomID,
		ShortID:    data.ShortID,
		UID:        data.UID,
		LiveStatus: data.LiveStatus,
	}, nil
}
