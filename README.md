# 指标采集 Metrics 服务

纯 Go 标准库（`net/http`）实现的后端服务，零第三方依赖，标准分层（cmd/internal/pkg），开箱即跑。

## 运行

```bash
cd origin
go run ./cmd/server
# 默认监听 :8080，可用 PORT/ADDR/MAX_PAGE_SIZE 环境变量覆盖
```

## 业务实体

Metric（指标定义，登记 counter/gauge/histogram 三类指标）、Sample（时序采样点，挂靠指标）、Aggregation（聚合规则，按窗口与方法聚合采样）、AlertRule（告警规则，阈值触发分级告警）、Exporter（导出目标，周期性推送指标）、Collector（采集器，从来源拉取指标）

## API 一览

统一响应结构：`{"code":0,"message":"ok","data":...}`。

| 模块 | 接口 | 说明 |
|------|------|------|
| metrics | POST /api/metrics | 创建Metric |
| metrics | GET /api/metrics | 列表查询（分页+筛选） |
| metrics | GET /api/metrics/{id} | 详情 |
| metrics | PUT /api/metrics/{id} | 更新 |
| metrics | DELETE /api/metrics/{id} | 删除 |
| metrics | PATCH /api/metrics/{id}/status | 状态流转 |
| samples | POST /api/samples | 创建Sample |
| samples | GET /api/samples | 列表查询（分页+筛选） |
| samples | GET /api/samples/{id} | 详情 |
| samples | DELETE /api/samples/{id} | 删除 |
| aggregations | POST /api/aggregations | 创建Aggregation |
| aggregations | GET /api/aggregations | 列表查询（分页+筛选） |
| aggregations | GET /api/aggregations/{id} | 详情 |
| aggregations | PUT /api/aggregations/{id} | 更新 |
| aggregations | DELETE /api/aggregations/{id} | 删除 |
| aggregations | PATCH /api/aggregations/{id}/status | 状态流转 |
| alert-rules | POST /api/alert-rules | 创建AlertRule |
| alert-rules | GET /api/alert-rules | 列表查询（分页+筛选） |
| alert-rules | GET /api/alert-rules/{id} | 详情 |
| alert-rules | PUT /api/alert-rules/{id} | 更新 |
| alert-rules | DELETE /api/alert-rules/{id} | 删除 |
| alert-rules | PATCH /api/alert-rules/{id}/status | 状态流转 |
| exporters | POST /api/exporters | 创建Exporter |
| exporters | GET /api/exporters | 列表查询（分页+筛选） |
| exporters | GET /api/exporters/{id} | 详情 |
| exporters | PUT /api/exporters/{id} | 更新 |
| exporters | DELETE /api/exporters/{id} | 删除 |
| exporters | PATCH /api/exporters/{id}/status | 状态流转 |
| collectors | POST /api/collectors | 创建Collector |
| collectors | GET /api/collectors | 列表查询（分页+筛选） |
| collectors | GET /api/collectors/{id} | 详情 |
| collectors | PUT /api/collectors/{id} | 更新 |
| collectors | DELETE /api/collectors/{id} | 删除 |
| collectors | PATCH /api/collectors/{id}/status | 状态流转 |
| stats | GET /api/stats/overview | 全局统计总览 |

## 说明

- 数据存储为内存实现，重启即清空。
- 金额/时间等数值字段统一采用整数（分 / 秒 / 毫秒 / Unix 时间戳），避免浮点精度问题。
