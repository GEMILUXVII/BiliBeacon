package api

import (
	"crypto/md5"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/go-resty/resty/v2"
)

var mixinKeyIndices = []int{
	46, 47, 18, 2, 53, 8, 23, 32, 15, 50, 10, 31, 58, 3, 45, 35, 27, 43, 5, 49,
	33, 9, 42, 19, 29, 28, 14, 39, 12, 38, 41, 13, 37, 48, 7, 16, 24, 55, 40,
	61, 26, 17, 0, 1, 60, 51, 30, 4, 22, 25, 54, 21, 56, 59, 6, 63, 57, 62, 11,
	36, 20, 34, 44, 52,
}

const (
	// API 基础地址
	APIBaseURL     = "https://api.bilibili.com"
	LiveAPIBaseURL = "https://api.live.bilibili.com"

	// User-Agent
	UserAgent = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36"
)

// Client Bilibili API 客户端
type Client struct {
	http        *resty.Client
	sessdata    string
	biliJct     string
	buvid3      string
	buvid4      string
	wbiKey      string
	wbiKeyExp   time.Time
	wbiKeyMutex sync.Mutex
}

// Response API 响应通用结构
type Response struct {
	Code    int             `json:"code"`
	Message string          `json:"message"`
	TTL     int             `json:"ttl"`
	Data    json.RawMessage `json:"data"`
}

// NewClient 创建新的 API 客户端
func NewClient(sessdata, biliJct, buvid3, buvid4 string) *Client {
	client := resty.New()
	client.SetTimeout(10 * time.Second)
	client.SetHeader("User-Agent", UserAgent)
	client.SetHeader("Referer", "https://space.bilibili.com")
	client.SetHeader("Origin", "https://space.bilibili.com")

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
	if buvid4 != "" {
		client.SetCookie(&http.Cookie{Name: "buvid4", Value: buvid4, Domain: ".bilibili.com"})
	}

	return &Client{
		http:     client,
		sessdata: sessdata,
		biliJct:  biliJct,
		buvid3:   buvid3,
		buvid4:   buvid4,
	}
}

// Get 发送 GET 请求
func (c *Client) Get(url string, params map[string]string) (*Response, error) {
	return c.request("GET", url, params, false)
}

// GetSigned 发送带 WBI 签名的 GET 请求
func (c *Client) GetSigned(url string, params map[string]string) (*Response, error) {
	return c.request("GET", url, params, true)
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

func (c *Client) request(method, urlStr string, params map[string]string, signed bool) (*Response, error) {
	req := c.http.R()

	if signed {
		if err := c.signWbi(params); err != nil {
			log.Printf("WBI 签名失败: %v", err)
		}
	}

	req.SetQueryParams(params)

	var resp *resty.Response
	var err error

	if method == "GET" {
		resp, err = req.Get(urlStr)
	} else {
		resp, err = req.Post(urlStr)
	}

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

func (c *Client) signWbi(params map[string]string) error {
	key, err := c.getWbiKey()
	if err != nil {
		return err
	}

	params["wts"] = strconv.FormatInt(time.Now().Unix(), 10)

	// 排序参数
	keys := make([]string, 0, len(params))
	for k := range params {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	var query []string
	for _, k := range keys {
		// 过滤特殊字符
		v := params[k]
		v = strings.ReplaceAll(v, "!", "")
		v = strings.ReplaceAll(v, "(", "")
		v = strings.ReplaceAll(v, ")", "")
		v = strings.ReplaceAll(v, "*", "")
		query = append(query, url.QueryEscape(k)+"="+url.QueryEscape(v))
	}

	data := strings.Join(query, "&") + key
	hash := md5.Sum([]byte(data))
	params["w_rid"] = hex.EncodeToString(hash[:])
	return nil
}

func (c *Client) getWbiKey() (string, error) {
	c.wbiKeyMutex.Lock()
	if time.Now().Before(c.wbiKeyExp) && c.wbiKey != "" {
		key := c.wbiKey
		c.wbiKeyMutex.Unlock()
		return key, nil
	}
	c.wbiKeyMutex.Unlock()

	// 刷新 Key
	resp, err := c.Get(APIBaseURL+"/x/web-interface/nav", nil)
	if err != nil {
		return "", err
	}

	var navData struct {
		WbiImg struct {
			ImgURL string `json:"img_url"`
			SubURL string `json:"sub_url"`
		} `json:"wbi_img"`
	}
	if err := json.Unmarshal(resp.Data, &navData); err != nil {
		return "", err
	}

	imgKey := getWbiKeyFilename(navData.WbiImg.ImgURL)
	subKey := getWbiKeyFilename(navData.WbiImg.SubURL)
	rawKey := imgKey + subKey

	// 防御接口返回异常导致 rawKey 长度不足 64 的情况，避免索引越界
	if len(rawKey) < len(mixinKeyIndices) {
		return "", fmt.Errorf("wbi key 长度不足: %d", len(rawKey))
	}

	// 混淆
	mixedKey := make([]byte, 64)
	for i, idx := range mixinKeyIndices {
		mixedKey[i] = rawKey[idx]
	}
	finalKey := string(mixedKey[:32])

	c.wbiKeyMutex.Lock()
	c.wbiKey = finalKey
	c.wbiKeyExp = time.Now().Add(24 * time.Hour)
	c.wbiKeyMutex.Unlock()

	return finalKey, nil
}

func getWbiKeyFilename(urlStr string) string {
	parts := strings.Split(urlStr, "/")
	if len(parts) == 0 {
		return ""
	}
	filename := parts[len(parts)-1]
	return strings.Split(filename, ".")[0]
}

// HasCredential 检查是否有登录凭据
func (c *Client) HasCredential() bool {
	return c.sessdata != ""
}

// GetSelfUID 获取当前登录用户的 UID (均未登录则返回 0)
func (c *Client) GetSelfUID() (int64, error) {
	if !c.HasCredential() {
		return 0, nil
	}

	url := APIBaseURL + "/x/web-interface/nav"
	resp, err := c.Get(url, nil)
	if err != nil {
		return 0, err
	}

	var result struct {
		Mid int64 `json:"mid"`
	}
	if err := json.Unmarshal(resp.Data, &result); err != nil {
		return 0, fmt.Errorf("解析用户信息失败: %w", err)
	}

	return result.Mid, nil
}
