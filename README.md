# 连接池管理

纯 Go 标准库（`net/http`）实现的后端服务，零第三方依赖，标准分层（cmd/internal/pkg），开箱即跑。

## 运行

```bash
cd origin
go run ./cmd/server
# 默认监听 :8080，可用 PORT/ADDR/MAX_PAGE_SIZE 环境变量覆盖
```

## 业务实体

Pool（连接池）、Policy（池配置策略）、Connection（连接）、Lease（租借记录）、Metric（监控指标）、Alert（告警）

## API 一览

统一响应结构：`{"code":0,"message":"ok","data":...}`。

| 模块 | 接口 | 说明 |
|------|------|------|
| pools | POST /api/pools | 创建Pool |
| pools | GET /api/pools | 列表查询（分页+筛选） |
| pools | GET /api/pools/{id} | 详情 |
| pools | PUT /api/pools/{id} | 更新 |
| pools | DELETE /api/pools/{id} | 删除 |
| pools | PATCH /api/pools/{id}/status | 状态流转 |
| policies | POST /api/policies | 创建Policy |
| policies | GET /api/policies | 列表查询（分页+筛选） |
| policies | GET /api/policies/{id} | 详情 |
| policies | PUT /api/policies/{id} | 更新 |
| policies | DELETE /api/policies/{id} | 删除 |
| policies | PATCH /api/policies/{id}/status | 状态流转 |
| connections | POST /api/connections | 创建Connection |
| connections | GET /api/connections | 列表查询（分页+筛选） |
| connections | GET /api/connections/{id} | 详情 |
| connections | PUT /api/connections/{id} | 更新 |
| connections | DELETE /api/connections/{id} | 删除 |
| connections | PATCH /api/connections/{id}/state | 状态流转 |
| leases | POST /api/leases | 创建Lease |
| leases | GET /api/leases | 列表查询（分页+筛选） |
| leases | GET /api/leases/{id} | 详情 |
| leases | DELETE /api/leases/{id} | 删除 |
| leases | PATCH /api/leases/{id}/return | 归还连接 |
| metrics | POST /api/metrics | 创建Metric |
| metrics | GET /api/metrics | 列表查询（分页+筛选） |
| metrics | GET /api/metrics/{id} | 详情 |
| metrics | DELETE /api/metrics/{id} | 删除 |
| alerts | POST /api/alerts | 创建Alert |
| alerts | GET /api/alerts | 列表查询（分页+筛选） |
| alerts | GET /api/alerts/{id} | 详情 |
| alerts | DELETE /api/alerts/{id} | 删除 |
| alerts | PATCH /api/alerts/{id}/status | 状态流转 |
| stats | GET /api/stats/overview | 全局统计总览 |

## 说明

- 数据存储为内存实现，重启即清空。
- 时间类数值字段（idle_timeout/max_lifetime/eviction_interval）单位为秒；borrowed_at/returned_at/recorded_at 为 Unix 毫秒时间戳。
