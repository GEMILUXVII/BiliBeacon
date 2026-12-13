package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/GEMILUXVII/BiliBeacon/internal/atoms/config"
)

type consoleHandler struct {
	APIHandlers
	cfg  *config.Config
	path string
}

func (h *consoleHandler) ReplaceSubscriptions(revision string, next []config.Subscription) error {
	return h.cfg.ReplaceSubscriptions(h.path, revision, next)
}

func TestSubscriptionConsole(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.yaml")
	const input = `server: {enable: true, api_key: "test-only", port: 8123}
account: {sessdata: "sensitive-cookie"}
push:
  type: qqofficial
  qqofficial: {app_id: "123", app_secret: "sensitive-qq"}
subscriptions: []
`
	if err := os.WriteFile(path, []byte(input), 0600); err != nil {
		t.Fatal(err)
	}
	cfg, err := config.LoadWithoutValidation(path)
	if err != nil {
		t.Fatal(err)
	}
	h := &consoleHandler{cfg: cfg, path: path}
	s := NewServer(cfg, h)
	send := func(method, path, key, body string, status int) string {
		t.Helper()
		r := httptest.NewRequest(method, path, strings.NewReader(body))
		r.Header.Set("X-API-Key", key)
		w := httptest.NewRecorder()
		s.mux.ServeHTTP(w, r)
		if w.Code != status {
			t.Fatalf("got %d, expected %d on %s: %s", w.Code, status, path, w.Body.String())
		}
		for _, secret := range []string{"sensitive-cookie", "sensitive-qq", "test-only"} {
			if strings.Contains(w.Body.String(), secret) {
				t.Fatal("exposed credentials")
			}
		}
		return w.Body.String()
	}
	const api = "/api/subscriptions"
	send("GET", "/", "", "", 404)
	send("GET", api, "test-only", "", 404)
	cfg.Server.Web = true
	s = NewServer(cfg, h)
	if s.addr != "127.0.0.1:8123" {
		t.Fatal("editor not limited to loopback by default")
	}
	for _, asset := range []string{"/", "/console.js", "/console.css", "/horizon.js"} {
		send("GET", asset, "", "", 200)
	}
	send("GET", api+"?api_key=test-only", "", "", 401)
	send("PUT", api, "", "{}", 401)
	send("POST", api, "test-only", "{}", http.StatusMethodNotAllowed)
	var state struct {
		Data struct {
			Revision      string
			Subscriptions []editorSubscription
		}
	}
	body := send("GET", api, "test-only", "", 200)
	if err := json.Unmarshal([]byte(body), &state); err != nil {
		t.Fatal(err)
	}
	request := `{"revision":"` + state.Data.Revision + `","subscriptions":[{"uid":"9223372036854775801","name":"测试","targets":[{"type":"group","group_openid":"GROUP_A"}],"features":{"dynamic":true,"live_start":true}}]}`
	send("PUT", api, "test-only", strings.Replace(request, "GROUP_A", "123456", 1), 400)
	send("PUT", api, "test-only", `{"revision":"`+state.Data.Revision+`","subscriptions":null}`, 400)
	send("PUT", api, "test-only", strings.Replace(request, `"name"`, `"secret"`, 1), 400)
	body = send("PUT", api, "test-only", request, 200)
	if err := json.Unmarshal([]byte(body), &state); err != nil {
		t.Fatal(err)
	}
	if len(state.Data.Subscriptions) != 1 {
		t.Fatal("save failed")
	}
	sub := state.Data.Subscriptions[0]
	if sub.UID != "9223372036854775801" || !sub.Features.Dynamic || !sub.Features.LiveStart || sub.Targets[0].GroupOpenID != "GROUP_A" {
		t.Error("failed to round-trip subscription")
	}
	send("PUT", api, "test-only", request, 409)
}
