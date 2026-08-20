package model

import (
	"strings"
	"time"
)

const (
	PolicyStatusPending   = "pending"
	PolicyStatusActive    = "active"
	PolicyStatusSuspended = "suspended"
	PolicyStatusLapsed    = "lapsed"
	PolicyStatusClaimed   = "claimed"
	PolicyStatusExpired   = "expired"
)

var policyTransitions = map[string]map[string]bool{
	"pending":   {"active": true, "lapsed": true},
	"active":    {"suspended": true, "lapsed": true, "claimed": true},
	"suspended": {"active": true, "lapsed": true},
}

// CanTransitionPolicy 判断 保单 状态流转是否合法。
func CanTransitionPolicy(from, to string) bool {
	if m, ok := policyTransitions[from]; ok {
		return m[to]
	}
	return false
}

// Policy 保单领域模型。
type Policy struct {
	ID        string    `json:"id"`
	PolicyNo  string    `json:"policy_no"`
	ProductID string    `json:"product_id"`
	HolderID  string    `json:"holder_id"`
	Amount    int64     `json:"amount"`
	Premium   int64     `json:"premium"`
	StartDate string    `json:"start_date"`
	EndDate   string    `json:"end_date"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// Validate 校验字段合法性。
func (e *Policy) Validate() error {
	e.PolicyNo = strings.TrimSpace(e.PolicyNo)
	if e.PolicyNo == "" {
		return NewValidationError("policy_no", "保单号不能为空")
	}
	e.ProductID = strings.TrimSpace(e.ProductID)
	if e.ProductID == "" {
		return NewValidationError("product_id", "险种ID不能为空")
	}
	e.HolderID = strings.TrimSpace(e.HolderID)
	if e.HolderID == "" {
		return NewValidationError("holder_id", "投保人ID不能为空")
	}
	if e.Amount <= 0 {
		return NewValidationError("amount", "保额(分)必须大于0")
	}
	if e.Premium <= 0 {
		return NewValidationError("premium", "保费(分)必须大于0")
	}
	e.StartDate = strings.TrimSpace(e.StartDate)
	e.EndDate = strings.TrimSpace(e.EndDate)
	e.Status = strings.TrimSpace(e.Status)
	if e.Status == "" {
		e.Status = "pending"
	}
	if e.Status != "pending" && e.Status != "active" && e.Status != "suspended" && e.Status != "lapsed" && e.Status != "claimed" && e.Status != "expired" {
		return NewValidationError("status", "状态取值不合法")
	}
	return nil
}

// PolicyFilter 查询过滤条件。
type PolicyFilter struct {
	PolicyNo string
	Status   string
}

// Match 判断实体是否命中过滤条件。
func (f PolicyFilter) Match(e *Policy) bool {
	if f.PolicyNo != "" && e.PolicyNo != f.PolicyNo {
		return false
	}
	if f.Status != "" && e.Status != f.Status {
		return false
	}
	return true
}
