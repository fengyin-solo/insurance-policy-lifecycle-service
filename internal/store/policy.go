package store

import (
	"insurance/internal/model"
)

func (s *MemoryStore) CreatePolicy(e *model.Policy) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, exist := range s.policy {
		if exist.PolicyNo == e.PolicyNo {
			return ErrConflict
		}
	}
	s.policy[e.ID] = e
	return nil
}
func (s *MemoryStore) GetPolicy(id string) (*model.Policy, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	e, ok := s.policy[id]
	if !ok {
		return nil, ErrNotFound
	}
	return e, nil
}
func (s *MemoryStore) GetPolicyByPolicyNo(v string) (*model.Policy, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, e := range s.policy {
		if e.PolicyNo == v {
			return e, nil
		}
	}
	return nil, ErrNotFound
}
func (s *MemoryStore) ListPolicys() []*model.Policy {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.Policy, 0, len(s.policy))
	for _, e := range s.policy {
		list = append(list, e)
	}
	return list
}
func (s *MemoryStore) UpdatePolicy(e *model.Policy) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.policy[e.ID]; !ok {
		return ErrNotFound
	}
	for _, exist := range s.policy {
		if exist.ID != e.ID && exist.PolicyNo == e.PolicyNo {
			return ErrConflict
		}
	}
	s.policy[e.ID] = e
	return nil
}
func (s *MemoryStore) DeletePolicy(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.policy[id]; !ok {
		return ErrNotFound
	}
	delete(s.policy, id)
	return nil
}
