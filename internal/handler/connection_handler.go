package handler

import (
	"net/http"

	"connectionpool/internal/model"
	"connectionpool/pkg/httpx"
)

func (s *Server) registerConnectionRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/connections", s.createConnection)
	mux.HandleFunc("GET /api/connections", s.listConnection)
	mux.HandleFunc("GET /api/connections/{id}", s.getConnection)
	mux.HandleFunc("PUT /api/connections/{id}", s.updateConnection)
	mux.HandleFunc("DELETE /api/connections/{id}", s.deleteConnection)
	mux.HandleFunc("PATCH /api/connections/{id}/state", s.transitionConnection)
}

type createConnectionRequest struct {
	PoolID string `json:"pool_id"`
	Host   string `json:"host"`
	Port   int    `json:"port"`
}

func (s *Server) createConnection(w http.ResponseWriter, r *http.Request) {
	var req createConnectionRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	x, err := s.svc.CreateConnection(model.Connection{PoolID: req.PoolID, Host: req.Host, Port: req.Port})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, x)
}

func (s *Server) listConnection(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.ConnectionFilter{
		PoolID: r.URL.Query().Get("pool_id"),
		State:  r.URL.Query().Get("state"),
	}
	items, total, err := s.svc.ListConnections(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) getConnection(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	x, err := s.svc.GetConnection(id)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, x)
}

type updateConnectionRequest struct {
	Host string `json:"host"`
	Port int    `json:"port"`
}

func (s *Server) updateConnection(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var req updateConnectionRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	x, err := s.svc.UpdateConnection(id, model.Connection{Host: req.Host, Port: req.Port})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, x)
}

func (s *Server) deleteConnection(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if err := s.svc.DeleteConnection(id); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}

type transitionConnectionRequest struct {
	State string `json:"state"`
}

func (s *Server) transitionConnection(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var req transitionConnectionRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	x, err := s.svc.TransitionConnection(id, req.State)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, x)
}
