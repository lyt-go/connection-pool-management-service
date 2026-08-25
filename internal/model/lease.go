// Lease 领域模型（租借记录）。
package model

import (
	"strings"
	"time"
)

const (
	LeaseStatusActive   = "active"
	LeaseStatusReturned = "returned"
)

type Lease struct {
	ID           string    `json:"id"`
	PoolID       string    `json:"pool_id"`
	ConnectionID string    `json:"connection_id"`
	ClientID     string    `json:"client_id"`
	BorrowedAt   int64     `json:"borrowed_at"`
	ReturnedAt   int64     `json:"returned_at"`
	Status       string    `json:"status"`
	CreatedAt    time.Time `json:"created_at"`
}

func (x *Lease) Validate() error {
	x.PoolID = strings.TrimSpace(x.PoolID)
	if x.PoolID == "" {
		return NewValidationError("pool_id", "连接池 ID 不能为空")
	}
	x.ConnectionID = strings.TrimSpace(x.ConnectionID)
	if x.ConnectionID == "" {
		return NewValidationError("connection_id", "连接 ID 不能为空")
	}
	x.ClientID = strings.TrimSpace(x.ClientID)
	if x.ClientID == "" {
		return NewValidationError("client_id", "客户端 ID 不能为空")
	}
	if x.Status == "" {
		x.Status = LeaseStatusActive
	}
	if !LeaseValidStatus(x.Status) {
		return NewValidationError("status", "状态不合法")
	}
	return nil
}

func LeaseValidStatus(s string) bool {
	switch s {
	case LeaseStatusActive, LeaseStatusReturned:
		return true
	default:
		return false
	}
}

var leaseTransitions = map[string]map[string]bool{
	LeaseStatusActive: {LeaseStatusReturned: true},
}

func LeaseCanTransition(from, to string) bool {
	if m, ok := leaseTransitions[from]; ok {
		return m[to]
	}
	return false
}

type LeaseFilter struct {
	PoolID string
	Status string
}

func (f LeaseFilter) Match(x *Lease) bool {
	if f.PoolID != "" && x.PoolID != f.PoolID {
		return false
	}
	if f.Status != "" && x.Status != f.Status {
		return false
	}
	return true
}
