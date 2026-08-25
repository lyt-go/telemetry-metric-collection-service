package handler

import (
	"net/http"

	"metriccollector/internal/model"
	"metriccollector/pkg/httpx"
)

func (s *Server) registerExporterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/exporters", s.createExporter)
	mux.HandleFunc("GET /api/exporters", s.listExporter)
	mux.HandleFunc("GET /api/exporters/{id}", s.getExporter)
	mux.HandleFunc("PUT /api/exporters/{id}", s.updateExporter)
	mux.HandleFunc("DELETE /api/exporters/{id}", s.deleteExporter)
	mux.HandleFunc("PATCH /api/exporters/{id}/status", s.transitionExporter)
}

type createExporterRequest struct {
	Name     string `json:"name"`
	Endpoint string `json:"endpoint"`
	Format   string `json:"format"`
	Interval int    `json:"interval"`
}

func (s *Server) createExporter(w http.ResponseWriter, r *http.Request) {
	var req createExporterRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	x, err := s.svc.CreateExporter(model.Exporter{Name: req.Name, Endpoint: req.Endpoint, Format: req.Format, Interval: req.Interval})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, x)
}

func (s *Server) listExporter(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.ExporterFilter{
		Format: r.URL.Query().Get("format"),
		Status: r.URL.Query().Get("status"),
	}
	items, total, err := s.svc.ListExporters(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) getExporter(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	x, err := s.svc.GetExporter(id)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, x)
}

type updateExporterRequest struct {
	Name     string `json:"name"`
	Endpoint string `json:"endpoint"`
	Format   string `json:"format"`
	Interval int    `json:"interval"`
}

func (s *Server) updateExporter(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var req updateExporterRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	x, err := s.svc.UpdateExporter(id, model.Exporter{Name: req.Name, Endpoint: req.Endpoint, Format: req.Format, Interval: req.Interval})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, x)
}

func (s *Server) deleteExporter(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if err := s.svc.DeleteExporter(id); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}

type transitionExporterRequest struct {
	Status string `json:"status"`
}

func (s *Server) transitionExporter(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var req transitionExporterRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	x, err := s.svc.TransitionExporter(id, req.Status)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, x)
}
