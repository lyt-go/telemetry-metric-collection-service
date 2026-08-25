package store

import (
	"metriccollector/internal/model"
)

func (s *MemoryStore) CreateAlertRule(x *model.AlertRule) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, exist := range s.alertRules {
		if exist.Name == x.Name {
			return ErrConflict
		}
	}
	s.alertRules[x.ID] = x
	return nil
}

func (s *MemoryStore) GetAlertRule(id string) (*model.AlertRule, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	x, ok := s.alertRules[id]
	if !ok {
		return nil, ErrNotFound
	}
	return x, nil
}

func (s *MemoryStore) GetAlertRuleByName(v string) (*model.AlertRule, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, x := range s.alertRules {
		if x.Name == v {
			return x, nil
		}
	}
	return nil, ErrNotFound
}

func (s *MemoryStore) ListAlertRules() []*model.AlertRule {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.AlertRule, 0, len(s.alertRules))
	for _, x := range s.alertRules {
		list = append(list, x)
	}
	return list
}

func (s *MemoryStore) UpdateAlertRule(x *model.AlertRule) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.alertRules[x.ID]; !ok {
		return ErrNotFound
	}
	for _, exist := range s.alertRules {
		if exist.ID != x.ID && exist.Name == x.Name {
			return ErrConflict
		}
	}
	s.alertRules[x.ID] = x
	return nil
}

func (s *MemoryStore) DeleteAlertRule(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.alertRules[id]; !ok {
		return ErrNotFound
	}
	delete(s.alertRules, id)
	return nil
}
