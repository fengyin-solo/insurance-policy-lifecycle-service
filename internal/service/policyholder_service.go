package service

import (
	"sort"
	"time"

	"insurance/internal/model"
	"insurance/pkg/idgen"
)

// CreatePolicyholder 创建投保人。
func (s *Service) CreatePolicyholder(input model.Policyholder) (*model.Policyholder, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}
	input.ID = idgen.Hex()
	now := time.Now()
	input.CreatedAt = now
	input.UpdatedAt = now
	e := &model.Policyholder{
		ID: input.ID, CreatedAt: input.CreatedAt, UpdatedAt: input.UpdatedAt,
		Name:    input.Name,
		IDCard:  input.IDCard,
		Phone:   input.Phone,
		Address: input.Address,
		Gender:  input.Gender,
	}
	if err := s.store.CreatePolicyholder(e); err != nil {
		return nil, err
	}
	return e, nil
}

// ListPolicyholders 分页查询投保人。
func (s *Service) ListPolicyholders(filter model.PolicyholderFilter, page, size int) ([]*model.Policyholder, int, error) {
	all := s.store.ListPolicyholders()
	matched := make([]*model.Policyholder, 0, len(all))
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
		return []*model.Policyholder{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

// GetPolicyholder 按 ID 查询投保人。
func (s *Service) GetPolicyholder(id string) (*model.Policyholder, error) {
	return s.store.GetPolicyholder(id)
}

// UpdatePolicyholder 更新投保人可编辑字段。
func (s *Service) UpdatePolicyholder(id string, patch model.Policyholder) (*model.Policyholder, error) {
	exist, err := s.store.GetPolicyholder(id)
	if err != nil {
		return nil, err
	}
	exist.Name = patch.Name
	exist.IDCard = patch.IDCard
	exist.Phone = patch.Phone
	exist.Address = patch.Address
	exist.Gender = patch.Gender
	exist.UpdatedAt = time.Now()
	if err := exist.Validate(); err != nil {
		return nil, err
	}
	if err := s.store.UpdatePolicyholder(exist); err != nil {
		return nil, err
	}
	return exist, nil
}

// DeletePolicyholder 删除投保人。
func (s *Service) DeletePolicyholder(id string) error {
	return s.store.DeletePolicyholder(id)
}
