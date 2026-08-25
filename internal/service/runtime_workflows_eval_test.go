package service

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestFanoutReturnsSourceErrorWithoutHanging(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 80*time.Millisecond)
	defer cancel()
	done := make(chan error, 1)
	go func() {
		_, err := CollectSamples(ctx, []string{"cpu", "broken-source", "memory"}, func(input string) (string, error) {
			if input == "broken-source" {
				return "", errors.New("collector source failed")
			}
			return "sample:" + input, nil
		})
		done <- err
	}()
	select {
	case err := <-done:
		if err == nil || err.Error() != "collector source failed" {
			t.Fatalf("fanout must return the source error, got %v", err)
		}
	case <-time.After(150 * time.Millisecond):
		t.Fatal("fanout hung after one source failed")
	}
}
