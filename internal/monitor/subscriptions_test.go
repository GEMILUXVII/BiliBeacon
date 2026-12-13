package monitor

import (
	"sync"
	"testing"
	"time"

	"github.com/GEMILUXVII/BiliBeacon/internal/atoms/api"
	"github.com/GEMILUXVII/BiliBeacon/internal/atoms/config"
	"github.com/GEMILUXVII/BiliBeacon/internal/atoms/danmaku"
)

func TestUpdatePreservesReportsAndTemporaryRooms(t *testing.T) {
	m := NewManager(&config.Config{}, nil, nil)
	if err := m.AddRoom(99, "temporary", nil, config.FeatureConfig{}); err != nil {
		t.Fatal(err)
	}
	initial := []config.Subscription{{UID: 1, Name: "before", Features: config.FeatureConfig{LiveReport: true}}}
	m.ApplySubscriptions(nil, initial)
	room := m.rooms[1]
	if room == nil {
		t.Fatal("missing room")
	}
	room.stats.DanmakuCount = 50
	room.isLive = true
	next := []config.Subscription{
		{UID: 1, Name: "after", Features: config.FeatureConfig{LiveReport: true}, Targets: []config.PushTarget{{Type: "group", ID: 42}}},
		{UID: 2, Features: config.FeatureConfig{Dynamic: true}},
	}
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		for range 100 {
			m.handleDanmaku(room, &danmaku.DanmakuEvent{UID: 23})
			_ = m.GetRooms()
		}
	}()
	for range 100 {
		m.ApplySubscriptions(initial, next)
	}
	wg.Wait()
	if m.rooms[1] != room || room.stats.DanmakuCount != 150 || !room.isLive || room.Name != "after" || room.Targets[0].ID != 42 {
		t.Error("edit reset live state or lost recipients")
	}
	if m.rooms[2] != nil {
		t.Error("dynamic-only subscription opened a live connection")
	}
	m.ApplySubscriptions(next, nil)
	if len(m.rooms) != 1 || m.rooms[99] == nil || !room.removed {
		t.Error("wrong rooms removed")
	}
}

func TestDynamicFilterHandlesRemovedCursorAndActivation(t *testing.T) {
	s := NewDynamicScheduler(&config.Config{}, nil, nil, nil)
	sub := &config.Subscription{UID: 12, DynamicSince: time.Unix(100, 0)}
	s.lastDynamicIDs[sub.UID] = "1001"
	item := func(id string, ts int64) *api.DynamicItem {
		d := &api.DynamicItem{IDStr: id}
		d.Modules.ModuleAuthor.PubTs = api.FlexibleInt(ts)
		return d
	}
	feed := []*api.DynamicItem{item("1005", 105), item("1005", 105), item("1004", 104), item("1003", 99), item("999", 101)}
	fresh := s.filterNewDynamics(sub, feed)
	if len(fresh) != 2 || fresh[0].IDStr != "1004" || fresh[1].IDStr != "1005" {
		t.Fatal("expected unique, chronological posts after activation and cursor")
	}
	s.lastDynamicIDs[sub.UID] = "1006"
	if len(s.filterNewDynamics(sub, feed)) != 0 {
		t.Fatal("older page replayed when cursor was missing")
	}
}
