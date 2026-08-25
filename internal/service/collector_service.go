package service

import (
	"sort"
	"time"

	"metriccollector/internal/model"
	"metriccollector/pkg/idgen"
)

func (s *Service) CreateCollector(input model.Collector) (*model.Collector, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}
	if _, err := s.store.GetCollectorByName(input.Name); err == nil {
		return nil, model.NewValidationError("name", "已存在")
	}
	now := time.Now()
	input.ID = idgen.Hex()
	input.CreatedAt = now
	input.UpdatedAt = now
	if err := s.store.CreateCollector(&input); err != nil {
		return nil, err
	}
	return &input, nil
}

func (s *Service) GetCollector(id string) (*model.Collector, error) {
	return s.store.GetCollector(id)
}

func (s *Service) ListCollectors(filter model.CollectorFilter, page, size int) ([]*model.Collector, int, error) {
	all := s.store.ListCollectors()
	matched := make([]*model.Collector, 0, len(all))
	for _, x := range all {
		if filter.Match(x) {
			matched = append(matched, x)
		}
	}
	sort.Slice(matched, func(i, j int) bool {
		return matched[i].CreatedAt.After(matched[j].CreatedAt)
	})
	total := len(matched)
	start := (page - 1) * size
	if start >= total {
		return []*model.Collector{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

func (s *Service) UpdateCollector(id string, input model.Collector) (*model.Collector, error) {
	exist, err := s.store.GetCollector(id)
	if err != nil {
		return nil, err
	}
	exist.Name = input.Name
	exist.Source = input.Source
	exist.MetricIDs = input.MetricIDs
	exist.Schedule = input.Schedule
	exist.Timeout = input.Timeout
	if err := exist.Validate(); err != nil {
		return nil, err
	}
	exist.UpdatedAt = time.Now()
	if err := s.store.UpdateCollector(exist); err != nil {
		return nil, err
	}
	return exist, nil
}

func (s *Service) DeleteCollector(id string) error {
	return s.store.DeleteCollector(id)
}

func (s *Service) TransitionCollector(id, target string) (*model.Collector, error) {
	if !model.CollectorValidStatus(target) {
		return nil, model.NewValidationError("status", "目标状态不合法")
	}
	exist, err := s.store.GetCollector(id)
	if err != nil {
		return nil, err
	}
	if !model.CollectorCanTransition(exist.Status, target) {
		return nil, model.NewValidationError("status", "不允许从 "+exist.Status+" 流转到 "+target)
	}
	exist.Status = target
	exist.UpdatedAt = time.Now()
	if err := s.store.UpdateCollector(exist); err != nil {
		return nil, err
	}
	return exist, nil
}
