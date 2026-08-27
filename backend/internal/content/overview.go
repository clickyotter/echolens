package content

type Overview struct {
	AnalyzedVideoCount    int     `json:"analyzedVideoCount"`
	ProcessedCommentCount int     `json:"processedCommentCount"`
	ProcessedDanmakuCount int     `json:"processedDanmakuCount"`
	AverageScore          float64 `json:"averageScore"`
}
type HistoryItem struct {
	ActivityID string  `json:"activityId"`
	Video      Video   `json:"video"`
	State      string  `json:"state"`
	Report     *Report `json:"report,omitempty"`
}

func (s *Store) Overview(uid string) Overview {
	s.mu.RLock()
	defer s.mu.RUnlock()
	videos := s.videos[uid]
	var score float64
	count := 0
	for _, v := range videos {
		if v.Status == "completed" {
			count++
			score += v.Score
		}
	}
	avg := float64(0)
	if count > 0 {
		avg = score / float64(count)
	}
	return Overview{AnalyzedVideoCount: count, ProcessedCommentCount: 12480, ProcessedDanmakuCount: 3210, AverageScore: avg}
}
func (s *Store) History(uid string) []HistoryItem {
	s.mu.RLock()
	defer s.mu.RUnlock()
	videos := s.videos[uid]
	out := make([]HistoryItem, 0, len(videos))
	for i, v := range videos {
		item := HistoryItem{ActivityID: "activity-" + v.BVID, Video: v, State: v.Status}
		if i == 0 {
			if report, ok := s.reports["run-demo"]; ok {
				item.Report = &report
			}
		}
		out = append(out, item)
	}
	return out
}
