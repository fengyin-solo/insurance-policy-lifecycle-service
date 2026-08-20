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
	s.Store.Begin(operationID)
	s.Audit.Complete(operationID)
	if err := s.Store.Commit(operationID); err != nil {
		return err
	}
	return nil
}
