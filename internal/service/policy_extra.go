package service

import (
	"time"

	"insurance/internal/model"
	"insurance/pkg/idgen"
)

// TransitionClaim 理赔状态流转，审批通过时联动保单状态。
func (s *Service) TransitionClaim(id, to string) (*model.Claim, error) {
	e, err := s.store.GetClaim(id)
	if err != nil {
		return nil, err
	}
	if !model.CanTransitionClaim(e.Status, to) {
		return nil, model.NewValidationError("status", "理赔状态流转不合法")
	}
	e.Status = to
	e.UpdatedAt = time.Now()
	if err := s.store.UpdateClaim(e); err != nil {
		return nil, err
	}
	if to == "approved" {
		if p, err := s.store.GetPolicy(e.PolicyID); err == nil && p.Status == "active" {
			p.Status = "claimed"
			p.UpdatedAt = time.Now()
			_ = s.store.UpdatePolicy(p)
		}
	}
	return e, nil
}

// PayPolicy 为保单缴费，生成一条已支付缴费记录。
func (s *Service) PayPolicy(policyID string, amount int64, method string) (*model.Payment, error) {
	if _, err := s.store.GetPolicy(policyID); err != nil {
		return nil, err
	}
	pm := &model.Payment{
		ID:        idgen.Hex(),
		PolicyID:  policyID,
		Amount:    amount,
		Method:    method,
		Status:    "paid",
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
	if err := pm.Validate(); err != nil {
		return nil, err
	}
	if err := s.store.CreatePayment(pm); err != nil {
		return nil, err
	}
	return pm, nil
}

// PolicyReport 保单统计报表。
type PolicyReport struct {
	Total         int            `json:"total"`
	TotalPremium  int64          `json:"total_premium"`
	TotalCoverage int64          `json:"total_coverage"`
	ByStatus      map[string]int `json:"by_status"`
}

func (s *Service) PolicyReport() *PolicyReport {
	r := &PolicyReport{ByStatus: map[string]int{}}
	for _, p := range s.store.ListPolicys() {
		r.Total++
		r.TotalPremium += p.Premium
		r.TotalCoverage += p.Amount
		r.ByStatus[p.Status]++
	}
	return r
}

// Summary 整体导出摘要。
type Summary struct {
	Policies      int `json:"policies"`
	Claims        int `json:"claims"`
	Payments      int `json:"payments"`
	Policyholders int `json:"policyholders"`
	Products      int `json:"products"`
}

func (s *Service) ExportSummary() *Summary {
	return &Summary{
		Policies:      len(s.store.ListPolicys()),
		Claims:        len(s.store.ListClaims()),
		Payments:      len(s.store.ListPayments()),
		Policyholders: len(s.store.ListPolicyholders()),
		Products:      len(s.store.ListProducts()),
	}
}
