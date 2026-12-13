package auth

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"math/big"
	"net/url"
	"regexp"
	"strings"
	"time"
)

// Public key used by Bilibili's web client for /correspond/1/.
const correspondModulus = "cb81dd8e02470656da04dd38544446e2a3412051cfe9adc6a330a5ef90228509684960970b91c3360ca29c49e1690ff8fa068cb9dfc6179d1e9585cb9424e847db1ef59f33e37dd4dca8ccfb7631ee9b4a92640d00c8204300152a0ab7cd802889d3445aec69918fe6022b534912e7b095be3424dad1ba81145e969b533181f1"

var refreshCSRF = regexp.MustCompile(`(?i)<[^>]*\sid\s*=\s*["']1-name["'][^>]*>\s*([a-z0-9_-]+)\s*</`)

func (c *loginClient) ticket(ctx context.Context, timestamp int64) (string, error) {
	if timestamp <= 0 {
		return "", errors.New("B 站未返回续期时间")
	}
	n, _ := new(big.Int).SetString(correspondModulus, 16)
	key := &rsa.PublicKey{N: n, E: 65537}
	path, err := rsa.EncryptOAEP(sha256.New(), rand.Reader, key, fmt.Appendf(nil, "refresh_%d", timestamp), nil)
	if err != nil {
		return "", errors.New("无法生成 B 站续期请求")
	}
	html, err := c.request(ctx, home+"correspond/1/"+hex.EncodeToString(path), nil)
	if err != nil {
		return "", err
	}
	match := refreshCSRF.FindSubmatch(html)
	if len(match) != 2 {
		return "", errors.New("B 站续期页面缺少校验信息")
	}
	return string(match[1]), nil
}

// refresh only prepares a candidate. The old token stays usable until the
// caller has durably stored the new cookies and verified the account.
func (c *loginClient) refresh(ctx context.Context, old session) (session, error) {
	var info struct {
		Refresh   *bool `json:"refresh"`
		Timestamp int64 `json:"timestamp"`
	}
	err := c.api(ctx, passport+"/cookie/info?csrf="+url.QueryEscape(old.Cookies.BiliJct), nil, &info)
	switch {
	case errors.Is(err, ErrLoggedOut):
		// A short-lived cookie may expire while its independent token is valid.
		info.Timestamp = time.Now().UnixMilli()
	case err != nil:
		return session{}, err
	case info.Refresh == nil:
		return session{}, errors.New("B 站未返回续期标记")
	case !*info.Refresh:
		return old, nil
	}

	ticket, err := c.ticket(ctx, info.Timestamp)
	if err != nil {
		return session{}, err
	}
	form := url.Values{
		"csrf": {old.Cookies.BiliJct}, "refresh_csrf": {ticket},
		"source": {"main_web"}, "refresh_token": {old.RefreshToken},
	}
	var result struct {
		Token string `json:"refresh_token"`
	}
	if err := c.api(ctx, passport+"/cookie/refresh", form, &result); err != nil {
		return session{}, err
	}
	cookies := c.cookies()
	if strings.TrimSpace(result.Token) == "" || result.Token == old.RefreshToken || !cookies.valid() || cookies.SESSDATA == old.Cookies.SESSDATA {
		return session{}, errors.New("B 站未返回新的完整会话")
	}
	if _, err := c.verify(ctx, old.UID); err != nil {
		return session{}, err
	}
	return session{
		UID: old.UID, ConfigHash: old.ConfigHash, Cookies: c.cookies(),
		RefreshToken: result.Token, PendingToken: old.RefreshToken,
	}, nil
}

func (c *loginClient) confirm(ctx context.Context, s session) error {
	return c.api(ctx, passport+"/confirm/refresh", url.Values{
		"csrf": {s.Cookies.BiliJct}, "refresh_token": {s.PendingToken},
	}, nil)
}
