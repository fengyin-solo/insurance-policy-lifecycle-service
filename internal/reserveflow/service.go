package reserveflow

import (
	"errors"

	"insurance/internal/reserveadapter"
	"insurance/internal/reserverepo"
)

type Service struct {
	Adapter *reserveadapter.Adapter
	Audit   []string
}

func (s *Service) Submit(policyID string) error {
	for attempt := 0; attempt < 2; attempt++ {
		s.Audit = append(s.Audit, policyID)
		err := s.Adapter.Reserve(policyID)
		if err == nil {
			return nil
		}
		if errors.Is(err, reserverepo.ErrConflict) {
			return err
		}
	}
	return errors.New("reserve retries exhausted")
}
