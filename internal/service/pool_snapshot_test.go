package service

import (
	"testing"

	"connectionpool/internal/model"
)

func TestPoolView(t *testing.T) {
	s := newEvaluatorService()
	p, err := s.CreatePool(model.Pool{Name: "pool-view", MaxSize: 5, MinSize: 1})
	if err != nil {
		t.Fatalf("create pool: %v", err)
	}
	items, _, err := s.ListPools(model.PoolFilter{}, 1, 10)
	if err != nil || len(items) != 1 {
		t.Fatalf("list pools: len=%d err=%v", len(items), err)
	}
	items[0].Name = "caller-mutated"
	got, err := s.GetPool(p.ID)
	if err != nil {
		t.Fatalf("get pool: %v", err)
	}
	if got.Name != "pool-view" {
		t.Fatalf("pool list exposed stored state: %q", got.Name)
	}
}
