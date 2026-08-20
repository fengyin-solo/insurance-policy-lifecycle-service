package store

import (
	"insurance/internal/model"
)

func (s *MemoryStore) CreatePolicyholder(e *model.Policyholder) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, exist := range s.policyholder {
		if exist.IDCard == e.IDCard {
			return ErrConflict
		}
	}
	s.policyholder[e.ID] = e
	return nil
}
func (s *MemoryStore) GetPolicyholder(id string) (*model.Policyholder, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	e, ok := s.policyholder[id]
	if !ok {
		return nil, ErrNotFound
	}
	return e, nil
}
func (s *MemoryStore) GetPolicyholderByIDCard(v string) (*model.Policyholder, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, e := range s.policyholder {
		if e.IDCard == v {
			return e, nil
		}
	}
	return nil, ErrNotFound
}
func (s *MemoryStore) ListPolicyholders() []*model.Policyholder {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.Policyholder, 0, len(s.policyholder))
	for _, e := range s.policyholder {
		list = append(list, e)
	}
	return list
}
func (s *MemoryStore) UpdatePolicyholder(e *model.Policyholder) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.policyholder[e.ID]; !ok {
		return ErrNotFound
	}
	for _, exist := range s.policyholder {
		if exist.ID != e.ID && exist.IDCard == e.IDCard {
			return ErrConflict
		}
	}
	s.policyholder[e.ID] = e
	return nil
}
func (s *MemoryStore) DeletePolicyholder(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.policyholder[id]; !ok {
		return ErrNotFound
	}
	delete(s.policyholder, id)
	return nil
}
