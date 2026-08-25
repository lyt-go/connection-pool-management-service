package service

import (
	"testing"

	"connectionpool/internal/model"
)

func TestAlertView(t *testing.T) {
	s := newEvaluatorService()
	p, _ := s.CreatePool(model.Pool{Name: "alert-view", MaxSize: 5, MinSize: 1})
	a, err := s.CreateAlert(model.Alert{PoolID: p.ID, Severity: model.AlertSeverityHigh, Message: "queue is full"})
	if err != nil {
		t.Fatalf("create alert: %v", err)
	}
	items, _, err := s.ListAlerts(model.AlertFilter{}, 1, 10)
	if err != nil || len(items) != 1 {
		t.Fatalf("list alerts: len=%d err=%v", len(items), err)
	}
	items[0].Message = "caller-mutated"
	got, err := s.GetAlert(a.ID)
	if err != nil {
		t.Fatalf("get alert: %v", err)
	}
	if got.Message != "queue is full" {
		t.Fatalf("alert list exposed stored state: %q", got.Message)
	}
}
