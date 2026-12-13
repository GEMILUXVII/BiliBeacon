package server

import (
	"context"
	"encoding/json"
	"io"
	"log"
	"net"
	"net/http"
	"strconv"
	"time"

	"github.com/GEMILUXVII/BiliBeacon/internal/atoms/config"
)

// Server HTTP API 服务器
type Server struct {
	cfg      *config.Config
	addr     string
	mux      *http.ServeMux
	server   *http.Server
	handlers APIHandlers
}

const maxBodySize = 1 << 20 // 1MB，限制请求体大小

// APIHandlers API 处理器接口
type APIHandlers interface {
	GetStatus() *StatusResponse
	GetRooms() []*RoomInfo
	AddRoom(uid int64, name string, targets []config.PushTarget, features config.FeatureConfig) error
	RemoveRoom(uid int64) error
	ReplaceSubscriptions(revision string, next []config.Subscription) error
}

// StatusResponse 状态响应
type StatusResponse struct {
	Version     string    `json:"version"`
	Uptime      int64     `json:"uptime"` // 秒
	StartTime   time.Time `json:"start_time"`
	RoomCount   int       `json:"room_count"`
	LiveCount   int       `json:"live_count"`
	DynamicSubs int       `json:"dynamic_subs"`
}

// RoomInfo 直播间信息
type RoomInfo struct {
	UID       int64  `json:"uid"`
	RoomID    int64  `json:"room_id"`
	Name      string `json:"name"`
	IsLive    bool   `json:"is_live"`
	Connected bool   `json:"connected"`
}

// APIResponse 通用 API 响应
type APIResponse struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

// NewServer 创建 HTTP 服务器
func NewServer(cfg *config.Config, handlers APIHandlers) *Server {
	port := cfg.Server.Port
	if port == 0 {
		port = 8080
	}
	host := cfg.Server.Host
	if host == "" && cfg.Server.Web {
		host = "127.0.0.1"
	}
	addr := net.JoinHostPort(host, strconv.Itoa(port))

	s := &Server{
		cfg:      cfg,
		addr:     addr,
		mux:      http.NewServeMux(),
		handlers: handlers,
	}

	s.setupRoutes()
	return s
}

// authMiddleware API Key 认证中间件
func (s *Server) authMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// 如果未配置 API Key，跳过认证
		if s.cfg.Server.APIKey == "" {
			next(w, r)
			return
		}

		// 从 Header 或 Query 获取 API Key
		apiKey := r.Header.Get("X-API-Key")
		if apiKey == "" {
			apiKey = r.URL.Query().Get("api_key")
		}

		if apiKey != s.cfg.Server.APIKey {
			s.jsonError(w, http.StatusUnauthorized, "Unauthorized: invalid or missing API key")
			return
		}

		next(w, r)
	}
}

// setupRoutes 设置路由
func (s *Server) setupRoutes() {
	// 公开端点
	s.mux.HandleFunc("/health", s.handleHealth)
	if s.cfg.Server.Web {
		s.setupConsole()
	}

	// 只读端点 (需认证)
	s.mux.HandleFunc("/api/status", s.authMiddleware(s.handleStatus))
	s.mux.HandleFunc("/api/rooms", s.authMiddleware(s.handleRooms))

	// 写操作端点 (需认证)
	s.mux.HandleFunc("/api/room/add", s.authMiddleware(s.handleAddRoom))
	s.mux.HandleFunc("/api/room/remove", s.authMiddleware(s.handleRemoveRoom))
}

// Start 启动服务器
func (s *Server) Start() error {
	ln, err := net.Listen("tcp", s.addr)
	if err != nil {
		return err
	}

	s.server = &http.Server{
		Addr:         s.addr,
		Handler:      s.loggingMiddleware(s.mux),
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
	}

	log.Printf("HTTP API 服务器已启动: %s (认证: %v)", s.addr, s.cfg.Server.APIKey != "")
	if s.cfg.Server.Web {
		log.Printf("订阅管理页 http://%s/", s.addr)
	}
	go func() {
		if err := s.server.Serve(ln); err != nil && err != http.ErrServerClosed {
			log.Printf("HTTP 服务器错误: %v", err)
		}
	}()

	return nil
}

