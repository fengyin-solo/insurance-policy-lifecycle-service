package service

import (
	"sort"
	"time"

	"insurance/internal/model"
	"insurance/pkg/idgen"
)

// CreateBeneficiary 创建受益人。
func (s *Service) CreateBeneficiary(input model.Beneficiary) (*model.Beneficiary, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}
	input.ID = idgen.Hex()
	now := time.Now()
	input.CreatedAt = now
	input.UpdatedAt = now
	e := &model.Beneficiary{
		ID: input.ID, CreatedAt: input.CreatedAt, UpdatedAt: input.UpdatedAt,
		PolicyID: input.PolicyID,
		Name:     input.Name,
		Relation: input.Relation,
		Ratio:    input.Ratio,
	}
	if err := s.store.CreateBeneficiary(e); err != nil {
		return nil, err
	}
	return e, nil
}

// ListBeneficiarys 分页查询受益人。
func (s *Service) ListBeneficiarys(filter model.BeneficiaryFilter, page, size int) ([]*model.Beneficiary, int, error) {
	all := s.store.ListBeneficiarys()
	matched := make([]*model.Beneficiary, 0, len(all))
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
		return []*model.Beneficiary{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

// GetBeneficiary 按 ID 查询受益人。
func (s *Service) GetBeneficiary(id string) (*model.Beneficiary, error) {
	return s.store.GetBeneficiary(id)
}

// UpdateBeneficiary 更新受益人可编辑字段。
func (s *Service) UpdateBeneficiary(id string, patch model.Beneficiary) (*model.Beneficiary, error) {
	exist, err := s.store.GetBeneficiary(id)
	if err != nil {
		return nil, err
	}
	exist.PolicyID = patch.PolicyID
	exist.Name = patch.Name
	exist.Relation = patch.Relation
	exist.Ratio = patch.Ratio
	exist.UpdatedAt = time.Now()
	if err := exist.Validate(); err != nil {
		return nil, err
	}
	if err := s.store.UpdateBeneficiary(exist); err != nil {
		return nil, err
	}
	return exist, nil
}

// DeleteBeneficiary 删除受益人。
func (s *Service) DeleteBeneficiary(id string) error {
	return s.store.DeleteBeneficiary(id)
}
