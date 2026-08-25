package store

import (
	"metriccollector/internal/model"
)

func (s *MemoryStore) CreateMetric(x *model.Metric) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, exist := range s.metrics {
		if exist.Name == x.Name {
			return ErrConflict
		}
	}
	s.metrics[x.ID] = x
	return nil
}

func (s *MemoryStore) GetMetric(id string) (*model.Metric, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	x, ok := s.metrics[id]
	if !ok {
		return nil, ErrNotFound
	}
	return x, nil
}

func (s *MemoryStore) GetMetricByName(v string) (*model.Metric, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, x := range s.metrics {
		if x.Name == v {
			return x, nil
		}
	}
	return nil, ErrNotFound
}

func (s *MemoryStore) ListMetrics() []*model.Metric {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.Metric, 0, len(s.metrics))
	for _, x := range s.metrics {
		list = append(list, x)
	}
	return list
}

func (s *MemoryStore) UpdateMetric(x *model.Metric) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.metrics[x.ID]; !ok {
		return ErrNotFound
	}
	for _, exist := range s.metrics {
		if exist.ID != x.ID && exist.Name == x.Name {
			return ErrConflict
		}
	}
	s.metrics[x.ID] = x
	return nil
}

func (s *MemoryStore) DeleteMetric(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.metrics[id]; !ok {
		return ErrNotFound
	}
	delete(s.metrics, id)
	return nil
}
