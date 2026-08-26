package service

import (
	"time"

	"secretsvault/internal/model"
)

// SecretOverview 密钥系统总览统计。
type SecretOverview struct {
	TotalSecrets    int `json:"total_secrets"`
	ActiveSecrets   int `json:"active_secrets"`
	DisabledSecrets int `json:"disabled_secrets"`
	RotatingSecrets int `json:"rotating_secrets"`
	RevokedSecrets  int `json:"revoked_secrets"`
	TotalVersions   int `json:"total_versions"`
	TotalGrants     int `json:"total_grants"`
	ActiveGrants    int `json:"active_grants"`
	TotalAuditLogs  int `json:"total_audit_logs"`
	RotationDue     int `json:"rotation_due"`
}

// NamespaceStat 命名空间维度统计。
type NamespaceStat struct {
	Namespace string `json:"namespace"`
	Count     int    `json:"count"`
}

// TypeStat 密钥类型维度统计。
type TypeStat struct {
	Type  string `json:"type"`
	Count int    `json:"count"`
}

// RotationDueItem 待轮换密钥明细。
type RotationDueItem struct {
	SecretID   string     `json:"secret_id"`
	Name       string     `json:"name"`
	NextRotate *time.Time `json:"next_rotation_at"`
}

// Overview 计算密钥系统总览统计。
func (s *Service) Overview() (*SecretOverview, error) {
	ov := &SecretOverview{}
	secrets := s.store.ListSecrets()
	ov.TotalSecrets = len(secrets)
	for _, sec := range secrets {
		switch sec.Status {
		case model.SecretActive:
			ov.ActiveSecrets++
		case model.SecretDisabled:
			ov.DisabledSecrets++
		case model.SecretRotating:
			ov.RotatingSecrets++
		case model.SecretRevoked:
			ov.RevokedSecrets++
		}
	}
	ov.TotalVersions = len(s.store.ListVersions(""))
	ov.TotalAuditLogs = len(s.store.ListAuditLogs())

	now := time.Now()
	for _, g := range s.store.ListGrants() {
		ov.TotalGrants++
		if g.Status == model.GrantActive && !g.IsExpired(now) {
			ov.ActiveGrants++
		}
	}
	for _, p := range s.store.ListRotationPolicies() {
		if p.NextRotationAt != nil && !p.NextRotationAt.After(now) {
			ov.RotationDue++
		}
	}
	return ov, nil
}

// NamespaceStats 按命名空间统计密钥数量。
func (s *Service) NamespaceStats() ([]NamespaceStat, error) {
	counter := map[string]int{}
	for _, sec := range s.store.ListSecrets() {
		counter[sec.Namespace]++
	}
	stats := make([]NamespaceStat, 0, len(counter))
	for ns, c := range counter {
		stats = append(stats, NamespaceStat{Namespace: ns, Count: c})
	}
	return stats, nil
}

// TypeStats 按类型统计密钥数量。
func (s *Service) TypeStats() ([]TypeStat, error) {
	counter := map[string]int{}
	for _, sec := range s.store.ListSecrets() {
		counter[sec.Type]++
	}
	stats := make([]TypeStat, 0, len(counter))
	for t, c := range counter {
		stats = append(stats, TypeStat{Type: t, Count: c})
	}
	return stats, nil
}

// RotationDueList 列出已到轮换期的密钥。
func (s *Service) RotationDueList() ([]RotationDueItem, error) {
	now := time.Now()
	items := make([]RotationDueItem, 0)
	for _, p := range s.store.ListRotationPolicies() {
		if p.NextRotationAt == nil || p.NextRotationAt.After(now) {
			continue
		}
		item := RotationDueItem{SecretID: p.SecretID, NextRotate: p.NextRotationAt}
		if sec, err := s.store.GetSecret(p.SecretID); err == nil {
			item.Name = sec.Name
		}
		items = append(items, item)
	}
	return items, nil
}
