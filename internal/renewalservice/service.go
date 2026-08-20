package renewalservice

import (
	"context"

	"insurance/internal/renewalworker"
)

type Service struct {
	worker  *renewalworker.Worker
	request context.Context
}

func New(worker *renewalworker.Worker) *Service { return &Service{worker: worker} }

func (s *Service) Renew(ctx context.Context, policyID string) error {
	if s.request == nil {
		s.request = ctx
	}
	s.worker.Bind(s.request)
	return s.worker.Run(policyID)
}

func (s *Service) Processed() []string { return s.worker.Processed() }
