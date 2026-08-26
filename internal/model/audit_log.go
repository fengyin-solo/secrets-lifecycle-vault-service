package model

import (
	"strings"
	"time"
)

// 审计动作常量。
const (
	AuditActionRead   = "read"
	AuditActionCreate = "create"
	AuditActionUpdate = "update"
	AuditActionRotate = "rotate"
	AuditActionRevoke = "revoke"
	AuditActionGrant  = "grant"
)

// 审计结果常量。
const (
	AuditSuccess = "success"
	AuditDenied  = "denied"
)

// AuditLog 密钥访问审计日志。
type AuditLog struct {
	ID        string    `json:"id"`
	SecretID  string    `json:"secret_id"`
	Actor     string    `json:"actor"`
	Action    string    `json:"action"`
	IP        string    `json:"ip"`
	Result    string    `json:"result"`
	Timestamp time.Time `json:"timestamp"`
}

// Validate 校验审计日志字段。
func (l *AuditLog) Validate() error {
	l.SecretID = strings.TrimSpace(l.SecretID)
	l.Actor = strings.TrimSpace(l.Actor)
	l.Action = strings.TrimSpace(l.Action)
	l.IP = strings.TrimSpace(l.IP)
	if l.Actor == "" {
		return NewValidationError("actor", "操作者不能为空")
	}
	if l.Action == "" {
		return NewValidationError("action", "审计动作不能为空")
	}
	if l.Result == "" {
		l.Result = AuditSuccess
	}
	if l.Result != AuditSuccess && l.Result != AuditDenied {
		return NewValidationError("result", "审计结果不合法")
	}
	return nil
}

// AuditFilter 审计日志筛选条件。
type AuditFilter struct {
	SecretID string
	Actor    string
	Action   string
	Result   string
}

// Match 判断审计日志是否命中筛选条件。
func (f AuditFilter) Match(l *AuditLog) bool {
	if f.SecretID != "" && l.SecretID != f.SecretID {
		return false
	}
	if f.Actor != "" && l.Actor != f.Actor {
		return false
	}
	if f.Action != "" && l.Action != f.Action {
		return false
	}
	if f.Result != "" && l.Result != f.Result {
		return false
	}
	return true
}
