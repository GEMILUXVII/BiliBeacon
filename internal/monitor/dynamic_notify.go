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

	cardData := makeDynamicCardData(dynamic)
	if dynamic.Orig != nil {
		cardData.OrigDynamic = makeDynamicCardData(dynamic.Orig)
	}

	imgBytes, err := draw.DrawDynamicCard(cardData, nil)
	if err != nil {
		log.Printf("绘制动态卡片失败: %v", err)
		return s.sendDynamicTextNotification(sub, dynamic, cardData.DynamicType, cardData.Content, succeeded)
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
