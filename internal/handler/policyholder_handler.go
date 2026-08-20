package handler

import (
	"net/http"

	"insurance/internal/model"
	"insurance/pkg/httpx"
)

// registerPolicyholderRoutes 注册投保人路由。
func (s *Server) registerPolicyholderRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/policyholders", s.createPolicyholder)
	mux.HandleFunc("GET /api/policyholders", s.listPolicyholders)
	mux.HandleFunc("GET /api/policyholders/{id}", s.getPolicyholder)
	mux.HandleFunc("PUT /api/policyholders/{id}", s.updatePolicyholder)
	mux.HandleFunc("DELETE /api/policyholders/{id}", s.deletePolicyholder)

}

type createPolicyholderRequest struct {
	Name string `json:"name"`
	IDCard string `json:"id_card"`
	Phone string `json:"phone"`
	Address string `json:"address"`
	Gender string `json:"gender"`
}

func (s *Server) createPolicyholder(w http.ResponseWriter, r *http.Request) {
	var req createPolicyholderRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	e, err := s.svc.CreatePolicyholder(model.Policyholder{
		Name: req.Name,
		IDCard: req.IDCard,
		Phone: req.Phone,
		Address: req.Address,
		Gender: req.Gender,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, e)
}

func (s *Server) listPolicyholders(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.PolicyholderFilter{
		Name: r.URL.Query().Get("name"),
		IDCard: r.URL.Query().Get("id_card"),
		Gender: r.URL.Query().Get("gender"),
	}
	items, total, err := s.svc.ListPolicyholders(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) getPolicyholder(w http.ResponseWriter, r *http.Request) {
	e, err := s.svc.GetPolicyholder(r.PathValue("id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, e)
}

type updatePolicyholderRequest struct {
	Name string `json:"name"`
	IDCard string `json:"id_card"`
	Phone string `json:"phone"`
	Address string `json:"address"`
	Gender string `json:"gender"`
}

func (s *Server) updatePolicyholder(w http.ResponseWriter, r *http.Request) {
	var req updatePolicyholderRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	e, err := s.svc.UpdatePolicyholder(r.PathValue("id"), model.Policyholder{
		Name: req.Name,
		IDCard: req.IDCard,
		Phone: req.Phone,
		Address: req.Address,
		Gender: req.Gender,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, e)
}

func (s *Server) deletePolicyholder(w http.ResponseWriter, r *http.Request) {
	if err := s.svc.DeletePolicyholder(r.PathValue("id")); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}
