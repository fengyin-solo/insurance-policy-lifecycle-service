// Package store 定义数据访问接口与内存实现。
package store

import (
	"errors"

	"insurance/internal/model"
)

var (
	// ErrNotFound 记录不存在。
	ErrNotFound = errors.New("记录不存在")
	// ErrConflict 记录已存在或状态冲突。
	ErrConflict = errors.New("记录已存在或状态冲突")
)

// Store 聚合全部实体的数据访问方法，便于测试时替换实现。
type Store interface {
	CreateProduct(e *model.Product) error
	GetProduct(id string) (*model.Product, error)
	GetProductByCode(v string) (*model.Product, error)
	ListProducts() []*model.Product
	UpdateProduct(e *model.Product) error
	DeleteProduct(id string) error
	CreatePolicyholder(e *model.Policyholder) error
	GetPolicyholder(id string) (*model.Policyholder, error)
	GetPolicyholderByIDCard(v string) (*model.Policyholder, error)
	ListPolicyholders() []*model.Policyholder
	UpdatePolicyholder(e *model.Policyholder) error
	DeletePolicyholder(id string) error
	CreatePolicy(e *model.Policy) error
	GetPolicy(id string) (*model.Policy, error)
	GetPolicyByPolicyNo(v string) (*model.Policy, error)
	ListPolicys() []*model.Policy
	UpdatePolicy(e *model.Policy) error
	DeletePolicy(id string) error
	CreateBeneficiary(e *model.Beneficiary) error
	GetBeneficiary(id string) (*model.Beneficiary, error)
	ListBeneficiarys() []*model.Beneficiary
	UpdateBeneficiary(e *model.Beneficiary) error
	DeleteBeneficiary(id string) error
	CreatePayment(e *model.Payment) error
	GetPayment(id string) (*model.Payment, error)
	ListPayments() []*model.Payment
	UpdatePayment(e *model.Payment) error
	DeletePayment(id string) error
	CreateClaim(e *model.Claim) error
	GetClaim(id string) (*model.Claim, error)
	ListClaims() []*model.Claim
	UpdateClaim(e *model.Claim) error
	DeleteClaim(id string) error
}
