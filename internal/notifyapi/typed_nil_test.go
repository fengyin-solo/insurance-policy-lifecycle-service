package notifyapi

import (
	"testing"

	"insurance/internal/notifyloader"
	"insurance/internal/notifyservice"
)

func TestMissingTargetDoesNotPoisonReceipt(t *testing.T) {
	loader := &notifyloader.Loader{}
	gateway := New(&notifyservice.Service{Loader: loader})
	if err := gateway.Notify("policy-7", ""); err == nil {
		t.Fatal("missing target should return an error")
	}
	if gateway.HasReceipt("policy-7") {
		t.Fatal("failed notification left a delivered receipt")
	}
	if err := gateway.Notify("policy-7", "buyer@example.com"); err != nil {
		t.Fatalf("valid retry was skipped or failed: %v", err)
	}
	if len(loader.Sent) != 1 || loader.Sent[0] != "policy-7" {
		t.Fatalf("sent notifications = %v, want one policy-7", loader.Sent)
	}
}
