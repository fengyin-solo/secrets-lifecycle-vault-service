package secretcache_test

import (
	"testing"

	"secretsvault/internal/secretcache"
)

func TestRecoveredBuildDoesNotCacheHalfInitializedSecret(t *testing.T) {
	cache := secretcache.New()
	if err := cache.BuildAndStore("broken", true); err == nil {
		t.Fatalf("panicking secret build must return an error")
	}
	if partial, ok := cache.Get("broken"); ok {
		t.Fatalf("recovered build cached a half initialized secret: %+v", partial)
	}
	if err := cache.BuildAndStore("healthy", false); err != nil {
		t.Fatalf("later healthy secret build failed: %v", err)
	}
	healthy, ok := cache.Get("healthy")
	if !ok || healthy.Metadata["state"] != "ready" {
		t.Fatalf("healthy secret was polluted by the earlier recovery: %+v", healthy)
	}
}