// loggingMiddleware 请求日志中间件
func (s *Server) loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		next.ServeHTTP(w, r)
		log.Printf("[API] %s %s %s", r.Method, r.URL.Path, time.Since(start))
	})
}

// Stop 停止服务器
func (s *Server) Stop() error {
	if s.server != nil {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		return s.server.Shutdown(ctx)
	}
	return nil
}

// handleStatus 处理状态请求
func (s *Server) handleStatus(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		s.jsonError(w, http.StatusMethodNotAllowed, "Method Not Allowed")
		return
	}

	status := s.handlers.GetStatus()
	s.jsonSuccess(w, status)
}

// handleRooms 处理房间列表请求
func (s *Server) handleRooms(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		s.jsonError(w, http.StatusMethodNotAllowed, "Method Not Allowed")
		return
	}

	rooms := s.handlers.GetRooms()
	s.jsonSuccess(w, rooms)
}

// handleAddRoom 处理添加房间请求
func (s *Server) handleAddRoom(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		s.jsonError(w, http.StatusMethodNotAllowed, "Method Not Allowed")
		return
	}

	var req struct {
		UID      int64                 `json:"uid"`
		Name     string                `json:"name"`
		Targets  []config.PushTarget   `json:"targets"`
		Features *config.FeatureConfig `json:"features"`
	}

	if ok := s.decodeJSON(w, r, &req); !ok {
		return
	}

	if req.UID == 0 {
		s.jsonError(w, http.StatusBadRequest, "UID is required")
		return
	}

	if err := s.cfg.Push.ValidateTargets(req.Targets); err != nil {
		s.jsonError(w, http.StatusBadRequest, err.Error())
		return
	}

	features := config.FeatureConfig{}
	if req.Features != nil {
		features = *req.Features
	}

	if err := s.handlers.AddRoom(req.UID, req.Name, req.Targets, features); err != nil {
		s.jsonError(w, http.StatusInternalServerError, err.Error())
		return
	}

	s.jsonSuccess(w, map[string]string{"message": "Room added successfully"})
}

// handleRemoveRoom 处理移除房间请求
func (s *Server) handleRemoveRoom(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost && r.Method != http.MethodDelete {
		s.jsonError(w, http.StatusMethodNotAllowed, "Method Not Allowed")
		return
	}

	uidStr := r.URL.Query().Get("uid")
	if uidStr == "" {
		var req struct {
			UID int64 `json:"uid"`
		}
		if ok := s.decodeJSON(w, r, &req); ok && req.UID > 0 {
			uidStr = strconv.FormatInt(req.UID, 10)
		}
	}

	uid, err := strconv.ParseInt(uidStr, 10, 64)
	if err != nil || uid == 0 {
		s.jsonError(w, http.StatusBadRequest, "Invalid UID")
		return
	}

	if err := s.handlers.RemoveRoom(uid); err != nil {
		s.jsonError(w, http.StatusInternalServerError, err.Error())
		return
	}

	s.jsonSuccess(w, map[string]string{"message": "Room removed successfully"})
}

// handleHealth 健康检查
func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	if _, err := w.Write([]byte("OK")); err != nil {
		log.Printf("health write failed: %v", err)
	}
}

// decodeJSON 对请求体做大小限制并禁止未知字段
func (s *Server) decodeJSON(w http.ResponseWriter, r *http.Request, dst interface{}) bool {
	r.Body = http.MaxBytesReader(w, r.Body, maxBodySize)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		s.jsonError(w, http.StatusBadRequest, "Invalid request body")
		return false
	}
	if err := dec.Decode(&struct{}{}); err != io.EOF {
		s.jsonError(w, http.StatusBadRequest, "Invalid request body")
		return false
	}
	return true
}

// jsonSuccess 发送成功响应
func (s *Server) jsonSuccess(w http.ResponseWriter, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(APIResponse{
		Code:    0,
		Message: "ok",
		Data:    data,
	}); err != nil {
		log.Printf("json success encode failed: %v", err)
	}
}

// jsonError 发送错误响应
func (s *Server) jsonError(w http.ResponseWriter, httpStatus int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(httpStatus)
	if err := json.NewEncoder(w).Encode(APIResponse{
		Code:    httpStatus,
		Message: message,
	}); err != nil {
		log.Printf("json error encode failed: %v", err)
	}
}
