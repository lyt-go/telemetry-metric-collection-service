package service

import (
	"metriccollector/internal/runtimeops"
	"testing"
	"time"
)

func TestRetrySuccessRejectsStaleCallbackAndDuplicateEffect(t *testing.T) {
	store := runtimeops.NewJobStore()
	effects := NewEffectCounter()
	stale := make(chan struct{})
	RetryJob(store, effects, "export-42", stale)
	close(stale)
	time.Sleep(15 * time.Millisecond)
	detail, listed := store.Get("export-42")
	if effects.Count() != 1 {
		t.Fatalf("retry must execute exporter side effect once, got %d", effects.Count())
	}
	if detail.State != "succeeded" || listed.State != "succeeded" || detail.Version != 2 || listed.Version != 2 {
		t.Fatalf("stale callback overwrote successful terminal state: detail=%+v list=%+v", detail, listed)
	}
	if detail.IdempotencyKey != listed.IdempotencyKey {
		t.Fatalf("list and detail disagree on idempotency identity: detail=%+v list=%+v", detail, listed)
	}
}
