package auth

import (
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

type transportFunc func(*http.Request) (*http.Response, error)

func (f transportFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func reply(body string, cookies ...string) (*http.Response, error) {
	h := http.Header{}
	for _, c := range cookies {
		h.Add("Set-Cookie", c+"; Domain=.bilibili.com; Path=/; Secure")
	}
	return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(body)), Header: h}, nil
}

func TestScanAndRestore(t *testing.T) {
	client := newLoginClient(transportFunc(func(r *http.Request) (*http.Response, error) {
		switch r.URL.String() {
		case deviceURL:
			return reply(`{"code":0,"data":{"b_3":"dev3","b_4":"dev4"}}`)
		case passport + "/qrcode/generate":
			if !strings.Contains(r.Header.Get("Cookie"), "buvid3=dev3") {
				t.Error("missing device cookie")
			}
			return reply(`{"code":0,"data":{"url":"https://example.com/","qrcode_key":"qr-key"}}`)
		case passport + "/qrcode/poll?qrcode_key=qr-key":
			return reply(`{"code":0,"data":{"code":0,"refresh_token":"token","url":"https://example.com/?SESSDATA=wrong"}}`,
				"SESSDATA=abc%2Cdef", "bili_jct=csrf", "DedeUserID=42")
		case navURL:
			if !strings.Contains(r.Header.Get("Cookie"), "SESSDATA=abc%2Cdef") {
				t.Error("poll cookies were lost or decoded")
			}
			return reply(`{"code":0,"data":{"mid":42,"isLogin":true}}`)
		default:
			t.Fatalf("unexpected request to %s", r.URL.Path)
			return nil, nil
		}
	}), Cookies{})
	qr, err := client.start(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	result, err := client.poll(t.Context(), qr.Key)
	if err != nil {
		t.Fatal(err)
	}
	s, err := client.complete(t.Context(), result)
	if err != nil {
		t.Fatal(err)
	}
	if s.UID != 42 || s.RefreshToken != "token" || s.Cookies.Buvid4 != "dev4" {
		t.Fatal("incomplete login")
	}
	path := filepath.Join(t.TempDir(), "config.yaml")
	m, err := Open(path, Cookies{}, false)
	if err != nil {
		t.Fatal(err)
	}
	s.ConfigHash = m.current.Load().ConfigHash
	if err := m.install(s); err != nil {
		t.Fatal(err)
	}
	restored, err := Open(path, Cookies{}, false)
	if err != nil || restored.Cookies() != s.Cookies || restored.current.Load().RefreshToken != s.RefreshToken {
		t.Fatalf("session not restored: %v", err)
	}
	manual := s.Cookies
	manual.SESSDATA = "manual"
	changed, err := Open(path, manual, false)
	if err != nil || changed.Cookies() != manual || changed.current.Load().RefreshToken != "" {
		t.Fatalf("QR token reused with manual cookies: %v", err)
	}
}

func TestCallbackAndLoginFailures(t *testing.T) {
	got := callbackCookies("https://example.com/?SESSDATA=a%2Cb%2F+&bili_jct=csrf")
	if got.SESSDATA != "a%2Cb%2F+" || got.BiliJct != "csrf" {
		t.Fatal("callback was decoded")
	}
	client := newLoginClient(transportFunc(func(r *http.Request) (*http.Response, error) {
		return nil, errors.New("private transport details")
	}), Cookies{})
	_, err := client.poll(t.Context(), "secret-key")
	if err == nil || strings.Contains(err.Error(), "secret-key") || strings.Contains(err.Error(), "private") {
		t.Fatal("sensitive poll error")
	}
	client.http.Transport = transportFunc(func(*http.Request) (*http.Response, error) {
		return reply(`{"code":0,"data":{}}`)
	})
	if _, err := client.poll(t.Context(), "key"); err == nil {
		t.Fatal("missing status counted as success")
	}
	if _, err := client.verify(t.Context(), 0); !errors.Is(err, ErrLoggedOut) {
		t.Error("accepted anonymous account")
	}
}

func TestRenewal(t *testing.T) {
	for _, mode := range []string{"refresh", "wrong account", "save error", "retry confirmation"} {
		t.Run(mode, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "config.yaml")
			m, err := Open(path, Cookies{}, false)
			if err != nil {
				t.Fatal(err)
			}
			s := session{UID: 42, ConfigHash: m.current.Load().ConfigHash, RefreshToken: "old-token",
				Cookies: Cookies{SESSDATA: "old", BiliJct: "old-csrf", Buvid3: "dev3", Buvid4: "dev4"}}
			if err := m.install(s); err != nil {
				t.Fatal(err)
			}
			if mode == "save error" {
				m.path = filepath.Join(t.TempDir(), "missing", "file")
			}
			refreshes, confirms := 0, 0
			m.transport = transportFunc(func(r *http.Request) (*http.Response, error) {
				switch {
				case r.URL.String() == passport+"/cookie/info?csrf=old-csrf":
					return reply(`{"code":0,"data":{"refresh":true,"timestamp":1700000000000}}`)
				case strings.HasPrefix(r.URL.String(), home+"correspond/1/"):
					return reply(`<div id="1-name">ticket</div>`)
				case r.URL.String() == passport+"/cookie/refresh":
					refreshes++
					if r.Method != "POST" || r.FormValue("refresh_token") != "old-token" || r.FormValue("refresh_csrf") != "ticket" || r.FormValue("csrf") != "old-csrf" {
						t.Error("unexpected renewal form")
					}
					return reply(`{"code":0,"data":{"refresh_token":"new-token"}}`, "SESSDATA=new", "bili_jct=new-csrf")
				case r.URL.String() == navURL:
					if mode == "wrong account" {
						return reply(`{"code":0,"data":{"isLogin":true,"mid":43}}`)
					}
					return reply(`{"code":0,"data":{"isLogin":true,"mid":42}}`)
				case r.URL.String() == passport+"/confirm/refresh":
					confirms++
					fromDisk, err := Open(path, Cookies{}, false)
					if err != nil || fromDisk.Cookies().SESSDATA != "new" || fromDisk.current.Load().PendingToken != "old-token" {
						t.Error("confirmation before durable save")
					}
					if r.FormValue("csrf") != "new-csrf" || r.FormValue("refresh_token") != "old-token" {
						t.Error("wrong confirmation pair")
					}
					if mode == "retry confirmation" && confirms == 1 {
						return nil, errors.New("offline")
					}
					return reply(`{"code":0}`)
				default:
					t.Errorf("unexpected request: %s", r.URL.Path)
					return nil, errors.New("unexpected request")
				}
			})
			var wg sync.WaitGroup
			for range 5 {
				wg.Add(1)
				go func() { defer wg.Done(); m.Recover("old") }()
			}
			wg.Wait()
			if refreshes != 1 {
				t.Fatalf("got %d renewals", refreshes)
			}
			if mode == "wrong account" || mode == "save error" {
				if confirms != 0 || m.Cookies() != s.Cookies {
					t.Error("lost original credentials")
				}
				return
			}
			if confirms != 1 || m.Cookies().SESSDATA != "new" {
				t.Fatal("missing new session")
			}
			restarted, err := Open(path, Cookies{}, false)
			if err != nil {
				t.Fatal(err)
			}
			if mode == "retry confirmation" {
				state := *restarted.current.Load()
				if state.PendingToken == "" || state.RetryAt.IsZero() {
					t.Fatal("confirmation retry was lost")
				}
				state.RetryAt = time.Time{}
				restarted.current.Store(&state)
				restarted.transport = m.transport
				restarted.maintain(t.Context(), "")
				if refreshes != 1 || confirms != 2 {
					t.Fatal("expected only confirmation to retry")
				}
			}
			if restarted.current.Load().PendingToken != "" {
				t.Error("pending token not cleared")
			}
		})
	}
}

func TestLoginPage(t *testing.T) {
	p := &loginPage{}
	p.setStatus("waiting")
	h := p.handler("127.0.0.1:2000", "/test/", []byte("QR"))
	for _, tc := range []struct {
		url  string
		want int
	}{
		{"http://127.0.0.1:2000/test/", 200},
		{"http://127.0.0.1:2000/test/qr.png", 200},
		{"http://example.com/test/qr.png", 404},
		{"http://127.0.0.1:2000/qr.png", 404},
	} {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", tc.url, nil))
		if w.Code != tc.want || w.Header().Get("Cache-Control") != "no-store" {
			t.Errorf("unexpected page response for %s", tc.url)
		}
	}
	p.setStatus("scanned")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("GET", "http://127.0.0.1:2000/test/qr.png", nil))
	if w.Code != 404 {
		t.Error("QR still available after scan")
	}
}
