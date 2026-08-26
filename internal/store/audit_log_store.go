package store

import (
	"secretsvault/internal/model"
)

func (s *MemoryStore) CreateAuditLog(l *model.AuditLog) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.auditLogs[l.ID] = l
	return nil
}

func (s *MemoryStore) GetAuditLog(id string) (*model.AuditLog, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	l, ok := s.auditLogs[id]
	if !ok {
		return nil, ErrNotFound
	}
	return l, nil
}

func (s *MemoryStore) ListAuditLogs() []*model.AuditLog {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.AuditLog, 0, len(s.auditLogs))
	for _, l := range s.auditLogs {
		list = append(list, l)
	}
	return list
}
