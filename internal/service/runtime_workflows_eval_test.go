package service

import (
	"metriccollector/internal/runtimeops"
	"testing"
)

func TestEmptyLabelConfigUsesDefaultsWithoutPanic(t *testing.T) {
	defer func() {
		if rec := recover(); rec != nil {
			t.Fatalf("empty label config must not panic: %v", rec)
		}
	}()
	labels, err := ApplyDefaultLabels(nil, map[string]string{"region": "default-zone"}, runtimeops.NewValidator(""))
	if err != nil {
		t.Fatalf("optional validator must allow defaults: %v", err)
	}
	if labels["region"] != "default-zone" {
		t.Fatalf("default region label missing: %v", labels)
	}
}
