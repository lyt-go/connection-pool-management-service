package service

import (
	"sort"
	"time"

	"connectionpool/internal/model"
	"connectionpool/pkg/idgen"
)

func (s *Service) CreateConnection(input model.Connection) (*model.Connection, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}
	if _, err := s.store.GetPool(input.PoolID); err != nil {
		return nil, model.NewValidationError("pool_id", "关联的连接池不存在")
	}
	now := time.Now()
	input.ID = idgen.Hex()
	input.CreatedAt = now
	input.UpdatedAt = now
	if err := s.store.CreateConnection(&input); err != nil {
		return nil, err
	}
	return &input, nil
}

func (s *Service) GetConnection(id string) (*model.Connection, error) {
	return s.store.GetConnection(id)
}

func (s *Service) ListConnections(filter model.ConnectionFilter, page, size int) ([]*model.Connection, int, error) {
	all := s.store.ListConnections()
	matched := make([]*model.Connection, 0, len(all))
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
		return []*model.Connection{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

func (s *Service) UpdateConnection(id string, input model.Connection) (*model.Connection, error) {
	exist, err := s.store.GetConnection(id)
	if err != nil {
		return nil, err
	}
	exist.Host = input.Host
	exist.Port = input.Port
	if err := exist.Validate(); err != nil {
		return nil, err
	}
	exist.UpdatedAt = time.Now()
	if err := s.store.UpdateConnection(exist); err != nil {
		return nil, err
	}
	return exist, nil
}

func (s *Service) DeleteConnection(id string) error {
	return s.store.DeleteConnection(id)
}

func (s *Service) TransitionConnection(id, target string) (*model.Connection, error) {
	if !model.ConnectionValidState(target) {
		return nil, model.NewValidationError("state", "目标状态不合法")
	}
	exist, err := s.store.GetConnection(id)
	if err != nil {
		return nil, err
	}
	if !model.ConnectionCanTransition(exist.State, target) {
		return nil, model.NewValidationError("state", "不允许从 "+exist.State+" 流转到 "+target)
	}
	exist.State = target
	exist.UpdatedAt = time.Now()
	if err := s.store.UpdateConnection(exist); err != nil {
		return nil, err
	}
	return exist, nil
}
