package handler

import (
	"net/http"

	"insurance/internal/model"
	"insurance/pkg/httpx"
)

// registerClaimRoutes 注册理赔路由。
func (s *Server) registerClaimRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/claims", s.createClaim)
	mux.HandleFunc("GET /api/claims", s.listClaims)
	mux.HandleFunc("GET /api/claims/{id}", s.getClaim)
	mux.HandleFunc("PUT /api/claims/{id}", s.updateClaim)
	mux.HandleFunc("DELETE /api/claims/{id}", s.deleteClaim)

}

type createClaimRequest struct {
	PolicyID string `json:"policy_id"`
	Amount int64 `json:"amount"`
	Reason string `json:"reason"`
	Status string `json:"status"`
}

func (s *Server) createClaim(w http.ResponseWriter, r *http.Request) {
	var req createClaimRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	e, err := s.svc.CreateClaim(model.Claim{
		PolicyID: req.PolicyID,
		Amount: req.Amount,
		Reason: req.Reason,
		Status: req.Status,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, e)
}

func (s *Server) listClaims(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.ClaimFilter{
		PolicyID: r.URL.Query().Get("policy_id"),
		Status: r.URL.Query().Get("status"),
	}
	items, total, err := s.svc.ListClaims(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) getClaim(w http.ResponseWriter, r *http.Request) {
	e, err := s.svc.GetClaim(r.PathValue("id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, e)
}

type updateClaimRequest struct {
	PolicyID string `json:"policy_id"`
	Amount int64 `json:"amount"`
	Reason string `json:"reason"`
	Status string `json:"status"`
}

func (s *Server) updateClaim(w http.ResponseWriter, r *http.Request) {
	var req updateClaimRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	e, err := s.svc.UpdateClaim(r.PathValue("id"), model.Claim{
		PolicyID: req.PolicyID,
		Amount: req.Amount,
		Reason: req.Reason,
		Status: req.Status,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, e)
}

func (s *Server) deleteClaim(w http.ResponseWriter, r *http.Request) {
	if err := s.svc.DeleteClaim(r.PathValue("id")); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}
