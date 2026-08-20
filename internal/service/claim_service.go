package service

import (
	"sort"
	"time"

	"insurance/internal/model"
	"insurance/pkg/idgen"
)

// CreateClaim 创建理赔。
func (s *Service) CreateClaim(input model.Claim) (*model.Claim, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}
	input.ID = idgen.Hex()
	now := time.Now()
	input.CreatedAt = now
	input.UpdatedAt = now
	e := &model.Claim{
		ID: input.ID, CreatedAt: input.CreatedAt, UpdatedAt: input.UpdatedAt,
		PolicyID: input.PolicyID,
		Amount:   input.Amount,
		Reason:   input.Reason,
		Status:   input.Status,
	}
	if err := s.store.CreateClaim(e); err != nil {
		return nil, err
	}
	return e, nil
}

// ListClaims 分页查询理赔。
func (s *Service) ListClaims(filter model.ClaimFilter, page, size int) ([]*model.Claim, int, error) {
	all := s.store.ListClaims()
	matched := make([]*model.Claim, 0, len(all))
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
		return []*model.Claim{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

// GetClaim 按 ID 查询理赔。
func (s *Service) GetClaim(id string) (*model.Claim, error) {
	return s.store.GetClaim(id)
}

// UpdateClaim 更新理赔可编辑字段。
func (s *Service) UpdateClaim(id string, patch model.Claim) (*model.Claim, error) {
	exist, err := s.store.GetClaim(id)
	if err != nil {
		return nil, err
	}
	exist.PolicyID = patch.PolicyID
	exist.Amount = patch.Amount
	exist.Reason = patch.Reason
	exist.Status = patch.Status
	exist.UpdatedAt = time.Now()
	if err := exist.Validate(); err != nil {
		return nil, err
	}
	if err := s.store.UpdateClaim(exist); err != nil {
		return nil, err
	}
	return exist, nil
}

// DeleteClaim 删除理赔。
func (s *Service) DeleteClaim(id string) error {
	return s.store.DeleteClaim(id)
}
