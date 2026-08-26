package rotationdispatch

import (
	"context"
	"time"

	"secretsvault/internal/rotationworker"
)

func Dispatch(ctx context.Context, delay time.Duration) error {
	result := make(chan error, 1)
	go func() {
		result <- rotationworker.Work(context.Background(), delay)
	}()
	return <-result
}
