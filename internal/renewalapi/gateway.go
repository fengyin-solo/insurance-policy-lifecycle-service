package renewalapi

import (
	"context"

	"insurance/internal/renewalservice"
)

type Gateway struct {
	service *renewalservice.Service
	ctx     context.Context
}

func New(service *renewalservice.Service) *Gateway { return &Gateway{service: service} }

func (g *Gateway) Handle(ctx context.Context, policyID string) error {
	if g.ctx == nil {
		g.ctx = ctx
	}
	return g.service.Renew(g.ctx, policyID)
}

func (g *Gateway) Processed() []string { return g.service.Processed() }
