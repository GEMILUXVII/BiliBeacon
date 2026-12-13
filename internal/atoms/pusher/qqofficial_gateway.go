package pusher

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"time"

	"github.com/gorilla/websocket"
)

// DiscoverGroupID 仅供初始化时使用。只读一次指定的群 @ 事件，不发送消息、不修改订阅。
func (p *QQOfficialPusher) DiscoverGroupID(ctx context.Context, ready func()) (string, error) {
	var gateway struct {
		URL string `json:"url"`
	}
	if err := p.call(ctx, "/gateway", nil, &gateway); err != nil {
		return "", fmt.Errorf("获取 QQ 网关失败: %w", err)
	}
	u, err := url.Parse(gateway.URL)
	if err != nil || u.Scheme != "wss" || !strings.HasSuffix(u.Hostname(), ".qq.com") || u.User != nil {
		return "", errors.New("QQ 网关地址无效")
	}
	token, err := p.accessToken(ctx)
	if err != nil {
		return "", err
	}
	conn, _, err := websocket.DefaultDialer.DialContext(ctx, gateway.URL, nil)
	if err != nil {
		return "", fmt.Errorf("连接 QQ 网关失败: %w", err)
	}
	defer conn.Close()
	return readQQGroupID(ctx, conn, token, ready)
}

type qqEvent struct {
	Op   int             `json:"op"`
	Seq  *int64          `json:"s"`
	Type string          `json:"t"`
	Data json.RawMessage `json:"d"`
}

func readQQGroupID(ctx context.Context, conn *websocket.Conn, token string, ready func()) (string, error) {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	conn.SetReadLimit(1 << 20)
	events := make(chan qqEvent)
	readErr := make(chan error, 1)
	go func() {
		for {
			var event qqEvent
			if err := conn.ReadJSON(&event); err != nil {
				readErr <- err
				return
			}
			select {
			case events <- event:
			case <-ctx.Done():
				return
			}
		}
	}()
	write := func(op int, data any) error {
		if err := conn.SetWriteDeadline(time.Now().Add(10 * time.Second)); err != nil {
			return err
		}
		return conn.WriteJSON(map[string]any{"op": op, "d": data})
	}
	var seq *int64
	var beats <-chan time.Time
	for {
		select {
		case <-ctx.Done():
			return "", ctx.Err()
		case err := <-readErr:
			return "", fmt.Errorf("读取 QQ 群事件失败: %w", err)
		case <-beats:
			if err := write(1, seq); err != nil {
				return "", err
			}
		case ev := <-events:
			if ev.Seq != nil {
				seq = ev.Seq
			}
			switch ev.Op {
			case 10: // Hello
				var hello struct {
					Interval int `json:"heartbeat_interval"`
				}
				if beats != nil || json.Unmarshal(ev.Data, &hello) != nil || hello.Interval <= 0 || hello.Interval > 300000 {
					return "", errors.New("QQ 网关返回了无效的心跳周期")
				}
				ticker := time.NewTicker(time.Duration(hello.Interval) * time.Millisecond)
				defer ticker.Stop()
				beats = ticker.C
				err := write(2, map[string]any{"token": "QQBot " + token, "intents": 1 << 25, "shard": [2]int{0, 1}})
				if err != nil {
					return "", err
				}
			case 7, 9:
				return "", fmt.Errorf("QQ 网关要求重新连接或鉴权失败 (op=%d)，请检查事件订阅及机器人权限后重试", ev.Op)
			case 0:
				switch ev.Type {
				case "READY":
					if ready != nil {
						ready()
					}
				case "GROUP_AT_MESSAGE_CREATE":
					var msg struct {
						OpenID  string `json:"group_openid"`
						Content string `json:"content"`
					}
					if json.Unmarshal(ev.Data, &msg) != nil || !strings.EqualFold(strings.TrimSpace(msg.Content), "群ID") {
						continue
					}
					target := Target{Type: "group", GroupOpenID: msg.OpenID}
					if err := target.ValidateQQGroup(); err != nil {
						return "", err
					}
					return msg.OpenID, nil
				}
			}
		}
	}
}
