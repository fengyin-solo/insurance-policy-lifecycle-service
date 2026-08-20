package model

import (
	"strings"
	"time"
)

// Policyholder 投保人领域模型。
type Policyholder struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	IDCard    string    `json:"id_card"`
	Phone     string    `json:"phone"`
	Address   string    `json:"address"`
	Gender    string    `json:"gender"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// Validate 校验字段合法性。
func (e *Policyholder) Validate() error {
	e.Name = strings.TrimSpace(e.Name)
	if e.Name == "" {
		return NewValidationError("name", "姓名不能为空")
	}
	e.IDCard = strings.TrimSpace(e.IDCard)
	if e.IDCard == "" {
		return NewValidationError("id_card", "身份证号不能为空")
	}
	e.Phone = strings.TrimSpace(e.Phone)
	if e.Phone == "" {
		return NewValidationError("phone", "联系电话不能为空")
	}
	e.Address = strings.TrimSpace(e.Address)
	e.Gender = strings.TrimSpace(e.Gender)
	if e.Gender != "male" && e.Gender != "female" {
		return NewValidationError("gender", "性别取值不合法")
	}
	return nil
}

// PolicyholderFilter 查询过滤条件。
type PolicyholderFilter struct {
	Name   string
	IDCard string
	Gender string
}

// Match 判断实体是否命中过滤条件。
func (f PolicyholderFilter) Match(e *Policyholder) bool {
	if f.Name != "" {
		k := strings.ToLower(strings.TrimSpace(f.Name))
		if k != "" && !strings.Contains(strings.ToLower(e.Name), k) {
			return false
		}
	}
	if f.IDCard != "" && e.IDCard != f.IDCard {
		return false
	}
	if f.Gender != "" && e.Gender != f.Gender {
		return false
	}
	return true
}
