package handler

import (
	"net/http"

	"secretsvault/pkg/httpx"
)

func (s *Server) registerStatsRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/stats/overview", s.statsOverview)
	mux.HandleFunc("GET /api/stats/namespaces", s.statsNamespaces)
	mux.HandleFunc("GET /api/stats/types", s.statsTypes)
	mux.HandleFunc("GET /api/stats/rotation-due", s.statsRotationDue)
}

func (s *Server) statsOverview(w http.ResponseWriter, r *http.Request) {
	ov, err := s.svc.Overview()
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, ov)
}

func (s *Server) statsNamespaces(w http.ResponseWriter, r *http.Request) {
	stats, err := s.svc.NamespaceStats()
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, stats)
}

func (s *Server) statsTypes(w http.ResponseWriter, r *http.Request) {
	stats, err := s.svc.TypeStats()
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, stats)
}

func (s *Server) statsRotationDue(w http.ResponseWriter, r *http.Request) {
	items, err := s.svc.RotationDueList()
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, items)
}
