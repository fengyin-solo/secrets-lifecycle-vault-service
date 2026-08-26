package store

import (
	"secretsvault/internal/model"
)

func (s *MemoryStore) CreateSecret(sec *model.Secret) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, exist := range s.secrets {
		if exist.Namespace == sec.Namespace && exist.Name == sec.Name {
			return ErrConflict
		}
	}
	s.secrets[sec.ID] = sec
	return nil
}

func (s *MemoryStore) GetSecret(id string) (*model.Secret, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	sec, ok := s.secrets[id]
	if !ok {
		return nil, ErrNotFound
	}
	return sec, nil
}

func (s *MemoryStore) GetSecretByName(namespace, name string) (*model.Secret, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, sec := range s.secrets {
		if sec.Namespace == namespace && sec.Name == name {
			return sec, nil
		}
	}
	return nil, ErrNotFound
}

func (s *MemoryStore) ListSecrets() []*model.Secret {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.Secret, 0, len(s.secrets))
	for _, sec := range s.secrets {
		list = append(list, sec)
	}
	return list
}

func (s *MemoryStore) UpdateSecret(sec *model.Secret) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.secrets[sec.ID]; !ok {
		return ErrNotFound
	}
	for _, exist := range s.secrets {
		if exist.ID != sec.ID && exist.Namespace == sec.Namespace && exist.Name == sec.Name {
			return ErrConflict
		}
	}
	s.secrets[sec.ID] = sec
	return nil
}

func (s *MemoryStore) DeleteSecret(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.secrets[id]; !ok {
		return ErrNotFound
	}
	delete(s.secrets, id)
	return nil
}
