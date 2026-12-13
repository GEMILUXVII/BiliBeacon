package config

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestSubscriptionSavePreservesFileAndChecksConflicts(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.yaml")
	source, err := os.ReadFile("../../../configs/config.example.yaml")
	if err != nil {
		t.Fatal(err)
	}
	source = append(source, []byte("\nextra_setting: preserved # keep this\n")...)
	if err := os.WriteFile(path, source, 0600); err != nil {
		t.Fatal(err)
	}
	cfg, err := LoadWithoutValidation(path)
	if err != nil {
		t.Fatal(err)
	}
	// Values supplied by login or the CLI must not be materialized in YAML.
	cfg.Account.SESSDATA = "runtime-session"
	cfg.Server.APIKey = "runtime-key"
	old := cfg.SubscriptionSnapshot()
	revision := Revision(old)
	edited := old[0]
	edited.Name = "变更后的名称"
	edited.Features.Dynamic = false
	added := Subscription{UID: 42, Targets: []PushTarget{{Type: "private", ID: 12}}, Features: FeatureConfig{Dynamic: true}}
	if err := cfg.ReplaceSubscriptions(path, revision, []Subscription{edited, added}); err != nil {
		t.Fatal(err)
	}
	if old[0].Name == edited.Name || cfg.SubscriptionSnapshot()[1].DynamicSince.IsZero() {
		t.Fatal("snapshot or activation time was lost")
	}
	backup, err := os.ReadFile(path + ".bak")
	if err != nil || !bytes.Equal(backup, source) {
		t.Fatal("expected exact backup")
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	for _, fragment := range []string{"extra_setting: preserved # keep this", "QQ 官方机器人", "变更后的名称", "示例订阅配置"} {
		if !bytes.Contains(data, []byte(fragment)) {
			t.Errorf("missing %q after save", fragment)
		}
	}
	if bytes.Contains(data, []byte("runtime-")) {
		t.Error("runtime credentials leaked")
	}
	reloaded, err := LoadWithoutValidation(path)
	if err != nil || Revision(reloaded.Subscriptions) != Revision(cfg.SubscriptionSnapshot()) {
		t.Fatalf("restart failed: %v", err)
	}
	if err := cfg.ReplaceSubscriptions(path, revision, []Subscription{}); !errors.Is(err, ErrSubscriptionConflict) {
		t.Errorf("stale editor: %v", err)
	}
	external := append(data, []byte("\n# external edit\n")...)
	if err := os.WriteFile(path, external, 0600); err != nil {
		t.Fatal(err)
	}
	if err := cfg.ReplaceSubscriptions(path, Revision(cfg.SubscriptionSnapshot()), []Subscription{}); !errors.Is(err, ErrFileChanged) {
		t.Errorf("external change: %v", err)
	}
	if after, _ := os.ReadFile(path); !bytes.Equal(after, external) {
		t.Error("overwrote external edit")
	}
}

func TestSubscriptionSaveFailureKeepsActiveState(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.yaml")
	const source = "push: {type: qqofficial}\n"
	if err := os.WriteFile(path, []byte(source), 0600); err != nil {
		t.Fatal(err)
	}
	cfg, err := LoadWithoutValidation(path)
	if err != nil {
		t.Fatal(err)
	}
	sub := Subscription{UID: 1, Targets: []PushTarget{{Type: "group", GroupOpenID: "group_A"}}}
	rev := Revision(cfg.SubscriptionSnapshot())
	for _, invalid := range [][]Subscription{
		{sub, sub}, {{UID: -1, Targets: sub.Targets}}, {{UID: 2}}, {{UID: 1, Targets: []PushTarget{{Type: "group", ID: 12}}}},
	} {
		if err := cfg.ReplaceSubscriptions(path, rev, invalid); err == nil {
			t.Error("invalid subscription accepted")
		}
	}
	if err := os.Mkdir(path+".bak", 0700); err != nil {
		t.Fatal(err)
	}
	if err := cfg.ReplaceSubscriptions(path, rev, []Subscription{sub}); err == nil {
		t.Fatal("expected backup error")
	}
	if data, _ := os.ReadFile(path); string(data) != source || len(cfg.SubscriptionSnapshot()) != 0 {
		t.Fatal("state changed after failed save")
	}
	if err := os.Remove(path + ".bak"); err != nil {
		t.Fatal(err)
	}
	if err := cfg.ReplaceSubscriptions(path, rev, []Subscription{sub}); err != nil {
		t.Fatal(err)
	}
	if err := cfg.ReplaceSubscriptions(path, Revision(cfg.SubscriptionSnapshot()), []Subscription{}); err != nil {
		t.Fatal(err)
	}
	reloaded, err := LoadWithoutValidation(path)
	if err != nil || len(reloaded.Subscriptions) != 0 {
		t.Fatalf("empty list not persisted: %v", err)
	}
}
