package model

import (
	"strings"
	"time"
)

// Beneficiary 受益人领域模型。
type Beneficiary struct {
	ID        string    `json:"id"`
	PolicyID  string    `json:"policy_id"`
	Name      string    `json:"name"`
	Relation  string    `json:"relation"`
	Ratio     float64   `json:"ratio"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// Validate 校验字段合法性。
func (e *Beneficiary) Validate() error {
	e.PolicyID = strings.TrimSpace(e.PolicyID)
	if e.PolicyID == "" {
		return NewValidationError("policy_id", "保单ID不能为空")
	}
	e.Name = strings.TrimSpace(e.Name)
	if e.Name == "" {
		return NewValidationError("name", "受益人姓名不能为空")
	}
	e.Relation = strings.TrimSpace(e.Relation)
	if e.Relation == "" {
		return NewValidationError("relation", "与投保人关系不能为空")
	}
	if e.Relation != "self" && e.Relation != "spouse" && e.Relation != "parent" && e.Relation != "child" && e.Relation != "other" {
		return NewValidationError("relation", "与投保人关系取值不合法")
	}
	if e.Ratio < 0 {
		return NewValidationError("ratio", "受益比例不能为负")
	}
	return nil
}

// BeneficiaryFilter 查询过滤条件。
type BeneficiaryFilter struct {
	PolicyID string
}

// Match 判断实体是否命中过滤条件。
func (f BeneficiaryFilter) Match(e *Beneficiary) bool {
	if f.PolicyID != "" && e.PolicyID != f.PolicyID {
		return false
	}
	return true
}
