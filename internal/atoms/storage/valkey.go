package storage

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

// ValkeyStorage Valkey/Redis 存储
type ValkeyStorage struct {
	client *redis.Client
	// 默认超时时间，防止命令卡死
	defaultTimeout time.Duration
}

// ValkeyConfig Valkey 配置
type ValkeyConfig struct {
	Addr     string
	Password string
	DB       int
	Timeout  time.Duration
}

// NewValkeyStorage 创建 Valkey 存储
func NewValkeyStorage(cfg *ValkeyConfig) (*ValkeyStorage, error) {
	client := redis.NewClient(&redis.Options{
		Addr:     cfg.Addr,
		Password: cfg.Password,
		DB:       cfg.DB,
	})

	// 测试连接
	pingTimeout := cfg.Timeout
	if pingTimeout <= 0 {
		pingTimeout = 5 * time.Second
	}
	ctx, cancel := context.WithTimeout(context.Background(), pingTimeout)
	defer cancel()
	if err := client.Ping(ctx).Err(); err != nil {
		return nil, fmt.Errorf("连接 Valkey 失败: %w", err)
	}

	return &ValkeyStorage{
		client:         client,
		defaultTimeout: pingTimeout,
	}, nil
}

// SetDefaultTimeout 允许外部配置命令超时
func (v *ValkeyStorage) SetDefaultTimeout(d time.Duration) {
	if d > 0 {
		v.defaultTimeout = d
	}
}

// ctx 返回用于操作的 context（带超时）
func (v *ValkeyStorage) ctx() (context.Context, context.CancelFunc) {
	return context.WithTimeout(context.Background(), v.defaultTimeout)
}

// Close 关闭连接
func (v *ValkeyStorage) Close() error {
	return v.client.Close()
}

// ========== 键值操作 ==========

// Set 设置键值
func (v *ValkeyStorage) Set(key, value string, expiration time.Duration) error {
	ctx, cancel := v.ctx()
	defer cancel()
	return v.client.Set(ctx, key, value, expiration).Err()
}

// Get 获取键值
func (v *ValkeyStorage) Get(key string) (string, error) {
	ctx, cancel := v.ctx()
	defer cancel()
	val, err := v.client.Get(ctx, key).Result()
	if err == redis.Nil {
		return "", nil
	}
	return val, err
}

// SetJSON 设置 JSON 键值
func (v *ValkeyStorage) SetJSON(key string, value interface{}, expiration time.Duration) error {
	data, err := json.Marshal(value)
	if err != nil {
		return err
	}
	return v.Set(key, string(data), expiration)
}

// GetJSON 获取 JSON 键值
func (v *ValkeyStorage) GetJSON(key string, dest interface{}) error {
	val, err := v.Get(key)
	if err != nil || val == "" {
		return err
	}
	return json.Unmarshal([]byte(val), dest)
}

// Delete 删除键
func (v *ValkeyStorage) Delete(keys ...string) error {
	ctx, cancel := v.ctx()
	defer cancel()
	return v.client.Del(ctx, keys...).Err()
}

// Exists 检查键是否存在
func (v *ValkeyStorage) Exists(key string) (bool, error) {
	ctx, cancel := v.ctx()
	defer cancel()
	n, err := v.client.Exists(ctx, key).Result()
	return n > 0, err
}

// ========== 直播状态缓存 ==========

const (
	keyLiveStatus  = "live:status:%d"  // 直播状态 (uid)
	keyLiveStats   = "live:stats:%d"   // 直播统计 (uid)
	keyLastDynamic = "dynamic:last:%d" // 最新动态ID (uid)
	keyDanmakuList = "danmaku:list:%d" // 弹幕列表 (uid)
)

// LiveStatusCache 直播状态缓存
type LiveStatusCache struct {
	IsLive    bool   `json:"is_live"`
	RoomID    int64  `json:"room_id"`
	StartTime int64  `json:"start_time"`
	Title     string `json:"title"`
}

// SetLiveStatus 设置直播状态
func (v *ValkeyStorage) SetLiveStatus(uid int64, status *LiveStatusCache) error {
	key := fmt.Sprintf(keyLiveStatus, uid)
	return v.SetJSON(key, status, 24*time.Hour)
}

