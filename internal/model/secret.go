package model

import (
	"strings"
	"time"
)

// 密钥类型常量。
const (
	SecretTypeAPIKey      = "api_key"
	SecretTypeToken       = "token"
	SecretTypePassword    = "password"
	SecretTypeCertificate = "certificate"
)

// 密钥状态常量。
const (
	SecretActive   = "active"
	SecretDisabled = "disabled"
	SecretRotating = "rotating"
	SecretRevoked  = "revoked"
)

// secretTransitions 定义密钥状态的合法流转。
var secretTransitions = map[string]map[string]bool{
	SecretActive:   {SecretRotating: true, SecretDisabled: true, SecretRevoked: true},
	SecretRotating: {SecretActive: true, SecretRevoked: true},
	SecretDisabled: {SecretActive: true, SecretRevoked: true},
	SecretRevoked:  {},
}

// CanTransitionSecret 判断密钥状态是否可合法流转。
func CanTransitionSecret(from, to string) bool {
	if m, ok := secretTransitions[from]; ok {
		return m[to]
	}
	return false
}

// IsValidSecretType 判断密钥类型是否合法。
func IsValidSecretType(t string) bool {
	switch t {
	case SecretTypeAPIKey, SecretTypeToken, SecretTypePassword, SecretTypeCertificate:
		return true
	default:
		return false
	}
}

// IsValidSecretStatus 判断密钥状态是否合法。
func IsValidSecretStatus(s string) bool {
	switch s {
	case SecretActive, SecretDisabled, SecretRotating, SecretRevoked:
		return true
	default:
		return false
	}
}

// Secret 密钥（服务端托管凭据）。
type Secret struct {
	ID             string    `json:"id"`
	Name           string    `json:"name"`
	Namespace      string    `json:"namespace"`
	Description    string    `json:"description"`
	Type           string    `json:"type"`
	Status         string    `json:"status"`
	CurrentVersion int       `json:"current_version"`
	Tags           []string  `json:"tags"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

// Validate 校验并规范化密钥字段。
func (s *Secret) Validate() error {
	s.Name = strings.TrimSpace(s.Name)
	s.Namespace = strings.TrimSpace(s.Namespace)
	s.Description = strings.TrimSpace(s.Description)
	if s.Name == "" {
		return NewValidationError("name", "密钥名称不能为空")
	}
	if s.Namespace == "" {
		return NewValidationError("namespace", "命名空间不能为空")
	}
	if s.Type == "" {
		s.Type = SecretTypePassword
	}
	if !IsValidSecretType(s.Type) {
		return NewValidationError("type", "密钥类型不合法")
	}
	if s.Status == "" {
		s.Status = SecretActive
	}
	if !IsValidSecretStatus(s.Status) {
		return NewValidationError("status", "密钥状态不合法")
	}
	if s.CurrentVersion < 0 {
		return NewValidationError("current_version", "当前版本号不能为负")
	}
	return nil
}

// SecretFilter 密钥列表筛选条件。
type SecretFilter struct {
	Namespace string
	Type      string
	Status    string
	Keyword   string
}

// Match 判断密钥是否命中筛选条件。
func (f SecretFilter) Match(s *Secret) bool {
	if f.Namespace != "" && s.Namespace != f.Namespace {
		return false
	}
	if f.Type != "" && s.Type != f.Type {
		return false
	}
	if f.Status != "" && s.Status != f.Status {
		return false
	}
	if k := strings.ToLower(strings.TrimSpace(f.Keyword)); k != "" {
		if !strings.Contains(strings.ToLower(s.Name), k) &&
			!strings.Contains(strings.ToLower(s.Namespace), k) &&
			!strings.Contains(strings.ToLower(s.Description), k) {
			return false
		}
	}
	return true
}
