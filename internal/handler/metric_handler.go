package handler

import (
	"net/http"

	"metriccollector/internal/model"
	"metriccollector/pkg/httpx"
)

func (s *Server) registerMetricRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/metrics", s.createMetric)
	mux.HandleFunc("GET /api/metrics", s.listMetric)
	mux.HandleFunc("GET /api/metrics/{id}", s.getMetric)
	mux.HandleFunc("PUT /api/metrics/{id}", s.updateMetric)
	mux.HandleFunc("DELETE /api/metrics/{id}", s.deleteMetric)
	mux.HandleFunc("PATCH /api/metrics/{id}/status", s.transitionMetric)
}

type createMetricRequest struct {
	Name        string   `json:"name"`
	Type        string   `json:"type"`
	Unit        string   `json:"unit"`
	Description string   `json:"description"`
	Labels      []string `json:"labels"`
}

func (s *Server) createMetric(w http.ResponseWriter, r *http.Request) {
	var req createMetricRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	x, err := s.svc.CreateMetric(model.Metric{Name: req.Name, Type: req.Type, Unit: req.Unit, Description: req.Description, Labels: req.Labels})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, x)
}

func (s *Server) listMetric(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.MetricFilter{
		Type:    r.URL.Query().Get("type"),
		Status:  r.URL.Query().Get("status"),
		Keyword: r.URL.Query().Get("keyword"),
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

type updateMetricRequest struct {
	Name        string   `json:"name"`
	Type        string   `json:"type"`
	Unit        string   `json:"unit"`
	Description string   `json:"description"`
	Labels      []string `json:"labels"`
}

func (s *Server) updateMetric(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var req updateMetricRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	x, err := s.svc.UpdateMetric(id, model.Metric{Name: req.Name, Type: req.Type, Unit: req.Unit, Description: req.Description, Labels: req.Labels})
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

type transitionMetricRequest struct {
	Status string `json:"status"`
}

func (s *Server) transitionMetric(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var req transitionMetricRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	x, err := s.svc.TransitionMetric(id, req.Status)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, x)
}
