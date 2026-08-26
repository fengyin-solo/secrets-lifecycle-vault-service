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

func (s *Service) Deliver(ctx context.Context) error {
	s.client.Bind(ctx)
	return s.client.Send(ctx, s.delay)
}
