package service

import (
	"sort"
	"time"

	"connectionpool/internal/model"
	"connectionpool/pkg/idgen"
)

func (s *Service) CreateLease(input model.Lease) (*model.Lease, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}
	if _, err := s.store.GetPool(input.PoolID); err != nil {
		return nil, model.NewValidationError("pool_id", "关联的连接池不存在")
	}
	conn, err := s.store.GetConnection(input.ConnectionID)
	if err != nil {
		return nil, model.NewValidationError("connection_id", "关联的连接不存在")
	}
	// 租借只能使用所属连接池里的连接，禁止跨池引用。
	if conn.PoolID != input.PoolID {
		return nil, model.NewValidationError("connection_id", "连接不属于该连接池")
	}
	now := time.Now()
	input.ID = idgen.Hex()
	input.CreatedAt = now
	if input.BorrowedAt == 0 {
		input.BorrowedAt = now.UnixMilli()
	}
	if err := s.store.CreateLease(&input); err != nil {
		return nil, err
	}
	return &input, nil
}

func (s *Service) GetLease(id string) (*model.Lease, error) {
	return s.store.GetLease(id)
}

func (s *Service) ListLeases(filter model.LeaseFilter, page, size int) ([]*model.Lease, int, error) {
	all := s.store.ListLeases()
	matched := make([]*model.Lease, 0, len(all))
	for _, x := range all {
		if filter.Match(x) {
			matched = append(matched, x)
		}
	}
	sort.Slice(matched, func(i, j int) bool {
		return matched[i].BorrowedAt > matched[j].BorrowedAt
	})
	total := len(matched)
	start := (page - 1) * size
	if start >= total {
		return []*model.Lease{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

func (s *Service) DeleteLease(id string) error {
	return s.store.DeleteLease(id)
}

func (s *Service) ReturnLease(id string) (*model.Lease, error) {
	exist, err := s.store.GetLease(id)
	if err != nil {
		return nil, err
	}
	if !model.LeaseCanTransition(exist.Status, model.LeaseStatusReturned) {
		return nil, model.NewValidationError("status", "不允许从 "+exist.Status+" 流转到 "+model.LeaseStatusReturned)
	}
	exist.Status = model.LeaseStatusReturned
	exist.ReturnedAt = time.Now().UnixMilli()
	if err := s.store.UpdateLease(exist); err != nil {
		return nil, err
	}
	return exist, nil
}
