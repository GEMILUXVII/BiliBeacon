package server

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/GEMILUXVII/BiliBeacon/internal/atoms/config"
)

func TestLegacyConfigServesOnlyHTTPAPI(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.yaml")
	const legacy = "server: {enable: true, web: true, port: 8123, api_key: test-only}\n"
	if err := os.WriteFile(path, []byte(legacy), 0600); err != nil {
		t.Fatal(err)
	}
	cfg, err := config.LoadWithoutValidation(path)
	if err != nil {
		t.Fatal(err)
	}
	s := NewServer(cfg, nil)
	if s.addr != "127.0.0.1:8123" {
		t.Fatalf("unexpected listen address %q", s.addr)
	}

	for _, tc := range []struct {
		method, path, key string
		want              int
	}{
		{"GET", "/health", "", http.StatusOK},
		{"GET", "/api/status", "", http.StatusUnauthorized},
		{"GET", "/api/rooms", "", http.StatusUnauthorized},
		{"GET", "/", "", http.StatusNotFound},
		{"GET", "/console.js", "", http.StatusNotFound},
		{"GET", "/api/subscriptions", "test-only", http.StatusNotFound},
		{"PUT", "/api/subscriptions", "test-only", http.StatusNotFound},
	} {
		req := httptest.NewRequest(tc.method, tc.path, nil)
		req.Header.Set("X-API-Key", tc.key)
		w := httptest.NewRecorder()
		s.mux.ServeHTTP(w, req)
		if w.Code != tc.want {
			t.Errorf("%s %s returned %d, want %d", tc.method, tc.path, w.Code, tc.want)
		}
	}
}
