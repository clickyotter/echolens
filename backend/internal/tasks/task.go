package tasks

import "sync"

type State string

const (
	Queued     State = "queued"
	Collecting State = "collecting_corpus"
	Generating State = "generating_review"
	Completed  State = "completed"
	Failed     State = "failed"
	Paused     State = "paused"
	Cancelled  State = "cancelled"
)

type Progress struct {
	ID               string `json:"taskId"`
	Type             string `json:"type"`
	State            State  `json:"state"`
	Total            int    `json:"total"`
	Completed        int    `json:"completed"`
	Failed           int    `json:"failed"`
	Percent          int    `json:"percent"`
	CurrentItem      string `json:"currentItem,omitempty"`
	CurrentStage     string `json:"currentStage,omitempty"`
	EstimatedSeconds int    `json:"estimatedSeconds"`
	Comments         int    `json:"comments"`
	Danmaku          int    `json:"danmaku"`
	Subtitles        int    `json:"subtitles"`
}
type Store struct {
	mu    sync.RWMutex
	items map[string]Progress
}

func NewStore() *Store          { return &Store{items: map[string]Progress{}} }
func (s *Store) Put(p Progress) { s.mu.Lock(); defer s.mu.Unlock(); s.items[p.ID] = p }
func (s *Store) Get(id string) (Progress, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	p, ok := s.items[id]
	return p, ok
}
