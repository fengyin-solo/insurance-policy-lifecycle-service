package payoutstore

import (
	"errors"

	"insurance/internal/payoutmodel"
)

var ErrProviderCommit = errors.New("provider commit failed")

type Store struct {
	Status     string
	DebitCount int
	FailCommit bool
	begun      map[string]bool
}

func New() *Store {
	return &Store{Status: payoutmodel.Approved, FailCommit: true, begun: map[string]bool{}}
}

// Begin 记账（扣款）。对同一流水号只扣一次：首次调用记账并推进到 Paying；
// 提交支付方失败后用同一流水号恢复时，不再重复扣款，仅保持 Paying。
func (s *Store) Begin(operationID string) bool {
	if s.begun[operationID] {
		s.Status = payoutmodel.Paying
		return true
	}
	s.begun[operationID] = true
	s.DebitCount++
	s.Status = payoutmodel.Paying
	return true
}

// Commit 将扣款提交给支付方。失败返回 ErrProviderCommit，状态留在 Paying，
// 调用方可用同一流水号再次进入 Begin/Commit 恢复，不会重复扣款。
func (s *Store) Commit(operationID string) error {
	if s.FailCommit {
		s.FailCommit = false
		return ErrProviderCommit
	}
	s.Status = payoutmodel.Paid
	return nil
}
