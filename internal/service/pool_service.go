package service

import (
	"sort"
	"time"

	"connectionpool/internal/model"
	"connectionpool/pkg/idgen"
)

func (s *Service) CreatePool(input model.Pool) (*model.Pool, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}
	if _, err := s.store.GetPoolByName(input.Name); err == nil {
		return nil, model.NewValidationError("name", "已存在")
	}
	now := time.Now()
	input.ID = idgen.Hex()
	input.CreatedAt = now
	input.UpdatedAt = now
	if err := s.store.CreatePool(&input); err != nil {
		return nil, err
	}
	return &input, nil
}

func (s *Service) GetPool(id string) (*model.Pool, error) {
	return s.store.GetPool(id)
}

func (s *Service) ListPools(filter model.PoolFilter, page, size int) ([]*model.Pool, int, error) {
	all := s.store.ListPools()
	matched := make([]*model.Pool, 0, len(all))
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
		return []*model.Pool{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

func (s *Service) UpdatePool(id string, input model.Pool) (*model.Pool, error) {
	exist, err := s.store.GetPool(id)
	if err != nil {
		return nil, err
	}
	exist.Name = input.Name
	exist.Description = input.Description
	exist.MaxSize = input.MaxSize
	exist.MinSize = input.MinSize
	exist.IdleTimeout = input.IdleTimeout
	exist.MaxLifetime = input.MaxLifetime
	if err := exist.Validate(); err != nil {
		return nil, err
	}
	exist.UpdatedAt = time.Now()
	if err := s.store.UpdatePool(exist); err != nil {
		return nil, err
	}
	return exist, nil
}

func (s *Service) DeletePool(id string) error {
	return s.store.DeletePool(id)
}

func (s *Service) TransitionPool(id, target string) (*model.Pool, error) {
	if !model.PoolValidStatus(target) {
		return nil, model.NewValidationError("status", "目标状态不合法")
	}
	exist, err := s.store.GetPool(id)
	if err != nil {
		return nil, err
	}
	if !model.PoolCanTransition(exist.Status, target) {
		return nil, model.NewValidationError("status", "不允许从 "+exist.Status+" 流转到 "+target)
	}
	exist.Status = target
	exist.UpdatedAt = time.Now()
	if err := s.store.UpdatePool(exist); err != nil {
		return nil, err
	}
	return exist, nil
}
