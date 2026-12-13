package pusher

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"image/png"
	"io"
	"net/http"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

type qqTransport func(*http.Request) (*http.Response, error)

func (f qqTransport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

var testGroup = Target{Type: "group", GroupOpenID: "A1B2C3D4"}

func qqMock(t *testing.T, handle func(string, string, map[string]any) (int, string)) *QQOfficialPusher {
	t.Helper()
	p := NewQQOfficialPusher("appid", "test-secret")
	t.Cleanup(func() { p.Close() })
	p.client.Transport = qqTransport(func(r *http.Request) (*http.Response, error) {
		if r.URL.Scheme != "https" || r.Host != "api.bot.qq.com" || r.Method != "POST" {
			t.Errorf("unexpected request: %s %s", r.Method, r.URL)
		}
		var fields map[string]any
		if err := json.NewDecoder(r.Body).Decode(&fields); err != nil {
			return nil, err
		}
		r.Body.Close()
		auth := r.Header.Get("Authorization")
		if r.URL.Path == "/app/getAppAccessToken" {
			if auth != "" || fields["appId"] != "appid" || fields["clientSecret"] != "test-secret" {
				t.Error("bad token request")
			}
		} else if !strings.HasPrefix(auth, "QQBot ") || fields["clientSecret"] != nil {
			t.Error("missing access token or exposed secret")
		}
		status, body := handle(r.URL.Path, auth, fields)
		return &http.Response{StatusCode: status, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(body))}, nil
	})
	return p
}

func pngFixture(t *testing.T) []byte {
	t.Helper()
	var b bytes.Buffer
	if err := png.Encode(&b, image.NewRGBA(image.Rect(0, 0, 12, 8))); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

const tokenReply = `{"access_token":"abc","expires_in":"7200"}`

func TestQQOfficialGroupCardAndLink(t *testing.T) {
	img := pngFixture(t)
	tokens, uploads, sends := 0, 0, 0
	var lastSeq float64
	p := qqMock(t, func(path, auth string, body map[string]any) (int, string) {
		switch path {
		case "/app/getAppAccessToken":
			tokens++
			return 200, tokenReply
		case "/v2/groups/A1B2C3D4/files":
			uploads++
			if auth != "QQBot abc" || body["file_type"] != float64(1) || body["file_name"] != "bilibeacon.png" || body["file_data"] != base64.StdEncoding.EncodeToString(img) || body["srv_send_msg"] != false {
				t.Error("incorrect image upload")
			}
			return 200, `{"file_info":"opaque-file-info"}`
		case "/v2/groups/A1B2C3D4/messages":
			sends++
			seq, ok := body["msg_seq"].(float64)
			if !ok || seq <= lastSeq || body["msg_id"] != nil || body["event_id"] != nil || auth != "QQBot abc" {
				t.Errorf("invalid proactive send: %v", body)
			}
			lastSeq = seq
			if sends == 1 {
				if body["content"] != "https://t.bilibili.com/42" {
					t.Error("missing caption")
				}
				return 400, `{"err_code":40054010}`
			}
			if sends == 3 {
				if body["msg_type"] != float64(0) || body["content"] != "下播了" || body["media"] != nil {
					t.Errorf("bad text payload: %v", body)
				}
			} else {
				media, _ := body["media"].(map[string]any)
				if media["file_info"] != "opaque-file-info" || body["msg_type"] != float64(7) || body["content"] != nil {
					t.Errorf("bad media: %v", body)
				}
			}
			return 200, `{"id":"ok"}`
		default:
			t.Errorf("unexpected path %s", path)
			return 404, ""
		}
	})
	if err := p.SendMessages(testGroup, []Message{NewImageMessage(img), NewTextMessage("https://t.bilibili.com/42")}); err != nil {
		t.Fatal(err)
	}
	if err := p.SendText(testGroup, "下播了"); err != nil {
		t.Fatal(err)
	}
	if err := p.SendImage(testGroup, img); err != nil {
		t.Fatal(err)
	}
	if tokens != 1 || uploads != 2 || sends != 4 {
		t.Fatalf("tokens=%d uploads=%d sends=%d", tokens, uploads, sends)
	}
}

func TestQQOfficialAtAllUsesTextOnlyAfterImage(t *testing.T) {
	var messages []map[string]any
	p := qqMock(t, func(path, _ string, body map[string]any) (int, string) {
		if path == "/app/getAppAccessToken" {
			return 200, tokenReply
		}
		if strings.HasSuffix(path, "/files") {
			return 200, `{"file_info":"file"}`
		}
		messages = append(messages, body)
		if len(messages) == 2 {
			return 400, `{"code":40054010}`
		}
		return 200, `{"id":"ok"}`
	})
	if err := p.SendMessages(testGroup, []Message{NewAtAllMessage(), NewImageMessage(pngFixture(t)), NewTextMessage("https://live.bilibili.com/123")}); err != nil {
		t.Fatal(err)
	}
	if len(messages) != 3 || messages[0]["media"] == nil || messages[0]["content"] != nil || messages[1]["media"] != nil || messages[2]["content"] != "<qqbot-at-everyone /> 直播间 123" {
		t.Fatalf("unexpected messages: %v", messages)
	}
}

func TestQQOfficialRefreshesExpiredTokenOnce(t *testing.T) {
	tokens, sends := 0, 0
	var seq any
	p := qqMock(t, func(path, auth string, body map[string]any) (int, string) {
		if path == "/app/getAppAccessToken" {
			tokens++
			return 200, fmt.Sprintf(`{"access_token":"tok-%d","expires_in":7200}`, tokens)
		}
		sends++
		if sends == 1 {
			seq = body["msg_seq"]
			return 401, "expired"
		}
		if sends == 2 && (auth != "QQBot tok-2" || body["msg_seq"] != seq) {
			t.Error("refresh should preserve request identity")
		}
		if sends > 2 {
			return 200, `{"err_code":11243}`
		}
		return 200, `{"id":"ok"}`
	})
	if err := p.SendText(testGroup, "A"); err != nil {
		t.Fatal(err)
	}
	if err := p.SendText(testGroup, "B"); err == nil {
		t.Fatal("persistent auth error ignored")
	}
	if sends != 4 || tokens != 3 {
		t.Fatalf("sends=%d tokens=%d", sends, tokens)
	}
}

func TestQQOfficialConcurrentTokenReuse(t *testing.T) {
	var calls atomic.Int32
	var seq sync.Map
	p := qqMock(t, func(path, _ string, body map[string]any) (int, string) {
		if path == "/app/getAppAccessToken" {
			calls.Add(1)
			return 200, tokenReply
		}
		if _, loaded := seq.LoadOrStore(body["msg_seq"], true); loaded {
			t.Error("duplicate sequence")
		}
		return 200, `{"id":"ok"}`
	})
	var wg sync.WaitGroup
	for range 16 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if err := p.SendText(testGroup, "text"); err != nil {
				t.Error(err)
			}
		}()
	}
	wg.Wait()
	if calls.Load() != 1 {
		t.Errorf("requested %d tokens", calls.Load())
	}
	p.refreshAt = time.Now().Add(-time.Second)
	if err := p.SendText(testGroup, "text"); err != nil || calls.Load() != 2 {
		t.Errorf("refresh: calls=%d err=%v", calls.Load(), err)
	}
}

