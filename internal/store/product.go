package store

import (
	"insurance/internal/model"
)

func (s *MemoryStore) CreateProduct(e *model.Product) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, exist := range s.product {
		if exist.Code == e.Code {
			return ErrConflict
		}
	}
	s.product[e.ID] = e
	return nil
}
func (s *MemoryStore) GetProduct(id string) (*model.Product, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	e, ok := s.product[id]
	if !ok {
		return nil, ErrNotFound
	}
	return e, nil
}
func (s *MemoryStore) GetProductByCode(v string) (*model.Product, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, e := range s.product {
		if e.Code == v {
			return e, nil
		}
	}
	return nil, ErrNotFound
}
func (s *MemoryStore) ListProducts() []*model.Product {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.Product, 0, len(s.product))
	for _, e := range s.product {
		list = append(list, e)
	}
	return list
}
func (s *MemoryStore) UpdateProduct(e *model.Product) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.product[e.ID]; !ok {
		return ErrNotFound
	}
	for _, exist := range s.product {
		if exist.ID != e.ID && exist.Code == e.Code {
			return ErrConflict
		}
	}
	s.product[e.ID] = e
	return nil
}
func (s *MemoryStore) DeleteProduct(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.product[id]; !ok {
		return ErrNotFound
	}
	delete(s.product, id)
	return nil
}
