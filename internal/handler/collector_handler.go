package handler

import (
	"net/http"

	"metriccollector/internal/model"
	"metriccollector/pkg/httpx"
)

func (s *Server) registerCollectorRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/collectors", s.createCollector)
	mux.HandleFunc("GET /api/collectors", s.listCollector)
	mux.HandleFunc("GET /api/collectors/{id}", s.getCollector)
	mux.HandleFunc("PUT /api/collectors/{id}", s.updateCollector)
	mux.HandleFunc("DELETE /api/collectors/{id}", s.deleteCollector)
	mux.HandleFunc("PATCH /api/collectors/{id}/status", s.transitionCollector)
}

type createCollectorRequest struct {
	Name      string   `json:"name"`
	Source    string   `json:"source"`
	MetricIDs []string `json:"metric_ids"`
	Schedule  string   `json:"schedule"`
	Timeout   int      `json:"timeout"`
}

func (s *Server) createCollector(w http.ResponseWriter, r *http.Request) {
	var req createCollectorRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	x, err := s.svc.CreateCollector(model.Collector{Name: req.Name, Source: req.Source, MetricIDs: req.MetricIDs, Schedule: req.Schedule, Timeout: req.Timeout})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, x)
}

func (s *Server) listCollector(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.CollectorFilter{
		Source: r.URL.Query().Get("source"),
		Status: r.URL.Query().Get("status"),
	}
	items, total, err := s.svc.ListCollectors(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) getCollector(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	x, err := s.svc.GetCollector(id)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, x)
}

type updateCollectorRequest struct {
	Name      string   `json:"name"`
	Source    string   `json:"source"`
	MetricIDs []string `json:"metric_ids"`
	Schedule  string   `json:"schedule"`
	Timeout   int      `json:"timeout"`
}

func (s *Server) updateCollector(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var req updateCollectorRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	x, err := s.svc.UpdateCollector(id, model.Collector{Name: req.Name, Source: req.Source, MetricIDs: req.MetricIDs, Schedule: req.Schedule, Timeout: req.Timeout})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, x)
}

func (s *Server) deleteCollector(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if err := s.svc.DeleteCollector(id); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}

type transitionCollectorRequest struct {
	Status string `json:"status"`
}

func (s *Server) transitionCollector(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var req transitionCollectorRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	x, err := s.svc.TransitionCollector(id, req.Status)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, x)
}
