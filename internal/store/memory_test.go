package store

import (
	"testing"

	"insurance/internal/model"
)

func TestMemoryStore_Product(t *testing.T) {
	s := NewMemoryStore()
	e := &model.Product{ID: "id1", Code: "test", Name: "test", Category: "test", PremiumRate: 99.5, CoverageAmount: 1000,}

	t.Run("CreateAndGet", func(t *testing.T) {
		if err := s.CreateProduct(e); err != nil {
			t.Fatalf("create: %v", err)
		}
		got, err := s.GetProduct("id1")
		if err != nil || got.ID != "id1" {
			t.Fatalf("get: got=%v err=%v", got, err)
		}
	})
	t.Run("GetMissing", func(t *testing.T) {
		if _, err := s.GetProduct("nope"); err != ErrNotFound {
			t.Fatalf("want ErrNotFound, got %v", err)
		}
	})
	t.Run("List", func(t *testing.T) {
		if n := len(s.ListProducts()); n != 1 {
			t.Fatalf("want 1, got %d", n)
		}
	})
	t.Run("Update", func(t *testing.T) {
		got, _ := s.GetProduct("id1")
		got.UpdatedAt = got.UpdatedAt.Add(1)
		if err := s.UpdateProduct(got); err != nil {
			t.Fatalf("update: %v", err)
		}
	})
	t.Run("UpdateMissing", func(t *testing.T) {
		if err := s.UpdateProduct(&model.Product{ID: "nope"}); err != ErrNotFound {
			t.Fatalf("want ErrNotFound, got %v", err)
		}
	})
	t.Run("Delete", func(t *testing.T) {
		if err := s.DeleteProduct("id1"); err != nil {
			t.Fatalf("delete: %v", err)
		}
		if _, err := s.GetProduct("id1"); err != ErrNotFound {
			t.Fatalf("want ErrNotFound after delete, got %v", err)
		}
	})
}
func TestMemoryStore_Product_Unique(t *testing.T) {
	s := NewMemoryStore()
	a := &model.Product{ID: "a", Code: "test", Name: "test", Category: "test", PremiumRate: 99.5, CoverageAmount: 1000,}
	b := &model.Product{ID: "b", Code: "test", Name: "test", Category: "test", PremiumRate: 99.5, CoverageAmount: 1000,}
	if err := s.CreateProduct(a); err != nil {
		t.Fatalf("create a: %v", err)
	}
	if err := s.CreateProduct(b); err != ErrConflict {
		t.Fatalf("want ErrConflict, got %v", err)
	}
}
func TestMemoryStore_Policyholder(t *testing.T) {
	s := NewMemoryStore()
	e := &model.Policyholder{ID: "id1", Name: "test", IDCard: "test", Phone: "test", Address: "test", Gender: "male",}

	t.Run("CreateAndGet", func(t *testing.T) {
		if err := s.CreatePolicyholder(e); err != nil {
			t.Fatalf("create: %v", err)
		}
		got, err := s.GetPolicyholder("id1")
		if err != nil || got.ID != "id1" {
			t.Fatalf("get: got=%v err=%v", got, err)
		}
	})
	t.Run("GetMissing", func(t *testing.T) {
		if _, err := s.GetPolicyholder("nope"); err != ErrNotFound {
			t.Fatalf("want ErrNotFound, got %v", err)
		}
	})
	t.Run("List", func(t *testing.T) {
		if n := len(s.ListPolicyholders()); n != 1 {
			t.Fatalf("want 1, got %d", n)
		}
	})
	t.Run("Update", func(t *testing.T) {
		got, _ := s.GetPolicyholder("id1")
		got.UpdatedAt = got.UpdatedAt.Add(1)
		if err := s.UpdatePolicyholder(got); err != nil {
			t.Fatalf("update: %v", err)
		}
	})
	t.Run("UpdateMissing", func(t *testing.T) {
		if err := s.UpdatePolicyholder(&model.Policyholder{ID: "nope"}); err != ErrNotFound {
			t.Fatalf("want ErrNotFound, got %v", err)
		}
	})
	t.Run("Delete", func(t *testing.T) {
		if err := s.DeletePolicyholder("id1"); err != nil {
			t.Fatalf("delete: %v", err)
		}
		if _, err := s.GetPolicyholder("id1"); err != ErrNotFound {
			t.Fatalf("want ErrNotFound after delete, got %v", err)
		}
	})
}
func TestMemoryStore_Policyholder_Unique(t *testing.T) {
	s := NewMemoryStore()
	a := &model.Policyholder{ID: "a", Name: "test", IDCard: "test", Phone: "test", Address: "test", Gender: "male",}
	b := &model.Policyholder{ID: "b", Name: "test", IDCard: "test", Phone: "test", Address: "test", Gender: "male",}
	if err := s.CreatePolicyholder(a); err != nil {
		t.Fatalf("create a: %v", err)
	}
	if err := s.CreatePolicyholder(b); err != ErrConflict {
		t.Fatalf("want ErrConflict, got %v", err)
	}
}
func TestMemoryStore_Policy(t *testing.T) {
	s := NewMemoryStore()
	e := &model.Policy{ID: "id1", PolicyNo: "test", ProductID: "test", HolderID: "test", Amount: 1000, Premium: 1000, StartDate: "test", EndDate: "test", Status: "pending",}

	t.Run("CreateAndGet", func(t *testing.T) {
		if err := s.CreatePolicy(e); err != nil {
			t.Fatalf("create: %v", err)
		}
		got, err := s.GetPolicy("id1")
		if err != nil || got.ID != "id1" {
			t.Fatalf("get: got=%v err=%v", got, err)
		}
	})
	t.Run("GetMissing", func(t *testing.T) {
		if _, err := s.GetPolicy("nope"); err != ErrNotFound {
			t.Fatalf("want ErrNotFound, got %v", err)
		}
	})
	t.Run("List", func(t *testing.T) {
		if n := len(s.ListPolicys()); n != 1 {
			t.Fatalf("want 1, got %d", n)
		}
	})
	t.Run("Update", func(t *testing.T) {
		got, _ := s.GetPolicy("id1")
		got.UpdatedAt = got.UpdatedAt.Add(1)
		if err := s.UpdatePolicy(got); err != nil {
			t.Fatalf("update: %v", err)
		}
	})
	t.Run("UpdateMissing", func(t *testing.T) {
		if err := s.UpdatePolicy(&model.Policy{ID: "nope"}); err != ErrNotFound {
			t.Fatalf("want ErrNotFound, got %v", err)
		}
	})
	t.Run("Delete", func(t *testing.T) {
		if err := s.DeletePolicy("id1"); err != nil {
			t.Fatalf("delete: %v", err)
		}
		if _, err := s.GetPolicy("id1"); err != ErrNotFound {
			t.Fatalf("want ErrNotFound after delete, got %v", err)
		}
	})
}
func TestMemoryStore_Policy_Unique(t *testing.T) {
	s := NewMemoryStore()
	a := &model.Policy{ID: "a", PolicyNo: "test", ProductID: "test", HolderID: "test", Amount: 1000, Premium: 1000, StartDate: "test", EndDate: "test", Status: "pending",}
	b := &model.Policy{ID: "b", PolicyNo: "test", ProductID: "test", HolderID: "test", Amount: 1000, Premium: 1000, StartDate: "test", EndDate: "test", Status: "pending",}
	if err := s.CreatePolicy(a); err != nil {
		t.Fatalf("create a: %v", err)
	}
	if err := s.CreatePolicy(b); err != ErrConflict {
		t.Fatalf("want ErrConflict, got %v", err)
	}
}
func TestMemoryStore_Beneficiary(t *testing.T) {
	s := NewMemoryStore()
	e := &model.Beneficiary{ID: "id1", PolicyID: "test", Name: "test", Relation: "self", Ratio: 99.5,}

	t.Run("CreateAndGet", func(t *testing.T) {
		if err := s.CreateBeneficiary(e); err != nil {
			t.Fatalf("create: %v", err)
		}
		got, err := s.GetBeneficiary("id1")
		if err != nil || got.ID != "id1" {
			t.Fatalf("get: got=%v err=%v", got, err)
		}
	})
	t.Run("GetMissing", func(t *testing.T) {
		if _, err := s.GetBeneficiary("nope"); err != ErrNotFound {
			t.Fatalf("want ErrNotFound, got %v", err)
		}
	})
	t.Run("List", func(t *testing.T) {
		if n := len(s.ListBeneficiarys()); n != 1 {
			t.Fatalf("want 1, got %d", n)
		}
	})
	t.Run("Update", func(t *testing.T) {
		got, _ := s.GetBeneficiary("id1")
		got.UpdatedAt = got.UpdatedAt.Add(1)
		if err := s.UpdateBeneficiary(got); err != nil {
			t.Fatalf("update: %v", err)
		}
	})
	t.Run("UpdateMissing", func(t *testing.T) {
		if err := s.UpdateBeneficiary(&model.Beneficiary{ID: "nope"}); err != ErrNotFound {
			t.Fatalf("want ErrNotFound, got %v", err)
		}
	})
	t.Run("Delete", func(t *testing.T) {
		if err := s.DeleteBeneficiary("id1"); err != nil {
			t.Fatalf("delete: %v", err)
		}
		if _, err := s.GetBeneficiary("id1"); err != ErrNotFound {
			t.Fatalf("want ErrNotFound after delete, got %v", err)
		}
	})
}
func TestMemoryStore_Payment(t *testing.T) {
	s := NewMemoryStore()
	e := &model.Payment{ID: "id1", PolicyID: "test", Amount: 1000, Method: "wechat", Status: "pending",}

	t.Run("CreateAndGet", func(t *testing.T) {
		if err := s.CreatePayment(e); err != nil {
			t.Fatalf("create: %v", err)
		}
		got, err := s.GetPayment("id1")
		if err != nil || got.ID != "id1" {
			t.Fatalf("get: got=%v err=%v", got, err)
		}
	})
	t.Run("GetMissing", func(t *testing.T) {
		if _, err := s.GetPayment("nope"); err != ErrNotFound {
			t.Fatalf("want ErrNotFound, got %v", err)
		}
	})
	t.Run("List", func(t *testing.T) {
		if n := len(s.ListPayments()); n != 1 {
			t.Fatalf("want 1, got %d", n)
		}
	})
	t.Run("Update", func(t *testing.T) {
		got, _ := s.GetPayment("id1")
		got.UpdatedAt = got.UpdatedAt.Add(1)
		if err := s.UpdatePayment(got); err != nil {
			t.Fatalf("update: %v", err)
		}
	})
	t.Run("UpdateMissing", func(t *testing.T) {
		if err := s.UpdatePayment(&model.Payment{ID: "nope"}); err != ErrNotFound {
			t.Fatalf("want ErrNotFound, got %v", err)
		}
	})
	t.Run("Delete", func(t *testing.T) {
		if err := s.DeletePayment("id1"); err != nil {
			t.Fatalf("delete: %v", err)
		}
		if _, err := s.GetPayment("id1"); err != ErrNotFound {
			t.Fatalf("want ErrNotFound after delete, got %v", err)
		}
	})
}
func TestMemoryStore_Claim(t *testing.T) {
	s := NewMemoryStore()
	e := &model.Claim{ID: "id1", PolicyID: "test", Amount: 1000, Reason: "test", Status: "submitted",}

	t.Run("CreateAndGet", func(t *testing.T) {
		if err := s.CreateClaim(e); err != nil {
			t.Fatalf("create: %v", err)
		}
		got, err := s.GetClaim("id1")
		if err != nil || got.ID != "id1" {
			t.Fatalf("get: got=%v err=%v", got, err)
		}
	})
	t.Run("GetMissing", func(t *testing.T) {
		if _, err := s.GetClaim("nope"); err != ErrNotFound {
			t.Fatalf("want ErrNotFound, got %v", err)
		}
	})
	t.Run("List", func(t *testing.T) {
		if n := len(s.ListClaims()); n != 1 {
			t.Fatalf("want 1, got %d", n)
		}
	})
	t.Run("Update", func(t *testing.T) {
		got, _ := s.GetClaim("id1")
		got.UpdatedAt = got.UpdatedAt.Add(1)
		if err := s.UpdateClaim(got); err != nil {
			t.Fatalf("update: %v", err)
		}
	})
	t.Run("UpdateMissing", func(t *testing.T) {
		if err := s.UpdateClaim(&model.Claim{ID: "nope"}); err != ErrNotFound {
			t.Fatalf("want ErrNotFound, got %v", err)
		}
	})
	t.Run("Delete", func(t *testing.T) {
		if err := s.DeleteClaim("id1"); err != nil {
			t.Fatalf("delete: %v", err)
		}
		if _, err := s.GetClaim("id1"); err != ErrNotFound {
			t.Fatalf("want ErrNotFound after delete, got %v", err)
		}
	})
}
