package service

import (
	"sort"
	"time"

	"secretsvault/internal/model"
	"secretsvault/pkg/idgen"
)

// CreateAccessPolicy 创建访问策略。
func (s *Service) CreateAccessPolicy(input model.AccessPolicy) (*model.AccessPolicy, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}
	if input.SecretID != "" {
		if _, err := s.store.GetSecret(input.SecretID); err != nil {
			return nil, err
		}
	}
	now := time.Now()
	p := &model.AccessPolicy{
		ID:             idgen.Hex(),
		Name:           input.Name,
		SecretID:       input.SecretID,
		AllowedRoles:   input.AllowedRoles,
		AllowedActions: input.AllowedActions,
		Effect:         input.Effect,
		CreatedAt:      now,
		UpdatedAt:      now,
	}
	if err := s.store.CreateAccessPolicy(p); err != nil {
		return nil, err
	}
	return p, nil
}

// GetAccessPolicy 获取单个策略。
func (s *Service) GetAccessPolicy(id string) (*model.AccessPolicy, error) {
	return s.store.GetAccessPolicy(id)
}

// ListAccessPolicies 分页列出策略。
func (s *Service) ListAccessPolicies(filter model.AccessPolicyFilter, page, size int) ([]*model.AccessPolicy, int, error) {
	all := s.store.ListAccessPolicies()
	matched := make([]*model.AccessPolicy, 0, len(all))
	for _, p := range all {
		if filter.Match(p) {
			matched = append(matched, p)
		}
	}
	sort.Slice(matched, func(i, j int) bool { return matched[i].CreatedAt.After(matched[j].CreatedAt) })
	return paginate(matched, page, size)
}

// UpdateAccessPolicy 更新策略。
func (s *Service) UpdateAccessPolicy(id string, input model.AccessPolicy) (*model.AccessPolicy, error) {
	existing, err := s.store.GetAccessPolicy(id)
	if err != nil {
		return nil, err
	}
	if err := input.Validate(); err != nil {
		return nil, err
	}
	existing.Name = input.Name
	existing.SecretID = input.SecretID
	existing.AllowedRoles = input.AllowedRoles
	existing.AllowedActions = input.AllowedActions
	existing.Effect = input.Effect
	existing.UpdatedAt = time.Now()
	if err := s.store.UpdateAccessPolicy(existing); err != nil {
		return nil, err
	}
	return existing, nil
}

// DeleteAccessPolicy 删除策略。
func (s *Service) DeleteAccessPolicy(id string) error {
	return s.store.DeleteAccessPolicy(id)
}

// EvaluateAccess 评估某角色对某动作是否有权（依次匹配策略，deny 优先）。
func (s *Service) EvaluateAccess(secretID, role, action string) (bool, error) {
	policies := s.store.ListAccessPolicies()
	allowed := false
	for _, p := range policies {
		if p.SecretID != "" && p.SecretID != secretID {
			continue
		}
		if !containsString(p.AllowedRoles, role) && len(p.AllowedRoles) > 0 {
			continue
		}
		if !containsString(p.AllowedActions, action) {
			continue
		}
		if p.Effect == model.EffectDeny {
			return false, nil
		}
		allowed = true
	}
	return allowed, nil
}

func containsString(list []string, target string) bool {
	for _, v := range list {
		if v == target {
			return true
		}
	}
	return false
}
