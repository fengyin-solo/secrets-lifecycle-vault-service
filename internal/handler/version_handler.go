package handler

import (
	"net/http"

	"secretsvault/pkg/httpx"
)

func (s *Server) registerVersionRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/secrets/{id}/versions", s.listVersions)
	mux.HandleFunc("GET /api/versions/{id}", s.getVersion)
}

func (s *Server) listVersions(w http.ResponseWriter, r *http.Request) {
	items, err := s.svc.ListVersions(r.PathValue("id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, items)
}

func (s *Server) getVersion(w http.ResponseWriter, r *http.Request) {
	v, err := s.svc.GetVersion(r.PathValue("id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, v)
}
