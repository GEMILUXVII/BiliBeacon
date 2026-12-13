package server

import (
	"crypto/subtle"
	"embed"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/GEMILUXVII/BiliBeacon/internal/atoms/config"
)

//go:embed web/*
var console embed.FS

// Keep numeric identifiers as decimal strings across the JS boundary. The
// existing room API and webhook payloads retain their original representations.
type editorTarget struct {
	Type        string `json:"type"`
	ID          string `json:"id,omitempty"`
	GroupOpenID string `json:"group_openid,omitempty"`
}

type editorFeatures struct {
	LiveStart  bool `json:"live_start"`
	LiveEnd    bool `json:"live_end"`
	LiveReport bool `json:"live_report"`
	Dynamic    bool `json:"dynamic"`
	AtAll      bool `json:"at_all"`
}

type editorSubscription struct {
	UID      string          `json:"uid"`
	Name     string          `json:"name"`
	Targets  []editorTarget  `json:"targets"`
	Features *editorFeatures `json:"features"`
}

func (s *Server) setupConsole() {
	for route, name := range map[string]string{
		"GET /{$}":         "index.html",
		"GET /console.css": "console.css",
		"GET /console.js":  "console.js",
		"GET /horizon.js":  "horizon.js",
	} {
		s.mux.HandleFunc(route, func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Security-Policy", "default-src 'self'; object-src 'none'; base-uri 'none'; frame-ancestors 'none'; form-action 'none'")
			w.Header().Set("Cache-Control", "no-store")
			w.Header().Set("Referrer-Policy", "no-referrer")
			w.Header().Set("X-Content-Type-Options", "nosniff")
			http.ServeFileFS(w, r, console, "web/"+name)
		})
	}
	s.mux.HandleFunc("/api/subscriptions", s.handleSubscriptions)
}

func (s *Server) handleSubscriptions(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	key := s.cfg.Server.APIKey
	if key == "" || subtle.ConstantTimeCompare([]byte(key), []byte(r.Header.Get("X-API-Key"))) != 1 {
		s.jsonError(w, http.StatusUnauthorized, "管理密钥不正确")
		return
	}
	switch r.Method {
	case http.MethodGet:
	case http.MethodPut:
		var req struct {
			Revision      string               `json:"revision"`
			Subscriptions []editorSubscription `json:"subscriptions"`
		}
		if !s.decodeJSON(w, r, &req) {
			return
		}
		if req.Revision == "" || req.Subscriptions == nil {
			s.jsonError(w, http.StatusBadRequest, "缺少订阅或版本信息")
			return
		}
		next, err := decodeSubscriptions(req.Subscriptions)
		if err == nil {
			err = s.cfg.ValidateSubscriptions(next)
		}
		if err != nil {
			s.jsonError(w, http.StatusBadRequest, err.Error())
			return
		}
		if err := s.handlers.ReplaceSubscriptions(req.Revision, next); err != nil {
			if errors.Is(err, config.ErrSubscriptionConflict) || errors.Is(err, config.ErrFileChanged) {
				s.jsonError(w, http.StatusConflict, err.Error())
			} else {
				s.jsonError(w, http.StatusInternalServerError, "保存失败，请检查 YAML 格式和配置目录的写入权限")
			}
			return
		}
	default:
		w.Header().Set("Allow", "GET, PUT")
		s.jsonError(w, http.StatusMethodNotAllowed, "Method Not Allowed")
		return
	}

	snapshot := s.cfg.SubscriptionSnapshot()
	items := make([]editorSubscription, 0, len(snapshot))
	for _, sub := range snapshot {
		features := editorFeatures(sub.Features)
		item := editorSubscription{UID: strconv.FormatInt(sub.UID, 10), Name: sub.Name, Targets: []editorTarget{}, Features: &features}
		for _, t := range sub.Targets {
			target := editorTarget{Type: t.Type, GroupOpenID: t.GroupOpenID}
			if t.ID != 0 {
				target.ID = strconv.FormatInt(t.ID, 10)
			}
			item.Targets = append(item.Targets, target)
		}
		items = append(items, item)
	}
	s.jsonSuccess(w, map[string]any{
		"revision": config.Revision(snapshot), "push_type": s.cfg.Push.Type, "subscriptions": items,
	})
}

func decodeSubscriptions(items []editorSubscription) ([]config.Subscription, error) {
	result := make([]config.Subscription, 0, len(items))
	for i, it := range items {
		uid, err := strconv.ParseInt(it.UID, 10, 64)
		if err != nil || uid <= 0 || it.Features == nil {
			return nil, fmt.Errorf("第 %d 项缺少有效 UID 或通知选项", i+1)
		}
		sub := config.Subscription{UID: uid, Name: strings.TrimSpace(it.Name), Features: config.FeatureConfig(*it.Features)}
		for _, target := range it.Targets {
			t := config.PushTarget{Type: target.Type, GroupOpenID: strings.TrimSpace(target.GroupOpenID)}
			if target.ID != "" {
				t.ID, err = strconv.ParseInt(target.ID, 10, 64)
				if err != nil || t.ID <= 0 {
					return nil, fmt.Errorf("第 %d 项的群号或 QQ 号无效", i+1)
				}
			}
			sub.Targets = append(sub.Targets, t)
		}
		result = append(result, sub)
	}
	return result, nil
}
