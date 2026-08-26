package store

import (
	"sort"

	"secretsvault/internal/model"
)

func (s *MemoryStore) CreateVersion(v *model.Version) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.versions[v.ID] = v
	return nil
}

func (s *MemoryStore) GetVersion(id string) (*model.Version, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	v, ok := s.versions[id]
	if !ok {
		return nil, ErrNotFound
	}
	return v, nil
}

func (s *MemoryStore) ListVersions(secretID string) []*model.Version {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.Version, 0)
	for _, v := range s.versions {
		if secretID == "" || v.SecretID == secretID {
			list = append(list, v)
		}
	}
	sort.Slice(list, func(i, j int) bool { return list[i].VersionNo > list[j].VersionNo })
	return list
}

func (s *MemoryStore) DeleteVersion(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.versions[id]; !ok {
		return ErrNotFound
	}
	delete(s.versions, id)
	return nil
}
