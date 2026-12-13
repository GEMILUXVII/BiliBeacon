package pusher

import (
	"encoding/base64"

	"github.com/GEMILUXVII/BiliBeacon/internal/atoms/config"
)

// Message 消息结构
type Message struct {
	Type    string // text, image, at
	Content string // 文本内容或图片Base64
	AtUID   int64  // @ 的用户 UID (当 Type 为 at 时)
}

// Pusher 消息推送接口
type Pusher interface {
	// SendText 发送文本消息
	SendText(target Target, text string) error
	// SendImage 发送图片消息
	SendImage(target Target, img []byte) error
	// SendImageBase64 发送 Base64 编码的图片
	SendImageBase64(target Target, base64Img string) error
	// SendMessages 发送组合消息
	SendMessages(target Target, messages []Message) error
	// Close 关闭连接
	Close() error
}

// Target 保留群 OpenID 用于动态投递去重和失败重试。
type Target = config.PushTarget

// NewTextMessage 创建文本消息
func NewTextMessage(text string) Message {
	return Message{Type: "text", Content: text}
}

// NewImageMessage 创建图片消息 (Base64)
func NewImageMessage(img []byte) Message {
	return Message{Type: "image", Content: base64.StdEncoding.EncodeToString(img)}
}

// NewImageBase64Message 创建 Base64 图片消息
func NewImageBase64Message(base64Img string) Message {
	return Message{Type: "image", Content: base64Img}
}

// NewAtMessage 创建 @ 消息
func NewAtMessage(uid int64) Message {
	return Message{Type: "at", AtUID: uid}
}

// NewAtAllMessage 创建 @全体 消息
func NewAtAllMessage() Message {
	return Message{Type: "at", Content: "all"}
}
