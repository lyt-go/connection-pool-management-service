package store

import (
	"connectionpool/internal/model"
)

func (s *MemoryStore) CreateConnection(x *model.Connection) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.connections[x.ID] = x
	return nil
}

func (s *MemoryStore) GetConnection(id string) (*model.Connection, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	x, ok := s.connections[id]
	if !ok {
		return nil, ErrNotFound
	}
	return x, nil
}

func (s *MemoryStore) ListConnections() []*model.Connection {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.Connection, 0, len(s.connections))
	for _, x := range s.connections {
		list = append(list, x)
	}
	return list
}

func (s *MemoryStore) UpdateConnection(x *model.Connection) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.connections[x.ID]; !ok {
		return ErrNotFound
	}
	s.connections[x.ID] = x
	return nil
}

func (s *MemoryStore) DeleteConnection(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.connections[id]; !ok {
		return ErrNotFound
	}
	delete(s.connections, id)
	return nil
}
