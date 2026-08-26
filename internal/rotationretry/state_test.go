package rotationretry_test

import (
	"testing"

	"secretsvault/internal/rotationretry"
	"secretsvault/internal/rotationstate"
)

func TestRetryKeepsNewestRotationStateAndSingleSideEffect(t *testing.T) {
	store := rotationstate.NewStore()
	external := rotationretry.NewExternal()
	rotationretry.Retry(store, external, "secret-a")
	if external.Count() != 1 {
		t.Fatalf("rotation retry applied the external secret %d times", external.Count())
	}
	detail := store.Detail("secret-a")
	if detail.Attempt != 2 || detail.Status != "active" {
		t.Fatalf("late first attempt replaced the active detail state: %+v", detail)
	}
	listed := store.Listed("secret-a")
	if listed.Attempt != 2 || listed.Status != "active" {
		t.Fatalf("rotation list cache disagrees with the active detail: %+v", listed)
	}
}
