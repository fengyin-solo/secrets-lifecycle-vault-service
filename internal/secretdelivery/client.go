package secretdelivery

import (
	"context"
	"time"
)

// Client 负责将密钥投递到下游。
//
// 每次发送独立使用调用方传入的 context，互不影响——
// 先前的请求不会把自身的 context 状态泄漏给后续请求。
type Client struct{}

// NewClient 创建投递客户端。
func NewClient() *Client { return &Client{} }

// Send 在 delay 时间内等待 ctx 被取消；若 ctx 未取消，则在到期后返回 nil 表示投递成功。
//
// 取消状态完全由本次调用的 ctx 决定，不沿用任何先前请求的 context，
// 避免上一次正常下发残留的 context 让本次被取消的请求仍等到超时并返回成功。
func (c *Client) Send(ctx context.Context, delay time.Duration) error {
	timer := time.NewTimer(delay)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}
