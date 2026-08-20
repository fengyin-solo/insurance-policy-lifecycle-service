package service

import (
	"testing"

	"insurance/internal/config"
	"insurance/internal/model"
	"insurance/internal/store"
	"insurance/pkg/logger"
)

func newTestService() *Service {
	cfg := &config.Config{MaxPageSize: 100}
	log := logger.NewLevel(logger.LevelError)
	return New(store.NewMemoryStore(), log, cfg)
}

func TestService_Product(t *testing.T) {
	s := newTestService()
	created, err := s.CreateProduct(model.Product{Code: "test", Name: "test", Category: "test", PremiumRate: 99.5, CoverageAmount: 1000})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if created.ID == "" {
		t.Fatal("expect id")
	}
	if _, err := s.GetProduct(created.ID); err != nil {
		t.Fatalf("get: %v", err)
	}
	items, total, err := s.ListProducts(model.ProductFilter{}, 1, 10)
	if err != nil || total != 1 || len(items) != 1 {
		t.Fatalf("list: items=%d total=%d err=%v", len(items), total, err)
	}
	updated, err := s.UpdateProduct(created.ID, model.Product{Code: "test", Name: "test", Category: "test", PremiumRate: 99.5, CoverageAmount: 1000})
	if err != nil {
		t.Fatalf("update: %v", err)
	}
	_ = updated
	if err := s.DeleteProduct(created.ID); err != nil {
		t.Fatalf("delete: %v", err)
	}
	if _, err := s.GetProduct(created.ID); err != store.ErrNotFound {
		t.Fatalf("want ErrNotFound, got %v", err)
	}
}
func TestService_Policyholder(t *testing.T) {
	s := newTestService()
	created, err := s.CreatePolicyholder(model.Policyholder{Name: "test", IDCard: "test", Phone: "test", Address: "test", Gender: "male"})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if created.ID == "" {
		t.Fatal("expect id")
	}
	if _, err := s.GetPolicyholder(created.ID); err != nil {
		t.Fatalf("get: %v", err)
	}
	items, total, err := s.ListPolicyholders(model.PolicyholderFilter{}, 1, 10)
	if err != nil || total != 1 || len(items) != 1 {
		t.Fatalf("list: items=%d total=%d err=%v", len(items), total, err)
	}
	updated, err := s.UpdatePolicyholder(created.ID, model.Policyholder{Name: "test", IDCard: "test", Phone: "test", Address: "test", Gender: "male"})
	if err != nil {
		t.Fatalf("update: %v", err)
	}
	_ = updated
	if err := s.DeletePolicyholder(created.ID); err != nil {
		t.Fatalf("delete: %v", err)
	}
	if _, err := s.GetPolicyholder(created.ID); err != store.ErrNotFound {
		t.Fatalf("want ErrNotFound, got %v", err)
	}
}
func TestService_Policy(t *testing.T) {
	s := newTestService()
	created, err := s.CreatePolicy(model.Policy{PolicyNo: "test", ProductID: "test", HolderID: "test", Amount: 1000, Premium: 1000, StartDate: "test", EndDate: "test", Status: "pending"})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if created.ID == "" {
		t.Fatal("expect id")
	}
	if _, err := s.GetPolicy(created.ID); err != nil {
		t.Fatalf("get: %v", err)
	}
	items, total, err := s.ListPolicys(model.PolicyFilter{}, 1, 10)
	if err != nil || total != 1 || len(items) != 1 {
		t.Fatalf("list: items=%d total=%d err=%v", len(items), total, err)
	}
	updated, err := s.UpdatePolicy(created.ID, model.Policy{PolicyNo: "test", ProductID: "test", HolderID: "test", Amount: 1000, Premium: 1000, StartDate: "test", EndDate: "test", Status: "pending"})
	if err != nil {
		t.Fatalf("update: %v", err)
	}
	_ = updated
	if err := s.DeletePolicy(created.ID); err != nil {
		t.Fatalf("delete: %v", err)
	}
	if _, err := s.GetPolicy(created.ID); err != store.ErrNotFound {
		t.Fatalf("want ErrNotFound, got %v", err)
	}
}
func TestService_Policy_Transition(t *testing.T) {
	s := newTestService()
	created, err := s.CreatePolicy(model.Policy{PolicyNo: "test", ProductID: "test", HolderID: "test", Amount: 1000, Premium: 1000, StartDate: "test", EndDate: "test", Status: "pending"})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if _, err := s.TransitionPolicy(created.ID, "active"); err != nil {
		t.Fatalf("valid transition: %v", err)
	}
	got, _ := s.GetPolicy(created.ID)
	if got.Status != "active" {
		t.Fatalf("want active, got %s", got.Status)
	}
	if _, err := s.TransitionPolicy(created.ID, "invalid"); err == nil {
		t.Fatal("expect invalid transition error")
	}
}
func TestService_Beneficiary(t *testing.T) {
	s := newTestService()
	created, err := s.CreateBeneficiary(model.Beneficiary{PolicyID: "test", Name: "test", Relation: "self", Ratio: 99.5})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if created.ID == "" {
		t.Fatal("expect id")
	}
	if _, err := s.GetBeneficiary(created.ID); err != nil {
		t.Fatalf("get: %v", err)
	}
	items, total, err := s.ListBeneficiarys(model.BeneficiaryFilter{}, 1, 10)
	if err != nil || total != 1 || len(items) != 1 {
		t.Fatalf("list: items=%d total=%d err=%v", len(items), total, err)
	}
	updated, err := s.UpdateBeneficiary(created.ID, model.Beneficiary{PolicyID: "test", Name: "test", Relation: "self", Ratio: 99.5})
	if err != nil {
		t.Fatalf("update: %v", err)
	}
	_ = updated
	if err := s.DeleteBeneficiary(created.ID); err != nil {
		t.Fatalf("delete: %v", err)
	}
	if _, err := s.GetBeneficiary(created.ID); err != store.ErrNotFound {
		t.Fatalf("want ErrNotFound, got %v", err)
	}
}
func TestService_Payment(t *testing.T) {
	s := newTestService()
	created, err := s.CreatePayment(model.Payment{PolicyID: "test", Amount: 1000, Method: "wechat", Status: "pending"})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if created.ID == "" {
		t.Fatal("expect id")
	}
	if _, err := s.GetPayment(created.ID); err != nil {
		t.Fatalf("get: %v", err)
	}
	items, total, err := s.ListPayments(model.PaymentFilter{}, 1, 10)
	if err != nil || total != 1 || len(items) != 1 {
		t.Fatalf("list: items=%d total=%d err=%v", len(items), total, err)
	}
	updated, err := s.UpdatePayment(created.ID, model.Payment{PolicyID: "test", Amount: 1000, Method: "wechat", Status: "pending"})
	if err != nil {
		t.Fatalf("update: %v", err)
	}
	_ = updated
	if err := s.DeletePayment(created.ID); err != nil {
		t.Fatalf("delete: %v", err)
	}
	if _, err := s.GetPayment(created.ID); err != store.ErrNotFound {
		t.Fatalf("want ErrNotFound, got %v", err)
	}
}
func TestService_Claim(t *testing.T) {
	s := newTestService()
	created, err := s.CreateClaim(model.Claim{PolicyID: "test", Amount: 1000, Reason: "test", Status: "submitted"})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if created.ID == "" {
		t.Fatal("expect id")
	}
	if _, err := s.GetClaim(created.ID); err != nil {
		t.Fatalf("get: %v", err)
	}
	items, total, err := s.ListClaims(model.ClaimFilter{}, 1, 10)
	if err != nil || total != 1 || len(items) != 1 {
		t.Fatalf("list: items=%d total=%d err=%v", len(items), total, err)
	}
	updated, err := s.UpdateClaim(created.ID, model.Claim{PolicyID: "test", Amount: 1000, Reason: "test", Status: "submitted"})
	if err != nil {
		t.Fatalf("update: %v", err)
	}
	_ = updated
	if err := s.DeleteClaim(created.ID); err != nil {
		t.Fatalf("delete: %v", err)
	}
	if _, err := s.GetClaim(created.ID); err != store.ErrNotFound {
		t.Fatalf("want ErrNotFound, got %v", err)
	}
}
func TestService_Claim_Transition(t *testing.T) {
	s := newTestService()
	created, err := s.CreateClaim(model.Claim{PolicyID: "test", Amount: 1000, Reason: "test", Status: "submitted"})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if _, err := s.TransitionClaim(created.ID, "reviewing"); err != nil {
		t.Fatalf("valid transition: %v", err)
	}
	got, _ := s.GetClaim(created.ID)
	if got.Status != "reviewing" {
		t.Fatalf("want reviewing, got %s", got.Status)
	}
	if _, err := s.TransitionClaim(created.ID, "invalid"); err == nil {
		t.Fatal("expect invalid transition error")
	}
}
