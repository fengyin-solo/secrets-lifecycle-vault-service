package service

import (
	"sort"
	"time"

	"secretsvault/internal/model"
	"secretsvault/internal/store"
	"secretsvault/pkg/idgen"
)

// CreateSecret 创建密钥，校验唯一性（命名空间 + 名称）。
func (s *Service) CreateSecret(input model.Secret) (*model.Secret, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}
	if _, err := s.store.GetSecretByName(input.Namespace, input.Name); err == nil {
		return nil, model.NewValidationError("name", "同命名空间下已存在同名密钥")
	} else if err != store.ErrNotFound {
		return nil, err
	}
	now := time.Now()
	sec := &model.Secret{
		ID:             idgen.Hex(),
		Name:           input.Name,
		Namespace:      input.Namespace,
		Description:    input.Description,
		Type:           input.Type,
		Status:         model.SecretActive,
		CurrentVersion: 0,
		Tags:           input.Tags,
		CreatedAt:      now,
		UpdatedAt:      now,
	}
	if err := s.store.CreateSecret(sec); err != nil {
		return nil, err
	}
	s.writeAudit(sec.ID, "system", model.AuditActionCreate, model.AuditSuccess)
	return sec, nil
}

// GetSecret 获取单个密钥。
func (s *Service) GetSecret(id string) (*model.Secret, error) {
	return s.store.GetSecret(id)
}

// ListSecrets 分页列出密钥。
func (s *Service) ListSecrets(filter model.SecretFilter, page, size int) ([]*model.Secret, int, error) {
	all := s.store.ListSecrets()
	matched := make([]*model.Secret, 0, len(all))
	for _, sec := range all {
		if filter.Match(sec) {
			matched = append(matched, sec)
		}
	}
	sort.Slice(matched, func(i, j int) bool { return matched[i].CreatedAt.After(matched[j].CreatedAt) })
	return paginate(matched, page, size)
}

// UpdateSecret 更新密钥基础信息（名称/描述/标签）。
func (s *Service) UpdateSecret(id string, input model.Secret) (*model.Secret, error) {
	existing, err := s.store.GetSecret(id)
	if err != nil {
		return nil, err
	}
	if err := input.Validate(); err != nil {
		return nil, err
	}
	existing.Name = input.Name
	existing.Namespace = input.Namespace
	existing.Description = input.Description
	existing.Type = input.Type
	existing.Tags = input.Tags
	existing.UpdatedAt = time.Now()
	if err := s.store.UpdateSecret(existing); err != nil {
		return nil, err
	}
	s.writeAudit(existing.ID, "system", model.AuditActionUpdate, model.AuditSuccess)
	return existing, nil
}

// DeleteSecret 删除密钥。
func (s *Service) DeleteSecret(id string) error {
	if err := s.store.DeleteSecret(id); err != nil {
		return err
	}
	return nil
}

// StartRotation 启动密钥轮换，状态流转 active -> rotating。
func (s *Service) StartRotation(id string) (*model.Secret, error) {
	sec, err := s.store.GetSecret(id)
	if err != nil {
		return nil, err
	}
	if !model.CanTransitionSecret(sec.Status, model.SecretRotating) {
		return nil, model.NewValidationError("status", "当前状态不允许启动轮换")
	}
	sec.Status = model.SecretRotating
	sec.UpdatedAt = time.Now()
	if err := s.store.UpdateSecret(sec); err != nil {
		return nil, err
	}
	return sec, nil
}

// CompleteRotation 完成轮换：生成新版本、递增版本号、状态 rotating -> active。
func (s *Service) CompleteRotation(id, value, note string) (*model.Secret, error) {
	sec, err := s.store.GetSecret(id)
	if err != nil {
		return nil, err
	}
	if sec.Status != model.SecretRotating {
		return nil, model.NewValidationError("status", "密钥未处于轮换中状态")
	}
	version := &model.Version{
		ID:        idgen.Hex(),
		SecretID:  sec.ID,
		VersionNo: sec.CurrentVersion + 1,
		Value:     value,
		CreatedBy: "system",
		Note:      note,
		CreatedAt: time.Now(),
	}
	if err := version.Validate(); err != nil {
		return nil, err
	}
	if err := s.store.CreateVersion(version); err != nil {
		return nil, err
	}
	sec.CurrentVersion = version.VersionNo
	sec.Status = model.SecretActive
	sec.UpdatedAt = time.Now()
	if err := s.store.UpdateSecret(sec); err != nil {
		return nil, err
	}
	s.touchRotationPolicy(sec.ID, time.Now())
	s.writeAudit(sec.ID, "system", model.AuditActionRotate, model.AuditSuccess)
	return sec, nil
}

// DisableSecret 停用密钥 active -> disabled。
func (s *Service) DisableSecret(id string) (*model.Secret, error) {
	return s.transitionSecret(id, model.SecretDisabled)
}

// EnableSecret 启用密钥 disabled -> active。
func (s *Service) EnableSecret(id string) (*model.Secret, error) {
	return s.transitionSecret(id, model.SecretActive)
}

// RevokeSecret 吊销密钥 -> revoked。
func (s *Service) RevokeSecret(id string) (*model.Secret, error) {
	sec, err := s.transitionSecret(id, model.SecretRevoked)
	if err != nil {
		return nil, err
	}
	s.writeAudit(sec.ID, "system", model.AuditActionRevoke, model.AuditSuccess)
	return sec, nil
}

func (s *Service) transitionSecret(id, target string) (*model.Secret, error) {
	sec, err := s.store.GetSecret(id)
	if err != nil {
		return nil, err
	}
	if !model.CanTransitionSecret(sec.Status, target) {
		return nil, model.NewValidationError("status", "当前状态不允许该操作")
	}
	sec.Status = target
	sec.UpdatedAt = time.Now()
	if err := s.store.UpdateSecret(sec); err != nil {
		return nil, err
	}
	return sec, nil
}

func (s *Service) touchRotationPolicy(secretID string, now time.Time) {
	p, err := s.store.GetRotationPolicyBySecret(secretID)
	if err != nil {
		return
	}
	next := now.AddDate(0, 0, p.IntervalDays)
	p.LastRotatedAt = &now
	p.NextRotationAt = &next
	p.UpdatedAt = now
	_ = s.store.UpdateRotationPolicy(p)
}

// writeAudit 写入一条审计日志（失败不阻断主流程）。
func (s *Service) writeAudit(secretID, actor, action, result string) {
	_ = s.store.CreateAuditLog(&model.AuditLog{
		ID:        idgen.Hex(),
		SecretID:  secretID,
		Actor:     actor,
		Action:    action,
		IP:        "",
		Result:    result,
		Timestamp: time.Now(),
	})
}
