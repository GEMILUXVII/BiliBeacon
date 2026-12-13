package monitor

import (
	"fmt"
	"log"
	"slices"
	"strconv"
	"sync"
	"time"

	"github.com/GEMILUXVII/BiliBeacon/internal/atoms/api"
	"github.com/GEMILUXVII/BiliBeacon/internal/atoms/config"
	"github.com/GEMILUXVII/BiliBeacon/internal/atoms/pusher"
	"github.com/GEMILUXVII/BiliBeacon/internal/atoms/storage"
)

// DynamicScheduler 动态检测调度器
type DynamicScheduler struct {
	cfg            *config.Config
	apiClient      *api.Client
	pusher         pusher.Pusher
	storage        *storage.HybridStorage
	localLock      *inProcessLock
	lastDynamicIDs map[int64]string
	pending        map[int64]*dynamicDelivery
	mu             sync.RWMutex
	lifecycleMu    sync.Mutex
	stopCh         chan struct{}
	doneCh         chan struct{}
	startTime      time.Time
}

// NewDynamicScheduler 创建动态检测调度器
func NewDynamicScheduler(cfg *config.Config, apiClient *api.Client, pusher pusher.Pusher, storage *storage.HybridStorage) *DynamicScheduler {
	return &DynamicScheduler{
		cfg:            cfg,
		apiClient:      apiClient,
		pusher:         pusher,
		storage:        storage,
		localLock:      newInProcessLock(),
		lastDynamicIDs: make(map[int64]string),
		pending:        make(map[int64]*dynamicDelivery),
		startTime:      time.Now(),
	}
}

// Start 启动动态检测
func (s *DynamicScheduler) Start() error {
	s.lifecycleMu.Lock()
	defer s.lifecycleMu.Unlock()
	if s.doneCh != nil {
		return nil
	}
	s.stopCh = make(chan struct{})
	s.doneCh = make(chan struct{})

	s.initDynamicBaseline()
	go s.runLoop()

	log.Printf("动态检测调度器已启动，检测间隔=%d秒", s.cfg.Check.DynamicInterval)
	return nil
}

// Stop 停止动态检测
func (s *DynamicScheduler) Stop() {
	s.lifecycleMu.Lock()
	defer s.lifecycleMu.Unlock()
	if s.doneCh == nil {
		return
	}
	close(s.stopCh)
	<-s.doneCh
	s.doneCh = nil
	log.Println("动态检测调度器已停止")
}

// initDynamicBaseline 初始化动态基线
func (s *DynamicScheduler) initDynamicBaseline() {
	subscribedUIDs := make(map[int64]bool)
	for _, sub := range s.cfg.SubscriptionSnapshot() {
		if !sub.Features.Dynamic {
			continue
		}
		subscribedUIDs[sub.UID] = true

		if s.storage != nil {
			if id, err := s.storage.GetLastDynamicID(sub.UID); err == nil && id != "" {
				s.lastDynamicIDs[sub.UID] = id
				log.Printf("初始化动态(缓存): UID=%d, 最新动态ID=%s", sub.UID, id)
			}
		}
	}

	needInit := make([]int64, 0)
	for uid := range subscribedUIDs {
		if _, ok := s.lastDynamicIDs[uid]; !ok {
			pending, err := s.getDynamicDelivery(uid)
			if err != nil {
				log.Printf("读取动态投递进度失败 UID=%d: %v", uid, err)
				delete(subscribedUIDs, uid)
				continue
			}
			if pending != nil {
				delete(subscribedUIDs, uid)
				continue
			}
			needInit = append(needInit, uid)
		}
	}

	if len(needInit) > 0 {
		result, err := s.apiClient.GetAllFollowedDynamics("")
		if err != nil {
			log.Printf("获取关注动态失败(初始化): %v", err)
			return
		}
		for _, item := range result.Items {
			authorUID := item.Modules.ModuleAuthor.Mid
			if _, need := subscribedUIDs[authorUID]; need {
				if _, ok := s.lastDynamicIDs[authorUID]; !ok {
					s.lastDynamicIDs[authorUID] = item.IDStr
					if s.storage != nil {
						_ = s.storage.SetLastDynamicID(authorUID, item.IDStr)
					}
					log.Printf("初始化动态(接口): UID=%d, 最新动态ID=%s", authorUID, item.IDStr)
				}
			}
		}
	}
}

// runLoop 检测循环
func (s *DynamicScheduler) runLoop() {
	defer close(s.doneCh)
	interval := time.Duration(s.cfg.Check.DynamicInterval) * time.Second
	if interval < 15*time.Second {
		interval = 15 * time.Second
	}

	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-s.stopCh:
			return
		case <-ticker.C:
			s.checkAllUsers()
		}
	}
}

