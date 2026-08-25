package service

import (
	"context"
	"errors"
	"metriccollector/internal/runtimeops"
	"testing"
	"time"
)

func TestCollectionDeadlineStopsRetriesAndShutdown(t *testing.T) {
	dispatcher := &runtimeops.Dispatcher{}
	ctx, cancel := context.WithTimeout(context.Background(), 25*time.Millisecond)
	defer cancel()
	result := RunCollection(ctx, dispatcher, SleepAttempt(time.Millisecond, errors.New("source unavailable")))
	select {
	case err := <-result:
		if !errors.Is(err, context.DeadlineExceeded) {
			t.Fatalf("deadline must be returned, got %v", err)
		}
	case <-time.After(150 * time.Millisecond):
		t.Fatal("collection did not return after request deadline")
	}
	calls := dispatcher.Calls()
	time.Sleep(20 * time.Millisecond)
	if dispatcher.Calls() != calls {
		t.Fatalf("source retries continued after deadline: before=%d after=%d", calls, dispatcher.Calls())
	}
	waitCtx, stop := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer stop()
	if err := WaitForDispatcher(waitCtx, dispatcher); err != nil {
		t.Fatalf("shutdown still waits for canceled collection: %v", err)
	}
}
