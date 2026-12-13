package coordinator

import (
	"path/filepath"
	"testing"

	"github.com/GEMILUXVII/BiliBeacon/internal/atoms/config"
	"github.com/GEMILUXVII/BiliBeacon/internal/atoms/pusher"
)

func TestExampleConfigCanSwitchFromOneBotToQQOfficial(t *testing.T) {
	// The example leaves Bilibili credentials blank for first-time QR login.
	cfg, err := config.LoadWithoutValidation(filepath.Join("..", "..", "configs", "config.example.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	cfg.Account = config.AccountConfig{SESSDATA: "test", BiliJct: "test", Buvid3: "test", Buvid4: "test"}
	path := filepath.Join(t.TempDir(), "config.yaml")
	if err := config.Save(cfg, path); err != nil {
		t.Fatal(err)
	}
	app, err := NewApp(path, false)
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
