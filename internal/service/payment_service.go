package service

import (
	"sort"
	"time"

	"insurance/internal/model"
	"insurance/pkg/idgen"
)

// CreatePayment 创建缴费。
func (s *Service) CreatePayment(input model.Payment) (*model.Payment, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}
	input.ID = idgen.Hex()
	now := time.Now()
	input.CreatedAt = now
	input.UpdatedAt = now
	e := &model.Payment{
		ID: input.ID, CreatedAt: input.CreatedAt, UpdatedAt: input.UpdatedAt,
		PolicyID: input.PolicyID,
		Amount:   input.Amount,
		Method:   input.Method,
		Status:   input.Status,
	}
	if err := s.store.CreatePayment(e); err != nil {
		return nil, err
	}
	return e, nil
}

// ListPayments 分页查询缴费。
func (s *Service) ListPayments(filter model.PaymentFilter, page, size int) ([]*model.Payment, int, error) {
	all := s.store.ListPayments()
	matched := make([]*model.Payment, 0, len(all))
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
		return []*model.Payment{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

// GetPayment 按 ID 查询缴费。
func (s *Service) GetPayment(id string) (*model.Payment, error) {
	return s.store.GetPayment(id)
}

// UpdatePayment 更新缴费可编辑字段。
func (s *Service) UpdatePayment(id string, patch model.Payment) (*model.Payment, error) {
	exist, err := s.store.GetPayment(id)
	if err != nil {
		return nil, err
	}
	exist.PolicyID = patch.PolicyID
	exist.Amount = patch.Amount
	exist.Method = patch.Method
	exist.Status = patch.Status
	exist.UpdatedAt = time.Now()
	if err := exist.Validate(); err != nil {
		return nil, err
	}
	if err := s.store.UpdatePayment(exist); err != nil {
		return nil, err
	}
	return exist, nil
}

// DeletePayment 删除缴费。
func (s *Service) DeletePayment(id string) error {
	return s.store.DeletePayment(id)
}
