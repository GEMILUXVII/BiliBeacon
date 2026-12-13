package config

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

var (
	ErrSubscriptionConflict = errors.New("订阅已被其他页面修改，请重新加载后再编辑")
	ErrFileChanged          = errors.New("配置文件已在外部修改，请重启服务加载最新配置")
)

// SubscriptionSnapshot returns an immutable slice. Writers always replace the
// whole slice, so polling can finish without holding a lock during network I/O.
func (c *Config) SubscriptionSnapshot() []Subscription {
	c.subMu.RLock()
	defer c.subMu.RUnlock()
	return c.Subscriptions
}

// Revision is derived only from editable, non-secret data.
func Revision(subs []Subscription) string {
	data, _ := json.Marshal(subs)
	return fmt.Sprintf("%x", sha256.Sum256(data))
}

func (c *Config) ValidateSubscriptions(subs []Subscription) error {
	seen := make(map[int64]bool, len(subs))
	for i, sub := range subs {
		if sub.UID <= 0 || seen[sub.UID] {
			return fmt.Errorf("第 %d 项 UID 必须为正整数且不能重复", i+1)
		}
		seen[sub.UID] = true
		if strings.ContainsAny(sub.Name, "\r\n\x00") {
			return fmt.Errorf("第 %d 项主播名称包含非法字符", i+1)
		}
		if err := c.Push.ValidateTargets(sub.Targets); err != nil {
			return fmt.Errorf("第 %d 项推送目标无效: %w", i+1, err)
		}
		targets := make(map[PushTarget]bool)
		for _, t := range sub.Targets {
			if t.ID < 0 || targets[t] {
				return fmt.Errorf("第 %d 项推送目标无效或重复", i+1)
			}
			targets[t] = true
		}
	}
	return nil
}

// ReplaceSubscriptions validates and persists a new snapshot before publishing
// it. Never serialize the runtime Config, which may contain imported cookies.
func (c *Config) ReplaceSubscriptions(path, revision string, next []Subscription) error {
	if err := c.ValidateSubscriptions(next); err != nil {
		return err
	}
	c.subMu.Lock()
	defer c.subMu.Unlock()
	if Revision(c.Subscriptions) != revision {
		return ErrSubscriptionConflict
	}
	next = slices.Clone(next)
	for i := range next {
		next[i].Targets = slices.Clone(next[i].Targets)
		next[i].DynamicSince = time.Time{}
	}
	if info, err := os.Lstat(path); err != nil || !info.Mode().IsRegular() {
		return errors.New("仅支持写入普通配置文件")
	}
	original, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	if sha256.Sum256(original) != c.fileHash {
		return ErrFileChanged
	}
	data, err := editSubscriptions(original, next)
	if err != nil {
		return err
	}
	if err := writePrivate(path+".bak", original); err != nil {
		return fmt.Errorf("备份配置失败: %w", err)
	}
	if err := writePrivate(path, data); err != nil {
		return fmt.Errorf("写入配置失败: %w", err)
	}

	previous := make(map[int64]Subscription, len(c.Subscriptions))
	for _, sub := range c.Subscriptions {
		previous[sub.UID] = sub
	}
	now := time.Now()
	for i, sub := range next {
		if sub.Features.Dynamic {
			if old := previous[sub.UID]; old.Features.Dynamic {
				next[i].DynamicSince = old.DynamicSince
			} else {
				next[i].DynamicSince = now
			}
		}
	}
	c.fileHash = sha256.Sum256(data)
	c.Subscriptions = next
	return nil
}

func writePrivate(path string, data []byte) error {
	f, err := os.CreateTemp(filepath.Dir(path), ".bilibeacon-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	if _, err = f.Write(data); err == nil {
		err = f.Sync()
	}
	if closeErr := f.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return err
	}
	return os.Rename(f.Name(), path)
}

func field(n *yaml.Node, key string) *yaml.Node {
	if n.Kind == yaml.MappingNode {
		for i := 0; i < len(n.Content); i += 2 {
			if n.Content[i].Value == key {
				return n.Content[i+1]
			}
		}
	}
	return nil
}

// Reuse mappings to retain comments and extension fields. Match subscriptions
// by UID and targets within a subscription by position.
func mergeFields(dst, src *yaml.Node) {
	if dst.Kind == yaml.MappingNode && src.Kind == yaml.MappingNode {
		for i := 0; i < len(src.Content); i += 2 {
			k, v := src.Content[i], src.Content[i+1]
			if prev := field(dst, k.Value); prev != nil {
				mergeFields(prev, v)
			} else {
				dst.Content = append(dst.Content, k, v)
			}
		}
		return
	}
	if dst.Kind == yaml.SequenceNode && src.Kind == yaml.SequenceNode {
		for i := 0; i < min(len(dst.Content), len(src.Content)); i++ {
			mergeFields(dst.Content[i], src.Content[i])
			src.Content[i] = dst.Content[i]
		}
	}
	src.HeadComment, src.LineComment, src.FootComment = dst.HeadComment, dst.LineComment, dst.FootComment
	*dst = *src
}

func editSubscriptions(original []byte, next []Subscription) ([]byte, error) {
	var doc yaml.Node
	dec := yaml.NewDecoder(bytes.NewReader(original))
	if dec.Decode(&doc) != nil || len(doc.Content) != 1 || doc.Content[0].Kind != yaml.MappingNode || dec.Decode(new(yaml.Node)) != io.EOF {
		return nil, errors.New("仅支持单个 YAML 配置文档")
	}
	root := doc.Content[0]
	list := field(root, "subscriptions")
	if list == nil {
		list = &yaml.Node{}
		root.Content = append(root.Content, &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: "subscriptions"}, list)
	}
	old := make(map[int64]*yaml.Node)
	for _, n := range list.Content {
		var sub Subscription
		if err := n.Decode(&sub); err != nil {
			return nil, err
		}
		old[sub.UID] = n
	}
	list.Kind, list.Tag, list.Content = yaml.SequenceNode, "!!seq", nil
	for _, sub := range next {
		node := new(yaml.Node)
		if err := node.Encode(sub); err != nil {
			return nil, err
		}
		if prev := old[sub.UID]; prev != nil {
			mergeFields(prev, node)
			node = prev
		}
		list.Content = append(list.Content, node)
	}

	var buf bytes.Buffer
	enc := yaml.NewEncoder(&buf)
	enc.SetIndent(2)
	if err := enc.Encode(&doc); err != nil {
		return nil, err
	}
	if err := enc.Close(); err != nil {
		return nil, err
	}
	var check struct {
		Subscriptions []Subscription `yaml:"subscriptions"`
	}
	if yaml.Unmarshal(buf.Bytes(), &check) != nil || !reflect.DeepEqual(check.Subscriptions, next) {
		return nil, errors.New("无法无损保存订阅配置")
	}
	// A YAML alias outside subscriptions might point into an edited entry.
	var before, after map[string]any
	if yaml.Unmarshal(original, &before) != nil || yaml.Unmarshal(buf.Bytes(), &after) != nil {
		return nil, errors.New("无法验证配置文件")
	}
	delete(before, "subscriptions")
	delete(after, "subscriptions")
	if !reflect.DeepEqual(before, after) {
		return nil, errors.New("保存会影响其他配置，已取消")
	}
	return buf.Bytes(), nil
}
