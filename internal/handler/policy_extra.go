package handler

import (
	"net/http"

	"insurance/pkg/httpx"
)

func (s *Server) registerPolicyExtraRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/claims/{id}/transition", s.transitionClaim)
	mux.HandleFunc("POST /api/policies/{id}/pay", s.payPolicy)
	mux.HandleFunc("GET /api/reports/policies", s.policyReport)
	mux.HandleFunc("GET /api/export/summary", s.exportSummary)
}

type transitionClaimRequest struct {
	Status string `json:"status"`
}

func (s *Server) transitionClaim(w http.ResponseWriter, r *http.Request) {
	var req transitionClaimRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	e, err := s.svc.TransitionClaim(r.PathValue("id"), req.Status)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, e)
}

type payPolicyRequest struct {
	Amount int64  `json:"amount"`
	Method string `json:"method"`
}

func (s *Server) payPolicy(w http.ResponseWriter, r *http.Request) {
	var req payPolicyRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	pm, err := s.svc.PayPolicy(r.PathValue("id"), req.Amount, req.Method)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, pm)
}

func (s *Server) policyReport(w http.ResponseWriter, r *http.Request) {
	httpx.OK(w, s.svc.PolicyReport())
}

func (s *Server) exportSummary(w http.ResponseWriter, r *http.Request) {
	httpx.OK(w, s.svc.ExportSummary())
}
