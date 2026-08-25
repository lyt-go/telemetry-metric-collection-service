package service

import (
	"sort"
	"time"

	"metriccollector/internal/model"
	"metriccollector/pkg/idgen"
)

func (s *Service) CreateAggregation(input model.Aggregation) (*model.Aggregation, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}
	if _, err := s.store.GetAggregationByName(input.Name); err == nil {
		return nil, model.NewValidationError("name", "已存在")
	}
	now := time.Now()
	input.ID = idgen.Hex()
	input.CreatedAt = now
	input.UpdatedAt = now
	if err := s.store.CreateAggregation(&input); err != nil {
		return nil, err
	}
	return &input, nil
}

func (s *Service) GetAggregation(id string) (*model.Aggregation, error) {
	return s.store.GetAggregation(id)
}

func (s *Service) ListAggregations(filter model.AggregationFilter, page, size int) ([]*model.Aggregation, int, error) {
	all := s.store.ListAggregations()
	matched := make([]*model.Aggregation, 0, len(all))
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
		return []*model.Aggregation{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

func (s *Service) UpdateAggregation(id string, input model.Aggregation) (*model.Aggregation, error) {
	exist, err := s.store.GetAggregation(id)
	if err != nil {
		return nil, err
	}
	exist.Name = input.Name
	exist.MetricID = input.MetricID
	exist.Window = input.Window
	exist.Method = input.Method
	if err := exist.Validate(); err != nil {
		return nil, err
	}
	exist.UpdatedAt = time.Now()
	if err := s.store.UpdateAggregation(exist); err != nil {
		return nil, err
	}
	return exist, nil
}

func (s *Service) DeleteAggregation(id string) error {
	return s.store.DeleteAggregation(id)
}

func (s *Service) TransitionAggregation(id, target string) (*model.Aggregation, error) {
	if !model.AggregationValidStatus(target) {
		return nil, model.NewValidationError("status", "目标状态不合法")
	}
	exist, err := s.store.GetAggregation(id)
	if err != nil {
		return nil, err
	}
	if !model.AggregationCanTransition(exist.Status, target) {
		return nil, model.NewValidationError("status", "不允许从 "+exist.Status+" 流转到 "+target)
	}
	exist.Status = target
	exist.UpdatedAt = time.Now()
	if err := s.store.UpdateAggregation(exist); err != nil {
		return nil, err
	}
	return exist, nil
}
