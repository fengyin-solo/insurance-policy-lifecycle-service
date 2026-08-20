package service

import (
	"sort"
	"time"

	"insurance/internal/model"
	"insurance/pkg/idgen"
)

// CreateProduct 创建险种。
func (s *Service) CreateProduct(input model.Product) (*model.Product, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}
	input.ID = idgen.Hex()
	now := time.Now()
	input.CreatedAt = now
	input.UpdatedAt = now
	e := &model.Product{
		ID: input.ID, CreatedAt: input.CreatedAt, UpdatedAt: input.UpdatedAt,
		Code:           input.Code,
		Name:           input.Name,
		Category:       input.Category,
		PremiumRate:    input.PremiumRate,
		CoverageAmount: input.CoverageAmount,
	}
	if err := s.store.CreateProduct(e); err != nil {
		return nil, err
	}
	return e, nil
}

// ListProducts 分页查询险种。
func (s *Service) ListProducts(filter model.ProductFilter, page, size int) ([]*model.Product, int, error) {
	all := s.store.ListProducts()
	matched := make([]*model.Product, 0, len(all))
	for _, e := range all {
		if filter.Match(e) {
			matched = append(matched, e)
		}
	}
	sort.Slice(matched, func(i, j int) bool {
		return matched[i].CreatedAt.After(matched[j].CreatedAt)
	})
	total := len(matched)
	start := (page - 1) * size
	if start >= total {
		return []*model.Product{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

// GetProduct 按 ID 查询险种。
func (s *Service) GetProduct(id string) (*model.Product, error) {
	return s.store.GetProduct(id)
}

// UpdateProduct 更新险种可编辑字段。
func (s *Service) UpdateProduct(id string, patch model.Product) (*model.Product, error) {
	exist, err := s.store.GetProduct(id)
	if err != nil {
		return nil, err
	}
	exist.Code = patch.Code
	exist.Name = patch.Name
	exist.Category = patch.Category
	exist.PremiumRate = patch.PremiumRate
	exist.CoverageAmount = patch.CoverageAmount
	exist.UpdatedAt = time.Now()
	if err := exist.Validate(); err != nil {
		return nil, err
	}
	if err := s.store.UpdateProduct(exist); err != nil {
		return nil, err
	}
	return exist, nil
}

// DeleteProduct 删除险种。
func (s *Service) DeleteProduct(id string) error {
	return s.store.DeleteProduct(id)
}
