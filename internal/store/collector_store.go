package store

import (
	"metriccollector/internal/model"
)

func (s *MemoryStore) CreateCollector(x *model.Collector) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, exist := range s.collectors {
		if exist.Name == x.Name {
			return ErrConflict
		}
	}
	s.collectors[x.ID] = x
	return nil
}

func (s *MemoryStore) GetCollector(id string) (*model.Collector, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	x, ok := s.collectors[id]
	if !ok {
		return nil, ErrNotFound
	}
	return x, nil
}

func (s *MemoryStore) GetCollectorByName(v string) (*model.Collector, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, x := range s.collectors {
		if x.Name == v {
			return x, nil
		}
	}
	return nil, ErrNotFound
}

func (s *MemoryStore) ListCollectors() []*model.Collector {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.Collector, 0, len(s.collectors))
	for _, x := range s.collectors {
		list = append(list, x)
	}
	return list
}

func (s *MemoryStore) UpdateCollector(x *model.Collector) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.collectors[x.ID]; !ok {
		return ErrNotFound
	}
	for _, exist := range s.collectors {
		if exist.ID != x.ID && exist.Name == x.Name {
			return ErrConflict
		}
	}
	s.collectors[x.ID] = x
	return nil
}

func (s *MemoryStore) DeleteCollector(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.collectors[id]; !ok {
		return ErrNotFound
	}
	delete(s.collectors, id)
	return nil
}
