package store

import (
	"insurance/internal/model"
)

func (s *MemoryStore) CreateClaim(e *model.Claim) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.claim[e.ID] = e
	return nil
}
func (s *MemoryStore) GetClaim(id string) (*model.Claim, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	e, ok := s.claim[id]
	if !ok {
		return nil, ErrNotFound
	}
	return e, nil
}
func (s *MemoryStore) ListClaims() []*model.Claim {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.Claim, 0, len(s.claim))
	for _, e := range s.claim {
		list = append(list, e)
	}
	return list
}
func (s *MemoryStore) UpdateClaim(e *model.Claim) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.claim[e.ID]; !ok {
		return ErrNotFound
	}
	s.claim[e.ID] = e
	return nil
}
func (s *MemoryStore) DeleteClaim(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.claim[id]; !ok {
		return ErrNotFound
	}
	delete(s.claim, id)
	return nil
}
