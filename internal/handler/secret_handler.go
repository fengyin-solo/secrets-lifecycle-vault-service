package handler

import (
	"net/http"

	"secretsvault/internal/model"
	"secretsvault/pkg/httpx"
)

func (s *Server) registerSecretRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/secrets", s.createSecret)
	mux.HandleFunc("GET /api/secrets", s.listSecrets)
	mux.HandleFunc("GET /api/secrets/{id}", s.getSecret)
	mux.HandleFunc("PUT /api/secrets/{id}", s.updateSecret)
	mux.HandleFunc("DELETE /api/secrets/{id}", s.deleteSecret)
	mux.HandleFunc("POST /api/secrets/{id}/rotate", s.startRotation)
	mux.HandleFunc("POST /api/secrets/{id}/rotate/complete", s.completeRotation)
	mux.HandleFunc("POST /api/secrets/{id}/disable", s.disableSecret)
	mux.HandleFunc("POST /api/secrets/{id}/enable", s.enableSecret)
	mux.HandleFunc("POST /api/secrets/{id}/revoke", s.revokeSecret)
}

type createSecretRequest struct {
	Name        string   `json:"name"`
	Namespace   string   `json:"namespace"`
	Description string   `json:"description"`
	Type        string   `json:"type"`
	Tags        []string `json:"tags"`
}

func (s *Server) createSecret(w http.ResponseWriter, r *http.Request) {
	var req createSecretRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	sec, err := s.svc.CreateSecret(model.Secret{
		Name: req.Name, Namespace: req.Namespace, Description: req.Description,
		Type: req.Type, Tags: req.Tags,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, sec)
}

func (s *Server) listSecrets(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.SecretFilter{
		Namespace: r.URL.Query().Get("namespace"),
		Type:      r.URL.Query().Get("type"),
		Status:    r.URL.Query().Get("status"),
		Keyword:   r.URL.Query().Get("keyword"),
	}
	items, total, err := s.svc.ListSecrets(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) getSecret(w http.ResponseWriter, r *http.Request) {
	sec, err := s.svc.GetSecret(r.PathValue("id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, sec)
}

type updateSecretRequest struct {
	Name        string   `json:"name"`
	Namespace   string   `json:"namespace"`
	Description string   `json:"description"`
	Type        string   `json:"type"`
	Tags        []string `json:"tags"`
}

func (s *Server) updateSecret(w http.ResponseWriter, r *http.Request) {
	var req updateSecretRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	sec, err := s.svc.UpdateSecret(r.PathValue("id"), model.Secret{
		Name: req.Name, Namespace: req.Namespace, Description: req.Description,
		Type: req.Type, Tags: req.Tags,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, sec)
}

func (s *Server) deleteSecret(w http.ResponseWriter, r *http.Request) {
	if err := s.svc.DeleteSecret(r.PathValue("id")); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}

func (s *Server) startRotation(w http.ResponseWriter, r *http.Request) {
	sec, err := s.svc.StartRotation(r.PathValue("id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, sec)
}

type completeRotationRequest struct {
	Value string `json:"value"`
	Note  string `json:"note"`
}

func (s *Server) completeRotation(w http.ResponseWriter, r *http.Request) {
	var req completeRotationRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	sec, err := s.svc.CompleteRotation(r.PathValue("id"), req.Value, req.Note)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, sec)
}

func (s *Server) disableSecret(w http.ResponseWriter, r *http.Request) {
	sec, err := s.svc.DisableSecret(r.PathValue("id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, sec)
}

func (s *Server) enableSecret(w http.ResponseWriter, r *http.Request) {
	sec, err := s.svc.EnableSecret(r.PathValue("id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, sec)
}

func (s *Server) revokeSecret(w http.ResponseWriter, r *http.Request) {
	sec, err := s.svc.RevokeSecret(r.PathValue("id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, sec)
}
