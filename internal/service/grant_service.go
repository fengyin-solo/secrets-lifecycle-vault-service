package service

import (
	"sort"
	"time"

	"secretsvault/internal/model"
	"secretsvault/pkg/idgen"
)

// CreateGrant 创建授权记录。
func (s *Service) CreateGrant(input model.Grant) (*model.Grant, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}
	if _, err := s.store.GetSecret(input.SecretID); err != nil {
		return nil, err
	}
	now := time.Now()
	g := &model.Grant{
		ID:        idgen.Hex(),
		SecretID:  input.SecretID,
		Grantee:   input.Grantee,
		Role:      input.Role,
		GrantedAt: now,
		ExpiresAt: input.ExpiresAt,
		Status:    model.GrantActive,
		CreatedAt: now,
	}
	if err := s.store.CreateGrant(g); err != nil {
		return nil, err
	}
	s.writeAudit(input.SecretID, "system", model.AuditActionGrant, model.AuditSuccess)
	return g, nil
}

// GetGrant 获取单个授权。
func (s *Service) GetGrant(id string) (*model.Grant, error) {
	return s.store.GetGrant(id)
}

// ListGrants 分页列出授权。
func (s *Service) ListGrants(filter model.GrantFilter, page, size int) ([]*model.Grant, int, error) {
	all := s.store.ListGrants()
	matched := make([]*model.Grant, 0, len(all))
	for _, g := range all {
		if filter.Match(g) {
			matched = append(matched, g)
		}
	}
	sort.Slice(matched, func(i, j int) bool { return matched[i].GrantedAt.After(matched[j].GrantedAt) })
	return paginate(matched, page, size)
}

// RevokeGrant 撤销授权 active -> revoked。
func (s *Service) RevokeGrant(id string) (*model.Grant, error) {
	g, err := s.store.GetGrant(id)
	if err != nil {
		return nil, err
	}
	if !model.CanTransitionGrant(g.Status, model.GrantRevoked) {
		return nil, model.NewValidationError("status", "授权已撤销，无法重复操作")
	}
	g.Status = model.GrantRevoked
	if err := s.store.UpdateGrant(g); err != nil {
		return nil, err
	}
	return g, nil
}

// DeleteGrant 删除授权记录。
func (s *Service) DeleteGrant(id string) error {
	return s.store.DeleteGrant(id)
}
