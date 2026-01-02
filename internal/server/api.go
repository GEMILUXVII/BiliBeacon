package server

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"time"

	"github.com/gemiclub/bililive-go/internal/config"
)

// Server HTTP API 服务器
type Server struct {
	cfg      *config.Config
	addr     string
	mux      *http.ServeMux
	server   *http.Server
	handlers APIHandlers
}

// APIHandlers API 处理器接口
type APIHandlers interface {
	GetStatus() *StatusResponse
	GetRooms() []*RoomInfo
	AddRoom(uid int64, name string) error
	RemoveRoom(uid int64) error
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
	addr := fmt.Sprintf(":%d", cfg.Server.Port)
	if cfg.Server.Port == 0 {
		addr = ":8080"
	}

	s := &Server{
		cfg:      cfg,
		addr:     addr,
		mux:      http.NewServeMux(),
		handlers: handlers,
	}

	s.setupRoutes()
	return s
}

// setupRoutes 设置路由
func (s *Server) setupRoutes() {
	s.mux.HandleFunc("/api/status", s.handleStatus)
	s.mux.HandleFunc("/api/rooms", s.handleRooms)
	s.mux.HandleFunc("/api/room/add", s.handleAddRoom)
	s.mux.HandleFunc("/api/room/remove", s.handleRemoveRoom)
	s.mux.HandleFunc("/health", s.handleHealth)
}

// Start 启动服务器
func (s *Server) Start() error {
	s.server = &http.Server{
		Addr:         s.addr,
		Handler:      s.mux,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
	}

	log.Printf("HTTP API 服务器已启动: %s", s.addr)
	go func() {
		if err := s.server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Printf("HTTP 服务器错误: %v", err)
		}
	}()

	return nil
}

// Stop 停止服务器
func (s *Server) Stop() error {
	if s.server != nil {
		return s.server.Close()
	}
	return nil
}

// handleStatus 处理状态请求
func (s *Server) handleStatus(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		s.jsonResponse(w, 405, "Method Not Allowed", nil)
		return
	}

	status := s.handlers.GetStatus()
	s.jsonResponse(w, 0, "ok", status)
}

// handleRooms 处理房间列表请求
func (s *Server) handleRooms(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		s.jsonResponse(w, 405, "Method Not Allowed", nil)
		return
	}

	rooms := s.handlers.GetRooms()
	s.jsonResponse(w, 0, "ok", rooms)
}

// handleAddRoom 处理添加房间请求
func (s *Server) handleAddRoom(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		s.jsonResponse(w, 405, "Method Not Allowed", nil)
		return
	}

	var req struct {
		UID  int64  `json:"uid"`
		Name string `json:"name"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		s.jsonResponse(w, 400, "Invalid request body", nil)
		return
	}

	if req.UID == 0 {
		s.jsonResponse(w, 400, "UID is required", nil)
		return
	}

	if err := s.handlers.AddRoom(req.UID, req.Name); err != nil {
		s.jsonResponse(w, 500, err.Error(), nil)
		return
	}

	s.jsonResponse(w, 0, "Room added successfully", nil)
}

// handleRemoveRoom 处理移除房间请求
func (s *Server) handleRemoveRoom(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost && r.Method != http.MethodDelete {
		s.jsonResponse(w, 405, "Method Not Allowed", nil)
		return
	}

	uidStr := r.URL.Query().Get("uid")
	if uidStr == "" {
		var req struct {
			UID int64 `json:"uid"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err == nil && req.UID > 0 {
			uidStr = strconv.FormatInt(req.UID, 10)
		}
	}

	uid, err := strconv.ParseInt(uidStr, 10, 64)
	if err != nil || uid == 0 {
		s.jsonResponse(w, 400, "Invalid UID", nil)
		return
	}

	if err := s.handlers.RemoveRoom(uid); err != nil {
		s.jsonResponse(w, 500, err.Error(), nil)
		return
	}

	s.jsonResponse(w, 0, "Room removed successfully", nil)
}

// handleHealth 健康检查
func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("OK"))
}

// jsonResponse 发送 JSON 响应
func (s *Server) jsonResponse(w http.ResponseWriter, code int, message string, data interface{}) {
	w.Header().Set("Content-Type", "application/json")

	resp := APIResponse{
		Code:    code,
		Message: message,
		Data:    data,
	}

	json.NewEncoder(w).Encode(resp)
}
