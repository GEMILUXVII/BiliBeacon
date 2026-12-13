// Package auth manages Bilibili web login and session renewal.
package auth

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"strconv"
	"strings"
	"time"

	"golang.org/x/net/publicsuffix"
)

const (
	passport  = "https://passport.bilibili.com/x/passport-login/web"
	navURL    = "https://api.bilibili.com/x/web-interface/nav"
	deviceURL = "https://api.bilibili.com/x/frontend/finger/spi"
	home      = "https://www.bilibili.com/"
	UserAgent = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36"
)

var (
	ErrLoggedOut = errors.New("B 站账号未登录")
	errRelogin   = errors.New("请重新扫码登录")
	site         = &url.URL{Scheme: "https", Host: "www.bilibili.com", Path: "/"}
)

// Cookies contains only the fields used by BiliBeacon, never a refresh token.
type Cookies struct {
	SESSDATA      string `json:"sessdata"`
	BiliJct       string `json:"bili_jct"`
	Buvid3        string `json:"buvid3"`
	Buvid4        string `json:"buvid4"`
	DedeUserID    string `json:"DedeUserID,omitempty"`
	DedeUserIDMd5 string `json:"DedeUserID__ckMd5,omitempty"`
	SID           string `json:"sid,omitempty"`
}

func (c Cookies) list() []*http.Cookie {
	var cookies []*http.Cookie
	for _, kv := range [][2]string{
		{"SESSDATA", c.SESSDATA}, {"bili_jct", c.BiliJct}, {"buvid3", c.Buvid3},
		{"buvid4", c.Buvid4}, {"DedeUserID", c.DedeUserID},
		{"DedeUserID__ckMd5", c.DedeUserIDMd5}, {"sid", c.SID},
	} {
		if kv[1] != "" {
			cookies = append(cookies, &http.Cookie{Name: kv[0], Value: kv[1], Domain: "bilibili.com", Path: "/", Secure: true})
		}
	}
	return cookies
}

func (c Cookies) Header() string {
	req := http.Request{Header: make(http.Header)}
	for _, cookie := range c.list() {
		req.AddCookie(cookie)
	}
	return req.Header.Get("Cookie")
}

func (c Cookies) valid() bool {
	if c.SESSDATA == "" || c.BiliJct == "" || c.Buvid3 == "" || c.Buvid4 == "" {
		return false
	}
	for _, cookie := range c.list() {
		if cookie.Valid() != nil {
			return false
		}
	}
	return true
}

// Each attempt has its own jar. A failed candidate must never mutate the active session.
type loginClient struct {
	http *http.Client
}

func newLoginClient(transport http.RoundTripper, cookies Cookies) *loginClient {
	jar, _ := cookiejar.New(&cookiejar.Options{PublicSuffixList: publicsuffix.List})
	jar.SetCookies(site, cookies.list())
	return &loginClient{http: &http.Client{
		Transport: transport, Jar: jar, Timeout: 10 * time.Second,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}}
}

func (c *loginClient) cookies() Cookies {
	fields := make(map[string]string)
	for _, cookie := range c.http.Jar.Cookies(site) {
		fields[cookie.Name] = cookie.Value
	}
	return Cookies{
		SESSDATA: fields["SESSDATA"], BiliJct: fields["bili_jct"],
		Buvid3: fields["buvid3"], Buvid4: fields["buvid4"], DedeUserID: fields["DedeUserID"],
		DedeUserIDMd5: fields["DedeUserID__ckMd5"], SID: fields["sid"],
	}
}

// Only fixed Bilibili endpoints are used. Never propagate URLs, response text or
// transport errors containing QR keys, CSRF values or other secrets.
func (c *loginClient) request(ctx context.Context, endpoint string, form url.Values) ([]byte, error) {
	method := http.MethodGet
	var body io.Reader
	if form != nil {
		method = http.MethodPost
		body = strings.NewReader(form.Encode())
	}
	req, err := http.NewRequestWithContext(ctx, method, endpoint, body)
	if err != nil {
		return nil, errors.New("无法创建 B 站登录请求")
	}
	req.Header.Set("User-Agent", UserAgent)
	req.Header.Set("Referer", home)
	if form != nil {
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	}
	resp, err := c.http.Do(req)
	if err != nil {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		return nil, errors.New("无法连接 B 站登录接口")
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("B 站登录接口 HTTP %d", resp.StatusCode)
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return nil, errors.New("读取 B 站登录响应失败")
	}
	return data, nil
}

func (c *loginClient) api(ctx context.Context, endpoint string, form url.Values, out any) error {
	body, err := c.request(ctx, endpoint, form)
	if err != nil {
		return err
	}
	var response struct {
		Code *int            `json:"code"`
		Data json.RawMessage `json:"data"`
	}
	if json.Unmarshal(body, &response) != nil || response.Code == nil {
		return errors.New("B 站登录响应格式错误")
	}
	switch *response.Code {
	case 0:
		if out != nil && json.Unmarshal(response.Data, out) != nil {
			return errors.New("B 站登录响应数据不完整")
		}
		return nil
	case -101:
		return ErrLoggedOut
	case -111, 86095:
		return fmt.Errorf("B 站续期凭据不匹配 (%d)，%w", *response.Code, errRelogin)
	default:
		return fmt.Errorf("B 站登录接口错误 (%d)", *response.Code)
	}
}

func (c *loginClient) verify(ctx context.Context, expectedUID int64) (int64, error) {
	var account struct {
		LoggedIn bool  `json:"isLogin"`
		UID      int64 `json:"mid"`
	}
	if err := c.api(ctx, navURL, nil, &account); err != nil {
		return 0, err
	}
	if !account.LoggedIn || account.UID <= 0 {
		return 0, ErrLoggedOut
	}
	id := c.cookies().DedeUserID
	if (expectedUID != 0 && account.UID != expectedUID) || (id != "" && id != strconv.FormatInt(account.UID, 10)) {
		return 0, fmt.Errorf("B 站账号校验不一致，%w", errRelogin)
	}
	return account.UID, nil
}
