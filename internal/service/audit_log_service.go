package service

import (
	"sort"
	"time"

	"secretsvault/internal/model"
	"secretsvault/pkg/idgen"
)

// CreateAuditLog 写入审计日志。
func (s *Service) CreateAuditLog(input model.AuditLog) (*model.AuditLog, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}
	l := &model.AuditLog{
		ID:        idgen.Hex(),
		SecretID:  input.SecretID,
		Actor:     input.Actor,
		Action:    input.Action,
		IP:        input.IP,
		Result:    input.Result,
		Timestamp: time.Now(),
	}
	if err := s.store.CreateAuditLog(l); err != nil {
		return nil, err
	}
	return l, nil
}

// GetAuditLog 获取单条审计日志。
func (s *Service) GetAuditLog(id string) (*model.AuditLog, error) {
	return s.store.GetAuditLog(id)
}

// ListAuditLogs 分页列出审计日志（按时间倒序）。
func (s *Service) ListAuditLogs(filter model.AuditFilter, page, size int) ([]*model.AuditLog, int, error) {
	all := s.store.ListAuditLogs()
	matched := make([]*model.AuditLog, 0, len(all))
	for _, l := range all {
		if filter.Match(l) {
			matched = append(matched, l)
		}
	}
	sort.Slice(matched, func(i, j int) bool { return matched[i].Timestamp.After(matched[j].Timestamp) })
	return paginate(matched, page, size)
}
