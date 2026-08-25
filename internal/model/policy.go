// Policy 领域模型（池配置策略）。
package model

import (
	"strings"
	"time"
)

const (
	PolicyStatusEnabled  = "enabled"
	PolicyStatusDisabled = "disabled"
)

type Policy struct {
	ID               string    `json:"id"`
	Name             string    `json:"name"`
	Description      string    `json:"description"`
	MaxRetries       int       `json:"max_retries"`
	BackoffMs        int       `json:"backoff_ms"`
	EvictionInterval int       `json:"eviction_interval"`
	Status           string    `json:"status"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
}

func (x *Policy) Validate() error {
	x.Name = strings.TrimSpace(x.Name)
	if x.Name == "" {
		return NewValidationError("name", "名称不能为空")
	}
	x.Description = strings.TrimSpace(x.Description)
	if x.MaxRetries < 0 {
		return NewValidationError("max_retries", "最大重试次数不能为负数")
	}
	if x.BackoffMs < 0 {
		return NewValidationError("backoff_ms", "退避毫秒数不能为负数")
	}
	if x.EvictionInterval <= 0 {
		return NewValidationError("eviction_interval", "驱逐间隔必须为正数")
	}
	if x.Status == "" {
		x.Status = PolicyStatusEnabled
	}
	if !PolicyValidStatus(x.Status) {
		return NewValidationError("status", "状态不合法")
	}
	return nil
}

func PolicyValidStatus(s string) bool {
	switch s {
	case PolicyStatusEnabled, PolicyStatusDisabled:
		return true
	default:
		return false
	}
}

var policyTransitions = map[string]map[string]bool{
	PolicyStatusEnabled:  {PolicyStatusDisabled: true},
	PolicyStatusDisabled: {PolicyStatusEnabled: true},
}

func PolicyCanTransition(from, to string) bool {
	if m, ok := policyTransitions[from]; ok {
		return m[to]
	}
	return false
}

type PolicyFilter struct {
	Status  string
	Keyword string
}

func (f PolicyFilter) Match(x *Policy) bool {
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
