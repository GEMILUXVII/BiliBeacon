package pusher

import (
	"bytes"
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"image"
	"image/jpeg"
	_ "image/png"
	"net/http"
	"regexp"
	"strings"

	"golang.org/x/image/draw"
)

var _ Pusher = (*QQOfficialPusher)(nil)

func (p *QQOfficialPusher) SendText(target Target, text string) error {
	return p.SendMessages(target, []Message{NewTextMessage(text)})
}

func (p *QQOfficialPusher) SendImage(target Target, img []byte) error {
	if len(img) == 0 {
		return errors.New("QQ 图片内容为空")
	}
	return p.sendGroup(target, "", img, false)
}

func (p *QQOfficialPusher) SendImageBase64(target Target, encoded string) error {
	return p.SendMessages(target, []Message{NewImageBase64Message(encoded)})
}

// SendMessages 将项目生成的卡片和链接合成一条富媒体消息，避免动态重试时重复发图。
func (p *QQOfficialPusher) SendMessages(target Target, messages []Message) error {
	var text strings.Builder
	var img []byte
	atAll := false
	for _, m := range messages {
		switch m.Type {
		case "text":
			// 来自 B 站的动态正文或昵称不能意外生成 QQ 提及标签。
			text.WriteString(strings.ReplaceAll(m.Content, "<", "&lt;"))
		case "at":
			if m.Content != "all" {
				return errors.New("QQ 群不能用数字 QQ 号提及成员")
			}
			atAll = true
		case "image":
			if img != nil {
				return errors.New("一条 QQ 群通知只支持一张图片")
			}
			data, err := base64.StdEncoding.DecodeString(m.Content)
			if err != nil || len(data) == 0 {
				return errors.New("QQ 图片 Base64 无效或为空")
			}
			img = data
		default:
			return fmt.Errorf("不支持的 QQ 消息类型 %q", m.Type)
		}
	}
	return p.sendGroup(target, strings.TrimSpace(text.String()), img, atAll)
}

type qqMedia struct {
	FileInfo string `json:"file_info"`
}

type qqMessage struct {
	Type    int      `json:"msg_type"`
	Seq     uint32   `json:"msg_seq"`
	Content string   `json:"content,omitempty"`
	Media   *qqMedia `json:"media,omitempty"`
}

func (p *QQOfficialPusher) sendGroup(target Target, text string, img []byte, atAll bool) error {
	if err := target.ValidateQQGroup(); err != nil {
		return err
	}
	if text == "" && len(img) == 0 {
		return errors.New("QQ 群通知内容为空")
	}
	path := "/v2/groups/" + target.GroupOpenID
	msg := qqMessage{Content: text}
	if len(img) > 0 {
		data, filename, err := qqImage(img)
		if err != nil {
			return err
		}
		// encoding/json 自动将 []byte 序列化为 Base64，不需要公开的图床。
		payload := map[string]any{"file_type": 1, "file_name": filename, "file_data": data, "srv_send_msg": false}
		var media qqMedia
		if err := p.call(context.Background(), path+"/files", payload, &media); err != nil {
			return fmt.Errorf("上传 QQ 群图片失败: %w", err)
		}
		if media.FileInfo == "" {
			return errors.New("QQ 群图片上传未返回 file_info")
		}
		msg.Type = 7
		msg.Media = &media
	}
	if atAll {
		// @全体 仅支持文本或 Markdown，先保证开播图片送达。
		if msg.Media != nil {
			if err := p.postGroup(path, qqMessage{Type: 7, Media: msg.Media}); err != nil {
				return err
			}
		}
		err := p.postGroup(path, qqMessage{Content: "<qqbot-at-everyone /> " + text})
		if err != nil && msg.Media != nil {
			return fmt.Errorf("开播图片已发送，@全体消息失败: %w", err)
		}
		return err
	}
	return p.postGroup(path, msg)
}

var (
	qqLiveLink    = regexp.MustCompile(`https://live\.bilibili\.com/([0-9]+)\b`)
	qqDynamicLink = regexp.MustCompile(`https://t\.bilibili\.com/([0-9]+)\b`)
)

func (p *QQOfficialPusher) postGroup(path string, msg qqMessage) error {
	send := func() error {
		msg.Seq = p.seq.Add(1)
		var result struct {
			ID string `json:"id"`
		}
		if err := p.call(context.Background(), path+"/messages", msg, &result); err != nil {
			return err
		}
		if result.ID == "" {
			return errors.New("QQ 群消息未返回消息 ID")
		}
		return nil
	}
	err := send()
	var apiErr *qqAPIError
	if !errors.As(err, &apiErr) {
		return err
	}
	// 仅在平台明确拒绝链接或图文组合时降级。权限、频控和网络错误交给上层处理。
	if apiErr.Code == 40054010 || (apiErr.Code == 22006 && msg.Media != nil) {
		plain := qqLiveLink.ReplaceAllString(msg.Content, "直播间 $1")
		plain = qqDynamicLink.ReplaceAllString(plain, "动态 $1")
		if plain != msg.Content {
			msg.Content = plain
			if msg.Media != nil {
				msg.Content = ""
			}
			return send()
		}
	}
	return err
}

// QQ 二进制直传上限为 5 MB。常规卡片保留原图，仅超限时转 JPEG 并按需缩小。
func qqImage(data []byte) ([]byte, string, error) {
	const maxBytes = 5 << 20
	var name string
	switch http.DetectContentType(data) {
	case "image/png":
		name = "bilibeacon.png"
	case "image/jpeg":
		name = "bilibeacon.jpg"
	default:
		return nil, "", errors.New("QQ 群图片需要 PNG 或 JPEG 格式")
	}
	if len(data) <= maxBytes {
		return data, name, nil
	}
	cfg, _, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil || cfg.Width <= 0 || cfg.Height <= 0 || cfg.Width > (64<<20)/cfg.Height {
		return nil, "", errors.New("QQ 图片无效或尺寸过大")
	}
	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, "", fmt.Errorf("解码 QQ 图片失败: %w", err)
	}
	for {
		var b bytes.Buffer
		if err := jpeg.Encode(&b, img, &jpeg.Options{Quality: 90}); err != nil {
			return nil, "", err
		}
		if b.Len() <= maxBytes {
			return b.Bytes(), "bilibeacon.jpg", nil
		}
		size := img.Bounds().Size()
		dst := image.NewRGBA(image.Rect(0, 0, max(1, size.X*3/4), max(1, size.Y*3/4)))
		draw.CatmullRom.Scale(dst, dst.Bounds(), img, img.Bounds(), draw.Src, nil)
		img = dst
	}
}
