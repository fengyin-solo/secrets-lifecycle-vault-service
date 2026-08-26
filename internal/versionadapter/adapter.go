package versionadapter

import "fmt"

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
		return &TransientError{Cause: fmt.Errorf("backend apply: %s", err)}
	}
	return nil
}
