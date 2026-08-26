package rotationrequest

import (
	"context"
	"time"

	"secretsvault/internal/secretdelivery"
)

type Service struct {
	client *secretdelivery.Client
	delay  time.Duration
}

func New(client *secretdelivery.Client, delay time.Duration) *Service {
	return &Service{client: client, delay: delay}
}

// Deliver 使用调用方传入的 ctx 进行投递。
// 每次请求独立使用自身的取消状态，互不影响。
func (s *Service) Deliver(ctx context.Context) error {
	return s.client.Send(ctx, s.delay)
}
