// Pool 领域模型（连接池）。
package model

import (
	"strings"
	"time"
)

const (
	PoolStatusActive   = "active"
	PoolStatusDraining = "draining"
	PoolStatusClosed   = "closed"
)

type Pool struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	MaxSize     int       `json:"max_size"`
	MinSize     int       `json:"min_size"`
	IdleTimeout int       `json:"idle_timeout"`
	MaxLifetime int       `json:"max_lifetime"`
	Status      string    `json:"status"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

func (x *Pool) Validate() error {
	x.Name = strings.TrimSpace(x.Name)
	if x.Name == "" {
		return NewValidationError("name", "名称不能为空")
	}
	x.Description = strings.TrimSpace(x.Description)
	if x.MaxSize <= 0 {
		return NewValidationError("max_size", "最大连接数必须为正数")
	}
	if x.MinSize < 0 {
		return NewValidationError("min_size", "最小连接数不能为负数")
	}
	if x.MinSize > x.MaxSize {
		return NewValidationError("min_size", "最小连接数不能大于最大连接数")
	}
	if x.IdleTimeout < 0 {
		return NewValidationError("idle_timeout", "空闲超时不能为负数")
	}
	if x.MaxLifetime < 0 {
		return NewValidationError("max_lifetime", "最大存活时间不能为负数")
	}
	if x.Status == "" {
		x.Status = PoolStatusActive
	}
	if !PoolValidStatus(x.Status) {
		return NewValidationError("status", "状态不合法")
	}
	return nil
}

func PoolValidStatus(s string) bool {
	switch s {
	case PoolStatusActive, PoolStatusDraining, PoolStatusClosed:
		return true
	default:
		return false
	}
}

var poolTransitions = map[string]map[string]bool{
	PoolStatusActive:   {PoolStatusDraining: true, PoolStatusClosed: true},
	PoolStatusDraining: {PoolStatusActive: true, PoolStatusClosed: true},
	PoolStatusClosed:   {PoolStatusActive: true},
}

func PoolCanTransition(from, to string) bool {
	if m, ok := poolTransitions[from]; ok {
		return m[to]
	}
	return false
}

type PoolFilter struct {
	Status  string
	Keyword string
}

func (f PoolFilter) Match(x *Pool) bool {
	if f.Status != "" && x.Status != f.Status {
		return false
	}
	if f.Keyword != "" {
		k := strings.ToLower(strings.TrimSpace(f.Keyword))
		if k != "" && !strings.Contains(strings.ToLower(x.Name), k) &&
			!strings.Contains(strings.ToLower(x.Description), k) {
			return false
		}
	}
	return true
}
