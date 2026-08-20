package model

import (
	"strings"
	"time"
)

// Payment 缴费领域模型。
type Payment struct {
	ID        string    `json:"id"`
	PolicyID  string    `json:"policy_id"`
	Amount    int64     `json:"amount"`
	Method    string    `json:"method"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// Validate 校验字段合法性。
func (e *Payment) Validate() error {
	e.PolicyID = strings.TrimSpace(e.PolicyID)
	if e.PolicyID == "" {
		return NewValidationError("policy_id", "保单ID不能为空")
	}
	if e.Amount <= 0 {
		return NewValidationError("amount", "缴费金额(分)必须大于0")
	}
	e.Method = strings.TrimSpace(e.Method)
	if e.Method == "" {
		return NewValidationError("method", "缴费方式不能为空")
	}
	if e.Method != "wechat" && e.Method != "alipay" && e.Method != "bank" && e.Method != "card" {
		return NewValidationError("method", "缴费方式取值不合法")
	}
	e.Status = strings.TrimSpace(e.Status)
	if e.Status == "" {
		e.Status = "pending"
	}
	if e.Status != "pending" && e.Status != "paid" && e.Status != "failed" {
		return NewValidationError("status", "缴费状态取值不合法")
	}
	return nil
}

// PaymentFilter 查询过滤条件。
type PaymentFilter struct {
	PolicyID string
	Status   string
}

// Match 判断实体是否命中过滤条件。
func (f PaymentFilter) Match(e *Payment) bool {
	if f.PolicyID != "" && e.PolicyID != f.PolicyID {
		return false
	}
	if f.Status != "" && e.Status != f.Status {
		return false
	}
	return true
}
