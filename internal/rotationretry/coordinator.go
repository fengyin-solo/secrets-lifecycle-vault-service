package rotationretry

import (
	"fmt"
	"sync"

	"secretsvault/internal/rotationstate"
)

type External struct {
	mu   sync.Mutex
	seen map[string]struct{}
}

func NewExternal() *External { return &External{seen: make(map[string]struct{})} }

func (e *External) Apply(key string) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.seen[key] = struct{}{}
}

func (e *External) Count() int {
	e.mu.Lock()
	defer e.mu.Unlock()
	return len(e.seen)
}

func Retry(store *rotationstate.Store, external *External, secretID string) {
	first := store.Start(secretID)
	external.Apply(fmt.Sprintf("%s:%d", secretID, first))
	store.Update(secretID, first, "failed")
	second := store.Start(secretID)
	external.Apply(fmt.Sprintf("%s:%d", secretID, second))
	store.Update(secretID, second, "active")
	store.Update(secretID, first, "running")
}
