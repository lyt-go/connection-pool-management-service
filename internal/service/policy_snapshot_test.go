package service

import (
	"testing"

	"connectionpool/internal/model"
)

func TestPolicyView(t *testing.T) {
	s := newEvaluatorService()
	p, err := s.CreatePolicy(model.Policy{Name: "policy-view", MaxRetries: 2, EvictionInterval: 30})
	if err != nil {
		t.Fatalf("create policy: %v", err)
	}
	items, _, err := s.ListPolicies(model.PolicyFilter{}, 1, 10)
	if err != nil || len(items) != 1 {
		t.Fatalf("list policies: len=%d err=%v", len(items), err)
	}
	items[0].Name = "caller-mutated"
	got, err := s.GetPolicy(p.ID)
	if err != nil {
		t.Fatalf("get policy: %v", err)
	}
	if got.Name != "policy-view" {
		t.Fatalf("policy list exposed stored state: %q", got.Name)
	}
}
