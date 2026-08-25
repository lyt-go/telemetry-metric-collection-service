package service

import (
	"sort"
	"time"

	"metriccollector/internal/model"
	"metriccollector/pkg/idgen"
)

func (s *Service) CreateMetric(input model.Metric) (*model.Metric, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}
	if _, err := s.store.GetMetricByName(input.Name); err == nil {
		return nil, model.NewValidationError("name", "已存在")
	}
	now := time.Now()
	input.ID = idgen.Hex()
	input.CreatedAt = now
	input.UpdatedAt = now
	if err := s.store.CreateMetric(&input); err != nil {
		return nil, err
	}
	return &input, nil
}

func (s *Service) GetMetric(id string) (*model.Metric, error) {
	return s.store.GetMetric(id)
}

func (s *Service) ListMetrics(filter model.MetricFilter, page, size int) ([]*model.Metric, int, error) {
	all := s.store.ListMetrics()
	matched := make([]*model.Metric, 0, len(all))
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
		return []*model.Metric{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

func (s *Service) UpdateMetric(id string, input model.Metric) (*model.Metric, error) {
	exist, err := s.store.GetMetric(id)
	if err != nil {
		return nil, err
	}
	exist.Name = input.Name
	exist.Type = input.Type
	exist.Unit = input.Unit
	exist.Description = input.Description
	exist.Labels = input.Labels
	if err := exist.Validate(); err != nil {
		return nil, err
	}
	exist.UpdatedAt = time.Now()
	if err := s.store.UpdateMetric(exist); err != nil {
		return nil, err
	}
	return exist, nil
}

func (s *Service) DeleteMetric(id string) error {
	return s.store.DeleteMetric(id)
}

func (s *Service) TransitionMetric(id, target string) (*model.Metric, error) {
	if !model.MetricValidStatus(target) {
		return nil, model.NewValidationError("status", "目标状态不合法")
	}
	exist, err := s.store.GetMetric(id)
	if err != nil {
		return nil, err
	}
	if !model.MetricCanTransition(exist.Status, target) {
		return nil, model.NewValidationError("status", "不允许从 "+exist.Status+" 流转到 "+target)
	}
	exist.Status = target
	exist.UpdatedAt = time.Now()
	if err := s.store.UpdateMetric(exist); err != nil {
		return nil, err
	}
	return exist, nil
}
