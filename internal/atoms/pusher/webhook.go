package pusher

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

// WebhookPusher Webhook 推送器
type WebhookPusher struct {
	url     string
	secret  string
	client  *http.Client
	headers map[string]string
}

// WebhookPayload Webhook 负载
type WebhookPayload struct {
	Event     string      `json:"event"`
	Timestamp int64       `json:"timestamp"`
	Data      interface{} `json:"data"`
}

// WebhookEvent 事件类型
const (
	WebhookEventLiveStart = "live_start"
	WebhookEventLiveEnd   = "live_end"
	WebhookEventDynamic   = "dynamic"
	WebhookEventDanmaku   = "danmaku"
	WebhookEventGift      = "gift"
	WebhookEventSuperChat = "super_chat"
	WebhookEventGuard     = "guard"
)

// NewWebhookPusher 创建 Webhook 推送器
func NewWebhookPusher(url, secret string, headers map[string]string) *WebhookPusher {
	mergedHeaders := map[string]string{
		"Content-Type": "application/json",
	}
	for k, v := range headers {
		mergedHeaders[k] = v
	}

	return &WebhookPusher{
		url:     url,
		secret:  secret,
		client:  &http.Client{Timeout: 10 * time.Second},
		headers: mergedHeaders,
	}
}

// SetHeader 设置自定义头
func (p *WebhookPusher) SetHeader(key, value string) {
	p.headers[key] = value
}

// computeHMAC 计算 HMAC-SHA256 签名
func (p *WebhookPusher) computeHMAC(body []byte) string {
	h := hmac.New(sha256.New, []byte(p.secret))
	h.Write(body)
	return hex.EncodeToString(h.Sum(nil))
}

// SendEvent 发送事件
func (p *WebhookPusher) SendEvent(event string, data interface{}) error {
	payload := WebhookPayload{
		Event:     event,
		Timestamp: time.Now().Unix(),
		Data:      data,
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("序列化负载失败: %w", err)
	}

	req, err := http.NewRequest("POST", p.url, bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("创建请求失败: %w", err)
	}

	// 设置头
	for k, v := range p.headers {
		req.Header.Set(k, v)
	}

	// 添加 HMAC 签名 (如果有 secret)
	if p.secret != "" {
		signature := p.computeHMAC(body)
		req.Header.Set("X-Webhook-Signature", "sha256="+signature)
	}

	resp, err := p.client.Do(req)
	if err != nil {
		return fmt.Errorf("发送请求失败: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("Webhook HTTP %d", resp.StatusCode)
	}

	return nil
}

// SendText 发送文本 (实现 Pusher 接口)
func (p *WebhookPusher) SendText(target Target, text string) error {
	return p.SendEvent("message", map[string]interface{}{
		"target": target,
		"type":   "text",
		"text":   text,
	})
}

// SendImage 发送图片 (实现 Pusher 接口)
func (p *WebhookPusher) SendImage(target Target, img []byte) error {
	// 编码为 Base64 并发送
	return p.SendImageBase64(target, encodeBase64(img))
}

// SendImageBase64 发送 Base64 图片
func (p *WebhookPusher) SendImageBase64(target Target, base64Img string) error {
	return p.SendEvent("message", map[string]interface{}{
		"target": target,
		"type":   "image",
		"image":  base64Img,
	})
}

// SendMessages 发送组合消息
func (p *WebhookPusher) SendMessages(target Target, messages []Message) error {
	return p.SendEvent("message", map[string]interface{}{
		"target":   target,
		"type":     "messages",
		"messages": messages,
	})
}

// Close 关闭 (无操作)
func (p *WebhookPusher) Close() error {
	return nil
}

// encodeBase64 编码 Base64
func encodeBase64(data []byte) string {
	return base64.StdEncoding.EncodeToString(data)
}

// LiveStartData 开播数据
type LiveStartData struct {
	UID       int64  `json:"uid"`
	RoomID    int64  `json:"room_id"`
	Name      string `json:"name"`
	Title     string `json:"title"`
	Cover     string `json:"cover"`
	Timestamp int64  `json:"timestamp"`
}

// LiveEndData 下播数据
type LiveEndData struct {
	UID          int64   `json:"uid"`
	RoomID       int64   `json:"room_id"`
	Name         string  `json:"name"`
	Duration     int64   `json:"duration"` // 秒
	DanmakuCount int     `json:"danmaku_count"`
	GiftValue    float64 `json:"gift_value"`
	SCValue      float64 `json:"sc_value"`
	GuardCount   int     `json:"guard_count"`
	Timestamp    int64   `json:"timestamp"`
}

// DynamicData 动态数据
type DynamicData struct {
	UID         int64    `json:"uid"`
	Name        string   `json:"name"`
	DynamicID   string   `json:"dynamic_id"`
	DynamicType string   `json:"dynamic_type"`
	Content     string   `json:"content"`
	Images      []string `json:"images,omitempty"`
	VideoTitle  string   `json:"video_title,omitempty"`
	Timestamp   int64    `json:"timestamp"`
}
