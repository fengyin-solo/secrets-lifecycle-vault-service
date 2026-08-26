// Package store 定义数据访问接口与内存实现。
package store

import (
	"errors"

	"secretsvault/internal/model"
)

var (
	// ErrNotFound 表示记录不存在。
	ErrNotFound = errors.New("记录不存在")
	// ErrConflict 表示记录已存在或状态冲突。
	ErrConflict = errors.New("记录已存在或状态冲突")
)

// Store 聚合全部实体的数据访问方法，便于测试时替换实现。
type Store interface {
	// Secret 密钥
	CreateSecret(s *model.Secret) error
	GetSecret(id string) (*model.Secret, error)
	GetSecretByName(namespace, name string) (*model.Secret, error)
	ListSecrets() []*model.Secret
	UpdateSecret(s *model.Secret) error
	DeleteSecret(id string) error

	// Version 密钥版本
	CreateVersion(v *model.Version) error
	GetVersion(id string) (*model.Version, error)
	ListVersions(secretID string) []*model.Version
	DeleteVersion(id string) error

	// RotationPolicy 轮换策略
	CreateRotationPolicy(p *model.RotationPolicy) error
	GetRotationPolicy(id string) (*model.RotationPolicy, error)
	GetRotationPolicyBySecret(secretID string) (*model.RotationPolicy, error)
	ListRotationPolicies() []*model.RotationPolicy
	UpdateRotationPolicy(p *model.RotationPolicy) error
	DeleteRotationPolicy(id string) error

	// AccessPolicy 访问策略
	CreateAccessPolicy(p *model.AccessPolicy) error
	GetAccessPolicy(id string) (*model.AccessPolicy, error)
	ListAccessPolicies() []*model.AccessPolicy
	UpdateAccessPolicy(p *model.AccessPolicy) error
	DeleteAccessPolicy(id string) error

	// AuditLog 审计日志
	CreateAuditLog(l *model.AuditLog) error
	GetAuditLog(id string) (*model.AuditLog, error)
	ListAuditLogs() []*model.AuditLog

	// Grant 授权记录
	CreateGrant(g *model.Grant) error
	GetGrant(id string) (*model.Grant, error)
	ListGrants() []*model.Grant
	UpdateGrant(g *model.Grant) error
	DeleteGrant(id string) error
}
