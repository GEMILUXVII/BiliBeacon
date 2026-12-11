package monitor

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"image/png"
	"testing"

	"github.com/GEMILUXVII/BiliBeacon/internal/atoms/api"
	"github.com/GEMILUXVII/BiliBeacon/internal/atoms/config"
	"github.com/GEMILUXVII/BiliBeacon/internal/atoms/pusher"
)

type recordingPusher struct {
	pusher.Pusher
	lastImage []byte
}

func (p *recordingPusher) SendMessages(_ pusher.Target, messages []pusher.Message) error {
	var err error
	p.lastImage, err = base64.StdEncoding.DecodeString(messages[0].Content)
	return err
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
	s := NewDynamicScheduler(&config.Config{}, nil, push, nil)
	sub := config.Subscription{Targets: []config.PushTarget{{Type: "group", ID: 1}}}
	cardHeight := func() int {
		var succeeded bool
		if err := s.sendDynamicNotification(sub, &item, &succeeded); err != nil || !succeeded {
			t.Fatalf("send notification: succeeded=%v, err=%v", succeeded, err)
		}
		cfg, err := png.DecodeConfig(bytes.NewReader(push.lastImage))
		if err != nil {
			t.Fatal(err)
		}
		return cfg.Height
	}
	withOriginal := cardHeight()
	item.Orig = nil
	if withoutOriginal := cardHeight(); withOriginal <= withoutOriginal {
		t.Fatalf("forward with original = %dpx, without = %dpx", withOriginal, withoutOriginal)
	}
}
