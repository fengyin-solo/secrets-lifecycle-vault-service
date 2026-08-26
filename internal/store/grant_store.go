package store

import (
	"secretsvault/internal/model"
)

func (s *MemoryStore) CreateGrant(g *model.Grant) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, exist := range s.grants {
		if exist.SecretID == g.SecretID && exist.Grantee == g.Grantee && exist.Status == model.GrantActive {
			return ErrConflict
		}
	}
	s.grants[g.ID] = g
	return nil
}

func (s *MemoryStore) GetGrant(id string) (*model.Grant, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	g, ok := s.grants[id]
	if !ok {
		return nil, ErrNotFound
	}
	return g, nil
}

func (s *MemoryStore) ListGrants() []*model.Grant {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.Grant, 0, len(s.grants))
	for _, g := range s.grants {
		list = append(list, g)
	}
	return list
}

func (s *MemoryStore) UpdateGrant(g *model.Grant) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.grants[g.ID]; !ok {
		return ErrNotFound
	}
	s.grants[g.ID] = g
	return nil
}

func (s *MemoryStore) DeleteGrant(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.grants[id]; !ok {
		return ErrNotFound
	}
	delete(s.grants, id)
	return nil
}
