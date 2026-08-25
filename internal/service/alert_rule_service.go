package service

import (
	"sort"
	"time"

	"metriccollector/internal/model"
	"metriccollector/pkg/idgen"
)

func (s *Service) CreateAlertRule(input model.AlertRule) (*model.AlertRule, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}
	if _, err := s.store.GetAlertRuleByName(input.Name); err == nil {
		return nil, model.NewValidationError("name", "已存在")
	}
	now := time.Now()
	input.ID = idgen.Hex()
	input.CreatedAt = now
	input.UpdatedAt = now
	if err := s.store.CreateAlertRule(&input); err != nil {
		return nil, err
	}
	return &input, nil
}

func (s *Service) GetAlertRule(id string) (*model.AlertRule, error) {
	return s.store.GetAlertRule(id)
}

func (s *Service) ListAlertRules(filter model.AlertRuleFilter, page, size int) ([]*model.AlertRule, int, error) {
	all := s.store.ListAlertRules()
	matched := make([]*model.AlertRule, 0, len(all))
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
		return []*model.AlertRule{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

func (s *Service) UpdateAlertRule(id string, input model.AlertRule) (*model.AlertRule, error) {
	exist, err := s.store.GetAlertRule(id)
	if err != nil {
		return nil, err
	}
	exist.Name = input.Name
	exist.MetricID = input.MetricID
	exist.Condition = input.Condition
	exist.Threshold = input.Threshold
	exist.Severity = input.Severity
	if err := exist.Validate(); err != nil {
		return nil, err
	}
	exist.UpdatedAt = time.Now()
	if err := s.store.UpdateAlertRule(exist); err != nil {
		return nil, err
	}
	return exist, nil
}

func (s *Service) DeleteAlertRule(id string) error {
	return s.store.DeleteAlertRule(id)
}

func (s *Service) TransitionAlertRule(id, target string) (*model.AlertRule, error) {
	if !model.AlertRuleValidStatus(target) {
		return nil, model.NewValidationError("status", "目标状态不合法")
	}
	exist, err := s.store.GetAlertRule(id)
	if err != nil {
		return nil, err
	}
	if !model.AlertRuleCanTransition(exist.Status, target) {
		return nil, model.NewValidationError("status", "不允许从 "+exist.Status+" 流转到 "+target)
	}
	exist.Status = target
	exist.UpdatedAt = time.Now()
	if err := s.store.UpdateAlertRule(exist); err != nil {
		return nil, err
	}
	return exist, nil
}
