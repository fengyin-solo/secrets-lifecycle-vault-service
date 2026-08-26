package service

import (
	"secretsvault/internal/model"
)

// ListVersions 列出某密钥的全部版本（按版本号降序）。
func (s *Service) ListVersions(secretID string) ([]*model.Version, error) {
	if secretID != "" {
		if _, err := s.store.GetSecret(secretID); err != nil {
			return nil, err
		}
	}
	return s.store.ListVersions(secretID), nil
}

// GetVersion 获取单个版本。
func (s *Service) GetVersion(id string) (*model.Version, error) {
	return s.store.GetVersion(id)
}
