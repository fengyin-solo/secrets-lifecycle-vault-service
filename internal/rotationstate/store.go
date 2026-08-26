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

// Update 更新指定 attempt 的轮换状态。
// 晚到的旧回调（attempt 早于当前 attempt）不得覆盖新状态：直接返回 false 且不写入，
// 确保 Detail（current）与 Listed（cache）都只反映最新的轮换结果。
func (s *Store) Update(secretID string, attempt int, status string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	cur := s.current[secretID]
	if attempt < cur.Attempt {
		return false
	}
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
