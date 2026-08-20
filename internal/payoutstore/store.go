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

func (s *Store) Begin(operationID string) bool {
	if s.begun[operationID] {
		return false
	}
	s.begun[operationID] = true
	s.DebitCount++
	s.Status = payoutmodel.Paying
	return true
}

func (s *Store) Commit(operationID string) error {
	if s.FailCommit {
		s.FailCommit = false
		return ErrProviderCommit
	}
	s.Status = payoutmodel.Paid
	return nil
}
