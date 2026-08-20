package handler

import (
	"net/http"

	"insurance/internal/model"
	"insurance/pkg/httpx"
)

// registerProductRoutes 注册险种路由。
func (s *Server) registerProductRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/products", s.createProduct)
	mux.HandleFunc("GET /api/products", s.listProducts)
	mux.HandleFunc("GET /api/products/{id}", s.getProduct)
	mux.HandleFunc("PUT /api/products/{id}", s.updateProduct)
	mux.HandleFunc("DELETE /api/products/{id}", s.deleteProduct)

}

type createProductRequest struct {
	Code string `json:"code"`
	Name string `json:"name"`
	Category string `json:"category"`
	PremiumRate float64 `json:"premium_rate"`
	CoverageAmount int64 `json:"coverage_amount"`
}

func (s *Server) createProduct(w http.ResponseWriter, r *http.Request) {
	var req createProductRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	e, err := s.svc.CreateProduct(model.Product{
		Code: req.Code,
		Name: req.Name,
		Category: req.Category,
		PremiumRate: req.PremiumRate,
		CoverageAmount: req.CoverageAmount,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, e)
}

func (s *Server) listProducts(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.ProductFilter{
		Code: r.URL.Query().Get("code"),
		Name: r.URL.Query().Get("name"),
		Category: r.URL.Query().Get("category"),
	}
	items, total, err := s.svc.ListProducts(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) getProduct(w http.ResponseWriter, r *http.Request) {
	e, err := s.svc.GetProduct(r.PathValue("id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, e)
}

type updateProductRequest struct {
	Code string `json:"code"`
	Name string `json:"name"`
	Category string `json:"category"`
	PremiumRate float64 `json:"premium_rate"`
	CoverageAmount int64 `json:"coverage_amount"`
}

func (s *Server) updateProduct(w http.ResponseWriter, r *http.Request) {
	var req updateProductRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	e, err := s.svc.UpdateProduct(r.PathValue("id"), model.Product{
		Code: req.Code,
		Name: req.Name,
		Category: req.Category,
		PremiumRate: req.PremiumRate,
		CoverageAmount: req.CoverageAmount,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, e)
}

func (s *Server) deleteProduct(w http.ResponseWriter, r *http.Request) {
	if err := s.svc.DeleteProduct(r.PathValue("id")); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}
