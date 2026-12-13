package monitor

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"errors"
	"image/png"
	"path/filepath"
	"slices"
	"testing"

	"github.com/GEMILUXVII/BiliBeacon/internal/atoms/api"
	"github.com/GEMILUXVII/BiliBeacon/internal/atoms/config"
	"github.com/GEMILUXVII/BiliBeacon/internal/atoms/pusher"
	"github.com/GEMILUXVII/BiliBeacon/internal/atoms/storage"
)

type recordedDelivery struct {
	target int64
	link   string
}

type recordingPusher struct {
	pusher.Pusher
	failTarget int64
	calls      []recordedDelivery
	lastImage  []byte
}

func (p *recordingPusher) SendMessages(target pusher.Target, messages []pusher.Message) error {
	p.calls = append(p.calls, recordedDelivery{target.ID, messages[1].Content})
	if target.ID == p.failTarget {
		return errors.New("target unavailable")
	}
	var err error
	p.lastImage, err = base64.StdEncoding.DecodeString(messages[0].Content)
	return err
}

func TestDynamicDeliveryResumesFailedTargetAfterRestart(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "beacon.db")
	store, err := storage.NewHybridStorage(&storage.HybridConfig{SQLitePath: dbPath})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = store.Close() })
	if err := store.SetLastDynamicID(1, "100"); err != nil {
		t.Fatal(err)
	}
	sub := &config.Subscription{
		UID:     1,
		Targets: []config.PushTarget{{Type: "group", ID: 1}, {Type: "group", ID: 2}},
	}
	const link = "https://t.bilibili.com/"
	feed := []*api.DynamicItem{{IDStr: "102"}, {IDStr: "101"}, {IDStr: "100"}}
	push := &recordingPusher{failTarget: 2}
	s := NewDynamicScheduler(&config.Config{}, nil, push, store)

	if err := s.deliverNewDynamics(sub, feed); err == nil {
		t.Fatal("expected target failure")
	}
	want := []recordedDelivery{{1, link + "101"}, {2, link + "101"}}
	if !slices.Equal(push.calls, want) {
		t.Fatalf("first poll = %v, want %v", push.calls, want)
	}
	if id, err := store.GetLastDynamicID(1); id != "100" || err != nil {
		t.Fatalf("cursor after partial send = %q, %v", id, err)
	}

	if err := store.Close(); err != nil {
		t.Fatal(err)
	}
	store, err = storage.NewHybridStorage(&storage.HybridConfig{SQLitePath: dbPath})
	if err != nil {
		t.Fatal(err)
	}
	push = &recordingPusher{}
	s = NewDynamicScheduler(&config.Config{}, nil, push, store)
	for range 2 {
		if err := s.deliverNewDynamics(sub, feed); err != nil {
			t.Fatal(err)
		}
	}
	want = []recordedDelivery{{2, link + "101"}, {1, link + "102"}, {2, link + "102"}}
	if !slices.Equal(push.calls, want) {
		t.Fatalf("calls after restart = %v, want %v", push.calls, want)
	}
	if id, err := store.GetLastDynamicID(1); id != "102" || err != nil {
		t.Fatalf("cursor after successful retry = %q, %v", id, err)
	}
}

func TestForwardNotificationRendersOriginalArticle(t *testing.T) {
	var item api.DynamicItem
	const payload = `{
		"id_str":"102","type":"DYNAMIC_TYPE_FORWARD",
		"modules":{"module_author":{"name":"转发作者"},"module_dynamic":{"desc":{"text":"转发附言"}}},
		"orig":{"id_str":"101","type":"DYNAMIC_TYPE_ARTICLE","modules":{
			"module_author":{"name":"原作者"},
			"module_dynamic":{"major":{"type":"MAJOR_TYPE_ARTICLE","article":{"title":"原专栏","id":1}}}
		}}
	}`
	if err := json.Unmarshal([]byte(payload), &item); err != nil {
		t.Fatal(err)
	}
	if card := makeDynamicCardData(item.Orig); card.Major == nil || card.Major.Article.Title != "原专栏" {
		t.Fatal("original article title was dropped")
	}
	push := &recordingPusher{}
	s := NewDynamicScheduler(&config.Config{Image: config.ImageConfig{Width: 640}}, nil, push, nil)
	target := pusher.Target{Type: "group", ID: 1}
	cardHeight := func() int {
		if err := s.dynamicNotification(&item)(target); err != nil {
			t.Fatal(err)
		}
		cfg, err := png.DecodeConfig(bytes.NewReader(push.lastImage))
		if err != nil {
			t.Fatal(err)
		}
		if cfg.Width != 640 {
			t.Fatalf("dynamic image width = %d, want 640", cfg.Width)
		}
		return cfg.Height
	}
	withOriginal := cardHeight()
	item.Orig = nil
	if withoutOriginal := cardHeight(); withOriginal <= withoutOriginal {
		t.Fatalf("forward with original = %dpx, without = %dpx", withOriginal, withoutOriginal)
	}
}
