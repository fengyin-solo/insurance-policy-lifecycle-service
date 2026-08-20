package payoutflow

import (
	"fmt"

	"insurance/internal/payoutaudit"
	"insurance/internal/payoutmodel"
	"insurance/internal/payoutstore"
)

type Service struct {
	Store *payoutstore.Store
	Audit *payoutaudit.Audit
}

func (s *Service) Pay(operationID string) error {
	if !payoutmodel.CanBegin(s.Store.Status) {
		return fmt.Errorf("cannot pay from status %s", s.Store.Status)
	}
	started := s.Store.Begin(operationID)
	if !started && s.Store.Status != payoutmodel.Paying {
		return fmt.Errorf("operation %s cannot resume", operationID)
	}
	if err := s.Store.Commit(operationID); err != nil {
		return err
	}
	if !s.Audit.Complete(operationID) {
		return fmt.Errorf("operation %s already completed", operationID)
	}
	return nil
}
