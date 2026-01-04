package monitor

import (
	"sync"
	"time"
)

// inProcessLock 简单本地锁，防止无存储时重复推送
type inProcessLock struct {
	mu   sync.Mutex
	data map[string]time.Time
}

func newInProcessLock() *inProcessLock {
	return &inProcessLock{data: make(map[string]time.Time)}
}

func (l *inProcessLock) TryLock(key string, ttl time.Duration) bool {
	l.mu.Lock()
	defer l.mu.Unlock()

	now := time.Now()
	if exp, ok := l.data[key]; ok && exp.After(now) {
		return false
	}

	if ttl <= 0 {
		ttl = 5 * time.Second
	}
	l.data[key] = now.Add(ttl)
	return true
}

func (l *inProcessLock) Unlock(key string) {
	l.mu.Lock()
	delete(l.data, key)
	l.mu.Unlock()
}
