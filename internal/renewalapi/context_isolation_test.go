package renewalapi

import (
	"context"
	"errors"
	"testing"

	"insurance/internal/renewalservice"
	"insurance/internal/renewalworker"
)

func TestRenewalRequestContextIsolation(t *testing.T) {
	gateway := New(renewalservice.New(&renewalworker.Worker{}))
	canceled, cancel := context.WithCancel(context.Background())
	cancel()
	if err := gateway.Handle(canceled, "policy-timeout"); !errors.Is(err, context.Canceled) {
		t.Fatalf("first request: want canceled, got %v", err)
	}
	if err := gateway.Handle(context.Background(), "policy-normal"); err != nil {
		t.Fatalf("second request inherited cancellation: %v", err)
	}
	got := gateway.Processed()
	if len(got) != 1 || got[0] != "policy-normal" {
		t.Fatalf("processed records = %v, want only policy-normal", got)
	}
}
