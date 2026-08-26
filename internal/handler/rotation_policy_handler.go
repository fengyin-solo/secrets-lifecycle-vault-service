package handler

import (
	"net/http"

	"secretsvault/internal/model"
	"secretsvault/pkg/httpx"
)

func (s *Server) registerRotationPolicyRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/rotation-policies", s.createRotationPolicy)
	mux.HandleFunc("GET /api/rotation-policies", s.listRotationPolicies)
	mux.HandleFunc("GET /api/rotation-policies/{id}", s.getRotationPolicy)
	mux.HandleFunc("PUT /api/rotation-policies/{id}", s.updateRotationPolicy)
	mux.HandleFunc("DELETE /api/rotation-policies/{id}", s.deleteRotationPolicy)
}

type createRotationPolicyRequest struct {
	SecretID     string `json:"secret_id"`
	IntervalDays int    `json:"interval_days"`
	AutoRotate   bool   `json:"auto_rotate"`
}

func (s *Server) createRotationPolicy(w http.ResponseWriter, r *http.Request) {
	var req createRotationPolicyRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	p, err := s.svc.CreateRotationPolicy(model.RotationPolicy{
		SecretID: req.SecretID, IntervalDays: req.IntervalDays, AutoRotate: req.AutoRotate,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, p)
}

func (s *Server) listRotationPolicies(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.RotationPolicyFilter{SecretID: r.URL.Query().Get("secret_id")}
	if v := r.URL.Query().Get("auto_rotate"); v == "true" || v == "false" {
		b := v == "true"
		filter.AutoRotate = &b
	}
	items, total, err := s.svc.ListRotationPolicies(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) getRotationPolicy(w http.ResponseWriter, r *http.Request) {
	p, err := s.svc.GetRotationPolicy(r.PathValue("id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, p)
}

type updateRotationPolicyRequest struct {
	IntervalDays int  `json:"interval_days"`
	AutoRotate   bool `json:"auto_rotate"`
}

func (s *Server) updateRotationPolicy(w http.ResponseWriter, r *http.Request) {
	var req updateRotationPolicyRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	p, err := s.svc.UpdateRotationPolicy(r.PathValue("id"), model.RotationPolicy{
		IntervalDays: req.IntervalDays, AutoRotate: req.AutoRotate,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, p)
}

func (s *Server) deleteRotationPolicy(w http.ResponseWriter, r *http.Request) {
	if err := s.svc.DeleteRotationPolicy(r.PathValue("id")); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}