// checkAllUsers 检测所有用户动态
func (s *DynamicScheduler) checkAllUsers() {
	subscribedUIDs := make(map[int64]*config.Subscription)
	snapshot := s.cfg.SubscriptionSnapshot()
	for i := range snapshot {
		sub := &snapshot[i]
		if sub.Features.Dynamic {
			subscribedUIDs[sub.UID] = sub
		}
	}

	if len(subscribedUIDs) == 0 {
		return
	}

	result, err := s.apiClient.GetAllFollowedDynamics("")
	if err != nil {
		log.Printf("获取关注动态失败: %v", err)
	}

	dynamicsByUID := make(map[int64][]*api.DynamicItem)
	if result != nil {
		for i := range result.Items {
			item := &result.Items[i]
			authorUID := item.Modules.ModuleAuthor.Mid
			if _, ok := subscribedUIDs[authorUID]; ok {
				dynamicsByUID[authorUID] = append(dynamicsByUID[authorUID], item)
			}
		}
	}

	for uid, sub := range subscribedUIDs {
		// If settings changed while fetching the feed, let the next poll
		// pick up the new recipients instead of using a stale snapshot.
		current := s.cfg.SubscriptionSnapshot()
		if len(current) == 0 || &current[0] != &snapshot[0] {
			return
		}
		lockKey := fmt.Sprintf("dynamic:lock:%d", uid)
		lockTTL := time.Duration(s.cfg.Check.DynamicInterval*2) * time.Second
		if lockTTL < 15*time.Second {
			lockTTL = 15 * time.Second
		}

		lockHeld := false
		if s.storage != nil {
			lockHeld = s.storage.TryLock(lockKey, lockTTL)
		} else {
			lockHeld = s.localLock.TryLock(lockKey, lockTTL)
		}
		if !lockHeld {
			continue
		}

		if err := s.deliverNewDynamics(sub, dynamicsByUID[uid]); err != nil {
			log.Printf("动态投递失败 UID=%d: %v", uid, err)
		}

		s.unlock(lockKey)
	}
}

func (s *DynamicScheduler) deliverNewDynamics(sub *config.Subscription, dynamics []*api.DynamicItem) error {
	uid := sub.UID
	if s.storage != nil {
		lastID, err := s.storage.GetLastDynamicID(uid)
		if err != nil {
			return err
		}
		s.mu.Lock()
		s.lastDynamicIDs[uid] = lastID
		s.mu.Unlock()
	}
	pending, err := s.getDynamicDelivery(uid)
	if err != nil {
		return err
	}
	if pending != nil {
		s.mu.RLock()
		lastID := s.lastDynamicIDs[uid]
		s.mu.RUnlock()
		if pending.Item.IDStr != lastID && pending.Item.GetTimestamp().After(sub.DynamicSince) {
			if err := s.deliverDynamic(uid, sub.Targets, pending); err != nil {
				return fmt.Errorf("动态 %s: %w", pending.Item.IDStr, err)
			}
		}
		if err := s.saveDynamicDelivery(uid, nil); err != nil {
			return err
		}
	}

	for _, dynamic := range s.filterNewDynamics(sub, dynamics) {
		delivery := &dynamicDelivery{Item: dynamic}
		if err := s.saveDynamicDelivery(uid, delivery); err != nil {
			return err
		}
		if err := s.deliverDynamic(uid, sub.Targets, delivery); err != nil {
			return fmt.Errorf("动态 %s: %w", dynamic.IDStr, err)
		}
		if err := s.saveDynamicDelivery(uid, nil); err != nil {
			return err
		}
	}
	return nil
}

// filterNewDynamics 从动态列表中筛选出新动态
func (s *DynamicScheduler) filterNewDynamics(sub *config.Subscription, dynamics []*api.DynamicItem) []*api.DynamicItem {
	uid := sub.UID
	s.mu.RLock()
	lastID := s.lastDynamicIDs[uid]
	s.mu.RUnlock()

	if len(dynamics) == 0 {
		return nil
	}

	since := sub.DynamicSince
	if lastID == "" && since.IsZero() {
		since = s.startTime
	}
	// A deleted post or a limited page may omit the cursor entirely.
	// Do not redeliver older numeric IDs or duplicates in the same feed.
	cursor, cursorErr := strconv.ParseUint(lastID, 10, 64)
	seen := make(map[string]bool, len(dynamics))
	var fresh []*api.DynamicItem
	for _, item := range dynamics {
		if item.IDStr == lastID && lastID != "" {
			break
		}
		if item.IDStr == "" || seen[item.IDStr] {
			continue
		}
		seen[item.IDStr] = true
		if id, err := strconv.ParseUint(item.IDStr, 10, 64); err == nil && cursorErr == nil && id <= cursor {
			continue
		}
		if !item.GetTimestamp().After(since) {
			continue
		}
		fresh = append(fresh, item)
	}
	if lastID == "" && len(fresh) == 0 && dynamics[0].IDStr != "" {
		if err := s.commitLastDynamicID(uid, dynamics[0].IDStr); err != nil {
			log.Printf("写入动态基线失败 UID=%d: %v", uid, err)
		}
	}
	slices.Reverse(fresh)
	return fresh
}

// unlock 释放锁
func (s *DynamicScheduler) unlock(key string) {
	if s.storage != nil {
		s.storage.Unlock(key)
	}
	s.localLock.Unlock(key)
}
