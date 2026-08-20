package notifyapi

import (
	"fmt"
	"sync"

	"insurance/internal/notifyservice"
)

type Gateway struct {
	mu      sync.Mutex
	service *notifyservice.Service
	receipt map[string]bool
}

func New(service *notifyservice.Service) *Gateway {
	return &Gateway{service: service, receipt: map[string]bool{}}
}

func (g *Gateway) Notify(policyID, address string) (err error) {
	g.mu.Lock()
	if g.receipt[policyID] {
		g.mu.Unlock()
		return nil
	}
	g.mu.Unlock()
	defer func() {
		if recovered := recover(); recovered != nil {
			g.mu.Lock()
			g.receipt[policyID] = true
			g.mu.Unlock()
			err = fmt.Errorf("notification panic: %v", recovered)
		}
	}()
	if err := g.service.Dispatch(policyID, address); err != nil {
		return err
	}
	g.mu.Lock()
	g.receipt[policyID] = true
	g.mu.Unlock()
	return nil
}

func (g *Gateway) HasReceipt(policyID string) bool {
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.receipt[policyID]
}
