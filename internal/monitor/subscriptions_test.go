package monitor

import (
	"testing"
	"time"

	"github.com/GEMILUXVII/BiliBeacon/internal/atoms/api"
	"github.com/GEMILUXVII/BiliBeacon/internal/atoms/config"
)

func TestTemporaryRoomDoesNotAffectConfiguredRooms(t *testing.T) {
	m := NewManager(&config.Config{}, nil, nil)
	m.upsertLocked(config.Subscription{UID: 1, Features: config.FeatureConfig{LiveReport: true}})
	m.upsertLocked(config.Subscription{UID: 2, Features: config.FeatureConfig{Dynamic: true}})
	if m.rooms[2] != nil {
		t.Error("dynamic-only subscription created a live monitor")
	}
	room := m.rooms[1]
	if room == nil {
		t.Fatal("missing configured room")
	}
	if err := m.AddRoom(99, "temporary", nil, config.FeatureConfig{}); err != nil {
		t.Fatal(err)
	}
	if err := m.RemoveRoom(99); err != nil {
		t.Fatal(err)
	}
	if len(m.rooms) != 1 || m.rooms[1] != room || room.removed {
		t.Error("removing a temporary room affected the configured room")
	}
}

func TestDynamicFilterHandlesRemovedCursorAndStartup(t *testing.T) {
	s := NewDynamicScheduler(&config.Config{}, nil, nil, nil)
	const uid = 12
	s.startTime = time.Unix(100, 0)
	item := func(id string, ts int64) *api.DynamicItem {
		d := &api.DynamicItem{IDStr: id}
		d.Modules.ModuleAuthor.PubTs = api.FlexibleInt(ts)
		return d
	}
	feed := []*api.DynamicItem{item("1005", 105), item("1005", 105), item("1004", 104), item("1003", 99)}
	fresh := s.filterNewDynamics(uid, feed)
	if len(fresh) != 2 || fresh[0].IDStr != "1004" || fresh[1].IDStr != "1005" {
		t.Fatal("expected unique, chronological posts after startup")
	}
	s.lastDynamicIDs[uid] = "1006"
	if len(s.filterNewDynamics(uid, feed)) != 0 {
		t.Fatal("older page replayed when cursor was missing")
	}
}
