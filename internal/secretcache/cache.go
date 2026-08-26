package secretcache

import (
	"sync"

	"secretsvault/internal/secretbuild"
)

type Cache struct {
	mu    sync.Mutex
	items map[string]*secretbuild.Secret
}

func New() *Cache { return &Cache{items: make(map[string]*secretbuild.Secret)} }

func (c *Cache) BuildAndStore(id string, fail bool) error {
	secret, err := secretbuild.Build(id, fail)
	if secret != nil {
		c.mu.Lock()
		c.items[id] = secret
		c.mu.Unlock()
	}
	return err
}

func (c *Cache) Get(id string) (*secretbuild.Secret, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	secret, ok := c.items[id]
	return secret, ok
}
