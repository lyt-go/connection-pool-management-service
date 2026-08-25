package handler

import (
	"net/http"

	"connectionpool/internal/model"
	"connectionpool/pkg/httpx"
)

func (s *Server) registerLeaseRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/leases", s.createLease)
	mux.HandleFunc("GET /api/leases", s.listLease)
	mux.HandleFunc("GET /api/leases/{id}", s.getLease)
	mux.HandleFunc("DELETE /api/leases/{id}", s.deleteLease)
	mux.HandleFunc("PATCH /api/leases/{id}/return", s.returnLease)
}

type createLeaseRequest struct {
	PoolID       string `json:"pool_id"`
	ConnectionID string `json:"connection_id"`
	ClientID     string `json:"client_id"`
}

func (s *Server) createLease(w http.ResponseWriter, r *http.Request) {
	var req createLeaseRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	x, err := s.svc.CreateLease(model.Lease{PoolID: req.PoolID, ConnectionID: req.ConnectionID, ClientID: req.ClientID})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, x)
}

func (s *Server) listLease(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.LeaseFilter{
		PoolID: r.URL.Query().Get("pool_id"),
		Status: r.URL.Query().Get("status"),
	}
	items, total, err := s.svc.ListLeases(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) getLease(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	x, err := s.svc.GetLease(id)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, x)
}

func (s *Server) deleteLease(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if err := s.svc.DeleteLease(id); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}

func (s *Server) returnLease(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	x, err := s.svc.ReturnLease(id)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, x)
}
