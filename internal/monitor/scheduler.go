package monitor

import (
	"fmt"
	"log"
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
	mu             sync.RWMutex
	stopCh         chan struct{}
	running        bool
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
		stopCh:         make(chan struct{}),
		startTime:      time.Now(),
	}
}

// Start 启动动态检测
func (s *DynamicScheduler) Start() error {
	s.mu.Lock()
	if s.running {
		s.mu.Unlock()
		return nil
	}
	if s.stopCh == nil {
		s.stopCh = make(chan struct{})
	} else {
		select {
		case <-s.stopCh:
			s.stopCh = make(chan struct{})
		default:
		}
	}
	s.running = true
	s.mu.Unlock()

	s.initDynamicBaseline()
	go s.runLoop()

	log.Printf("动态检测调度器已启动，检测间隔=%d秒", s.cfg.Check.DynamicInterval)
	return nil
}

// Stop 停止动态检测
func (s *DynamicScheduler) Stop() {
	s.mu.Lock()
	defer s.mu.Unlock()

	if !s.running {
		return
	}

	select {
	case <-s.stopCh:
	default:
		close(s.stopCh)
	}
	s.running = false
	log.Println("动态检测调度器已停止")
}

// initDynamicBaseline 初始化动态基线
func (s *DynamicScheduler) initDynamicBaseline() {
	subscribedUIDs := make(map[int64]bool)
	for _, sub := range s.cfg.Subscriptions {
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
	for i := range s.cfg.Subscriptions {
		sub := &s.cfg.Subscriptions[i]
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
		return
	}

	if len(result.Items) == 0 {
		return
	}

	dynamicsByUID := make(map[int64][]*api.DynamicItem)
	for i := range result.Items {
		item := &result.Items[i]
		authorUID := item.Modules.ModuleAuthor.Mid
		if _, ok := subscribedUIDs[authorUID]; ok {
			dynamicsByUID[authorUID] = append(dynamicsByUID[authorUID], item)
		}
	}

	for uid, dynamics := range dynamicsByUID {
		sub := subscribedUIDs[uid]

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

		newDynamics := s.filterNewDynamics(uid, dynamics)
		if len(newDynamics) == 0 {
			s.unlock(lockKey)
			continue
		}

		for _, dynamic := range newDynamics {
			succeeded := false
			if err := s.sendDynamicNotification(*sub, dynamic, &succeeded); err != nil {
				log.Printf("发送动态通知失败 UID=%d DynamicID=%s: %v", uid, dynamic.IDStr, err)
			}
			if succeeded {
				s.commitLastDynamicID(uid, dynamic.IDStr)
			}
		}

		s.unlock(lockKey)
	}
}

// filterNewDynamics 从动态列表中筛选出新动态
func (s *DynamicScheduler) filterNewDynamics(uid int64, dynamics []*api.DynamicItem) []*api.DynamicItem {
	s.mu.RLock()
	lastID := s.lastDynamicIDs[uid]
	s.mu.RUnlock()

	if len(dynamics) == 0 {
		return nil
	}

	if lastID == "" {
		var dynamicsAfterStart []*api.DynamicItem
		for _, item := range dynamics {
			ts := item.GetTimestamp()
			if ts.After(s.startTime) {
				dynamicsAfterStart = append(dynamicsAfterStart, item)
			}
		}

		s.mu.Lock()
		s.lastDynamicIDs[uid] = dynamics[0].IDStr
		s.mu.Unlock()
		if s.storage != nil {
			_ = s.storage.SetLastDynamicID(uid, dynamics[0].IDStr)
		}

		if len(dynamicsAfterStart) > 0 {
			for i, j := 0, len(dynamicsAfterStart)-1; i < j; i, j = i+1, j-1 {
				dynamicsAfterStart[i], dynamicsAfterStart[j] = dynamicsAfterStart[j], dynamicsAfterStart[i]
			}
			return dynamicsAfterStart
		}
		return nil
	}

	var newDynamics []*api.DynamicItem
	for _, item := range dynamics {
		if item.IDStr == lastID {
			break
		}
		newDynamics = append(newDynamics, item)
	}

	if len(newDynamics) > 0 {
		log.Printf("检测到用户 %d 有 %d 条新动态", uid, len(newDynamics))
		for i, j := 0, len(newDynamics)-1; i < j; i, j = i+1, j-1 {
			newDynamics[i], newDynamics[j] = newDynamics[j], newDynamics[i]
		}
	}

	return newDynamics
}

// unlock 释放锁
func (s *DynamicScheduler) unlock(key string) {
	if s.storage != nil {
		s.storage.Unlock(key)
	}
	s.localLock.Unlock(key)
}
