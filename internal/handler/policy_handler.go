package handler

import (
	"net/http"

	"connectionpool/internal/model"
	"connectionpool/pkg/httpx"
)

func (s *Server) registerPolicyRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/policies", s.createPolicy)
	mux.HandleFunc("GET /api/policies", s.listPolicy)
	mux.HandleFunc("GET /api/policies/{id}", s.getPolicy)
	mux.HandleFunc("PUT /api/policies/{id}", s.updatePolicy)
	mux.HandleFunc("DELETE /api/policies/{id}", s.deletePolicy)
	mux.HandleFunc("PATCH /api/policies/{id}/status", s.transitionPolicy)
}

type createPolicyRequest struct {
	Name             string `json:"name"`
	Description      string `json:"description"`
	MaxRetries       int    `json:"max_retries"`
	BackoffMs        int    `json:"backoff_ms"`
	EvictionInterval int    `json:"eviction_interval"`
}

func (s *Server) createPolicy(w http.ResponseWriter, r *http.Request) {
	var req createPolicyRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	x, err := s.svc.CreatePolicy(model.Policy{
		Name:             req.Name,
		Description:      req.Description,
		MaxRetries:       req.MaxRetries,
		BackoffMs:        req.BackoffMs,
		EvictionInterval: req.EvictionInterval,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, x)
}

func (s *Server) listPolicy(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.PolicyFilter{
		Status:  r.URL.Query().Get("status"),
		Keyword: r.URL.Query().Get("keyword"),
	}
	items, total, err := s.svc.ListPolicies(filter, pp.Page, pp.Size)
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
	id := r.PathValue("id")
	x, err := s.svc.GetPolicy(id)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, x)
}

type updatePolicyRequest struct {
	Name             string `json:"name"`
	Description      string `json:"description"`
	MaxRetries       int    `json:"max_retries"`
	BackoffMs        int    `json:"backoff_ms"`
	EvictionInterval int    `json:"eviction_interval"`
}

func (s *Server) updatePolicy(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var req updatePolicyRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	x, err := s.svc.UpdatePolicy(id, model.Policy{
		Name:             req.Name,
		Description:      req.Description,
		MaxRetries:       req.MaxRetries,
		BackoffMs:        req.BackoffMs,
		EvictionInterval: req.EvictionInterval,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, x)
}

func (s *Server) deletePolicy(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if err := s.svc.DeletePolicy(id); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}

type transitionPolicyRequest struct {
	Status string `json:"status"`
}

func (s *Server) transitionPolicy(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var req transitionPolicyRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	x, err := s.svc.TransitionPolicy(id, req.Status)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, x)
}
