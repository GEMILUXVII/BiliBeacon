package monitor

import "maps"

func (s *LiveStats) hasActivity() bool {
	return s.DanmakuCount > 0 || len(s.GiftTimes) > 0 || s.SCCount > 0 || len(s.GuardCount) > 0
}

// newLiveStats 创建新的统计数据
func newLiveStats() *LiveStats {
	return &LiveStats{
		DanmakuUsers: make(map[int64]int),
		DanmakuTexts: make([]string, 0),
		UserNames:    make(map[int64]string),
		GiftUsers:    make(map[int64]float64),
		GuardCount:   make(map[int]int),
		GuardList:    make([]GuardInfo, 0),
		DanmakuTimes: make([]TimePoint, 0),
		GiftTimes:    make([]TimePoint, 0),
		SCTimes:      make([]TimePoint, 0),
	}
}

// Reset 重置统计数据
func (s *LiveStats) Reset() {
	s.StartTime = 0
	s.EndTime = 0
	s.DanmakuCount = 0
	s.DanmakuUsers = make(map[int64]int)
	s.DanmakuTexts = make([]string, 0)
	s.UserNames = make(map[int64]string)
	s.GiftValue = 0
	s.GiftUsers = make(map[int64]float64)
	s.SCCount = 0
	s.SCValue = 0
	s.GuardCount = make(map[int]int)
	s.GuardList = make([]GuardInfo, 0)
	s.DanmakuTimes = make([]TimePoint, 0)
	s.GiftTimes = make([]TimePoint, 0)
	s.SCTimes = make([]TimePoint, 0)
}

// copyLiveStats 深拷贝统计数据，避免并发修改导致的脏读
func copyLiveStats(src *LiveStats) LiveStats {
	out := LiveStats{
		StartTime:    src.StartTime,
		EndTime:      src.EndTime,
		DanmakuCount: src.DanmakuCount,
		UserNames:    maps.Clone(src.UserNames),
		GiftValue:    src.GiftValue,
		SCCount:      src.SCCount,
		SCValue:      src.SCValue,
	}

	if len(src.DanmakuUsers) > 0 {
		out.DanmakuUsers = make(map[int64]int, len(src.DanmakuUsers))
		for k, v := range src.DanmakuUsers {
			out.DanmakuUsers[k] = v
		}
	} else {
		out.DanmakuUsers = make(map[int64]int)
	}

	if len(src.DanmakuTexts) > 0 {
		out.DanmakuTexts = append([]string(nil), src.DanmakuTexts...)
	} else {
		out.DanmakuTexts = make([]string, 0)
	}

	if len(src.GiftUsers) > 0 {
		out.GiftUsers = make(map[int64]float64, len(src.GiftUsers))
		for k, v := range src.GiftUsers {
			out.GiftUsers[k] = v
		}
	} else {
		out.GiftUsers = make(map[int64]float64)
	}

	if len(src.GuardCount) > 0 {
		out.GuardCount = make(map[int]int, len(src.GuardCount))
		for k, v := range src.GuardCount {
			out.GuardCount[k] = v
		}
	} else {
		out.GuardCount = make(map[int]int)
	}

	// 复制大航海详细列表
	if len(src.GuardList) > 0 {
		out.GuardList = append([]GuardInfo(nil), src.GuardList...)
	} else {
		out.GuardList = make([]GuardInfo, 0)
	}

	// 复制时间序列数据（用于互动曲线图）
	if len(src.DanmakuTimes) > 0 {
		out.DanmakuTimes = append([]TimePoint(nil), src.DanmakuTimes...)
	} else {
		out.DanmakuTimes = make([]TimePoint, 0)
	}

	if len(src.GiftTimes) > 0 {
		out.GiftTimes = append([]TimePoint(nil), src.GiftTimes...)
	} else {
		out.GiftTimes = make([]TimePoint, 0)
	}

	if len(src.SCTimes) > 0 {
		out.SCTimes = append([]TimePoint(nil), src.SCTimes...)
	} else {
		out.SCTimes = make([]TimePoint, 0)
	}

	return out
}
