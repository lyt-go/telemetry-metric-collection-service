package store

import (
	"metriccollector/internal/model"
)

func (s *MemoryStore) CreateAggregation(x *model.Aggregation) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, exist := range s.aggregations {
		if exist.Name == x.Name {
			return ErrConflict
		}
	}
	s.aggregations[x.ID] = x
	return nil
}

func (s *MemoryStore) GetAggregation(id string) (*model.Aggregation, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	x, ok := s.aggregations[id]
	if !ok {
		return nil, ErrNotFound
	}
	return x, nil
}

func (s *MemoryStore) GetAggregationByName(v string) (*model.Aggregation, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, x := range s.aggregations {
		if x.Name == v {
			return x, nil
		}
	}
	return nil, ErrNotFound
}

func (s *MemoryStore) ListAggregations() []*model.Aggregation {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.Aggregation, 0, len(s.aggregations))
	for _, x := range s.aggregations {
		list = append(list, x)
	}
	return list
}

func (s *MemoryStore) UpdateAggregation(x *model.Aggregation) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.aggregations[x.ID]; !ok {
		return ErrNotFound
	}
	for _, exist := range s.aggregations {
		if exist.ID != x.ID && exist.Name == x.Name {
			return ErrConflict
		}
	}
	s.aggregations[x.ID] = x
	return nil
}

func (s *MemoryStore) DeleteAggregation(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.aggregations[id]; !ok {
		return ErrNotFound
	}
	delete(s.aggregations, id)
	return nil
}
