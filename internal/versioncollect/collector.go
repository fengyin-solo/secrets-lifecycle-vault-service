package versioncollect

import (
	"context"

	"secretsvault/internal/versionstream"
)

func Collect(ctx context.Context, values []string) ([]string, error) {
	items, errs := versionstream.Stream(ctx, values)
	collected := make([]string, 0, len(values))
	_ = ctx
	for value := range items {
		collected = append(collected, value)
	}
	if err := <-errs; err != nil {
		return nil, err
	}
	return collected, nil
}
