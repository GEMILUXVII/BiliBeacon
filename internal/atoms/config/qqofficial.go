package config

import (
	"errors"
	"fmt"
	"os"
	"regexp"
	"strconv"
	"strings"
)

// QQOfficialConfig 仅用于 QQ 官方机器人，不复用 OneBot 凭证。
type QQOfficialConfig struct {
	AppID     string `yaml:"app_id"`
	AppSecret string `yaml:"app_secret"`
}

// Credentials 允许仅通过环境变量提供密钥，避免写入配置文件。
func (q QQOfficialConfig) Credentials() (appID, secret string) {
	appID = strings.TrimSpace(q.AppID)
	secret = strings.TrimSpace(q.AppSecret)
	if appID == "" {
		appID = strings.TrimSpace(os.Getenv("BILIBEACON_QQ_APP_ID"))
	}
	if secret == "" {
		secret = strings.TrimSpace(os.Getenv("BILIBEACON_QQ_APP_SECRET"))
	}
	return appID, secret
}

func (q QQOfficialConfig) Validate() error {
	appID, secret := q.Credentials()
	if appID == "" || secret == "" {
		return errors.New("请配置 push.qqofficial.app_id 和 app_secret，或设置 BILIBEACON_QQ_APP_ID 和 BILIBEACON_QQ_APP_SECRET")
	}
	return nil
}

var qqOpenID = regexp.MustCompile(`^[A-Za-z0-9_-]+$`)

func (t PushTarget) ValidateQQGroup() error {
	// 常见错误是把原来的 QQ 群号挪到了 group_openid 字段。
	_, numberErr := strconv.ParseUint(t.GroupOpenID, 10, 64)
	if t.Type != "group" || t.ID != 0 || numberErr == nil || !qqOpenID.MatchString(t.GroupOpenID) {
		return errors.New("QQ 官方机器人仅支持 type=group 和 group_openid，请移除数字群号 id，可用 -qq-group-id 获取群 OpenID")
	}
	return nil
}

// ValidateTargets 供配置加载和 HTTP 添加房间共用。
func (p PushConfig) ValidateTargets(targets []PushTarget) error {
	if len(targets) == 0 {
		return errors.New("targets is required")
	}
	for i, t := range targets {
		if p.Type == "qqofficial" {
			if err := t.ValidateQQGroup(); err != nil {
				return fmt.Errorf("targets[%d]: %w", i, err)
			}
			continue
		}
		if t.Type != "group" && t.Type != "private" {
			return errors.New("invalid target type")
		}
		if t.ID == 0 {
			return errors.New("target id is required")
		}
		if t.GroupOpenID != "" {
			return errors.New("group_openid requires push.type=qqofficial")
		}
	}
	return nil
}
