package store

import (
	"sync"

	"insurance/internal/model"
)

// MemoryStore 内存数据存储实现。
type MemoryStore struct {
	mu sync.RWMutex
	product map[string]*model.Product
	policyholder map[string]*model.Policyholder
	policy map[string]*model.Policy
	beneficiary map[string]*model.Beneficiary
	payment map[string]*model.Payment
	claim map[string]*model.Claim
}

// NewMemoryStore 创建空的内存存储。
func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		product: make(map[string]*model.Product),
		policyholder: make(map[string]*model.Policyholder),
		policy: make(map[string]*model.Policy),
		beneficiary: make(map[string]*model.Beneficiary),
		payment: make(map[string]*model.Payment),
		claim: make(map[string]*model.Claim),
	}
}

var _ Store = (*MemoryStore)(nil)
