package store

import (
	"secretsvault/internal/model"
)

func (s *MemoryStore) CreateAccessPolicy(p *model.AccessPolicy) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, exist := range s.accessPolicies {
		if exist.Name == p.Name {
			return ErrConflict
		}
	}
	s.accessPolicies[p.ID] = p
	return nil
}

func (s *MemoryStore) GetAccessPolicy(id string) (*model.AccessPolicy, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	p, ok := s.accessPolicies[id]
	if !ok {
		return nil, ErrNotFound
	}
	return p, nil
}

func (s *MemoryStore) ListAccessPolicies() []*model.AccessPolicy {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.AccessPolicy, 0, len(s.accessPolicies))
	for _, p := range s.accessPolicies {
		list = append(list, p)
	}
	return list
}

func (s *MemoryStore) UpdateAccessPolicy(p *model.AccessPolicy) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.accessPolicies[p.ID]; !ok {
		return ErrNotFound
	}
	for _, exist := range s.accessPolicies {
		if exist.ID != p.ID && exist.Name == p.Name {
			return ErrConflict
		}
	}
	s.accessPolicies[p.ID] = p
	return nil
}

func (s *MemoryStore) DeleteAccessPolicy(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.accessPolicies[id]; !ok {
		return ErrNotFound
	}
	delete(s.accessPolicies, id)
	return nil
}
