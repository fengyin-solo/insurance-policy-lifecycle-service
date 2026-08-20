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

// TestAlreadyPaidNotReDebited 校验：赔付已完成后再用同一流水号发起，必须被拒绝，
// 既不重复扣款也不重复通知（“只扣一次、只通知一次”）。
func TestAlreadyPaidNotReDebited(t *testing.T) {
	store := payoutstore.New()
	audit := payoutaudit.New()
	service := &Service{Store: store, Audit: audit}

	// 首次提交失败，恢复后完成。
	if err := service.Pay("pay-policy-22"); !errors.Is(err, payoutstore.ErrProviderCommit) {
		t.Fatalf("first payment: want provider error, got %v", err)
	}
	if err := service.Pay("pay-policy-22"); err != nil {
		t.Fatalf("retry should resume: %v", err)
	}
	if store.Status != payoutmodel.Paid || store.DebitCount != 1 || len(audit.Events) != 1 {
		t.Fatalf("after resume status=%s debits=%d events=%v", store.Status, store.DebitCount, audit.Events)
	}

	// 已完成后再发起：拒绝，且扣款次数与通知次数都不增加。
	if err := service.Pay("pay-policy-22"); err == nil {
		t.Fatalf("already paid: want error, got nil")
	}
	if store.DebitCount != 1 || len(audit.Events) != 1 {
		t.Fatalf("re-debit debits=%d events=%v", store.DebitCount, audit.Events)
	}
}

// TestCompleteNotifyOnce 校验：即使完成通知被重复触发，同一流水号也只通知一次。
func TestCompleteNotifyOnce(t *testing.T) {
	audit := payoutaudit.New()
	if !audit.Complete("pay-policy-33") {
		t.Fatal("first complete should record")
	}
	if audit.Complete("pay-policy-33") {
		t.Fatal("duplicate complete should be suppressed")
	}
	if audit.Complete("pay-policy-33") {
		t.Fatal("third complete should be suppressed")
	}
	if len(audit.Events) != 1 || audit.Events[0] != "pay-policy-33" {
		t.Fatalf("completion events=%v", audit.Events)
	}
}
