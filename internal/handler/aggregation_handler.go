package handler

import (
	"net/http"

	"metriccollector/internal/model"
	"metriccollector/pkg/httpx"
)

func (s *Server) registerAggregationRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/aggregations", s.createAggregation)
	mux.HandleFunc("GET /api/aggregations", s.listAggregation)
	mux.HandleFunc("GET /api/aggregations/{id}", s.getAggregation)
	mux.HandleFunc("PUT /api/aggregations/{id}", s.updateAggregation)
	mux.HandleFunc("DELETE /api/aggregations/{id}", s.deleteAggregation)
	mux.HandleFunc("PATCH /api/aggregations/{id}/status", s.transitionAggregation)
}

type createAggregationRequest struct {
	Name     string `json:"name"`
	MetricID string `json:"metric_id"`
	Window   int    `json:"window"`
	Method   string `json:"method"`
}

func (s *Server) createAggregation(w http.ResponseWriter, r *http.Request) {
	var req createAggregationRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	x, err := s.svc.CreateAggregation(model.Aggregation{Name: req.Name, MetricID: req.MetricID, Window: req.Window, Method: req.Method})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, x)
}

func (s *Server) listAggregation(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.AggregationFilter{
		Method: r.URL.Query().Get("method"),
		Status: r.URL.Query().Get("status"),
	}
	items, total, err := s.svc.ListAggregations(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) getAggregation(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	x, err := s.svc.GetAggregation(id)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, x)
}

type updateAggregationRequest struct {
	Name     string `json:"name"`
	MetricID string `json:"metric_id"`
	Window   int    `json:"window"`
	Method   string `json:"method"`
}

func (s *Server) updateAggregation(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var req updateAggregationRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	x, err := s.svc.UpdateAggregation(id, model.Aggregation{Name: req.Name, MetricID: req.MetricID, Window: req.Window, Method: req.Method})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, x)
}

func (s *Server) deleteAggregation(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if err := s.svc.DeleteAggregation(id); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}

type transitionAggregationRequest struct {
	Status string `json:"status"`
}

func (s *Server) transitionAggregation(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var req transitionAggregationRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	x, err := s.svc.TransitionAggregation(id, req.Status)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, x)
}
