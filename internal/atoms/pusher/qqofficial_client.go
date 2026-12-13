package pusher

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"sync"
	"sync/atomic"
	"time"
)

const qqAPI = "https://api.bot.qq.com"

// QQOfficialPusher 通过 QQ 开放平台 v2 接口向已授权的群发送主动消息。
type QQOfficialPusher struct {
	appID, secret string
	client        *http.Client
	seq           atomic.Uint32

	// 开播、报告和动态可能并发发送，共享同一份访问凭证。
	mu        sync.Mutex
	token     string
	refreshAt time.Time
}

func NewQQOfficialPusher(appID, secret string) *QQOfficialPusher {
	p := &QQOfficialPusher{
		appID: appID, secret: secret,
		client: &http.Client{
			Timeout:       20 * time.Second,
			CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
		},
	}
	p.seq.Store(uint32(time.Now().UnixMilli() & 0x3fffffff))
	return p
}

func (p *QQOfficialPusher) Close() error {
	p.client.CloseIdleConnections()
	return nil
}

type qqAPIError struct {
	status  int
	Code    int    `json:"code"`
	ErrCode int    `json:"err_code"`
	TraceID string `json:"trace_id"`
}

func (e *qqAPIError) Error() string {
	// 不记录原始响应或请求体，避免泄露凭证和图片内容。
	hint := ""
	switch e.Code {
	case 100007, 100016, 11251:
		hint = "，请检查 AppID 和 AppSecret"
	case 11253:
		hint = "，机器人未获得接口权限"
	case 40034105:
		hint = "，请检查机器人和目标群是否允许主动推送"
	case 40034100, 100001:
		hint = "，已触发平台频率或配额限制"
	case 40034101, 40054003:
		hint = "，请确认机器人已加入目标群并核对 group_openid"
	case 40054002, 850018:
		hint = "，机器人或群被禁言"
	case 40054010:
		hint = "，消息包含未获许可的链接"
	}
	return fmt.Sprintf("QQ API HTTP %d, code=%d, trace_id=%q%s", e.status, e.Code, e.TraceID, hint)
}

// request 同时检查 HTTP 状态和业务错误码。凭证接口的失败也可能返回 HTTP 200。
func (p *QQOfficialPusher) request(ctx context.Context, path, token string, payload, out any) error {
	method := http.MethodGet
	var body io.Reader
	if payload != nil {
		data, err := json.Marshal(payload)
		if err != nil {
			return err
		}
		method = http.MethodPost
		body = bytes.NewReader(data)
	}
	req, err := http.NewRequestWithContext(ctx, method, qqAPI+path, body)
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json; charset=utf-8")
	if token != "" {
		req.Header.Set("Authorization", "QQBot "+token)
	}
	resp, err := p.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	b, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return err
	}
	result := qqAPIError{status: resp.StatusCode}
	parseErr := json.Unmarshal(b, &result)
	if result.ErrCode != 0 {
		result.Code = result.ErrCode
	}
	if result.TraceID == "" {
		result.TraceID = resp.Header.Get("X-Tps-trace-ID")
	}
	if result.status < 200 || result.status >= 300 || result.Code != 0 {
		return &result
	}
	if parseErr != nil || json.Unmarshal(b, out) != nil {
		return errors.New("QQ API 响应格式无效")
	}
	return nil
}

func (p *QQOfficialPusher) accessToken(ctx context.Context) (string, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	now := time.Now()
	if p.token != "" && now.Before(p.refreshAt) {
		return p.token, nil
	}
	if p.appID == "" || p.secret == "" {
		return "", errors.New("缺少 QQ 机器人 AppID 或 AppSecret")
	}
	var result struct {
		Token     string      `json:"access_token"`
		ExpiresIn json.Number `json:"expires_in"`
	}
	body := map[string]string{"appId": p.appID, "clientSecret": p.secret}
	if err := p.request(ctx, "/app/getAppAccessToken", "", body, &result); err != nil {
		return "", fmt.Errorf("获取 QQ 访问凭证失败: %w", err)
	}
	seconds, err := result.ExpiresIn.Int64()
	if err != nil || seconds <= 0 || result.Token == "" {
		return "", errors.New("QQ 返回的访问凭证或有效期无效")
	}
	ttl := time.Duration(min(seconds, 7200)) * time.Second
	p.token = result.Token
	p.refreshAt = now.Add(ttl - min(time.Minute, ttl/2))
	return p.token, nil
}

// 只在明确的鉴权失败时刷新并重试一次，网络超时不在此重发消息。
func (p *QQOfficialPusher) call(ctx context.Context, path string, payload, out any) error {
	for attempt := 0; ; attempt++ {
		token, err := p.accessToken(ctx)
		if err != nil {
			return err
		}
		err = p.request(ctx, path, token, payload, out)
		var apiErr *qqAPIError
		if !errors.As(err, &apiErr) || (apiErr.status != http.StatusUnauthorized && apiErr.Code != 11243 && apiErr.Code != 11242) {
			return err
		}
		p.mu.Lock()
		if p.token == token {
			p.token = ""
		}
		p.mu.Unlock()
		if attempt > 0 {
			return err
		}
	}
}
