package store

import (
	"metriccollector/internal/model"
)

func (s *MemoryStore) CreateSample(x *model.Sample) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.samples[x.ID] = x
	return nil
}

func (s *MemoryStore) GetSample(id string) (*model.Sample, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	x, ok := s.samples[id]
	if !ok {
		return nil, ErrNotFound
	}
	return x, nil
}

func (s *MemoryStore) ListSamples() []*model.Sample {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.Sample, 0, len(s.samples))
	for _, x := range s.samples {
		list = append(list, x)
	}
	return list
}

func (s *MemoryStore) DeleteSample(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.samples[id]; !ok {
		return ErrNotFound
	}
	delete(s.samples, id)
	return nil
}
