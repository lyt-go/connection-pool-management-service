// Alert 领域模型（告警）。
package model

import (
	"strings"
	"time"
)

const (
	AlertStatusPending  = "pending"
	AlertStatusResolved = "resolved"

	AlertSeverityLow    = "low"
	AlertSeverityMedium = "medium"
	AlertSeverityHigh   = "high"
)

type Alert struct {
	ID        string    `json:"id"`
	PoolID    string    `json:"pool_id"`
	Severity  string    `json:"severity"`
	Message   string    `json:"message"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (x *Alert) Validate() error {
	x.PoolID = strings.TrimSpace(x.PoolID)
	if x.PoolID == "" {
		return NewValidationError("pool_id", "连接池 ID 不能为空")
	}
	if x.Severity == "" {
		x.Severity = AlertSeverityLow
	}
	if !AlertValidSeverity(x.Severity) {
		return NewValidationError("severity", "告警级别不合法")
	}
	x.Message = strings.TrimSpace(x.Message)
	if x.Message == "" {
		return NewValidationError("message", "告警内容不能为空")
	}
	if x.Status == "" {
		x.Status = AlertStatusPending
	}
	if !AlertValidStatus(x.Status) {
		return NewValidationError("status", "状态不合法")
	}
	return nil
}

func AlertValidSeverity(s string) bool {
	switch s {
	case AlertSeverityLow, AlertSeverityMedium, AlertSeverityHigh:
		return true
	default:
		return false
	}
}

func AlertValidStatus(s string) bool {
	switch s {
	case AlertStatusPending, AlertStatusResolved:
		return true
	default:
		return false
	}
}

var alertTransitions = map[string]map[string]bool{
	AlertStatusPending: {AlertStatusResolved: true},
}

func AlertCanTransition(from, to string) bool {
	if m, ok := alertTransitions[from]; ok {
		return m[to]
	}
	return false
}

type AlertFilter struct {
	PoolID   string
	Severity string
	Status   string
}

func (f AlertFilter) Match(x *Alert) bool {
	if f.PoolID != "" && x.PoolID != f.PoolID {
		return false
	}
	if f.Severity != "" && x.Severity != f.Severity {
		return false
	}
	if f.Status != "" && x.Status != f.Status {
		return false
	}
	return true
}
