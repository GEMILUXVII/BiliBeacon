package storage

import (
	"fmt"
	"log"
	"sync"
	"time"
)

// HybridStorage 混合存储 (Valkey 缓存 + SQLite 持久化)
type HybridStorage struct {
	cache   *ValkeyStorage
	persist *SQLiteStorage
	local   *inProcessLock
}

// HybridConfig 混合存储配置
type HybridConfig struct {
	// Valkey 配置
	ValkeyAddr     string
	ValkeyPassword string
	ValkeyDB       int
	ValkeyTimeout  time.Duration
	// SQLite 配置
	SQLitePath string
}

// NewHybridStorage 创建混合存储
func NewHybridStorage(cfg *HybridConfig) (*HybridStorage, error) {
	// 创建 SQLite 持久化存储
	persist, err := NewSQLiteStorage(cfg.SQLitePath)
	if err != nil {
		return nil, err
	}

	// 创建 Valkey 缓存 (可选)
	var cache *ValkeyStorage
	if cfg.ValkeyAddr != "" {
		cache, err = NewValkeyStorage(&ValkeyConfig{
			Addr:     cfg.ValkeyAddr,
			Password: cfg.ValkeyPassword,
			DB:       cfg.ValkeyDB,
			Timeout:  cfg.ValkeyTimeout,
		})
		if err != nil {
			log.Printf("警告: Valkey 连接失败，将仅使用 SQLite: %v", err)
			cache = nil
		} else {
			log.Printf("已连接 Valkey: %s", cfg.ValkeyAddr)
		}
	}

	return &HybridStorage{
		cache:   cache,
		persist: persist,
		local:   newInProcessLock(),
	}, nil
}

// Close 关闭存储
func (h *HybridStorage) Close() error {
	if h.cache != nil {
		h.cache.Close()
	}
	if h.persist != nil {
		h.persist.Close()
	}
	return nil
}

// HasCache 是否有缓存层
func (h *HybridStorage) HasCache() bool {
	return h.cache != nil
}

// SQLite 返回 SQLite 存储
func (h *HybridStorage) SQLite() *SQLiteStorage {
	return h.persist
}

// Valkey 返回 Valkey 存储
func (h *HybridStorage) Valkey() *ValkeyStorage {
	return h.cache
}

// ========== 直播状态 ==========

// SetLiveStatus 设置直播状态 (缓存 + 持久化)
func (h *HybridStorage) SetLiveStatus(uid int64, status *LiveStatusCache) error {
	// 先写缓存 (快速)
	if h.cache != nil {
		if err := h.cache.SetLiveStatus(uid, status); err != nil {
			log.Printf("写入 Valkey 缓存失败: %v", err)
		}
	}
	// 同时持久化到 SQLite
	return h.persist.SetKVJSON(fmt.Sprintf("live:status:%d", uid), status)
}

// GetLiveStatus 获取直播状态 (优先缓存，回退数据库)
func (h *HybridStorage) GetLiveStatus(uid int64) (*LiveStatusCache, error) {
	// 优先从缓存读取
	if h.cache != nil {
		status, err := h.cache.GetLiveStatus(uid)
		if err == nil && status != nil {
			return status, nil
		}
	}
	// 回退到 SQLite
	var status LiveStatusCache
	if found, err := h.persist.GetKVJSON(fmt.Sprintf("live:status:%d", uid), &status); err != nil {
		return nil, err
	} else if !found || status.RoomID == 0 {
		return nil, nil // 不存在
	}
	return &status, nil
}

// ========== 弹幕缓存 ==========

// PushDanmaku 添加弹幕 (写入缓存)
func (h *HybridStorage) PushDanmaku(uid int64, text string) {
	if h.cache != nil {
		if err := h.cache.PushDanmaku(uid, text); err != nil {
			log.Printf("PushDanmaku cache error: %v", err)
		}
	}
}

// GetDanmakuList 获取弹幕列表
func (h *HybridStorage) GetDanmakuList(uid int64, limit int64) ([]string, error) {
	if h.cache != nil {
		return h.cache.GetDanmakuList(uid, limit)
	}
	return nil, nil
}

// ClearDanmakuList 清空弹幕列表
func (h *HybridStorage) ClearDanmakuList(uid int64) {
	if h.cache != nil {
		if err := h.cache.ClearDanmakuList(uid); err != nil {
			log.Printf("ClearDanmakuList cache error: %v", err)
		}
	}
}

// ========== 动态ID ==========

// SetLastDynamicID 设置最新动态ID
func (h *HybridStorage) SetLastDynamicID(uid int64, dynamicID string) error {
	if err := h.persist.SetKV(fmt.Sprintf("dynamic:last:%d", uid), dynamicID); err != nil {
		return err
	}
	// 写入缓存
	if h.cache != nil {
		if err := h.cache.SetLastDynamicID(uid, dynamicID); err != nil {
			log.Printf("写入动态ID缓存失败: %v", err)
		}
	}
	return nil
}

// GetLastDynamicID 获取最新动态ID
func (h *HybridStorage) GetLastDynamicID(uid int64) (string, error) {
	// 优先缓存
	if h.cache != nil {
		id, err := h.cache.GetLastDynamicID(uid)
		if err == nil && id != "" {
			return id, nil
		}
	}
	// 回退到数据库
	value, found, err := h.persist.GetKV(fmt.Sprintf("dynamic:last:%d", uid))
	if err != nil || !found {
		return "", err
	}
	return value, nil
}

// ========== 直播场次持久化 ==========

// SaveLiveSession 保存直播场次 (持久化到 SQLite)
func (h *HybridStorage) SaveLiveSession(session *LiveSession) error {
	return h.persist.SaveLiveSession(session)
}

// GetLiveSessionsByUID 获取用户直播场次
func (h *HybridStorage) GetLiveSessionsByUID(uid int64, limit int) ([]*LiveSession, error) {
	return h.persist.GetLiveSessionsByUID(uid, limit)
}

// ========== 动态记录持久化 ==========

// SaveDynamicRecord 保存动态记录
func (h *HybridStorage) SaveDynamicRecord(uid int64, dynamicID, dynamicType, content string) error {
	return h.persist.SaveDynamicRecord(uid, dynamicID, dynamicType, content)
}

// HasDynamic 检查动态是否已推送
func (h *HybridStorage) HasDynamic(dynamicID string) (bool, error) {
	return h.persist.HasDynamic(dynamicID)
}

// ========== 分布式锁 ==========

// TryLock 尝试获取锁 (需要 Valkey)
func (h *HybridStorage) TryLock(key string, ttl time.Duration) bool {
	if h.cache == nil {
		return h.local.TryLock(key, ttl)
	}
	ok, _ := h.cache.TryLock(key, ttl)
	return ok
}

// Unlock 释放锁
func (h *HybridStorage) Unlock(key string) {
	if h.cache != nil {
		if err := h.cache.Unlock(key); err != nil {
			log.Printf("unlock cache error: %v", err)
		}
	}
	// 释放本地锁，允许单实例场景防抖
	h.local.Unlock(key)
}

// inProcessLock 仅用于无缓存场景的本地互斥，避免单实例重复推送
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
