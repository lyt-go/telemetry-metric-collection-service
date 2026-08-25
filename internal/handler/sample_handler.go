package handler

import (
	"net/http"

	"metriccollector/internal/model"
	"metriccollector/pkg/httpx"
)

func (s *Server) registerSampleRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/samples", s.createSample)
	mux.HandleFunc("GET /api/samples", s.listSample)
	mux.HandleFunc("GET /api/samples/{id}", s.getSample)
	mux.HandleFunc("DELETE /api/samples/{id}", s.deleteSample)
}

type createSampleRequest struct {
	MetricID  string  `json:"metric_id"`
	Value     float64 `json:"value"`
	Source    string  `json:"source"`
	Timestamp int64   `json:"timestamp"`
}

func (s *Server) createSample(w http.ResponseWriter, r *http.Request) {
	var req createSampleRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	x, err := s.svc.CreateSample(model.Sample{MetricID: req.MetricID, Value: req.Value, Source: req.Source, Timestamp: req.Timestamp})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, x)
}

func (s *Server) listSample(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.SampleFilter{
		MetricId: r.URL.Query().Get("metric_id"),
		Source:   r.URL.Query().Get("source"),
	}
	items, total, err := s.svc.ListSamples(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) getSample(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	x, err := s.svc.GetSample(id)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, x)
}

func (s *Server) deleteSample(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if err := s.svc.DeleteSample(id); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}
