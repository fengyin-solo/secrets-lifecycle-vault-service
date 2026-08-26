package versionadapter

import (
	"errors"
	"fmt"
)

type RejectedError struct{ Reason string }

func (e *RejectedError) Error() string { return "rejected: " + e.Reason }

type TransientError struct{ Cause error }

func (e *TransientError) Error() string { return "temporary: " + e.Cause.Error() }
func (e *TransientError) Unwrap() error { return e.Cause }

type Backend interface {
	Apply(value string) error
}

type Adapter struct{ Backend Backend }

func (a Adapter) Apply(value string) error {
	if a.Backend == nil {
		return fmt.Errorf("missing backend")
	}
	if err := a.Backend.Apply(value); err != nil {
		// 下游拒绝属于永久失败，必须原样透传，不能被当成临时失败重试。
		var rejected *RejectedError
		if errors.As(err, &rejected) {
			return err
		}
		return &TransientError{Cause: fmt.Errorf("backend apply: %s", err)}
	}
	return nil
}
