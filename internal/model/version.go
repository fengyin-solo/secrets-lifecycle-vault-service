package model

import (
	"strings"
	"time"
)

// Version 密钥的某个历史版本。
type Version struct {
	ID        string    `json:"id"`
	SecretID  string    `json:"secret_id"`
	VersionNo int       `json:"version_no"`
	Value     string    `json:"value"`
	CreatedBy string    `json:"created_by"`
	Note      string    `json:"note"`
	CreatedAt time.Time `json:"created_at"`
}

// Validate 校验密钥版本字段。
func (v *Version) Validate() error {
	v.SecretID = strings.TrimSpace(v.SecretID)
	v.Value = strings.TrimSpace(v.Value)
	v.CreatedBy = strings.TrimSpace(v.CreatedBy)
	v.Note = strings.TrimSpace(v.Note)
	if v.SecretID == "" {
		return NewValidationError("secret_id", "密钥 ID 不能为空")
	}
	if v.VersionNo < 1 {
		return NewValidationError("version_no", "版本号必须为正整数")
	}
	if v.Value == "" {
		return NewValidationError("value", "密钥值不能为空")
	}
	return nil
}

// VersionFilter 密钥版本筛选条件。
type VersionFilter struct {
	SecretID string
}

// Match 判断版本是否命中筛选条件。
func (f VersionFilter) Match(v *Version) bool {
	if f.SecretID != "" && v.SecretID != f.SecretID {
		return false
	}
	return true
}
