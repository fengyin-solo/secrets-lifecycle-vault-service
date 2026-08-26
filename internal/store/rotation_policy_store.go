package store

import (
	"secretsvault/internal/model"
)

func (s *MemoryStore) CreateRotationPolicy(p *model.RotationPolicy) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, exist := range s.policies {
		if exist.SecretID == p.SecretID {
			return ErrConflict
		}
	}
	s.policies[p.ID] = p
	return nil
}

func (s *MemoryStore) GetRotationPolicy(id string) (*model.RotationPolicy, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	p, ok := s.policies[id]
	if !ok {
		return nil, ErrNotFound
	}
	return p, nil
}

func (s *MemoryStore) GetRotationPolicyBySecret(secretID string) (*model.RotationPolicy, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, p := range s.policies {
		if p.SecretID == secretID {
			return p, nil
		}
	}
	return nil, ErrNotFound
}

func (s *MemoryStore) ListRotationPolicies() []*model.RotationPolicy {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.RotationPolicy, 0, len(s.policies))
	for _, p := range s.policies {
		list = append(list, p)
	}
	return list
}

func (s *MemoryStore) UpdateRotationPolicy(p *model.RotationPolicy) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.policies[p.ID]; !ok {
		return ErrNotFound
	}
	s.policies[p.ID] = p
	return nil
}

func (s *MemoryStore) DeleteRotationPolicy(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.policies[id]; !ok {
		return ErrNotFound
	}
	delete(s.policies, id)
	return nil
}
