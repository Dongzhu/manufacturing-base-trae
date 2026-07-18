# 02 监控

## 1. 指标体系

### 1.1 主机

| 指标 | 阈值 |
|------|------|
| CPU | warn > 70%, alert > 85% |
| 内存 | warn > 75%, alert > 90% |
| 磁盘 | warn > 75%, alert > 90% |
| 网络 | 出入向流量,丢包率 |

### 1.2 Go 服务

| 指标 | 来源 |
|------|------|
| QPS | prometheus middleware |
| P50 / P95 / P99 延迟 | 同上 |
| 错误率 (5xx / 总) | 同上 |
| Goroutine 数 | `runtime.NumGoroutine` |
| GC 暂停时间 | `go_gc_duration_seconds` |
| DB 连接池 | GORM stats |

### 1.3 MySQL

| 指标 | 阈值 |
|------|------|
| QPS / TPS | |
| 慢查询 (> 1s) | alert > 10/min |
| 主从延迟 | alert > 5s |
| 连接数 | warn > 70% max |
| InnoDB Buffer Pool 命中率 | < 99% 警告 |
| 死锁 | alert > 0/小时 |

### 1.4 Redis

| 指标 | 阈值 |
|------|------|
| 命中率 | < 90% 警告 |
| 连接数 | warn > 70% |
| 内存使用 | warn > 75% |

### 1.5 业务

| 指标 | 来源 |
|------|------|
| 报告生成成功率 | 业务日志 |
| Binding 命中率 | `match_source` 分布 |
| 模板渲染 P99 | prometheus |
| Python 渲染队列深度 | (规划) |

## 2. Prometheus 抓取

`prometheus.yml`:

```yaml
scrape_configs:
  - job_name: 'mfg-go'
    static_configs:
      - targets: ['api01:8080', 'api02:8080']
    metrics_path: /metrics
  - job_name: 'mfg-python'
    static_configs:
      - targets: ['api01:8083', 'api02:8083']
  - job_name: 'node'
    static_configs:
      - targets: ['api01:9100', 'api02:9100', 'db-master:9100', ...]
  - job_name: 'mysqld'
    static_configs:
      - targets: ['db-master:9104']
```

Go 服务用 `prometheus/client_golang`,默认路径 `/metrics`。

## 3. Grafana 面板

| 面板 | 内容 |
|------|------|
| Overview | QPS / 错误率 / P99 / 在线用户 |
| Go Runtime | Goroutine / GC / 内存 |
| MySQL | QPS / 慢查询 / 主从延迟 / Buffer Pool |
| Redis | 命中率 / 内存 / 连接 |
| Business | 报告生成量 / 命中率 / 模板 TOP10 |

## 4. 告警规则 (alertmanager)

```yaml
groups:
- name: mfg
  rules:
  - alert: GoHighErrorRate
    expr: sum(rate(http_requests_total{code=~"5.."}[5m])) / sum(rate(http_requests_total[5m])) > 0.05
    for: 5m
    labels: { severity: critical }
    annotations: { summary: "Go 5xx > 5%" }

  - alert: GoP99High
    expr: histogram_quantile(0.99, sum(rate(http_request_duration_seconds_bucket[5m])) by (le)) > 2
    for: 10m
    labels: { severity: warning }

  - alert: MySQLSlaveLag
    expr: mysql_slave_status_seconds_behind_master > 10
    for: 5m
    labels: { severity: critical }

  - alert: DiskSpaceLow
    expr: (node_filesystem_avail_bytes{mountpoint="/"} / node_filesystem_size_bytes) < 0.1
    for: 5m
    labels: { severity: critical }
```

## 5. 告警通道

- 严重: 钉钉 + 电话 (7×24 一线)
- 警告: 钉钉 + 邮件
- 信息: 邮件

## 6. 业务监控 (自定义)

`/api/v1/admin/stats/templates` 提供:

- 模板总数 / 各状态分布
- 7 日渲染量 / 成功率
- 命中来源分布 (binding/default/none)
- TOP 模板

## 7. 健康检查

- Liveness: `GET /healthz` (返回 ok 即进程存活)
- Readiness: `GET /readyz` (db/redis/minio/python 全部 ok)
- K8s 用: 端口 8080, 路径 `/healthz` 和 `/readyz`
