package handler

import (
	"net/http"

	"insurance/internal/model"
	"insurance/pkg/httpx"
)

// registerPolicyRoutes 注册保单路由。
func (s *Server) registerPolicyRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/policies", s.createPolicy)
	mux.HandleFunc("GET /api/policies", s.listPolicys)
	mux.HandleFunc("GET /api/policies/{id}", s.getPolicy)
	mux.HandleFunc("PUT /api/policies/{id}", s.updatePolicy)
	mux.HandleFunc("DELETE /api/policies/{id}", s.deletePolicy)
	mux.HandleFunc("POST /api/policies/{id}/transition", s.transitionPolicy)
}

type createPolicyRequest struct {
	PolicyNo string `json:"policy_no"`
	ProductID string `json:"product_id"`
	HolderID string `json:"holder_id"`
	Amount int64 `json:"amount"`
	Premium int64 `json:"premium"`
	StartDate string `json:"start_date"`
	EndDate string `json:"end_date"`
	Status string `json:"status"`
}

func (s *Server) createPolicy(w http.ResponseWriter, r *http.Request) {
	var req createPolicyRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	e, err := s.svc.CreatePolicy(model.Policy{
		PolicyNo: req.PolicyNo,
		ProductID: req.ProductID,
		HolderID: req.HolderID,
		Amount: req.Amount,
		Premium: req.Premium,
		StartDate: req.StartDate,
		EndDate: req.EndDate,
		Status: req.Status,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, e)
}

func (s *Server) listPolicys(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.PolicyFilter{
		PolicyNo: r.URL.Query().Get("policy_no"),
		Status: r.URL.Query().Get("status"),
	}
	items, total, err := s.svc.ListPolicys(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) getPolicy(w http.ResponseWriter, r *http.Request) {
	e, err := s.svc.GetPolicy(r.PathValue("id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, e)
}

type updatePolicyRequest struct {
	PolicyNo string `json:"policy_no"`
	ProductID string `json:"product_id"`
	HolderID string `json:"holder_id"`
	Amount int64 `json:"amount"`
	Premium int64 `json:"premium"`
	StartDate string `json:"start_date"`
	EndDate string `json:"end_date"`
	Status string `json:"status"`
}

func (s *Server) updatePolicy(w http.ResponseWriter, r *http.Request) {
	var req updatePolicyRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	e, err := s.svc.UpdatePolicy(r.PathValue("id"), model.Policy{
		PolicyNo: req.PolicyNo,
		ProductID: req.ProductID,
		HolderID: req.HolderID,
		Amount: req.Amount,
		Premium: req.Premium,
		StartDate: req.StartDate,
		EndDate: req.EndDate,
		Status: req.Status,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, e)
}

func (s *Server) deletePolicy(w http.ResponseWriter, r *http.Request) {
	if err := s.svc.DeletePolicy(r.PathValue("id")); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}

type transitionPolicyRequest struct {
	Status string `json:"status"`
}

func (s *Server) transitionPolicy(w http.ResponseWriter, r *http.Request) {
	var req transitionPolicyRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	e, err := s.svc.TransitionPolicy(r.PathValue("id"), req.Status)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, e)
}
