package handler

import (
	"net/http"

	"secretsvault/internal/model"
	"secretsvault/pkg/httpx"
)

func (s *Server) registerAuditLogRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/audit-logs", s.createAuditLog)
	mux.HandleFunc("GET /api/audit-logs", s.listAuditLogs)
	mux.HandleFunc("GET /api/audit-logs/{id}", s.getAuditLog)
}

type createAuditLogRequest struct {
	SecretID string `json:"secret_id"`
	Actor    string `json:"actor"`
	Action   string `json:"action"`
	IP       string `json:"ip"`
	Result   string `json:"result"`
}

func (s *Server) createAuditLog(w http.ResponseWriter, r *http.Request) {
	var req createAuditLogRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	l, err := s.svc.CreateAuditLog(model.AuditLog{
		SecretID: req.SecretID, Actor: req.Actor, Action: req.Action, IP: req.IP, Result: req.Result,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, l)
}

func (s *Server) listAuditLogs(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.AuditFilter{
		SecretID: r.URL.Query().Get("secret_id"),
		Actor:    r.URL.Query().Get("actor"),
		Action:   r.URL.Query().Get("action"),
		Result:   r.URL.Query().Get("result"),
	}
	items, total, err := s.svc.ListAuditLogs(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) getAuditLog(w http.ResponseWriter, r *http.Request) {
	l, err := s.svc.GetAuditLog(r.PathValue("id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, l)
}
