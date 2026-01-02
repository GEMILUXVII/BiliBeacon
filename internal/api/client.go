package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/go-resty/resty/v2"
)

const (
	// API 基础地址
	APIBaseURL     = "https://api.bilibili.com"
	LiveAPIBaseURL = "https://api.live.bilibili.com"

	// User-Agent
	UserAgent = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36"
)

// Client Bilibili API 客户端
type Client struct {
	http     *resty.Client
	sessdata string
	biliJct  string
	buvid3   string
}

// Response API 响应通用结构
type Response struct {
	Code    int             `json:"code"`
	Message string          `json:"message"`
	TTL     int             `json:"ttl"`
	Data    json.RawMessage `json:"data"`
}

// NewClient 创建新的 API 客户端
func NewClient(sessdata, biliJct, buvid3 string) *Client {
	client := resty.New()
	client.SetTimeout(10 * time.Second)
	client.SetHeader("User-Agent", UserAgent)
	client.SetHeader("Referer", "https://www.bilibili.com")

	// 设置 Cookie
	if sessdata != "" {
		client.SetCookie(&http.Cookie{Name: "SESSDATA", Value: sessdata, Domain: ".bilibili.com"})
	}
	if biliJct != "" {
		client.SetCookie(&http.Cookie{Name: "bili_jct", Value: biliJct, Domain: ".bilibili.com"})
	}
	if buvid3 != "" {
		client.SetCookie(&http.Cookie{Name: "buvid3", Value: buvid3, Domain: ".bilibili.com"})
	}

	return &Client{
		http:     client,
		sessdata: sessdata,
		biliJct:  biliJct,
		buvid3:   buvid3,
	}
}

// Get 发送 GET 请求
func (c *Client) Get(url string, params map[string]string) (*Response, error) {
	resp, err := c.http.R().
		SetQueryParams(params).
		Get(url)

	if err != nil {
		return nil, fmt.Errorf("请求失败: %w", err)
	}

	if resp.StatusCode() != 200 {
		return nil, fmt.Errorf("HTTP 状态码: %d", resp.StatusCode())
	}

	var result Response
	if err := json.Unmarshal(resp.Body(), &result); err != nil {
		return nil, fmt.Errorf("解析响应失败: %w", err)
	}

	if result.Code != 0 {
		return nil, fmt.Errorf("API 错误 [%d]: %s", result.Code, result.Message)
	}

	return &result, nil
}

// Post 发送 POST 请求
func (c *Client) Post(url string, data map[string]string) (*Response, error) {
	resp, err := c.http.R().
		SetFormData(data).
		Post(url)

	if err != nil {
		return nil, fmt.Errorf("请求失败: %w", err)
	}

	if resp.StatusCode() != 200 {
		return nil, fmt.Errorf("HTTP 状态码: %d", resp.StatusCode())
	}

	var result Response
	if err := json.Unmarshal(resp.Body(), &result); err != nil {
		return nil, fmt.Errorf("解析响应失败: %w", err)
	}

	if result.Code != 0 {
		return nil, fmt.Errorf("API 错误 [%d]: %s", result.Code, result.Message)
	}

	return &result, nil
}

// HasCredential 检查是否有登录凭据
func (c *Client) HasCredential() bool {
	return c.sessdata != ""
}
