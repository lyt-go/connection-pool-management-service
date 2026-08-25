package service

import (
	"testing"

	"connectionpool/internal/model"
)

func TestLeaseRejectsConnectionFromAnotherPool(t *testing.T) {
	s := newEvaluatorService()
	poolA, err := s.CreatePool(model.Pool{Name: "pool-a", MaxSize: 5, MinSize: 1})
	if err != nil {
		t.Fatalf("create pool a: %v", err)
	}
	poolB, err := s.CreatePool(model.Pool{Name: "pool-b", MaxSize: 5, MinSize: 1})
	if err != nil {
		t.Fatalf("create pool b: %v", err)
	}
	conn, err := s.CreateConnection(model.Connection{PoolID: poolA.ID, Host: "127.0.0.1", Port: 5432})
	if err != nil {
		t.Fatalf("create connection: %v", err)
	}
	if _, err := s.CreateLease(model.Lease{PoolID: poolB.ID, ConnectionID: conn.ID, ClientID: "client-b"}); err == nil {
		t.Fatal("lease accepted a connection owned by another pool")
	}
}
