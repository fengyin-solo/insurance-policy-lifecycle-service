package store

import (
	"insurance/internal/model"
)

func (s *MemoryStore) CreatePayment(e *model.Payment) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.payment[e.ID] = e
	return nil
}
func (s *MemoryStore) GetPayment(id string) (*model.Payment, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	e, ok := s.payment[id]
	if !ok {
		return nil, ErrNotFound
	}
	return e, nil
}
func (s *MemoryStore) ListPayments() []*model.Payment {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.Payment, 0, len(s.payment))
	for _, e := range s.payment {
		list = append(list, e)
	}
	return list
}
func (s *MemoryStore) UpdatePayment(e *model.Payment) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.payment[e.ID]; !ok {
		return ErrNotFound
	}
	s.payment[e.ID] = e
	return nil
}
func (s *MemoryStore) DeletePayment(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.payment[id]; !ok {
		return ErrNotFound
	}
	delete(s.payment, id)
	return nil
}
