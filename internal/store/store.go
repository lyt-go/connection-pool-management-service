// Package store 定义数据访问接口与内存实现。
package store

import (
	"errors"

	"connectionpool/internal/model"
)

var (
	ErrNotFound = errors.New("记录不存在")
	ErrConflict = errors.New("记录已存在或状态冲突")
)

// Store 聚合全部实体的数据访问方法，便于测试时替换实现。
type Store interface {
	CreatePool(x *model.Pool) error
	GetPool(id string) (*model.Pool, error)
	GetPoolByName(v string) (*model.Pool, error)
	ListPools() []*model.Pool
	UpdatePool(x *model.Pool) error
	DeletePool(id string) error
	CreatePolicy(x *model.Policy) error
	GetPolicy(id string) (*model.Policy, error)
	GetPolicyByName(v string) (*model.Policy, error)
	ListPolicies() []*model.Policy
	UpdatePolicy(x *model.Policy) error
	DeletePolicy(id string) error
	CreateConnection(x *model.Connection) error
	GetConnection(id string) (*model.Connection, error)
	ListConnections() []*model.Connection
	UpdateConnection(x *model.Connection) error
	DeleteConnection(id string) error
	CreateLease(x *model.Lease) error
	GetLease(id string) (*model.Lease, error)
	ListLeases() []*model.Lease
	UpdateLease(x *model.Lease) error
	DeleteLease(id string) error
	CreateMetric(x *model.Metric) error
	GetMetric(id string) (*model.Metric, error)
	ListMetrics() []*model.Metric
	DeleteMetric(id string) error
	CreateAlert(x *model.Alert) error
	GetAlert(id string) (*model.Alert, error)
	ListAlerts() []*model.Alert
	UpdateAlert(x *model.Alert) error
	DeleteAlert(id string) error
}
