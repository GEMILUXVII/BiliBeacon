package pusher

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/go-resty/resty/v2"
)

// OneBotPusher OneBot v11 推送器
type OneBotPusher struct {
	httpEndpoint string
	accessToken  string
	client       *resty.Client
}

// OneBotResponse OneBot 响应
type OneBotResponse struct {
	Status  string          `json:"status"`
	RetCode int             `json:"retcode"`
	Data    json.RawMessage `json:"data"`
	Echo    string          `json:"echo"`
}

// NewOneBotPusher 创建 OneBot 推送器
func NewOneBotPusher(httpEndpoint, accessToken string) *OneBotPusher {
	client := resty.New()
	client.SetTimeout(10 * time.Second)

	if accessToken != "" {
		client.SetHeader("Authorization", "Bearer "+accessToken)
	}

	return &OneBotPusher{
		httpEndpoint: httpEndpoint,
		accessToken:  accessToken,
		client:       client,
	}
}

// SendText 发送文本消息
func (p *OneBotPusher) SendText(target Target, text string) error {
	return p.SendMessages(target, []Message{NewTextMessage(text)})
}

// SendImage 发送图片消息
func (p *OneBotPusher) SendImage(target Target, img []byte) error {
	return p.SendMessages(target, []Message{NewImageMessage(img)})
}

// SendImageBase64 发送 Base64 编码的图片
func (p *OneBotPusher) SendImageBase64(target Target, base64Img string) error {
	return p.SendMessages(target, []Message{NewImageBase64Message(base64Img)})
}

// SendMessages 发送组合消息
func (p *OneBotPusher) SendMessages(target Target, messages []Message) error {
	// 构建 CQ 消息数组
	var msgArray []map[string]interface{}

	for _, msg := range messages {
		switch msg.Type {
		case "text":
			msgArray = append(msgArray, map[string]interface{}{
				"type": "text",
				"data": map[string]interface{}{
					"text": msg.Content,
				},
			})
		case "image":
			msgArray = append(msgArray, map[string]interface{}{
				"type": "image",
				"data": map[string]interface{}{
					"file": "base64://" + msg.Content,
				},
			})
		case "at":
			if msg.Content == "all" {
				msgArray = append(msgArray, map[string]interface{}{
					"type": "at",
					"data": map[string]interface{}{
						"qq": "all",
					},
				})
			} else {
				msgArray = append(msgArray, map[string]interface{}{
					"type": "at",
					"data": map[string]interface{}{
						"qq": msg.AtUID,
					},
				})
			}
		}
	}

	// 根据目标类型选择 API
	var api string
	var params map[string]interface{}

	switch target.Type {
	case "group":
		api = "/send_group_msg"
		params = map[string]interface{}{
			"group_id": target.ID,
			"message":  msgArray,
		}
	case "private":
		api = "/send_private_msg"
		params = map[string]interface{}{
			"user_id": target.ID,
			"message": msgArray,
		}
	default:
		return fmt.Errorf("未知的目标类型: %s", target.Type)
	}

	// 发送请求
	resp, err := p.client.R().
		SetHeader("Content-Type", "application/json").
		SetBody(params).
		Post(p.httpEndpoint + api)

	if err != nil {
		return fmt.Errorf("发送请求失败: %w", err)
	}
	if resp.StatusCode() < 200 || resp.StatusCode() >= 300 {
		return fmt.Errorf("OneBot HTTP %d: %s", resp.StatusCode(), resp.String())
	}

	// 解析响应
	var result OneBotResponse
	if err := json.Unmarshal(resp.Body(), &result); err != nil {
		return fmt.Errorf("解析响应失败: %w", err)
	}

	if result.RetCode != 0 {
		return fmt.Errorf("OneBot 错误 [%d]: %s", result.RetCode, result.Status)
	}

	return nil
}

// SendForward 发送合并转发消息
func (p *OneBotPusher) SendForward(target Target, nodes []ForwardNode) error {
	var msgArray []map[string]interface{}

	for _, node := range nodes {
		var content []map[string]interface{}
		for _, msg := range node.Messages {
			switch msg.Type {
			case "text":
				content = append(content, map[string]interface{}{
					"type": "text",
					"data": map[string]interface{}{"text": msg.Content},
				})
			case "image":
				content = append(content, map[string]interface{}{
					"type": "image",
					"data": map[string]interface{}{"file": "base64://" + msg.Content},
				})
			}
		}

		msgArray = append(msgArray, map[string]interface{}{
			"type": "node",
			"data": map[string]interface{}{
				"name":    node.Name,
				"uin":     node.UID,
				"content": content,
			},
		})
	}

	var api string
	var params map[string]interface{}

	switch target.Type {
	case "group":
		api = "/send_group_forward_msg"
		params = map[string]interface{}{
			"group_id": target.ID,
			"messages": msgArray,
		}
	case "private":
		api = "/send_private_forward_msg"
		params = map[string]interface{}{
			"user_id":  target.ID,
			"messages": msgArray,
		}
	default:
		return fmt.Errorf("未知的目标类型: %s", target.Type)
	}

	resp, err := p.client.R().
		SetHeader("Content-Type", "application/json").
		SetBody(params).
		Post(p.httpEndpoint + api)

	if err != nil {
		return fmt.Errorf("发送请求失败: %w", err)
	}
	if resp.StatusCode() < 200 || resp.StatusCode() >= 300 {
		return fmt.Errorf("OneBot HTTP %d: %s", resp.StatusCode(), resp.String())
	}

	var result OneBotResponse
	if err := json.Unmarshal(resp.Body(), &result); err != nil {
		return fmt.Errorf("解析响应失败: %w", err)
	}

	if result.RetCode != 0 {
		return fmt.Errorf("OneBot 错误 [%d]: %s", result.RetCode, result.Status)
	}

	return nil
}

// Close 关闭连接
func (p *OneBotPusher) Close() error {
	return nil
}

// ForwardNode 转发节点
type ForwardNode struct {
	Name     string
	UID      int64
	Messages []Message
}
