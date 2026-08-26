package handler

import (
	"net/http"
	"time"

	"secretsvault/internal/model"
	"secretsvault/pkg/httpx"
)

func (s *Server) registerGrantRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/grants", s.createGrant)
	mux.HandleFunc("GET /api/grants", s.listGrants)
	mux.HandleFunc("GET /api/grants/{id}", s.getGrant)
	mux.HandleFunc("POST /api/grants/{id}/revoke", s.revokeGrant)
	mux.HandleFunc("DELETE /api/grants/{id}", s.deleteGrant)
}

type createGrantRequest struct {
	SecretID  string `json:"secret_id"`
	Grantee   string `json:"grantee"`
	Role      string `json:"role"`
	ExpiresAt string `json:"expires_at"`
}

func (s *Server) createGrant(w http.ResponseWriter, r *http.Request) {
	var req createGrantRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	var expiresAt *time.Time
	if req.ExpiresAt != "" {
		if t, err := time.Parse(time.RFC3339, req.ExpiresAt); err == nil {
			expiresAt = &t
		} else {
			httpx.BadRequest(w, "expires_at 格式需为 RFC3339")
			return
		}
	}
	g, err := s.svc.CreateGrant(model.Grant{
		SecretID: req.SecretID, Grantee: req.Grantee, Role: req.Role, ExpiresAt: expiresAt,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, g)
}

func (s *Server) listGrants(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.GrantFilter{
		SecretID: r.URL.Query().Get("secret_id"),
		Grantee:  r.URL.Query().Get("grantee"),
		Status:   r.URL.Query().Get("status"),
	}
	items, total, err := s.svc.ListGrants(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) getGrant(w http.ResponseWriter, r *http.Request) {
	g, err := s.svc.GetGrant(r.PathValue("id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, g)
}

func (s *Server) revokeGrant(w http.ResponseWriter, r *http.Request) {
	g, err := s.svc.RevokeGrant(r.PathValue("id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, g)
}

func (s *Server) deleteGrant(w http.ResponseWriter, r *http.Request) {
	if err := s.svc.DeleteGrant(r.PathValue("id")); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}
