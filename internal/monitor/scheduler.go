package monitor

import (
	"fmt"
	"log"
	"sync"
	"time"

	"github.com/GEMILUXVII/BiliBeacon/internal/api"
	"github.com/GEMILUXVII/BiliBeacon/internal/config"
	"github.com/GEMILUXVII/BiliBeacon/internal/draw"
	"github.com/GEMILUXVII/BiliBeacon/internal/pusher"
	"github.com/GEMILUXVII/BiliBeacon/internal/storage"
)

// DynamicScheduler 动态检测调度器
type DynamicScheduler struct {
	cfg       *config.Config
	apiClient *api.Client
	pusher    pusher.Pusher
	storage   *storage.HybridStorage
	localLock *inProcessLock
	// 每个用户最新动态ID
	lastDynamicIDs map[int64]string
	mu             sync.RWMutex
	stopCh         chan struct{}
	running        bool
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

	// 初始化：优先从存储读取最新动态ID
	subscribedUIDs := make(map[int64]bool)
	for _, sub := range s.cfg.Subscriptions {
		if !sub.Features.Dynamic {
			continue
		}
		subscribedUIDs[sub.UID] = true

		// 1) 尝试读取持久化的最新动态ID
		if s.storage != nil {
			if id, err := s.storage.GetLastDynamicID(sub.UID); err == nil && id != "" {
				s.lastDynamicIDs[sub.UID] = id
				log.Printf("初始化动态(缓存): UID=%d, 最新动态ID=%s", sub.UID, id)
			} else if err != nil {
				log.Printf("读取动态缓存失败 UID=%d: %v", sub.UID, err)
			}
		}
	}

	// 2) 对于缓存缺失的用户，通过 /feed/all 一次性获取基线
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
		} else {
			// 为每个需要初始化的用户找到最新动态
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

	// 启动定时检测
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
		// already closed
	default:
		close(s.stopCh)
	}
	s.running = false
	log.Println("动态检测调度器已停止")
}

