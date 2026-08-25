package store

import (
	"connectionpool/internal/model"
)

func (s *MemoryStore) CreatePolicy(x *model.Policy) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, exist := range s.policies {
		if exist.Name == x.Name {
			return ErrConflict
		}
	}
	s.policies[x.ID] = x
	return nil
}

// GetPolicy 返回策略的副本，调用方修改返回值不会影响存储中的持久状态。
func (s *MemoryStore) GetPolicy(id string) (*model.Policy, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	x, ok := s.policies[id]
	if !ok {
		return nil, ErrNotFound
	}
	cp := *x
	return &cp, nil
}

// GetPolicyByName 返回策略的副本，调用方修改返回值不会影响存储中的持久状态。
func (s *MemoryStore) GetPolicyByName(v string) (*model.Policy, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, x := range s.policies {
		if x.Name == v {
			cp := *x
			return &cp, nil
		}
	}
	return nil, ErrNotFound
}

// ListPolicies 返回各策略的副本，调用方修改列表元素不会影响存储中的持久状态。
func (s *MemoryStore) ListPolicies() []*model.Policy {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.Policy, 0, len(s.policies))
	for _, x := range s.policies {
		cp := *x
		list = append(list, &cp)
	}
	return list
}

func (s *MemoryStore) UpdatePolicy(x *model.Policy) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.policies[x.ID]; !ok {
		return ErrNotFound
	}
	for _, exist := range s.policies {
		if exist.ID != x.ID && exist.Name == x.Name {
			return ErrConflict
		}
	}
	s.policies[x.ID] = x
	return nil
}

func (s *MemoryStore) DeletePolicy(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.policies[id]; !ok {
		return ErrNotFound
	}
	delete(s.policies, id)
	return nil
}
