package model

import (
	"strings"
	"time"
)

// 访问策略效果常量。
const (
	EffectAllow = "allow"
	EffectDeny  = "deny"
)

// AccessPolicy 密钥访问策略（角色 + 动作授权）。
type AccessPolicy struct {
	ID            string    `json:"id"`
	Name          string    `json:"name"`
	SecretID      string    `json:"secret_id"` // 为空表示全局策略
	AllowedRoles  []string  `json:"allowed_roles"`
	AllowedActions []string `json:"allowed_actions"`
	Effect        string    `json:"effect"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

// Validate 校验访问策略字段。
func (p *AccessPolicy) Validate() error {
	p.Name = strings.TrimSpace(p.Name)
	p.SecretID = strings.TrimSpace(p.SecretID)
	if p.Name == "" {
		return NewValidationError("name", "策略名称不能为空")
	}
	if p.Effect == "" {
		p.Effect = EffectAllow
	}
	if p.Effect != EffectAllow && p.Effect != EffectDeny {
		return NewValidationError("effect", "策略效果不合法")
	}
	if len(p.AllowedActions) == 0 {
		return NewValidationError("allowed_actions", "至少需要指定一个允许的动作")
	}
	return nil
}

// AccessPolicyFilter 访问策略筛选条件。
type AccessPolicyFilter struct {
	SecretID string
	Effect   string
}

// Match 判断策略是否命中筛选条件。
func (f AccessPolicyFilter) Match(p *AccessPolicy) bool {
	if f.SecretID != "" && p.SecretID != f.SecretID {
		return false
	}
	if f.Effect != "" && p.Effect != f.Effect {
		return false
	}
	return true
}
