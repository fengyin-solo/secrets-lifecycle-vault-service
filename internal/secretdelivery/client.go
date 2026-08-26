package secretdelivery

import (
	"context"
	"sync"
	"time"
)

type Client struct {
	mu    sync.Mutex
	bound context.Context
}

func NewClient() *Client { return &Client{} }

func (c *Client) Bind(ctx context.Context) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.bound == nil {
		c.bound = ctx
	}
}

func (c *Client) Send(ctx context.Context, delay time.Duration) error {
	c.mu.Lock()
	if c.bound != nil {
		ctx = c.bound
	}
	c.mu.Unlock()
	timer := time.NewTimer(delay)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}