func TestQQOfficialRejectsFailedRequestsWithoutLeakingSecrets(t *testing.T) {
	for _, tc := range []struct {
		name   string
		status int
		body   string
		want   string
	}{
		{"permission", 200, `{"err_code":40034105,"message":"test-secret","trace_id":"trace"}`, "40034105"},
		{"rate", 429, `{"code":40034100}`, "40034100"},
		{"server", 503, "test-secret", "503"},
		{"malformed", 200, "not-json", "响应格式"},
		{"missingID", 200, "{}", "消息 ID"},
		{"token", 200, `{"code":100016,"message":"test-secret"}`, "100016"},
		{"upload", 200, "{}", "file_info"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var calls int
			p := qqMock(t, func(path, _ string, _ map[string]any) (int, string) {
				if path == "/app/getAppAccessToken" && tc.name != "token" {
					return 200, tokenReply
				}
				calls++
				return tc.status, tc.body
			})
			var err error
			if tc.name == "upload" {
				err = p.SendImage(testGroup, pngFixture(t))
			} else {
				err = p.SendText(testGroup, "text")
			}
			if err == nil || !strings.Contains(err.Error(), tc.want) || strings.Contains(err.Error(), "test-secret") || calls != 1 {
				t.Fatalf("calls=%d err=%v", calls, err)
			}
		})
	}
}

func TestQQOfficialRejectsInvalidInputsBeforeSending(t *testing.T) {
	p := NewQQOfficialPusher("id", "secret")
	p.client.Transport = qqTransport(func(*http.Request) (*http.Response, error) {
		t.Error("unexpected network access")
		return nil, errors.New("unexpected request")
	})
	for _, err := range []error{
		p.SendText(Target{Type: "group", ID: 123}, "hi"),
		p.SendText(Target{Type: "private", GroupOpenID: "test"}, "hi"),
		p.SendText(Target{Type: "group", GroupOpenID: "../bad"}, "hi"),
		p.SendText(testGroup, ""),
		p.SendImageBase64(testGroup, "!!!"),
		p.SendImage(testGroup, []byte("not an image")),
		p.SendMessages(testGroup, []Message{NewAtMessage(1)}),
		p.SendMessages(testGroup, []Message{NewImageMessage(pngFixture(t)), NewImageMessage(pngFixture(t))}),
	} {
		if err == nil {
			t.Error("invalid input accepted")
		}
	}
}

func TestQQOfficialOversizePNGUsesJPEG(t *testing.T) {
	img := append(pngFixture(t), make([]byte, 5<<20)...)
	data, name, err := qqImage(img)
	if err != nil || len(data) > 5<<20 || name != "bilibeacon.jpg" || http.DetectContentType(data) != "image/jpeg" {
		t.Fatalf("image %s len=%d err=%v", name, len(data), err)
	}
}
