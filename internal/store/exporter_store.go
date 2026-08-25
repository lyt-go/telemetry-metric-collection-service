package store

import (
	"metriccollector/internal/model"
)

func (s *MemoryStore) CreateExporter(x *model.Exporter) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, exist := range s.exporters {
		if exist.Name == x.Name {
			return ErrConflict
		}
	}
	s.exporters[x.ID] = x
	return nil
}

func (s *MemoryStore) GetExporter(id string) (*model.Exporter, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	x, ok := s.exporters[id]
	if !ok {
		return nil, ErrNotFound
	}
	return x, nil
}

func (s *MemoryStore) GetExporterByName(v string) (*model.Exporter, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, x := range s.exporters {
		if x.Name == v {
			return x, nil
		}
	}
	return nil, ErrNotFound
}

func (s *MemoryStore) ListExporters() []*model.Exporter {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.Exporter, 0, len(s.exporters))
	for _, x := range s.exporters {
		list = append(list, x)
	}
	return list
}

func (s *MemoryStore) UpdateExporter(x *model.Exporter) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.exporters[x.ID]; !ok {
		return ErrNotFound
	}
	for _, exist := range s.exporters {
		if exist.ID != x.ID && exist.Name == x.Name {
			return ErrConflict
		}
	}
	s.exporters[x.ID] = x
	return nil
}

func (s *MemoryStore) DeleteExporter(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.exporters[id]; !ok {
		return ErrNotFound
	}
	delete(s.exporters, id)
	return nil
}
