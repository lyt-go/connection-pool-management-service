package store

import (
	"connectionpool/internal/model"
)

// cloneAlert 返回 x 的副本。存储在对外返回与写入时都使用副本，
// 使调用方对返回值的修改不会回写并污染存储内部状态。
func cloneAlert(x *model.Alert) *model.Alert {
	if x == nil {
		return nil
	}
	c := *x
	return &c
}

func (s *MemoryStore) CreateAlert(x *model.Alert) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.alerts[x.ID] = cloneAlert(x)
	return nil
}

func (s *MemoryStore) GetAlert(id string) (*model.Alert, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	x, ok := s.alerts[id]
	if !ok {
		return nil, ErrNotFound
	}
	return cloneAlert(x), nil
}

func (s *MemoryStore) ListAlerts() []*model.Alert {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.Alert, 0, len(s.alerts))
	for _, x := range s.alerts {
		list = append(list, cloneAlert(x))
	}
	return list
}

func (s *MemoryStore) UpdateAlert(x *model.Alert) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.alerts[x.ID]; !ok {
		return ErrNotFound
	}
	s.alerts[x.ID] = cloneAlert(x)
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
