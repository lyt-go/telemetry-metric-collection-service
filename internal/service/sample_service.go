package service

import (
	"sort"
	"time"

	"metriccollector/internal/model"
	"metriccollector/pkg/idgen"
)

func (s *Service) CreateSample(input model.Sample) (*model.Sample, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}
	now := time.Now()
	input.ID = idgen.Hex()
	input.CreatedAt = now
	input.UpdatedAt = now
	if err := s.store.CreateSample(&input); err != nil {
		return nil, err
	}
	return &input, nil
}

func (s *Service) GetSample(id string) (*model.Sample, error) {
	return s.store.GetSample(id)
}

func (s *Service) ListSamples(filter model.SampleFilter, page, size int) ([]*model.Sample, int, error) {
	all := s.store.ListSamples()
	matched := make([]*model.Sample, 0, len(all))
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
		return []*model.Sample{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

func (s *Service) DeleteSample(id string) error {
	return s.store.DeleteSample(id)
}
