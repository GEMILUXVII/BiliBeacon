package server

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/GEMILUXVII/BiliBeacon/internal/atoms/config"
)

type qqRoomHandler struct {
	APIHandlers
	targets []config.PushTarget
}

func (h *qqRoomHandler) AddRoom(_ int64, _ string, targets []config.PushTarget, _ config.FeatureConfig) error {
	h.targets = targets
	return nil
}

func TestAddRoomValidatesQQOfficialTarget(t *testing.T) {
	h := &qqRoomHandler{}
	s := NewServer(&config.Config{Push: config.PushConfig{Type: "qqofficial"}, Server: config.ServerConfig{APIKey: "test"}}, h)
	for _, tc := range []struct {
		target string
		status int
	}{
		{`{"type":"group","id":123}`, 400},
		{`{"type":"private","group_openid":"abc"}`, 400},
		{`{"type":"group","group_openid":"abc"}`, 200},
	} {
		req := httptest.NewRequest(http.MethodPost, "/api/room/add", strings.NewReader(`{"uid":123,"targets":[`+tc.target+`]}`))
		req.Header.Set("X-API-Key", "test")
		w := httptest.NewRecorder()
		s.mux.ServeHTTP(w, req)
		if w.Code != tc.status {
			t.Fatalf("%s: %d, %s", tc.target, w.Code, w.Body)
		}
	}
	if len(h.targets) != 1 || h.targets[0].GroupOpenID != "abc" {
		t.Fatalf("targets: %+v", h.targets)
	}
}
