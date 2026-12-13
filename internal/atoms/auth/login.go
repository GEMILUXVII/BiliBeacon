package auth

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/url"
	"strings"
	"time"
)

const (
	PollInterval = 2 * time.Second
	LoginTimeout = 180 * time.Second
)

type qrCode struct {
	URL string `json:"url"`
	Key string `json:"qrcode_key"`
}

type pollResult struct {
	Code         *int   `json:"code"`
	URL          string `json:"url"`
	RefreshToken string `json:"refresh_token"`
}

func (c *loginClient) start(ctx context.Context) (qrCode, error) {
	var device struct {
		Buvid3 string `json:"b_3"`
		Buvid4 string `json:"b_4"`
	}
	if err := c.api(ctx, deviceURL, nil, &device); err != nil {
		return qrCode{}, fmt.Errorf("获取设备标识失败: %w", err)
	}
	if device.Buvid3 == "" || device.Buvid4 == "" {
		return qrCode{}, errors.New("B 站未返回完整的设备标识")
	}
	c.http.Jar.SetCookies(site, Cookies{Buvid3: device.Buvid3, Buvid4: device.Buvid4}.list())
	var qr qrCode
	if err := c.api(ctx, passport+"/qrcode/generate", nil, &qr); err != nil {
		return qrCode{}, fmt.Errorf("获取二维码失败: %w", err)
	}
	if qr.Key == "" || qr.URL == "" {
		return qrCode{}, errors.New("二维码数据不完整")
	}
	return qr, nil
}

func (c *loginClient) poll(ctx context.Context, key string) (pollResult, error) {
	var result pollResult
	err := c.api(ctx, passport+"/qrcode/poll?qrcode_key="+url.QueryEscape(key), nil, &result)
	if err == nil && result.Code == nil {
		err = errors.New("缺少二维码登录状态")
	}
	return result, err
}

// Some responses supply credentials only in the callback. Never visit that
// address or unescape SESSDATA: the percent escapes are part of the cookie.
func callbackCookies(callback string) Cookies {
	u, err := url.Parse(callback)
	if err != nil {
		return Cookies{}
	}
	var result Cookies
	for _, part := range strings.Split(u.RawQuery, "&") {
		name, value, _ := strings.Cut(part, "=")
		switch name {
		case "SESSDATA":
			result.SESSDATA = value
		case "bili_jct":
			result.BiliJct = value
		case "DedeUserID":
			result.DedeUserID = value
		case "DedeUserID__ckMd5":
			result.DedeUserIDMd5 = value
		}
	}
	return result
}

func (c *loginClient) complete(ctx context.Context, result pollResult) (session, error) {
	cookies := c.cookies()
	if cookies.SESSDATA == "" || cookies.BiliJct == "" {
		fallback := callbackCookies(result.URL)
		if cookies.SESSDATA != "" {
			fallback.SESSDATA = cookies.SESSDATA
		}
		if cookies.BiliJct != "" {
			fallback.BiliJct = cookies.BiliJct
		}
		if cookies.DedeUserID != "" {
			fallback.DedeUserID = cookies.DedeUserID
		}
		c.http.Jar.SetCookies(site, fallback.list())
	}
	if !c.cookies().valid() {
		return session{}, errors.New("B 站未返回完整的登录 Cookie")
	}
	uid, err := c.verify(ctx, 0)
	if err != nil {
		return session{}, fmt.Errorf("扫码账号校验失败: %w", err)
	}
	return session{
		UID: uid, Cookies: c.cookies(), RefreshToken: result.RefreshToken, CheckedAt: time.Now(),
	}, nil
}

func (m *Manager) login(ctx context.Context) error {
	fmt.Println("正在获取 BiliBeacon 登录二维码…")
	c := newLoginClient(m.transport, Cookies{})
	qr, err := c.start(ctx)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(ctx, LoginTimeout)
	defer cancel()
	PrintQRCodeToTerminal(qr.URL)
	page := showLoginPage(qr.URL)
	defer page.close()

	ticker := time.NewTicker(PollInterval)
	defer ticker.Stop()
	scanned := false
	for {
		select {
		case <-ctx.Done():
			return errors.New("登录超时，请重新运行 -login")
		case <-ticker.C:
		}
		result, err := c.poll(ctx, qr.Key)
		if err != nil {
			log.Printf("轮询登录状态失败: %v", err)
			continue
		}
		switch *result.Code {
		case 86101:
			continue
		case 86090:
			if !scanned {
				fmt.Println("已扫码，请在手机上确认登录。")
				page.setStatus("scanned")
				scanned = true
			}
		case 86038:
			return errors.New("二维码已失效，请重新运行 -login")
		case 0:
			page.setStatus("verifying")
			s, err := c.complete(ctx, result)
			if err != nil {
				return err
			}
			s.ConfigHash = m.current.Load().ConfigHash
			if err := m.install(s); err != nil {
				return err
			}
			page.setStatus("saved")
			log.Printf("B 站登录成功，已保存会话 (UID=%d)", s.UID)
			if s.RefreshToken == "" {
				log.Println("B 站未返回续期令牌，会话失效后请重新扫码")
			}
			return nil
		default:
			return fmt.Errorf("未知扫码状态 (%d)", *result.Code)
		}
	}
}
