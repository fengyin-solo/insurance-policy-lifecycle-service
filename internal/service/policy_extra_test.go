package service

import (
	"testing"

	"insurance/internal/model"
)

func TestService_Claim_ApprovedLinksPolicy(t *testing.T) {
	s := newTestService()
	p, _ := s.CreatePolicy(model.Policy{PolicyNo: "P001", ProductID: "prd", HolderID: "h", Amount: 1000000, Premium: 5000})
	if _, err := s.TransitionPolicy(p.ID, "active"); err != nil {
		t.Fatalf("activate: %v", err)
	}
	c, _ := s.CreateClaim(model.Claim{PolicyID: p.ID, Amount: 20000, Reason: "意外"})
	if _, err := s.TransitionClaim(c.ID, "reviewing"); err != nil {
		t.Fatalf("reviewing: %v", err)
	}
	if _, err := s.TransitionClaim(c.ID, "approved"); err != nil {
		t.Fatalf("approved: %v", err)
	}
	got, _ := s.GetPolicy(p.ID)
	if got.Status != "claimed" {
		t.Fatalf("want claimed, got %s", got.Status)
	}
	if _, err := s.TransitionClaim(c.ID, "reviewing"); err == nil {
		t.Fatal("expect invalid transition error")
	}
}

func TestService_PayPolicyAndReport(t *testing.T) {
	s := newTestService()
	p, _ := s.CreatePolicy(model.Policy{PolicyNo: "P002", ProductID: "prd", HolderID: "h", Amount: 500000, Premium: 2000})
	if _, err := s.PayPolicy(p.ID, 2000, "wechat"); err != nil {
		t.Fatalf("pay: %v", err)
	}
	rep := s.PolicyReport()
	if rep.Total != 1 || rep.TotalPremium != 2000 || rep.ByStatus["pending"] != 1 {
		t.Fatalf("unexpected report: %+v", rep)
	}
	sm := s.ExportSummary()
	if sm.Policies != 1 || sm.Payments != 1 {
		t.Fatalf("unexpected summary: %+v", sm)
	}
}
