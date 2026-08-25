package store

import (
	"connectionpool/internal/model"
)

func (s *MemoryStore) CreatePool(x *model.Pool) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, exist := range s.pools {
		if exist.Name == x.Name {
			return ErrConflict
		}
	}
	s.pools[x.ID] = x
	return nil
}

func (s *MemoryStore) GetPool(id string) (*model.Pool, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	x, ok := s.pools[id]
	if !ok {
		return nil, ErrNotFound
	}
	return x, nil
}

func (s *MemoryStore) GetPoolByName(v string) (*model.Pool, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, x := range s.pools {
		if x.Name == v {
			return x, nil
		}
	}
	return nil, ErrNotFound
}

func (s *MemoryStore) ListPools() []*model.Pool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.Pool, 0, len(s.pools))
	for _, x := range s.pools {
		// 复制后返回，确保列表为独立快照，调用方改动不会写回池配置。
		cp := *x
		list = append(list, &cp)
	}
	return list
}

func (s *MemoryStore) UpdatePool(x *model.Pool) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.pools[x.ID]; !ok {
		return ErrNotFound
	}
	for _, exist := range s.pools {
		if exist.ID != x.ID && exist.Name == x.Name {
			return ErrConflict
		}
	}
	s.pools[x.ID] = x
	return nil
}

func (s *MemoryStore) DeletePool(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.pools[id]; !ok {
		return ErrNotFound
	}
	delete(s.pools, id)
	return nil
}
