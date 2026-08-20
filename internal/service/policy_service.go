package service

import (
	"sort"
	"time"

	"insurance/internal/model"
	"insurance/pkg/idgen"
)

// CreatePolicy 创建保单。
func (s *Service) CreatePolicy(input model.Policy) (*model.Policy, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}
	input.ID = idgen.Hex()
	now := time.Now()
	input.CreatedAt = now
	input.UpdatedAt = now
	e := &model.Policy{
		ID: input.ID, CreatedAt: input.CreatedAt, UpdatedAt: input.UpdatedAt,
		PolicyNo:  input.PolicyNo,
		ProductID: input.ProductID,
		HolderID:  input.HolderID,
		Amount:    input.Amount,
		Premium:   input.Premium,
		StartDate: input.StartDate,
		EndDate:   input.EndDate,
		Status:    input.Status,
	}
	if err := s.store.CreatePolicy(e); err != nil {
		return nil, err
	}
	return e, nil
}

// ListPolicys 分页查询保单。
func (s *Service) ListPolicys(filter model.PolicyFilter, page, size int) ([]*model.Policy, int, error) {
	all := s.store.ListPolicys()
	matched := make([]*model.Policy, 0, len(all))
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
		return []*model.Policy{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

// GetPolicy 按 ID 查询保单。
func (s *Service) GetPolicy(id string) (*model.Policy, error) {
	return s.store.GetPolicy(id)
}

// UpdatePolicy 更新保单可编辑字段。
func (s *Service) UpdatePolicy(id string, patch model.Policy) (*model.Policy, error) {
	exist, err := s.store.GetPolicy(id)
	if err != nil {
		return nil, err
	}
	exist.PolicyNo = patch.PolicyNo
	exist.ProductID = patch.ProductID
	exist.HolderID = patch.HolderID
	exist.Amount = patch.Amount
	exist.Premium = patch.Premium
	exist.StartDate = patch.StartDate
	exist.EndDate = patch.EndDate
	exist.Status = patch.Status
	exist.UpdatedAt = time.Now()
	if err := exist.Validate(); err != nil {
		return nil, err
	}
	if err := s.store.UpdatePolicy(exist); err != nil {
		return nil, err
	}
	return exist, nil
}

// DeletePolicy 删除保单。
func (s *Service) DeletePolicy(id string) error {
	return s.store.DeletePolicy(id)
}

// TransitionPolicy 执行保单状态流转。
func (s *Service) TransitionPolicy(id, to string) (*model.Policy, error) {
	e, err := s.store.GetPolicy(id)
	if err != nil {
		return nil, err
	}
	if !model.CanTransitionPolicy(e.Status, to) {
		return nil, model.NewValidationError("status", "状态流转不合法")
	}
	e.Status = to
	e.UpdatedAt = time.Now()
	if err := s.store.UpdatePolicy(e); err != nil {
		return nil, err
	}
	return e, nil
}
