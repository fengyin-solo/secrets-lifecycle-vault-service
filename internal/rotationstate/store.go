package rotationstate

import "sync"

type State struct {
	Attempt int
	Status  string
}

type Store struct {
	mu      sync.Mutex
	current map[string]State
	cache   map[string]State
}

func NewStore() *Store {
	return &Store{current: make(map[string]State), cache: make(map[string]State)}
}

func (s *Store) Start(secretID string) int {
	s.mu.Lock()
	defer s.mu.Unlock()
	next := s.current[secretID].Attempt + 1
	state := State{Attempt: next, Status: "running"}
	s.current[secretID] = state
	s.cache[secretID] = state
	return next
}

func (s *Store) Update(secretID string, attempt int, status string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	state := State{Attempt: attempt, Status: status}
	s.current[secretID] = state
	s.cache[secretID] = state
	return true
}

func (s *Store) Detail(secretID string) State {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.current[secretID]
}

func (s *Store) Listed(secretID string) State {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.cache[secretID]
}
