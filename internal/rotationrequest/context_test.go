package rotationrequest_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"secretsvault/internal/rotationrequest"
	"secretsvault/internal/secretdelivery"
)

func TestLaterCancelledDeliveryDoesNotReuseEarlierRequestContext(t *testing.T) {
	service := rotationrequest.New(secretdelivery.NewClient(), 15*time.Millisecond)
	if err := service.Deliver(context.Background()); err != nil {
		t.Fatalf("first secret delivery failed: %v", err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	err := service.Deliver(ctx)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("later cancelled delivery reused the earlier request context: %v", err)
	}
}
