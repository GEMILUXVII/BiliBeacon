package auth

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"time"

	"github.com/go-resty/resty/v2"
)

const (
	// Bilibili passport API endpoints
	QRCodeGenerateURL = "https://passport.bilibili.com/x/passport-login/web/qrcode/generate"
	QRCodePollURL     = "https://passport.bilibili.com/x/passport-login/web/qrcode/poll"

	// User-Agent for requests
	UserAgent = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36"
)

// QRCodeData 二维码数据
type QRCodeData struct {
	URL       string `json:"url"`
	QRCodeKey string `json:"qrcode_key"`
}

// PollResult 轮询结果
type PollResult struct {
	Code         int    `json:"code"`
	Message      string `json:"message"`
	URL          string `json:"url"`
	RefreshToken string `json:"refresh_token"`
	Timestamp    int64  `json:"timestamp"`
}

// LoginResult 登录结果
type LoginResult struct {
	SESSDATA     string
	BiliJct      string
	DedeUserID   string
	RefreshToken string
}

// APIResponse Bilibili API 通用响应
type APIResponse struct {
	Code    int             `json:"code"`
	Message string          `json:"message"`
	Data    json.RawMessage `json:"data"`
}

// loginClient 登录专用 HTTP 客户端
type loginClient struct {
	http *resty.Client
}

// newLoginClient 创建登录客户端
func newLoginClient() *loginClient {
	client := resty.New()
	client.SetTimeout(10 * time.Second)
	client.SetHeader("User-Agent", UserAgent)
	client.SetHeader("Referer", "https://passport.bilibili.com")
	return &loginClient{http: client}
}

// GetLoginQRCode 获取登录二维码
func GetLoginQRCode() (*QRCodeData, error) {
	client := newLoginClient()

	resp, err := client.http.R().Get(QRCodeGenerateURL)
	if err != nil {
		return nil, fmt.Errorf("请求二维码失败: %w", err)
	}

	if resp.StatusCode() != http.StatusOK {
		return nil, fmt.Errorf("HTTP 状态码: %d", resp.StatusCode())
	}

	var apiResp APIResponse
	if err := json.Unmarshal(resp.Body(), &apiResp); err != nil {
		return nil, fmt.Errorf("解析响应失败: %w", err)
	}

	if apiResp.Code != 0 {
		return nil, fmt.Errorf("API 错误 [%d]: %s", apiResp.Code, apiResp.Message)
	}

	var data QRCodeData
	if err := json.Unmarshal(apiResp.Data, &data); err != nil {
		return nil, fmt.Errorf("解析二维码数据失败: %w", err)
	}

	return &data, nil
}

// PollLoginStatus 轮询登录状态
// 返回值说明:
// - code 0: 登录成功
// - code 86038: 二维码已失效
// - code 86090: 已扫码未确认
// - code 86101: 未扫码
func PollLoginStatus(qrcodeKey string) (*PollResult, error) {
	client := newLoginClient()

	resp, err := client.http.R().
		SetQueryParam("qrcode_key", qrcodeKey).
		Get(QRCodePollURL)
	if err != nil {
		return nil, fmt.Errorf("轮询失败: %w", err)
	}

	if resp.StatusCode() != http.StatusOK {
		return nil, fmt.Errorf("HTTP 状态码: %d", resp.StatusCode())
	}

	var apiResp APIResponse
	if err := json.Unmarshal(resp.Body(), &apiResp); err != nil {
		return nil, fmt.Errorf("解析响应失败: %w", err)
	}

	if apiResp.Code != 0 {
		return nil, fmt.Errorf("API 错误 [%d]: %s", apiResp.Code, apiResp.Message)
	}

	var result PollResult
	if err := json.Unmarshal(apiResp.Data, &result); err != nil {
		return nil, fmt.Errorf("解析轮询结果失败: %w", err)
	}

	return &result, nil
}

// ParseLoginResult 从回调 URL 解析登录结果
func ParseLoginResult(callbackURL string, refreshToken string) (*LoginResult, error) {
	u, err := url.Parse(callbackURL)
	if err != nil {
		return nil, fmt.Errorf("解析回调 URL 失败: %w", err)
	}

	query := u.Query()
	result := &LoginResult{
		RefreshToken: refreshToken,
	}

	// 解析关键 cookie 值
	if v := query.Get("SESSDATA"); v != "" {
		result.SESSDATA = v
	}
	if v := query.Get("bili_jct"); v != "" {
		result.BiliJct = v
	}
	if v := query.Get("DedeUserID"); v != "" {
		result.DedeUserID = v
	}

	if result.SESSDATA == "" || result.BiliJct == "" {
		return nil, fmt.Errorf("回调 URL 缺少必要参数")
	}

	return result, nil
}
