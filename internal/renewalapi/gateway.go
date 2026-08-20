package renewalapi

import (
	"context"

	"insurance/internal/renewalservice"
)

type Gateway struct{ service *renewalservice.Service }

func New(service *renewalservice.Service) *Gateway { return &Gateway{service: service} }

func (g *Gateway) Handle(ctx context.Context, policyID string) error {
	return g.service.Renew(ctx, policyID)
}

func (g *Gateway) Processed() []string { return g.service.Processed() }
