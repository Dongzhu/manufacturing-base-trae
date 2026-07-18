# 08 日志聚合

## 1. 日志来源

| 来源 | 格式 | 路径 |
|------|------|------|
| Go 服务 | JSON | `/opt/mfg/logs/go.log`, `go.err` |
| Python 服务 | JSON | `/opt/mfg/logs/python.log` |
| Nginx access | combined | `/var/log/nginx/access.log` |
| Nginx error | error | `/var/log/nginx/error.log` |
| MySQL slow | text | `/var/lib/mysql/slow.log` |
| MySQL error | text | `/var/lib/mysql/mysql.err` |
| Redis | text | `/var/log/redis/redis.log` |
| MinIO | text | `/var/log/minio.log` |

## 2. 结构化日志 (Go)

```go
slog.Info("template rendered",
  "template_id", tpl.ID,
  "entity_type", entityType,
  "match_source", matchSource,
  "duration_ms", time.Since(start).Milliseconds(),
  "trace_id", traceID,
  "user", op,
)
```

输出 (JSON):

```json
{
  "time": "2026-06-21T10:30:00Z",
  "level": "INFO",
  "msg": "template rendered",
  "template_id": "t-1",
  "entity_type": "purchase.order",
  "match_source": "binding",
  "duration_ms": 145,
  "trace_id": "abc-123",
  "user": "U0001"
}
```

## 3. 采集

用 Filebeat → Logstash → Elasticsearch (或 Loki + Promtail + Grafana)。

`filebeat.yml`:

```yaml
filebeat.inputs:
  - type: log
    paths: [/opt/mfg/logs/*.log]
    json.keys_under_root: true
    json.add_error_key: true
    fields:
      app: mfg-go
  - type: log
    paths: [/opt/mfg/logs/python.log]
    fields:
      app: mfg-python

output.logstash:
  hosts: ["logstash:5044"]
```

## 4. 查询 (Kibana / Grafana)

常用查询:

```
# 5xx 错误
level: "ERROR" AND app: "mfg-go"

# 模板渲染慢
app: "mfg-go" AND msg: "template rendered" AND duration_ms: > 1000

# 某 trace_id
trace_id: "abc-123"
```

## 5. 保留

- 热: 7 天 (ES)
- 温: 30 天 (压缩)
- 冷: 1 年 (OSS)

## 6. 敏感信息

- 禁止记录: 密码、token、身份证、银行卡
- 字段级加密: 身份证 → `id_card_enc` (AES)
- 审计: `audit_logs` 单独表
