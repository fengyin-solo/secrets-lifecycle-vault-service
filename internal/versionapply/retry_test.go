package versionapply_test

import (
	"errors"
	"testing"

	"secretsvault/internal/versionadapter"
	"secretsvault/internal/versionapply"
)

type rejectingBackend struct{ calls int }

func (b *rejectingBackend) Apply(string) error {
	b.calls++
	return &versionadapter.RejectedError{Reason: "policy denied"}
}

type flakyBackend struct{ calls int }

func (b *flakyBackend) Apply(string) error {
	b.calls++
	if b.calls == 1 {
		return &versionadapter.TransientError{Cause: errors.New("temporary outage")}
	}
	return nil
}

func TestErrorClassControlsRetryAndVersionCommit(t *testing.T) {
	rejecting := &rejectingBackend{}
	rejectedStore := &versionapply.Store{}
	err := versionapply.Apply(versionadapter.Adapter{Backend: rejecting}, rejectedStore, "denied-value")
	var rejected *versionadapter.RejectedError
	if !errors.As(err, &rejected) || rejecting.calls != 1 {
		t.Fatalf("rejected version was misclassified and retried: err=%v calls=%d", err, rejecting.calls)
	}
	if len(rejectedStore.Values()) != 0 {
		t.Fatalf("rejected version left committed values: %v", rejectedStore.Values())
	}
	flaky := &flakyBackend{}
	retryStore := &versionapply.Store{}
	if err := versionapply.Apply(versionadapter.Adapter{Backend: flaky}, retryStore, "rotated-value"); err != nil {
		t.Fatalf("temporary version failure did not recover: %v", err)
	}
	if flaky.calls != 2 || len(retryStore.Values()) != 1 {
		t.Fatalf("temporary retry committed the wrong number of versions: calls=%d values=%v", flaky.calls, retryStore.Values())
	}
}
