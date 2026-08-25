package store

import (
	"connectionpool/internal/model"
)

func (s *MemoryStore) CreateLease(x *model.Lease) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.leases[x.ID] = x
	return nil
}

func (s *MemoryStore) GetLease(id string) (*model.Lease, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	x, ok := s.leases[id]
	if !ok {
		return nil, ErrNotFound
	}
	return x, nil
}

func (s *MemoryStore) ListLeases() []*model.Lease {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.Lease, 0, len(s.leases))
	for _, x := range s.leases {
		list = append(list, x)
	}
	return list
}

func (s *MemoryStore) UpdateLease(x *model.Lease) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.leases[x.ID]; !ok {
		return ErrNotFound
	}
	s.leases[x.ID] = x
	return nil
}

func (s *MemoryStore) DeleteLease(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.leases[id]; !ok {
		return ErrNotFound
	}
	delete(s.leases, id)
	return nil
}
