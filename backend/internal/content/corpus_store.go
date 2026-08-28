package content

import "sync"

type CorpusStore struct {
	mu    sync.RWMutex
	items map[string]CorpusArtifact
}

func NewCorpusStore() *CorpusStore { return &CorpusStore{items: map[string]CorpusArtifact{}} }
func (s *CorpusStore) Put(item CorpusArtifact) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.items[item.BVID+":"+item.Kind+":"+item.ContentHash]; ok {
		return false
	}
	s.items[item.BVID+":"+item.Kind+":"+item.ContentHash] = item
	return true
}
func (s *CorpusStore) List(bvid, kind string) []CorpusArtifact {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]CorpusArtifact, 0)
	for _, item := range s.items {
		if item.BVID == bvid && (kind == "" || item.Kind == kind) {
			out = append(out, item)
		}
	}
	return out
}

func (s *CorpusStore) Count(bvid, kind string) int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	n := 0
	for _, item := range s.items {
		if item.BVID == bvid && (kind == "" || item.Kind == kind) {
			n++
		}
	}
	return n
}
