package store

import (
	"sync"

	"metriccollector/internal/model"
)

type MemoryStore struct {
	mu           sync.RWMutex
	metrics      map[string]*model.Metric
	samples      map[string]*model.Sample
	aggregations map[string]*model.Aggregation
	alertRules   map[string]*model.AlertRule
	exporters    map[string]*model.Exporter
	collectors   map[string]*model.Collector
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		metrics:      make(map[string]*model.Metric),
		samples:      make(map[string]*model.Sample),
		aggregations: make(map[string]*model.Aggregation),
		alertRules:   make(map[string]*model.AlertRule),
		exporters:    make(map[string]*model.Exporter),
		collectors:   make(map[string]*model.Collector),
	}
}

var _ Store = (*MemoryStore)(nil)
