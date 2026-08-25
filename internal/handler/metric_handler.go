package handler

import (
	"net/http"

	"connectionpool/internal/model"
	"connectionpool/pkg/httpx"
)

func (s *Server) registerMetricRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/metrics", s.createMetric)
	mux.HandleFunc("GET /api/metrics", s.listMetric)
	mux.HandleFunc("GET /api/metrics/{id}", s.getMetric)
	mux.HandleFunc("DELETE /api/metrics/{id}", s.deleteMetric)
}

type createMetricRequest struct {
	PoolID      string `json:"pool_id"`
	ActiveCount int    `json:"active_count"`
	IdleCount   int    `json:"idle_count"`
	WaitCount   int    `json:"wait_count"`
	AvgWaitMs   int64  `json:"avg_wait_ms"`
}

func (s *Server) createMetric(w http.ResponseWriter, r *http.Request) {
	var req createMetricRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	x, err := s.svc.CreateMetric(model.Metric{
		PoolID:      req.PoolID,
		ActiveCount: req.ActiveCount,
		IdleCount:   req.IdleCount,
		WaitCount:   req.WaitCount,
		AvgWaitMs:   req.AvgWaitMs,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, x)
}

func (s *Server) listMetric(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.MetricFilter{
		PoolID: r.URL.Query().Get("pool_id"),
	}
	items, total, err := s.svc.ListMetrics(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) getMetric(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	x, err := s.svc.GetMetric(id)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, x)
}

func (s *Server) deleteMetric(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if err := s.svc.DeleteMetric(id); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}
