package versionstream

import (
	"context"
	"errors"
)

var ErrInvalidVersion = errors.New("invalid version payload")

func Stream(ctx context.Context, values []string) (<-chan string, <-chan error) {
	items := make(chan string)
	errs := make(chan error)
	go func() {
		for _, value := range values {
			if value == "invalid" {
				errs <- ErrInvalidVersion
				return
			}
			select {
			case items <- value:
			case <-ctx.Done():
				errs <- ctx.Err()
				return
			}
		}
		close(items)
		close(errs)
	}()
	return items, errs
}
