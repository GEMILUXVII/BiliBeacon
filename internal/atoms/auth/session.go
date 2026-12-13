package auth

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"time"
)

type session struct {
	ConfigHash   string    `json:"config_hash"`
	UID          int64     `json:"uid"`
	Cookies      Cookies   `json:"cookies"`
	RefreshToken string    `json:"refresh_token,omitempty"`
	PendingToken string    `json:"pending_token,omitempty"`
	CheckedAt    time.Time `json:"checked_at"`
	RetryAt      time.Time `json:"retry_at"`
	Failures     int       `json:"failures,omitempty"`
	NeedsLogin   bool      `json:"needs_login,omitempty"`
}

// Manager publishes immutable snapshots. Reads and WebSocket reconnects do
// not block while a new session is being verified.
type Manager struct {
	current     atomic.Pointer[session]
	path        string
	transport   http.RoundTripper
	mu          sync.Mutex
	lastAttempt time.Time
}

// Open keeps manually supplied credentials separate from the private QR state.
// Changing configured cookies invalidates the association with a saved token.
func Open(configPath string, configured Cookies, login bool) (*Manager, error) {
	data, err := json.Marshal(configured)
	if err != nil {
		return nil, err
	}
	m := &Manager{path: configPath + ".session.json"}
	base := session{ConfigHash: fmt.Sprintf("%x", sha256.Sum256(data)), Cookies: configured}
	m.current.Store(&base)
	if login {
		if err := m.login(context.Background()); err != nil {
			return nil, err
		}
		return m, nil
	}

	data, err = os.ReadFile(m.path)
	if errors.Is(err, os.ErrNotExist) {
		return m, nil
	}
	if err != nil {
		return nil, fmt.Errorf("读取 B 站会话失败: %w", err)
	}
	var saved session
	if json.Unmarshal(data, &saved) != nil || saved.ConfigHash == "" {
		return nil, errors.New("B 站会话文件损坏，请使用 -login 重新扫码")
	}
	if saved.ConfigHash != base.ConfigHash {
		log.Println("B 站手动配置已更改，忽略原扫码会话")
		return m, nil
	}
	if saved.UID <= 0 || !saved.Cookies.valid() || saved.Failures < 0 {
		return nil, errors.New("B 站会话数据不完整，请使用 -login 重新扫码")
	}
	m.current.Store(&saved)
	if saved.NeedsLogin {
		log.Println("B 站自动续期已停止，请使用 -login 重新扫码")
	}
	return m, nil
}

func (m *Manager) Cookies() Cookies { return m.current.Load().Cookies }

// Persist before publishing, including the old token while confirmation is pending.
func (m *Manager) install(next session) error {
	if next.UID <= 0 || !next.Cookies.valid() {
		return errors.New("拒绝保存不完整的 B 站会话")
	}
	data, err := json.Marshal(next)
	if err != nil {
		return errors.New("无法编码 B 站会话")
	}
	tmp, err := os.CreateTemp(filepath.Dir(m.path), filepath.Base(m.path)+".*")
	if err != nil {
		return fmt.Errorf("无法创建 B 站会话文件: %w", err)
	}
	defer os.Remove(tmp.Name())
	if _, err = tmp.Write(data); err == nil {
		err = tmp.Sync()
	}
	if closeErr := tmp.Close(); err == nil {
		err = closeErr
	}
	if err == nil {
		err = os.Rename(tmp.Name(), m.path)
	}
	if err != nil {
		return fmt.Errorf("保存 B 站会话失败: %w", err)
	}
	m.current.Store(&next)
	return nil
}

// Run checks whether renewal is due, without contacting Bilibili every tick.
func (m *Manager) Run(ctx context.Context) {
	ticker := time.NewTicker(time.Minute)
	defer ticker.Stop()
	for {
		m.maintain(ctx, "")
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

// Recover coalesces concurrent -101 responses. Retry a read only when its
// original session has actually been replaced.
func (m *Manager) Recover(failed string) bool {
	if failed == "" {
		return false
	}
	m.maintain(context.Background(), failed)
	return m.Cookies().SESSDATA != failed
}

func (m *Manager) maintain(ctx context.Context, failed string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	s := *m.current.Load()
	if ctx.Err() != nil || s.RefreshToken == "" || s.NeedsLogin || (failed != "" && failed != s.Cookies.SESSDATA) {
		return
	}
	now := time.Now()
	if now.Before(s.RetryAt) || now.Sub(m.lastAttempt) < 5*time.Minute {
		return
	}
	if failed == "" && s.PendingToken == "" && now.Sub(s.CheckedAt) < 24*time.Hour {
		return
	}

	m.lastAttempt = now
	ctx, cancel := context.WithTimeout(ctx, 50*time.Second)
	defer cancel()
	if s.PendingToken == "" {
		client := newLoginClient(m.transport, s.Cookies)
		next, err := client.refresh(ctx, s)
		if err != nil {
			m.recordFailure(s, err)
			return
		}
		next.CheckedAt, next.RetryAt, next.Failures = now, time.Time{}, 0
		if err := m.install(next); err != nil {
			log.Printf("B 站续期未切换，保留原会话: %v", err)
			return
		}
		s = next
		if s.PendingToken == "" {
			return
		}
		log.Printf("B 站会话已续期 (UID=%d)", s.UID)
	}

	// Confirm using only the credentials that could be restored from disk.
	if err := newLoginClient(m.transport, s.Cookies).confirm(ctx, s); err != nil {
		m.recordFailure(s, err)
		return
	}
	s.PendingToken, s.RetryAt, s.Failures = "", time.Time{}, 0
	if err := m.install(s); err != nil {
		log.Printf("保存 B 站续期确认结果失败: %v", err)
	}
}

func (m *Manager) recordFailure(s session, err error) {
	if errors.Is(err, context.Canceled) {
		return
	}
	delays := [...]time.Duration{5 * time.Minute, 30 * time.Minute, 6 * time.Hour}
	s.Failures++
	if errors.Is(err, errRelogin) || (s.PendingToken != "" && (errors.Is(err, ErrLoggedOut) || s.Failures > len(delays))) {
		s.NeedsLogin = true
		s.PendingToken = ""
		log.Printf("B 站自动续期已停止，请使用 -login 重新扫码: %v", err)
	} else {
		s.Failures = min(s.Failures, len(delays))
		delay := delays[s.Failures-1]
		s.RetryAt = time.Now().Add(delay)
		log.Printf("B 站会话维护失败，%s 后重试: %v", delay, err)
	}
	if saveErr := m.install(s); saveErr != nil {
		log.Printf("保存 B 站续期状态失败: %v", saveErr)
	}
}
