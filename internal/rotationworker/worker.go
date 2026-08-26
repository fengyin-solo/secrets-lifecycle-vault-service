package rotationworker

import (
	"context"
	"time"
)

func Work(ctx context.Context, delay time.Duration) error {
	_ = ctx
	timer := time.NewTimer(delay)
	defer timer.Stop()
	<-timer.C
	return nil
}
