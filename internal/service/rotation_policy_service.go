package service

import (
	"sort"
	"time"

	"secretsvault/internal/model"
	"secretsvault/pkg/idgen"
)

// CreateRotationPolicy 创建轮换策略（每个密钥最多一条）。
func (s *Service) CreateRotationPolicy(input model.RotationPolicy) (*model.RotationPolicy, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}
	if _, err := s.store.GetSecret(input.SecretID); err != nil {
		return nil, err
	}
	if _, err := s.store.GetRotationPolicyBySecret(input.SecretID); err == nil {
		return nil, model.NewValidationError("secret_id", "该密钥已存在轮换策略")
	}
	now := time.Now()
	next := now.AddDate(0, 0, input.IntervalDays)
	p := &model.RotationPolicy{
		ID:             idgen.Hex(),
		SecretID:       input.SecretID,
		IntervalDays:   input.IntervalDays,
		AutoRotate:     input.AutoRotate,
		NextRotationAt: &next,
		CreatedAt:      now,
		UpdatedAt:      now,
	}
	if err := s.store.CreateRotationPolicy(p); err != nil {
		return nil, err
	}
	return p, nil
}

// GetRotationPolicy 获取单个策略。
func (s *Service) GetRotationPolicy(id string) (*model.RotationPolicy, error) {
	return s.store.GetRotationPolicy(id)
}

// GetRotationPolicyBySecret 按密钥查询策略。
func (s *Service) GetRotationPolicyBySecret(secretID string) (*model.RotationPolicy, error) {
	return s.store.GetRotationPolicyBySecret(secretID)
}

// ListRotationPolicies 分页列出策略。
func (s *Service) ListRotationPolicies(filter model.RotationPolicyFilter, page, size int) ([]*model.RotationPolicy, int, error) {
	all := s.store.ListRotationPolicies()
	matched := make([]*model.RotationPolicy, 0, len(all))
	for _, p := range all {
		if filter.Match(p) {
			matched = append(matched, p)
		}
	}
	sort.Slice(matched, func(i, j int) bool { return matched[i].CreatedAt.After(matched[j].CreatedAt) })
	return paginate(matched, page, size)
}

// UpdateRotationPolicy 更新策略（轮换周期、自动轮换开关）。
func (s *Service) UpdateRotationPolicy(id string, input model.RotationPolicy) (*model.RotationPolicy, error) {
	existing, err := s.store.GetRotationPolicy(id)
	if err != nil {
		return nil, err
	}
	if err := input.Validate(); err != nil {
		return nil, err
	}
	existing.IntervalDays = input.IntervalDays
	existing.AutoRotate = input.AutoRotate
	existing.UpdatedAt = time.Now()
	if existing.LastRotatedAt != nil {
		next := existing.LastRotatedAt.AddDate(0, 0, input.IntervalDays)
		existing.NextRotationAt = &next
	}
	if err := s.store.UpdateRotationPolicy(existing); err != nil {
		return nil, err
	}
	return existing, nil
}

// DeleteRotationPolicy 删除策略。
func (s *Service) DeleteRotationPolicy(id string) error {
	return s.store.DeleteRotationPolicy(id)
}
