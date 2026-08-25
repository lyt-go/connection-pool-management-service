package store

import (
	"connectionpool/internal/model"
)

func (s *MemoryStore) CreateAlert(x *model.Alert) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.alerts[x.ID] = x
	return nil
}

func (s *MemoryStore) GetAlert(id string) (*model.Alert, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	x, ok := s.alerts[id]
	if !ok {
		return nil, ErrNotFound
	}
	return x, nil
}

func (s *MemoryStore) ListAlerts() []*model.Alert {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.Alert, 0, len(s.alerts))
	for _, x := range s.alerts {
		list = append(list, x)
	}
	return list
}

func (s *MemoryStore) UpdateAlert(x *model.Alert) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.alerts[x.ID]; !ok {
		return ErrNotFound
	}
	s.alerts[x.ID] = x
	return nil
}

func (s *MemoryStore) DeleteAlert(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.alerts[id]; !ok {
		return ErrNotFound
	}
	delete(s.alerts, id)
	return nil
}
