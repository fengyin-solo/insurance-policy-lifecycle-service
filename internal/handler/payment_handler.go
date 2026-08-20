package handler

import (
	"net/http"

	"insurance/internal/model"
	"insurance/pkg/httpx"
)

// registerPaymentRoutes 注册缴费路由。
func (s *Server) registerPaymentRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/payments", s.createPayment)
	mux.HandleFunc("GET /api/payments", s.listPayments)
	mux.HandleFunc("GET /api/payments/{id}", s.getPayment)
	mux.HandleFunc("PUT /api/payments/{id}", s.updatePayment)
	mux.HandleFunc("DELETE /api/payments/{id}", s.deletePayment)

}

type createPaymentRequest struct {
	PolicyID string `json:"policy_id"`
	Amount int64 `json:"amount"`
	Method string `json:"method"`
	Status string `json:"status"`
}

func (s *Server) createPayment(w http.ResponseWriter, r *http.Request) {
	var req createPaymentRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	e, err := s.svc.CreatePayment(model.Payment{
		PolicyID: req.PolicyID,
		Amount: req.Amount,
		Method: req.Method,
		Status: req.Status,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, e)
}

func (s *Server) listPayments(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.PaymentFilter{
		PolicyID: r.URL.Query().Get("policy_id"),
		Status: r.URL.Query().Get("status"),
	}
	items, total, err := s.svc.ListPayments(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) getPayment(w http.ResponseWriter, r *http.Request) {
	e, err := s.svc.GetPayment(r.PathValue("id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, e)
}

type updatePaymentRequest struct {
	PolicyID string `json:"policy_id"`
	Amount int64 `json:"amount"`
	Method string `json:"method"`
	Status string `json:"status"`
}

func (s *Server) updatePayment(w http.ResponseWriter, r *http.Request) {
	var req updatePaymentRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	e, err := s.svc.UpdatePayment(r.PathValue("id"), model.Payment{
		PolicyID: req.PolicyID,
		Amount: req.Amount,
		Method: req.Method,
		Status: req.Status,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, e)
}

func (s *Server) deletePayment(w http.ResponseWriter, r *http.Request) {
	if err := s.svc.DeletePayment(r.PathValue("id")); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}
