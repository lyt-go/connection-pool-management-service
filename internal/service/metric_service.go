package service

import (
	"sort"
	"time"

	"connectionpool/internal/model"
	"connectionpool/pkg/idgen"
)

func (s *Service) CreateMetric(input model.Metric) (*model.Metric, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}
	if _, err := s.store.GetPool(input.PoolID); err != nil {
		return nil, model.NewValidationError("pool_id", "关联的连接池不存在")
	}
	now := time.Now()
	input.ID = idgen.Hex()
	input.CreatedAt = now
	if input.RecordedAt == 0 {
		input.RecordedAt = now.UnixMilli()
	}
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
		return matched[i].RecordedAt > matched[j].RecordedAt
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

func (s *Service) DeleteMetric(id string) error {
	return s.store.DeleteMetric(id)
}
