// Connection 领域模型（连接）。
package model

import (
	"strings"
	"time"
)

const (
	ConnStateIdle   = "idle"
	ConnStateActive = "active"
	ConnStateClosed = "closed"
)

type Connection struct {
	ID        string    `json:"id"`
	PoolID    string    `json:"pool_id"`
	Host      string    `json:"host"`
	Port      int       `json:"port"`
	State     string    `json:"state"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (x *Connection) Validate() error {
	x.PoolID = strings.TrimSpace(x.PoolID)
	if x.PoolID == "" {
		return NewValidationError("pool_id", "连接池 ID 不能为空")
	}
	x.Host = strings.TrimSpace(x.Host)
	if x.Host == "" {
		return NewValidationError("host", "主机不能为空")
	}
	if x.Port <= 0 {
		return NewValidationError("port", "端口必须为正数")
	}
	if x.State == "" {
		x.State = ConnStateIdle
	}
	if !ConnectionValidState(x.State) {
		return NewValidationError("state", "状态不合法")
	}
	return nil
}

func ConnectionValidState(s string) bool {
	switch s {
	case ConnStateIdle, ConnStateActive, ConnStateClosed:
		return true
	default:
		return false
	}
}

var connectionTransitions = map[string]map[string]bool{
	ConnStateIdle:   {ConnStateActive: true, ConnStateClosed: true},
	ConnStateActive: {ConnStateIdle: true, ConnStateClosed: true},
	ConnStateClosed: {ConnStateIdle: true},
}

func ConnectionCanTransition(from, to string) bool {
	if m, ok := connectionTransitions[from]; ok {
		return m[to]
	}
	return false
}

type ConnectionFilter struct {
	PoolID string
	State  string
}

func (f ConnectionFilter) Match(x *Connection) bool {
	if f.PoolID != "" && x.PoolID != f.PoolID {
		return false
	}
	if f.State != "" && x.State != f.State {
		return false
	}
	return true
}
