package model

import (
	"strings"
	"time"
)

// Product 险种领域模型。
type Product struct {
	ID             string    `json:"id"`
	Code           string    `json:"code"`
	Name           string    `json:"name"`
	Category       string    `json:"category"`
	PremiumRate    float64   `json:"premium_rate"`
	CoverageAmount int64     `json:"coverage_amount"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

// Validate 校验字段合法性。
func (e *Product) Validate() error {
	e.Code = strings.TrimSpace(e.Code)
	if e.Code == "" {
		return NewValidationError("code", "险种代码不能为空")
	}
	e.Name = strings.TrimSpace(e.Name)
	if e.Name == "" {
		return NewValidationError("name", "险种名称不能为空")
	}
	e.Category = strings.TrimSpace(e.Category)
	if e.Category == "" {
		return NewValidationError("category", "分类不能为空")
	}
	if e.PremiumRate <= 0 {
		return NewValidationError("premium_rate", "费率必须大于0")
	}
	if e.CoverageAmount <= 0 {
		return NewValidationError("coverage_amount", "保额(分)必须大于0")
	}
	return nil
}

// ProductFilter 查询过滤条件。
type ProductFilter struct {
	Code     string
	Name     string
	Category string
}

// Match 判断实体是否命中过滤条件。
func (f ProductFilter) Match(e *Product) bool {
	if f.Code != "" && e.Code != f.Code {
		return false
	}
	if f.Name != "" {
		k := strings.ToLower(strings.TrimSpace(f.Name))
		if k != "" && !strings.Contains(strings.ToLower(e.Name), k) {
			return false
		}
	}
	if f.Category != "" && e.Category != f.Category {
		return false
	}
	return true
}
