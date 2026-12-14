package coordinator

import (
	"time"

	"github.com/GEMILUXVII/BiliBeacon/internal/atoms/config"
	"github.com/GEMILUXVII/BiliBeacon/internal/monitor"
	"github.com/GEMILUXVII/BiliBeacon/internal/server"
)

const Version = "v0.17.2"

// APIHandlers implements server.APIHandlers interface.
// It acts as an adapter between the HTTP server and the monitor layer.
type APIHandlers struct {
	cfg       *config.Config
	mgr       *monitor.Manager
	startTime time.Time
}

// NewAPIHandlers creates a new API handlers adapter.
func NewAPIHandlers(cfg *config.Config, mgr *monitor.Manager, startTime time.Time) *APIHandlers {
	return &APIHandlers{
		cfg:       cfg,
		mgr:       mgr,
		startTime: startTime,
	}
}

// GetStatus returns the service status.
func (h *APIHandlers) GetStatus() *server.StatusResponse {
	rooms := h.mgr.GetRooms()
	liveCount := 0
	for _, room := range rooms {
		if room.IsLive {
			liveCount++
		}
	}

	dynamicSubs := 0
	if h.cfg != nil {
		for _, sub := range h.cfg.Subscriptions {
			if sub.Features.Dynamic {
				dynamicSubs++
			}
		}
	}

	return &server.StatusResponse{
		Version:     Version,
		Uptime:      int64(time.Since(h.startTime).Seconds()),
		StartTime:   h.startTime,
		RoomCount:   len(rooms),
		LiveCount:   liveCount,
		DynamicSubs: dynamicSubs,
	}
}

// GetRooms returns the list of monitored rooms.
func (h *APIHandlers) GetRooms() []*server.RoomInfo {
	mgrRooms := h.mgr.GetRooms()
	rooms := make([]*server.RoomInfo, 0, len(mgrRooms))
	for _, r := range mgrRooms {
		rooms = append(rooms, &server.RoomInfo{
			UID:       r.UID,
			RoomID:    r.RoomID,
			Name:      r.Name,
			IsLive:    r.IsLive,
			Connected: r.Connected,
		})
	}
	return rooms
}

// AddRoom adds a room to monitoring.
func (h *APIHandlers) AddRoom(uid int64, name string, targets []config.PushTarget, features config.FeatureConfig) error {
	return h.mgr.AddRoom(uid, name, targets, features)
}

// RemoveRoom removes a room from monitoring.
func (h *APIHandlers) RemoveRoom(uid int64) error {
	return h.mgr.RemoveRoom(uid)
}