// GetLiveStatus 获取直播状态
func (v *ValkeyStorage) GetLiveStatus(uid int64) (*LiveStatusCache, error) {
	key := fmt.Sprintf(keyLiveStatus, uid)
	var status LiveStatusCache
	if err := v.GetJSON(key, &status); err != nil {
		return nil, err
	}
	return &status, nil
}

// LiveStatsCache 直播统计缓存
type LiveStatsCache struct {
	DanmakuCount int               `json:"danmaku_count"`
	DanmakuUsers map[int64]int     `json:"danmaku_users"`
	GiftValue    float64           `json:"gift_value"`
	GiftUsers    map[int64]float64 `json:"gift_users"`
	SCCount      int               `json:"sc_count"`
	SCValue      float64           `json:"sc_value"`
	GuardCount   map[int]int       `json:"guard_count"`
}

// SetLiveStats 设置直播统计
func (v *ValkeyStorage) SetLiveStats(uid int64, stats *LiveStatsCache) error {
	key := fmt.Sprintf(keyLiveStats, uid)
	return v.SetJSON(key, stats, 24*time.Hour)
}

// GetLiveStats 获取直播统计
func (v *ValkeyStorage) GetLiveStats(uid int64) (*LiveStatsCache, error) {
	key := fmt.Sprintf(keyLiveStats, uid)
	var stats LiveStatsCache
	if err := v.GetJSON(key, &stats); err != nil {
		return nil, err
	}
	return &stats, nil
}

// IncrDanmakuCount 增加弹幕计数
func (v *ValkeyStorage) IncrDanmakuCount(uid int64) error {
	stats, err := v.GetLiveStats(uid)
	if err != nil {
		return err
	}
	if stats == nil {
		stats = &LiveStatsCache{}
	}
	stats.DanmakuCount++
	return v.SetLiveStats(uid, stats)
}

// ========== 动态缓存 ==========

// SetLastDynamicID 设置最新动态ID
func (v *ValkeyStorage) SetLastDynamicID(uid int64, dynamicID string) error {
	key := fmt.Sprintf(keyLastDynamic, uid)
	return v.Set(key, dynamicID, 0) // 永不过期
}

// GetLastDynamicID 获取最新动态ID
func (v *ValkeyStorage) GetLastDynamicID(uid int64) (string, error) {
	key := fmt.Sprintf(keyLastDynamic, uid)
	return v.Get(key)
}

// ========== 弹幕缓存 (用于词云) ==========

// PushDanmaku 添加弹幕到列表
func (v *ValkeyStorage) PushDanmaku(uid int64, text string) error {
	key := fmt.Sprintf(keyDanmakuList, uid)
	// 限制列表长度，保留最近10000条
	pipe := v.client.Pipeline()
	ctx, cancel := v.ctx()
	defer cancel()
	pipe.LPush(ctx, key, text)
	pipe.LTrim(ctx, key, 0, 9999)
	pipe.Expire(ctx, key, 24*time.Hour)
	_, err := pipe.Exec(ctx)
	return err
}

// GetDanmakuList 获取弹幕列表
func (v *ValkeyStorage) GetDanmakuList(uid int64, limit int64) ([]string, error) {
	key := fmt.Sprintf(keyDanmakuList, uid)
	ctx, cancel := v.ctx()
	defer cancel()
	return v.client.LRange(ctx, key, 0, limit-1).Result()
}

// ClearDanmakuList 清空弹幕列表
func (v *ValkeyStorage) ClearDanmakuList(uid int64) error {
	key := fmt.Sprintf(keyDanmakuList, uid)
	return v.Delete(key)
}

// ========== 分布式锁 ==========

// TryLock 尝试获取锁
func (v *ValkeyStorage) TryLock(key string, ttl time.Duration) (bool, error) {
	ctx, cancel := v.ctx()
	defer cancel()
	return v.client.SetNX(ctx, "lock:"+key, "1", ttl).Result()
}

// Unlock 释放锁
func (v *ValkeyStorage) Unlock(key string) error {
	return v.Delete("lock:" + key)
}
