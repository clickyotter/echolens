package tasks

import "context"

type Persister interface {
	Save(context.Context, Progress) error
}
type PersistentStore struct {
	memory    *Store
	persister Persister
}

func NewPersistentStore(p Persister) *PersistentStore {
	return &PersistentStore{memory: NewStore(), persister: p}
}
func (s *PersistentStore) Put(ctx context.Context, p Progress) error {
	s.memory.Put(p)
	if s.persister == nil {
		return nil
	}
	return s.persister.Save(ctx, p)
}
func (s *PersistentStore) Get(id string) (Progress, bool) { return s.memory.Get(id) }
func (s *PersistentStore) Transition(ctx context.Context, id string, state State) (Progress, bool, error) {
	p, ok := s.memory.Transition(id, state)
	if !ok {
		return Progress{}, false, nil
	}
	if s.persister != nil {
		if err := s.persister.Save(ctx, p); err != nil {
			return p, true, err
		}
	}
	return p, true, nil
}
