package renewalservice

import (
	"context"

	"insurance/internal/renewalworker"
)

type Service struct{ worker *renewalworker.Worker }

func New(worker *renewalworker.Worker) *Service { return &Service{worker: worker} }

func (s *Service) Renew(ctx context.Context, policyID string) error {
	return s.worker.Run(ctx, policyID)
}

func (s *Service) Processed() []string { return s.worker.Processed() }
