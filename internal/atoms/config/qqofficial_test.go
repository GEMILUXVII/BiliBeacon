package config

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestQQOfficialConfig(t *testing.T) {
	t.Setenv("BILIBEACON_QQ_APP_ID", "")
	t.Setenv("BILIBEACON_QQ_APP_SECRET", "")
	const content = `account: {sessdata: abc, bili_jct: abc, buvid3: abc, buvid4: abc}
push:
  type: qqofficial
  qqofficial:
    app_id: "123"
    app_secret: ""
subscriptions:
- uid: 123
  targets:
  - type: group
    group_openid: "ABC_DEF-123"
  features: {dynamic: true}
`
	path := filepath.Join(t.TempDir(), "qq.yaml")
	if err := os.WriteFile(path, []byte(content), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(path); err == nil || !strings.Contains(err.Error(), "app_secret") {
		t.Fatalf("missing credentials: %v", err)
	}
	t.Setenv("BILIBEACON_QQ_APP_SECRET", "temporary")
	c, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	id, secret := c.Push.QQOfficial.Credentials()
	if id != "123" || secret != "temporary" || c.Push.QQOfficial.AppSecret != "" {
		t.Error("environment fallback persisted or ignored")
	}
	target := c.Subscriptions[0].Targets[0]
	if target.GroupOpenID != "ABC_DEF-123" || target.ID != 0 {
		t.Errorf("wrong group: %+v", target)
	}
	for _, bad := range [][]PushTarget{
		nil,
		{{Type: "private", GroupOpenID: "abc"}},
		{{Type: "group", ID: 12}},
		{{Type: "group", GroupOpenID: "123456789"}},
		{{Type: "group", ID: 12, GroupOpenID: "abc"}},
		{{Type: "group", GroupOpenID: "a/b"}},
	} {
		c.Subscriptions[0].Targets = bad
		if err := c.Validate(); err == nil {
			t.Errorf("bad target accepted: %v", bad)
		}
	}
}

func TestLegacyTargetJSONUnchanged(t *testing.T) {
	target := PushTarget{Type: "group", ID: 123456}
	b, err := json.Marshal(target)
	if err != nil || string(b) != `{"Type":"group","ID":123456}` {
		t.Fatalf("webhook payload changed: %s, %v", b, err)
	}
	for _, kind := range []string{"onebot", "webhook"} {
		p := PushConfig{Type: kind}
		if err := p.ValidateTargets([]PushTarget{target}); err != nil {
			t.Error(err)
		}
	}
}
