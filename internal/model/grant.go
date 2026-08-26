package model

import (
	"strings"
	"time"
)

// 授权状态常量。
const (
	GrantActive  = "active"
	GrantRevoked = "revoked"
)

// grantTransitions 授权状态流转。
var grantTransitions = map[string]map[string]bool{
	GrantActive:  {GrantRevoked: true},
	GrantRevoked: {},
}

// CanTransitionGrant 判断授权状态是否可合法流转。
func CanTransitionGrant(from, to string) bool {
	if m, ok := grantTransitions[from]; ok {
		return m[to]
	}
	return false
}

// Grant 密钥访问授权记录。
type Grant struct {
	ID        string     `json:"id"`
	SecretID  string     `json:"secret_id"`
	Grantee   string     `json:"grantee"`
	Role      string     `json:"role"`
	GrantedAt time.Time  `json:"granted_at"`
	ExpiresAt *time.Time `json:"expires_at"`
	Status    string     `json:"status"`
	CreatedAt time.Time  `json:"created_at"`
}

// Validate 校验授权记录字段。
func (g *Grant) Validate() error {
	g.SecretID = strings.TrimSpace(g.SecretID)
	g.Grantee = strings.TrimSpace(g.Grantee)
	g.Role = strings.TrimSpace(g.Role)
	if g.SecretID == "" {
		return NewValidationError("secret_id", "密钥 ID 不能为空")
	}
	if g.Grantee == "" {
		return NewValidationError("grantee", "被授权者不能为空")
	}
	if g.Role == "" {
		return NewValidationError("role", "授权角色不能为空")
	}
	if g.Status == "" {
		g.Status = GrantActive
	}
	if g.Status != GrantActive && g.Status != GrantRevoked {
		return NewValidationError("status", "授权状态不合法")
	}
	return nil
}

// IsExpired 判断授权是否已过期。
func (g *Grant) IsExpired(now time.Time) bool {
	return g.ExpiresAt != nil && g.ExpiresAt.Before(now)
}

// GrantFilter 授权记录筛选条件。
type GrantFilter struct {
	SecretID string
	Grantee  string
	Status   string
}

// Match 判断授权是否命中筛选条件。
func (f GrantFilter) Match(g *Grant) bool {
	if f.SecretID != "" && g.SecretID != f.SecretID {
		return false
	}
	if f.Grantee != "" && g.Grantee != f.Grantee {
		return false
	}
	if f.Status != "" && g.Status != f.Status {
		return false
	}
	return true
}
