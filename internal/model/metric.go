// Metric 领域模型（监控指标）。
package model

import (
	"strings"
	"time"
)

type Metric struct {
	ID          string    `json:"id"`
	PoolID      string    `json:"pool_id"`
	ActiveCount int       `json:"active_count"`
	IdleCount   int       `json:"idle_count"`
	WaitCount   int       `json:"wait_count"`
	AvgWaitMs   int64     `json:"avg_wait_ms"`
	RecordedAt  int64     `json:"recorded_at"`
	CreatedAt   time.Time `json:"created_at"`
}

func (x *Metric) Validate() error {
	x.PoolID = strings.TrimSpace(x.PoolID)
	if x.PoolID == "" {
		return NewValidationError("pool_id", "连接池 ID 不能为空")
	}
	if x.ActiveCount < 0 {
		return NewValidationError("active_count", "活跃连接数不能为负数")
	}
	if x.IdleCount < 0 {
		return NewValidationError("idle_count", "空闲连接数不能为负数")
	}
	if x.WaitCount < 0 {
		return NewValidationError("wait_count", "等待数不能为负数")
	}
	if x.AvgWaitMs < 0 {
		return NewValidationError("avg_wait_ms", "平均等待毫秒不能为负数")
	}
	return nil
}

type MetricFilter struct {
	PoolID string
}

func (f MetricFilter) Match(x *Metric) bool {
	if f.PoolID != "" && x.PoolID != f.PoolID {
		return false
	}
	return true
}
