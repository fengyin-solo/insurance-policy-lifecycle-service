package reserveflow

import (
	"errors"
	"testing"

	"insurance/internal/reserveadapter"
	"insurance/internal/reserverepo"
)

func TestConflictRollsBackBeforeNextSubmission(t *testing.T) {
	repo := reserverepo.New()
	service := &Service{Adapter: &reserveadapter.Adapter{Repo: repo}}
	if err := service.Submit("policy-9"); !errors.Is(err, reserverepo.ErrConflict) {
		t.Fatalf("first submit should expose conflict, got %v", err)
	}
	if repo.Count("policy-9") != 0 || len(service.Audit) != 0 {
		t.Fatalf("failed submit leaked reserve=%d audit=%v", repo.Count("policy-9"), service.Audit)
	}
	if err := service.Submit("policy-9"); err != nil {
		t.Fatalf("second submit: %v", err)
	}
	if repo.Count("policy-9") != 1 || len(service.Audit) != 1 {
		t.Fatalf("successful submit reserve=%d audit=%v", repo.Count("policy-9"), service.Audit)
	}
}
