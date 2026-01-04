package monitor

import (
	"log"

	"github.com/GEMILUXVII/BiliBeacon/internal/atoms/api"
	"github.com/GEMILUXVII/BiliBeacon/internal/atoms/config"
	"github.com/GEMILUXVII/BiliBeacon/internal/atoms/draw"
	"github.com/GEMILUXVII/BiliBeacon/internal/atoms/pusher"
)

// sendDynamicNotification 发送动态通知
func (s *DynamicScheduler) sendDynamicNotification(sub config.Subscription, dynamic *api.DynamicItem, succeeded *bool) error {
	log.Printf("发送动态通知: UID=%d, DynamicID=%s, Type=%s",
		sub.UID, dynamic.IDStr, dynamic.Type)

	typeStr := api.ParseDynamicType(dynamic.Type)
	content := dynamic.GetDynamicContent()
	author := dynamic.Modules.ModuleAuthor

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

	if dynamic.Type == api.DynamicTypeVideo {
		title, cover, _ := dynamic.GetVideoInfo()
		cardData.VideoTitle = title
		cardData.VideoCover = cover
	}

	imgBytes, err := draw.DrawDynamicCard(cardData, nil)
	if err != nil {
		log.Printf("绘制动态卡片失败: %v", err)
		return s.sendDynamicTextNotification(sub, dynamic, typeStr, content, succeeded)
	}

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

// sendDynamicTextNotification 发送文本动态通知 (图片失败时的回退)
func (s *DynamicScheduler) sendDynamicTextNotification(sub config.Subscription, dynamic *api.DynamicItem, typeStr, content string, succeeded *bool) error {
	author := dynamic.Modules.ModuleAuthor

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
