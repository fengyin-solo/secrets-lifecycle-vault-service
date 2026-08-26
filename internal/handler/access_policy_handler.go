package handler

import (
	"net/http"

	"secretsvault/internal/model"
	"secretsvault/pkg/httpx"
)

func (s *Server) registerAccessPolicyRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/access-policies", s.createAccessPolicy)
	mux.HandleFunc("GET /api/access-policies", s.listAccessPolicies)
	mux.HandleFunc("GET /api/access-policies/{id}", s.getAccessPolicy)
	mux.HandleFunc("PUT /api/access-policies/{id}", s.updateAccessPolicy)
	mux.HandleFunc("DELETE /api/access-policies/{id}", s.deleteAccessPolicy)
	mux.HandleFunc("POST /api/access-policies/evaluate", s.evaluateAccess)
}

type createAccessPolicyRequest struct {
	Name           string   `json:"name"`
	SecretID       string   `json:"secret_id"`
	AllowedRoles   []string `json:"allowed_roles"`
	AllowedActions []string `json:"allowed_actions"`
	Effect         string   `json:"effect"`
}

func (s *Server) createAccessPolicy(w http.ResponseWriter, r *http.Request) {
	var req createAccessPolicyRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	p, err := s.svc.CreateAccessPolicy(model.AccessPolicy{
		Name: req.Name, SecretID: req.SecretID, AllowedRoles: req.AllowedRoles,
		AllowedActions: req.AllowedActions, Effect: req.Effect,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, p)
}

func (s *Server) listAccessPolicies(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.AccessPolicyFilter{
		SecretID: r.URL.Query().Get("secret_id"),
		Effect:   r.URL.Query().Get("effect"),
	}
	items, total, err := s.svc.ListAccessPolicies(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) getAccessPolicy(w http.ResponseWriter, r *http.Request) {
	p, err := s.svc.GetAccessPolicy(r.PathValue("id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, p)
}

func (s *Server) updateAccessPolicy(w http.ResponseWriter, r *http.Request) {
	var req createAccessPolicyRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	p, err := s.svc.UpdateAccessPolicy(r.PathValue("id"), model.AccessPolicy{
		Name: req.Name, SecretID: req.SecretID, AllowedRoles: req.AllowedRoles,
		AllowedActions: req.AllowedActions, Effect: req.Effect,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, p)
}

func (s *Server) deleteAccessPolicy(w http.ResponseWriter, r *http.Request) {
	if err := s.svc.DeleteAccessPolicy(r.PathValue("id")); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}

type evaluateAccessRequest struct {
	SecretID string `json:"secret_id"`
	Role     string `json:"role"`
	Action   string `json:"action"`
}

func (s *Server) evaluateAccess(w http.ResponseWriter, r *http.Request) {
	var req evaluateAccessRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	allowed, err := s.svc.EvaluateAccess(req.SecretID, req.Role, req.Action)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, map[string]interface{}{"allowed": allowed})
}
