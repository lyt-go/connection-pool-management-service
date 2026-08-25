package handler

import (
	"net/http"

	"connectionpool/internal/model"
	"connectionpool/pkg/httpx"
)

func (s *Server) registerPoolRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/pools", s.createPool)
	mux.HandleFunc("GET /api/pools", s.listPool)
	mux.HandleFunc("GET /api/pools/{id}", s.getPool)
	mux.HandleFunc("PUT /api/pools/{id}", s.updatePool)
	mux.HandleFunc("DELETE /api/pools/{id}", s.deletePool)
	mux.HandleFunc("PATCH /api/pools/{id}/status", s.transitionPool)
}

type createPoolRequest struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	MaxSize     int    `json:"max_size"`
	MinSize     int    `json:"min_size"`
	IdleTimeout int    `json:"idle_timeout"`
	MaxLifetime int    `json:"max_lifetime"`
}

func (s *Server) createPool(w http.ResponseWriter, r *http.Request) {
	var req createPoolRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	x, err := s.svc.CreatePool(model.Pool{
		Name:        req.Name,
		Description: req.Description,
		MaxSize:     req.MaxSize,
		MinSize:     req.MinSize,
		IdleTimeout: req.IdleTimeout,
		MaxLifetime: req.MaxLifetime,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, x)
}

func (s *Server) listPool(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.PoolFilter{
		Status:  r.URL.Query().Get("status"),
		Keyword: r.URL.Query().Get("keyword"),
	}
	items, total, err := s.svc.ListPools(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) getPool(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	x, err := s.svc.GetPool(id)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, x)
}

type updatePoolRequest struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	MaxSize     int    `json:"max_size"`
	MinSize     int    `json:"min_size"`
	IdleTimeout int    `json:"idle_timeout"`
	MaxLifetime int    `json:"max_lifetime"`
}

func (s *Server) updatePool(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var req updatePoolRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	x, err := s.svc.UpdatePool(id, model.Pool{
		Name:        req.Name,
		Description: req.Description,
		MaxSize:     req.MaxSize,
		MinSize:     req.MinSize,
		IdleTimeout: req.IdleTimeout,
		MaxLifetime: req.MaxLifetime,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, x)
}

func (s *Server) deletePool(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if err := s.svc.DeletePool(id); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}

type transitionPoolRequest struct {
	Status string `json:"status"`
}

func (s *Server) transitionPool(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var req transitionPoolRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	x, err := s.svc.TransitionPool(id, req.Status)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, x)
}
