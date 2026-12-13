package coordinator

import (
	"path/filepath"
	"testing"

	"github.com/GEMILUXVII/BiliBeacon/internal/atoms/config"
	"github.com/GEMILUXVII/BiliBeacon/internal/atoms/pusher"
)

func TestExampleConfigCanSwitchFromOneBotToQQOfficial(t *testing.T) {
	app, err := NewApp(filepath.Join("..", "..", "configs", "config.example.yaml"), false)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := app.createPusher().(*pusher.OneBotPusher); !ok {
		t.Fatal("example should default to OneBot")
	}
	t.Setenv("BILIBEACON_QQ_APP_ID", "123")
	t.Setenv("BILIBEACON_QQ_APP_SECRET", "test-key")
	app.cfg.Push.Type = "qqofficial"
	if err := app.cfg.Validate(); err == nil {
		t.Fatal("accepted a numeric OneBot group ID")
	}
	app.cfg.Subscriptions[0].Targets = []config.PushTarget{{Type: "group", GroupOpenID: "AABBCCDD"}}
	if err := app.cfg.Validate(); err != nil {
		t.Fatal(err)
	}
	if _, ok := app.createPusher().(*pusher.QQOfficialPusher); !ok {
		t.Fatal("wrong pusher for qqofficial")
	}
}