// runLoop 检测循环
func (s *DynamicScheduler) runLoop() {
	interval := time.Duration(s.cfg.Check.DynamicInterval) * time.Second
	if interval < 15*time.Second {
		interval = 15 * time.Second // 最小15秒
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

// checkAllUsers 检测所有用户动态 (使用 /feed/all 一次性获取)
func (s *DynamicScheduler) checkAllUsers() {
	// 构建订阅 UID 集合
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

	// 使用 /feed/all 获取所有关注用户的动态
	result, err := s.apiClient.GetAllFollowedDynamics("")
	if err != nil {
		log.Printf("获取关注动态失败: %v", err)
		return
	}

	if len(result.Items) == 0 {
		return
	}

	// 按 UID 分组动态
	dynamicsByUID := make(map[int64][]*api.DynamicItem)
	for i := range result.Items {
		item := &result.Items[i]
		authorUID := item.Modules.ModuleAuthor.Mid
		if _, ok := subscribedUIDs[authorUID]; ok {
			dynamicsByUID[authorUID] = append(dynamicsByUID[authorUID], item)
		}
	}

	// 处理每个订阅用户的新动态
	for uid, dynamics := range dynamicsByUID {
		sub := subscribedUIDs[uid]

		// 尝试获取锁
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

		// 检测新动态
		newDynamics := s.filterNewDynamics(uid, dynamics)
		if len(newDynamics) == 0 {
			s.unlock(lockKey)
			continue
		}

		// 发送新动态通知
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

	// 缺少基线时先记录最新一条，避免把历史全部推送
	if lastID == "" {
		s.mu.Lock()
		s.lastDynamicIDs[uid] = dynamics[0].IDStr
		s.mu.Unlock()
		if s.storage != nil {
			if err := s.storage.SetLastDynamicID(uid, dynamics[0].IDStr); err != nil {
				log.Printf("写入动态ID缓存失败 UID=%d: %v", uid, err)
			}
		}
		log.Printf("初始化动态基线: UID=%d, 最新动态ID=%s", uid, dynamics[0].IDStr)
		return nil
	}

	// 找出新动态
	var newDynamics []*api.DynamicItem
	for _, item := range dynamics {
		if item.IDStr == lastID {
			break // 到达上次检测的位置
		}
		newDynamics = append(newDynamics, item)
	}

	if len(newDynamics) > 0 {
		log.Printf("检测到用户 %d 有 %d 条新动态", uid, len(newDynamics))
	}

	// 逆序返回（从旧到新）
	for i, j := 0, len(newDynamics)-1; i < j; i, j = i+1, j-1 {
		newDynamics[i], newDynamics[j] = newDynamics[j], newDynamics[i]
	}

	return newDynamics
}

// checkUser 检测单个用户动态
func (s *DynamicScheduler) checkUser(uid int64) []*api.DynamicItem {
	s.mu.RLock()
	lastID := s.lastDynamicIDs[uid]
	s.mu.RUnlock()

	// 获取最新动态列表
	result, err := s.apiClient.GetUserDynamics(uid, "")
	if err != nil {
		log.Printf("获取用户 %d 动态失败: %v", uid, err)
		return nil
	}

	if len(result.Items) == 0 {
		return nil
	}

	// 缺少基线时先记录最新一条，避免把历史全部推送
	if lastID == "" {
		s.mu.Lock()
		s.lastDynamicIDs[uid] = result.Items[0].IDStr
		s.mu.Unlock()
		if s.storage != nil {
			if err := s.storage.SetLastDynamicID(uid, result.Items[0].IDStr); err != nil {
				log.Printf("写入动态ID缓存失败 UID=%d: %v", uid, err)
			}
		}
		return nil
	}

	// 找出新动态
	var newDynamics []*api.DynamicItem
	for i := range result.Items {
		item := &result.Items[i]
		if item.IDStr == lastID {
			break // 到达上次检测的位置
		}
		newDynamics = append(newDynamics, item)
	}

	if len(newDynamics) > 0 {
		log.Printf("检测到用户 %d 有 %d 条新动态", uid, len(newDynamics))
	}

	// 逆序返回（从旧到新）
	for i, j := 0, len(newDynamics)-1; i < j; i, j = i+1, j-1 {
		newDynamics[i], newDynamics[j] = newDynamics[j], newDynamics[i]
	}

	return newDynamics
}

// sendDynamicNotification 发送动态通知
func (s *DynamicScheduler) sendDynamicNotification(sub config.Subscription, dynamic *api.DynamicItem, succeeded *bool) error {
	log.Printf("发送动态通知: UID=%d, DynamicID=%s, Type=%s",
		sub.UID, dynamic.IDStr, dynamic.Type)

	// 获取动态内容
	typeStr := api.ParseDynamicType(dynamic.Type)
	content := dynamic.GetDynamicContent()
	author := dynamic.Modules.ModuleAuthor

	// 尝试绘制动态卡片
	cardData := &draw.DynamicCardData{
		UID:         author.Mid,
		Name:        author.Name,
		FaceURL:     author.Face,
		Official:    author.Official.Type,
		IsVIP:       author.Vip.Status == 1,
		DynamicID:   dynamic.IDStr,
		DynamicType: typeStr,
		Content:     content,
		Images:      dynamic.GetDynamicImages(),
		Timestamp:   dynamic.GetTimestamp(),
	}

	// 视频动态特殊处理
	if dynamic.Type == api.DynamicTypeVideo {
		title, cover, _ := dynamic.GetVideoInfo()
		cardData.VideoTitle = title
		cardData.VideoCover = cover
	}

	imgBytes, err := draw.DrawDynamicCard(cardData, nil)
	if err != nil {
		log.Printf("绘制动态卡片失败: %v", err)
		return s.sendTextNotification(sub, dynamic, typeStr, content, succeeded)
	}

	// 发送图片通知
	var sendErr error
	for _, target := range sub.Targets {
		t := pusher.Target{Type: target.Type, ID: target.ID}
		msgs := []pusher.Message{
			pusher.NewImageMessage(imgBytes),
			pusher.NewTextMessage("https://t.bilibili.com/" + dynamic.IDStr),
		}
		if err := s.pusher.SendMessages(t, msgs); err != nil {
			if sendErr == nil {
				sendErr = err
			}
		} else {
			*succeeded = true
		}
	}

	return sendErr
}

// sendTextNotification 发送文本动态通知
func (s *DynamicScheduler) sendTextNotification(sub config.Subscription, dynamic *api.DynamicItem, typeStr, content string, succeeded *bool) error {
	author := dynamic.Modules.ModuleAuthor

	// 限制内容长度
	if len([]rune(content)) > 100 {
		content = string([]rune(content)[:100]) + "..."
	}

	text := author.Name + " 发布了" + typeStr + "\n"
	if content != "" {
		text += content + "\n"
	}
	text += "https://t.bilibili.com/" + dynamic.IDStr

	var sendErr error
	for _, target := range sub.Targets {
		t := pusher.Target{Type: target.Type, ID: target.ID}
		if err := s.pusher.SendText(t, text); err != nil {
			if sendErr == nil {
				sendErr = err
			}
		} else {
			// 即使走文本回退路径，只要有成功目标也算成功
			*succeeded = true
		}
	}

	return sendErr
}

// commitLastDynamicID 在推送成功后提交偏移，避免丢消息
func (s *DynamicScheduler) commitLastDynamicID(uid int64, dynamicID string) {
	s.mu.Lock()
	s.lastDynamicIDs[uid] = dynamicID
	s.mu.Unlock()
	if s.storage != nil {
		if err := s.storage.SetLastDynamicID(uid, dynamicID); err != nil {
			log.Printf("写入动态ID缓存失败 UID=%d: %v", uid, err)
		}
	}
}

// unlock 根据存储/本地锁释放
func (s *DynamicScheduler) unlock(key string) {
	if s.storage != nil {
		s.storage.Unlock(key)
	}
	s.localLock.Unlock(key)
}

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
