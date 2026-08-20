package payoutflow

import (
	"errors"
	"testing"

	"insurance/internal/payoutaudit"
	"insurance/internal/payoutmodel"
	"insurance/internal/payoutstore"
)

func TestProviderFailureCanResumeExactlyOnce(t *testing.T) {
	store := payoutstore.New()
	audit := payoutaudit.New()
	service := &Service{Store: store, Audit: audit}
	if err := service.Pay("pay-policy-11"); !errors.Is(err, payoutstore.ErrProviderCommit) {
		t.Fatalf("first payment: want provider error, got %v", err)
	}
	if store.Status != payoutmodel.Paying || store.DebitCount != 1 || len(audit.Events) != 0 {
		t.Fatalf("failed attempt status=%s debits=%d events=%v", store.Status, store.DebitCount, audit.Events)
	}
	if err := service.Pay("pay-policy-11"); err != nil {
		t.Fatalf("retry should resume: %v", err)
	}
	if store.Status != payoutmodel.Paid || store.DebitCount != 1 {
		t.Fatalf("retry status=%s debits=%d", store.Status, store.DebitCount)
	}
	if len(audit.Events) != 1 || audit.Events[0] != "pay-policy-11" {
		t.Fatalf("completion events=%v", audit.Events)
	}
}
