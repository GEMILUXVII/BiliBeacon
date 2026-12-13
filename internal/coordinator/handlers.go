package coordinator

import (
	"sync"
	"time"

	"github.com/GEMILUXVII/BiliBeacon/internal/atoms/config"
	"github.com/GEMILUXVII/BiliBeacon/internal/monitor"
	"github.com/GEMILUXVII/BiliBeacon/internal/server"
)

const Version = "v0.17.1"

// APIHandlers implements server.APIHandlers interface.
// It acts as an adapter between the HTTP server and the monitor layer.
type APIHandlers struct {
	cfg        *config.Config
	mgr        *monitor.Manager
	startTime  time.Time
	configPath string
	editMu     sync.Mutex
}

// NewAPIHandlers creates a new API handlers adapter.
func NewAPIHandlers(cfg *config.Config, mgr *monitor.Manager, startTime time.Time, configPath string) *APIHandlers {
	return &APIHandlers{
		cfg:        cfg,
		mgr:        mgr,
		startTime:  startTime,
		configPath: configPath,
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
		for _, sub := range h.cfg.SubscriptionSnapshot() {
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

func (h *APIHandlers) ReplaceSubscriptions(revision string, next []config.Subscription) error {
	h.editMu.Lock()
	defer h.editMu.Unlock()
	before := h.cfg.SubscriptionSnapshot()
	if err := h.cfg.ReplaceSubscriptions(h.configPath, revision, next); err != nil {
		return err
	}
	h.mgr.ApplySubscriptions(before, h.cfg.SubscriptionSnapshot())
	return nil
}
