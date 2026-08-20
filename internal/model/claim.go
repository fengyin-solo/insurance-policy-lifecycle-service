package model

import (
	"strings"
	"time"
)

const (
	ClaimStatusSubmitted = "submitted"
	ClaimStatusReviewing = "reviewing"
	ClaimStatusApproved  = "approved"
	ClaimStatusRejected  = "rejected"
	ClaimStatusPaid      = "paid"
)

var claimTransitions = map[string]map[string]bool{
	"submitted": {"reviewing": true},
	"reviewing": {"approved": true, "rejected": true},
	"approved":  {"paid": true},
}

// CanTransitionClaim 判断 理赔 状态流转是否合法。
func CanTransitionClaim(from, to string) bool {
	if m, ok := claimTransitions[from]; ok {
		return m[to]
	}
	return false
}

// Claim 理赔领域模型。
type Claim struct {
	ID        string    `json:"id"`
	PolicyID  string    `json:"policy_id"`
	Amount    int64     `json:"amount"`
	Reason    string    `json:"reason"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// Validate 校验字段合法性。
func (e *Claim) Validate() error {
	e.PolicyID = strings.TrimSpace(e.PolicyID)
	if e.PolicyID == "" {
		return NewValidationError("policy_id", "保单ID不能为空")
	}
	if e.Amount <= 0 {
		return NewValidationError("amount", "理赔金额(分)必须大于0")
	}
	e.Reason = strings.TrimSpace(e.Reason)
	if e.Reason == "" {
		return NewValidationError("reason", "理赔事由不能为空")
	}
	e.Status = strings.TrimSpace(e.Status)
	if e.Status == "" {
		e.Status = "submitted"
	}
	if e.Status != "submitted" && e.Status != "reviewing" && e.Status != "approved" && e.Status != "rejected" && e.Status != "paid" {
		return NewValidationError("status", "状态取值不合法")
	}
	return nil
}

// ClaimFilter 查询过滤条件。
type ClaimFilter struct {
	PolicyID string
	Status   string
}

// Match 判断实体是否命中过滤条件。
func (f ClaimFilter) Match(e *Claim) bool {
	if f.PolicyID != "" && e.PolicyID != f.PolicyID {
		return false
	}
	if f.Status != "" && e.Status != f.Status {
		return false
	}
	return true
}
