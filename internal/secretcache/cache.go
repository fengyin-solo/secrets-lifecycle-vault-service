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
	// 仅在构建成功时写入缓存：失败的半成品绝不落地，
	// 既保证失败对象不可被 Get 查到，也避免污染后续其它密钥的构建。
	if err != nil {
		return err
	}
	c.mu.Lock()
	c.items[id] = secret
	c.mu.Unlock()
	return nil
}

func (c *Cache) Get(id string) (*secretbuild.Secret, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	secret, ok := c.items[id]
	return secret, ok
}
