package store

import (
	"insurance/internal/model"
)

func (s *MemoryStore) CreateBeneficiary(e *model.Beneficiary) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.beneficiary[e.ID] = e
	return nil
}
func (s *MemoryStore) GetBeneficiary(id string) (*model.Beneficiary, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	e, ok := s.beneficiary[id]
	if !ok {
		return nil, ErrNotFound
	}
	return e, nil
}
func (s *MemoryStore) ListBeneficiarys() []*model.Beneficiary {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.Beneficiary, 0, len(s.beneficiary))
	for _, e := range s.beneficiary {
		list = append(list, e)
	}
	return list
}
func (s *MemoryStore) UpdateBeneficiary(e *model.Beneficiary) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.beneficiary[e.ID]; !ok {
		return ErrNotFound
	}
	s.beneficiary[e.ID] = e
	return nil
}
func (s *MemoryStore) DeleteBeneficiary(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.beneficiary[id]; !ok {
		return ErrNotFound
	}
	delete(s.beneficiary, id)
	return nil
}
