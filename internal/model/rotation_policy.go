package model

import (
	"strings"
	"time"
)

// RotationPolicy 密钥轮换策略。
type RotationPolicy struct {
	ID             string     `json:"id"`
	SecretID       string     `json:"secret_id"`
	IntervalDays   int        `json:"interval_days"`
	AutoRotate     bool       `json:"auto_rotate"`
	LastRotatedAt  *time.Time `json:"last_rotated_at"`
	NextRotationAt *time.Time `json:"next_rotation_at"`
	CreatedAt      time.Time  `json:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at"`
}

// Validate 校验轮换策略字段。
func (p *RotationPolicy) Validate() error {
	p.SecretID = strings.TrimSpace(p.SecretID)
	if p.SecretID == "" {
		return NewValidationError("secret_id", "密钥 ID 不能为空")
	}
	if p.IntervalDays < 1 {
		return NewValidationError("interval_days", "轮换周期必须为正整数")
	}
	return nil
}

// RotationPolicyFilter 轮换策略筛选条件。
type RotationPolicyFilter struct {
	SecretID   string
	AutoRotate *bool
}

// Match 判断策略是否命中筛选条件。
func (f RotationPolicyFilter) Match(p *RotationPolicy) bool {
	if f.SecretID != "" && p.SecretID != f.SecretID {
		return false
	}
	if f.AutoRotate != nil && p.AutoRotate != *f.AutoRotate {
		return false
	}
	return true
}
