package monitor

import (
	"fmt"
	"log"

	"github.com/GEMILUXVII/BiliBeacon/internal/atoms/api"
	"github.com/GEMILUXVII/BiliBeacon/internal/atoms/config"
	"github.com/GEMILUXVII/BiliBeacon/internal/atoms/draw"
	"github.com/GEMILUXVII/BiliBeacon/internal/atoms/pusher"
)

// dynamicDelivery 跟踪尚未送达所有目标的动态。
type dynamicDelivery struct {
	Item      *api.DynamicItem
	Delivered []pusher.Target
}

func (s *DynamicScheduler) deliverDynamic(uid int64, targets []config.PushTarget, delivery *dynamicDelivery) error {
	dynamic := delivery.Item
	delivered := make(map[pusher.Target]bool, len(delivery.Delivered))
	for _, target := range delivery.Delivered {
		delivered[target] = true
	}
	var remaining []pusher.Target
	for _, target := range targets {
		t := pusher.Target{Type: target.Type, ID: target.ID}
		if !delivered[t] {
			remaining = append(remaining, t)
			delivered[t] = true // 同一订阅的重复目标只发送一次
		}
	}

	if len(remaining) > 0 {
		log.Printf("发送动态通知: UID=%d, DynamicID=%s, Type=%s", uid, dynamic.IDStr, dynamic.Type)
		send := s.dynamicNotification(dynamic)
		var sendErr error
		for _, target := range remaining {
			if err := send(target); err != nil {
				if sendErr == nil {
					sendErr = err
				}
				continue
			}
			delivery.Delivered = append(delivery.Delivered, target)
			if err := s.saveDynamicDelivery(uid, delivery); err != nil {
				return err
			}
		}
		if sendErr != nil {
			return sendErr
		}
	}

	return s.commitLastDynamicID(uid, dynamic.IDStr)
}

func (s *DynamicScheduler) dynamicNotification(dynamic *api.DynamicItem) func(pusher.Target) error {
	cardData := makeDynamicCardData(dynamic)
	if dynamic.Orig != nil {
		cardData.OrigDynamic = makeDynamicCardData(dynamic.Orig)
	}

	link := "https://t.bilibili.com/" + dynamic.IDStr
	imgBytes, err := draw.DrawDynamicCard(cardData, draw.NewCardTheme(s.cfg.Image.Width, s.cfg.Image.ThemeColor))
	if err != nil {
		log.Printf("绘制动态卡片失败: %v", err)
		text := cardData.Name + " 发布了" + cardData.DynamicType + "\n"
		if content := []rune(cardData.Content); len(content) > 0 {
			if len(content) > 100 {
				content = append(content[:100:100], '…')
			}
			text += string(content) + "\n"
		}
		return func(target pusher.Target) error {
			return s.pusher.SendText(target, text+link)
		}
	}

	msgs := []pusher.Message{pusher.NewImageMessage(imgBytes), pusher.NewTextMessage(link)}
	return func(target pusher.Target) error {
		return s.pusher.SendMessages(target, msgs)
	}
}

func makeDynamicCardData(dynamic *api.DynamicItem) *draw.DynamicCardData {
	author := dynamic.Modules.ModuleAuthor

	cardData := &draw.DynamicCardData{
		UID:         author.Mid,
		Name:        author.Name,
		FaceURL:     author.Face,
		Official:    author.Official.Type,
		IsVIP:       author.Vip.Status == 1,
		DynamicID:   dynamic.IDStr,
		DynamicType: api.ParseDynamicType(dynamic.Type),
		Content:     dynamic.GetDynamicContent(),
		Images:      dynamic.GetDynamicImages(),
		Timestamp:   dynamic.GetTimestamp(),
	}

	major := dynamic.Modules.ModuleDynamic.Major
	switch {
	case dynamic.Type == api.DynamicTypeVideo || major.Type == string(draw.MajorTypeArchive):
		archive := major.Archive
		if archive.Title != "" || archive.Cover != "" {
			cardData.Major = &draw.MajorContent{
				Type: draw.MajorTypeArchive,
				Archive: &draw.ArchiveInfo{
					Title: archive.Title, Cover: archive.Cover, Desc: archive.Desc,
					DurationText: archive.Duration, PlayCount: int64(archive.Stat.Play),
					DanmakuCount: int64(archive.Stat.Danmaku),
				},
			}
		}
	case dynamic.Type == api.DynamicTypeArticle || major.Type == string(draw.MajorTypeArticle):
		article := major.Article
		if article.Title != "" || len(article.Covers) > 0 {
			cardData.Major = &draw.MajorContent{
				Type:    draw.MajorTypeArticle,
				Article: &draw.ArticleInfo{ID: article.ID, Title: article.Title, Covers: article.Covers},
			}
		}
	}
	return cardData
}

func deliveryKey(uid int64) string {
	return fmt.Sprintf("dynamic:pending:%d", uid)
}

func (s *DynamicScheduler) getDynamicDelivery(uid int64) (*dynamicDelivery, error) {
	if s.storage == nil {
		return s.pending[uid], nil
	}
	var delivery dynamicDelivery
	if _, err := s.storage.SQLite().GetKVJSON(deliveryKey(uid), &delivery); err != nil {
		return nil, err
	}
	if delivery.Item == nil {
		return nil, nil
	}
	return &delivery, nil
}

func (s *DynamicScheduler) saveDynamicDelivery(uid int64, delivery *dynamicDelivery) error {
	if s.storage == nil {
		s.pending[uid] = delivery
		return nil
	}
	return s.storage.SQLite().SetKVJSON(deliveryKey(uid), delivery)
}

// commitLastDynamicID 在所有目标成功后提交偏移，避免跨过投递失败的动态。
func (s *DynamicScheduler) commitLastDynamicID(uid int64, dynamicID string) error {
	if s.storage != nil {
		if err := s.storage.SetLastDynamicID(uid, dynamicID); err != nil {
			return err
		}
	}
	s.mu.Lock()
	s.lastDynamicIDs[uid] = dynamicID
	s.mu.Unlock()
	return nil
}
