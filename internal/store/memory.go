package store

import (
	"sync"

	"secretsvault/internal/model"
)

// MemoryStore 基于内存的 Store 实现，使用读写锁保证并发安全。
type MemoryStore struct {
	mu         sync.RWMutex
	secrets    map[string]*model.Secret
	versions   map[string]*model.Version
	policies   map[string]*model.RotationPolicy
	accessPolicies map[string]*model.AccessPolicy
	auditLogs  map[string]*model.AuditLog
	grants     map[string]*model.Grant
}

// NewMemoryStore 创建空的内存存储。
func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		secrets:        make(map[string]*model.Secret),
		versions:       make(map[string]*model.Version),
		policies:       make(map[string]*model.RotationPolicy),
		accessPolicies: make(map[string]*model.AccessPolicy),
		auditLogs:      make(map[string]*model.AuditLog),
		grants:         make(map[string]*model.Grant),
	}
}

var _ Store = (*MemoryStore)(nil)
