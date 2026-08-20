package handler

import (
	"net/http"

	"insurance/internal/model"
	"insurance/pkg/httpx"
)

// registerBeneficiaryRoutes 注册受益人路由。
func (s *Server) registerBeneficiaryRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/beneficiaries", s.createBeneficiary)
	mux.HandleFunc("GET /api/beneficiaries", s.listBeneficiarys)
	mux.HandleFunc("GET /api/beneficiaries/{id}", s.getBeneficiary)
	mux.HandleFunc("PUT /api/beneficiaries/{id}", s.updateBeneficiary)
	mux.HandleFunc("DELETE /api/beneficiaries/{id}", s.deleteBeneficiary)

}

type createBeneficiaryRequest struct {
	PolicyID string `json:"policy_id"`
	Name string `json:"name"`
	Relation string `json:"relation"`
	Ratio float64 `json:"ratio"`
}

func (s *Server) createBeneficiary(w http.ResponseWriter, r *http.Request) {
	var req createBeneficiaryRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	e, err := s.svc.CreateBeneficiary(model.Beneficiary{
		PolicyID: req.PolicyID,
		Name: req.Name,
		Relation: req.Relation,
		Ratio: req.Ratio,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, e)
}

func (s *Server) listBeneficiarys(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.BeneficiaryFilter{
		PolicyID: r.URL.Query().Get("policy_id"),
	}
	items, total, err := s.svc.ListBeneficiarys(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) getBeneficiary(w http.ResponseWriter, r *http.Request) {
	e, err := s.svc.GetBeneficiary(r.PathValue("id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, e)
}

type updateBeneficiaryRequest struct {
	PolicyID string `json:"policy_id"`
	Name string `json:"name"`
	Relation string `json:"relation"`
	Ratio float64 `json:"ratio"`
}

func (s *Server) updateBeneficiary(w http.ResponseWriter, r *http.Request) {
	var req updateBeneficiaryRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	e, err := s.svc.UpdateBeneficiary(r.PathValue("id"), model.Beneficiary{
		PolicyID: req.PolicyID,
		Name: req.Name,
		Relation: req.Relation,
		Ratio: req.Ratio,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, e)
}

func (s *Server) deleteBeneficiary(w http.ResponseWriter, r *http.Request) {
	if err := s.svc.DeleteBeneficiary(r.PathValue("id")); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}
