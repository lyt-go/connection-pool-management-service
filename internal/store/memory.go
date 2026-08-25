package store

import (
	"sync"

	"connectionpool/internal/model"
)

type MemoryStore struct {
	mu          sync.RWMutex
	pools       map[string]*model.Pool
	policies    map[string]*model.Policy
	connections map[string]*model.Connection
	leases      map[string]*model.Lease
	metrics     map[string]*model.Metric
	alerts      map[string]*model.Alert
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		pools:       make(map[string]*model.Pool),
		policies:    make(map[string]*model.Policy),
		connections: make(map[string]*model.Connection),
		leases:      make(map[string]*model.Lease),
		metrics:     make(map[string]*model.Metric),
		alerts:      make(map[string]*model.Alert),
	}
}

var _ Store = (*MemoryStore)(nil)
