package api

import (
	"encoding/json"
	"fmt"
	"strconv"
)

// UserInfo 用户信息
type UserInfo struct {
	UID      int64  `json:"mid"`
	Name     string `json:"name"`
	Face     string `json:"face"`     // 头像
	Sign     string `json:"sign"`     // 签名
	Level    int    `json:"level"`    // 等级
	Sex      string `json:"sex"`      // 性别
	Birthday string `json:"birthday"` // 生日
	Official struct {
		Type  int    `json:"type"`  // 认证类型 -1=无, 0=个人, 1=机构
		Title string `json:"title"` // 认证信息
	} `json:"official"`
	Vip struct {
		Type   int `json:"type"`   // 0=无, 1=月度, 2=年度
		Status int `json:"status"` // 0=无, 1=有
	} `json:"vip"`
}

// GetUserInfo 获取用户信息
func (c *Client) GetUserInfo(uid int64) (*UserInfo, error) {
	url := APIBaseURL + "/x/space/acc/info"
	resp, err := c.GetSigned(url, map[string]string{
		"mid": strconv.FormatInt(uid, 10),
	})
	if err != nil {
		return nil, err
	}

	var info UserInfo
	if err := json.Unmarshal(resp.Data, &info); err != nil {
		return nil, fmt.Errorf("解析用户信息失败: %w", err)
	}

	return &info, nil
}

// GetMultiUserInfo 批量获取用户信息
func (c *Client) GetMultiUserInfo(uids []int64) (map[int64]*UserInfo, error) {
	result := make(map[int64]*UserInfo)

	// Bilibili API 限制每次最多50个
	batchSize := 50
	for i := 0; i < len(uids); i += batchSize {
		end := i + batchSize
		if end > len(uids) {
			end = len(uids)
		}
		batch := uids[i:end]

		// 构建 uids 参数
		uidsStr := ""
		for j, uid := range batch {
			if j > 0 {
				uidsStr += ","
			}
			uidsStr += strconv.FormatInt(uid, 10)
		}

		url := APIBaseURL + "/x/polymer/pc-electron/v1/user/cards"
		resp, err := c.Get(url, map[string]string{
			"uids": uidsStr,
		})
		if err != nil {
			return nil, err
		}

		var users map[string]UserInfo
		if err := json.Unmarshal(resp.Data, &users); err != nil {
			// 尝试逐个获取
			for _, uid := range batch {
				if info, err := c.GetUserInfo(uid); err == nil {
					result[uid] = info
				}
			}
			continue
		}

		for uidStr, info := range users {
			uid, _ := strconv.ParseInt(uidStr, 10, 64)
			infoCopy := info
			result[uid] = &infoCopy
		}
	}

	return result, nil
}
