package content

import "sync"

type Creator struct {
	UID       string `json:"uid"`
	Name      string `json:"name"`
	AvatarURL string `json:"avatarUrl"`
	Readiness string `json:"readiness"`
}
type Video struct {
	BVID          string  `json:"bvid"`
	AID           int64   `json:"aid,omitempty"`
	CID           int64   `json:"cid,omitempty"`
	CreatorUID    string  `json:"creatorUid"`
	Title         string  `json:"title"`
	Duration      int     `json:"duration"`
	FeedbackCount int     `json:"feedbackCount"`
	Score         float64 `json:"score"`
	Status        string  `json:"status"`
}
type Report struct {
	RunID       string             `json:"runId"`
	BVID        string             `json:"bvid"`
	Score       float64            `json:"score"`
	Summary     string             `json:"summary"`
	Strengths   []string           `json:"strengths"`
	Weaknesses  []string           `json:"weaknesses"`
	Suggestions []string           `json:"suggestions"`
	Sentiment   map[string]float64 `json:"sentiment"`
}
type Persona struct {
	ID      string   `json:"personaId"`
	Name    string   `json:"name"`
	Share   float64  `json:"share"`
	Tags    []string `json:"tags"`
	Opening string   `json:"opening"`
}
type Store struct {
	mu       sync.RWMutex
	creators map[string]Creator
	videos   map[string][]Video
	reports  map[string]Report
	personas map[string][]Persona
}

func NewStore() *Store {
	s := &Store{creators: map[string]Creator{}, videos: map[string][]Video{}, reports: map[string]Report{}, personas: map[string][]Persona{}}
	c := Creator{UID: "946974", Name: "影视飓风", Readiness: "ready"}
	s.creators[c.UID] = c
	s.videos[c.UID] = []Video{{BVID: "BV1ECHO01", CreatorUID: c.UID, Title: "如果把城市装进一台相机，会发生什么？", Duration: 1122, FeedbackCount: 2184, Score: 8.7, Status: "completed"}, {BVID: "BV1ECHO02", CreatorUID: c.UID, Title: "我们用 72 小时穿过一座陌生城市", Duration: 1456, FeedbackCount: 4932, Score: 9.1, Status: "completed"}}
	s.reports["run-demo"] = Report{RunID: "run-demo", BVID: "BV1ECHO01", Score: 8.7, Summary: "观众认可影像完成度与叙事节奏，同时期待更多幕后决策依据。", Strengths: []string{"视觉信息密度高", "叙事推进清晰"}, Weaknesses: []string{"开场信息略密集"}, Suggestions: []string{"增加幕后取舍说明", "把高频问题做成后续选题"}, Sentiment: map[string]float64{"positive": .68, "neutral": .23, "negative": .09}}
	s.personas[c.UID] = []Persona{{ID: "core-fan", Name: "长期影像党", Share: .42, Tags: []string{"器材", "幕后", "叙事"}, Opening: "我最在意你们为什么这样拍，以及每次选择背后的取舍。"}, {ID: "curious-viewer", Name: "好奇体验派", Share: .31, Tags: []string{"旅行", "体验", "实用"}, Opening: "我会被新鲜体验吸引，也希望得到可以照着做的信息。"}}
	return s
}
func (s *Store) PutCreator(c Creator) { s.mu.Lock(); defer s.mu.Unlock(); s.creators[c.UID] = c }

func (s *Store) Creators() []Creator {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]Creator, 0, len(s.creators))
	for _, v := range s.creators {
		out = append(out, v)
	}
	return out
}
func (s *Store) PutVideo(v Video) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.videos[v.CreatorUID] = append(s.videos[v.CreatorUID], v)
}

func (s *Store) Videos(uid string) []Video {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return append([]Video(nil), s.videos[uid]...)
}
func (s *Store) PutReport(report Report) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.reports[report.RunID] = report
}

func (s *Store) Report(id string) (Report, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	v, ok := s.reports[id]
	return v, ok
}
func (s *Store) Personas(uid string) []Persona {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return append([]Persona(nil), s.personas[uid]...)
}
