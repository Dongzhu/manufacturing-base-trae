# 04 故障排查

> 常见问题与处置

## 1. 服务无法启动

### 1.1 Go 启动失败

| 现象 | 原因 | 处置 |
|------|------|------|
| `panic: failed to connect to mysql` | MYSQL_DSN 错/网络 | 检查 .env, `mysql -h ... -e "select 1"` |
| `bind: address already in use` | 端口被占 | `lsof -i:8080`, kill 占用进程 |
| `JWT_SECRET is required` | .env 缺失 | 设置 JWT_SECRET |
| `migrate: file not found` | migration 路径 | 检查 working dir, 绝对路径 |

### 1.2 Python 启动失败

| 现象 | 处置 |
|------|------|
| `ModuleNotFoundError` | `pip install -r requirements.txt` |
| `WeasyPrint` 缺系统库 | `apt install libpango-1.0-0 libpangoft2-1.0-0` |
| 端口占用 | `lsof -i:8083` |

## 2. API 5xx

### 2.1 500 Internal Server Error

1. 看 `logs/go.err` 与 `logs/go.log`
2. 找 `trace_id`, 在日志中 grep
3. 常见:
   - `gorm.ErrInvalidSQL` → SQL 错误, 检查代码
   - `context deadline exceeded` → 上游慢, 增加超时或优化
   - `json: cannot unmarshal` → 请求体错误, 看请求日志

### 2.2 502 Bad Gateway

Nginx 拿不到 upstream 响应:

1. `systemctl status mfg-go` 看是否存活
2. `curl http://api01:8080/healthz` 直接试
3. 日志中找 panic 或 OOM

### 2.3 504 Gateway Timeout

upstream 慢:

1. 看 API P99 是否飙高
2. 慢查询 → `SHOW PROCESSLIST` + `EXPLAIN`
3. Python 渲染慢 → 检查 `/healthz` 中 python 部分

## 3. 数据库问题

### 3.1 连接耗尽

```
Error 1040: Too many connections
```

1. `SHOW STATUS LIKE 'Threads_connected'`
2. `SHOW PROCESSLIST` 看活跃
3. 优化: 调整 `max_connections`, 修复连接泄漏
4. 紧急: 重启服务, 暂时调高 max_connections

### 3.2 慢查询

```sql
-- 找当前慢查询
SELECT * FROM information_schema.PROCESSLIST
WHERE COMMAND != 'Sleep' AND TIME > 5
ORDER BY TIME DESC;

-- 查慢日志
SET GLOBAL slow_query_log = 'ON';
SET GLOBAL long_query_time = 1;
```

### 3.3 死锁

```sql
SHOW ENGINE INNODB STATUS\G
```

看 `LATEST DETECTED DEADLOCK` 段。

## 4. Redis 问题

### 4.1 连接失败

```
dial tcp: connect: connection refused
```

1. `redis-cli -h redis01 ping`
2. `systemctl status redis`
3. 防火墙 / 安全组

### 4.2 内存爆

```
OOM command not allowed when used memory > 'maxmemory'
```

1. 看 `INFO memory`
2. 清理: `redis-cli --scan --pattern 'cache:*' | xargs redis-cli del`
3. 调整 `maxmemory-policy allkeys-lru`

## 5. 模板与报告问题

### 5.1 模板渲染失败 (50100)

1. 模板语法错 (Go html/template) → 用 `html/template` 沙箱验证
2. 字段不存在 (`map has no entry for key "X"`) → 检查 DataLoader
3. FuncMap 未注册 → 检查 `template/func_map.go`

### 5.2 binding 解析返回 none

1. 查 `template_bindings` 是否启用 + 上下文匹配
2. 查 `entity_types.type_key` 是否正确
3. 查 `custom_templates.is_default=true` 是否存在
4. 查业务表 `report_template_id` 是否设置

### 5.3 Python 报告失败 (50103)

1. `curl http://api01:8083/healthz`
2. `journalctl -u mfg-python` 看错误
3. WeasyPrint 缺字体: `apt install fonts-noto-cjk`

## 6. 前端问题

### 6.1 401 频繁

1. token 过期 → 刷新 / 重新登录
2. 时钟不同步 → 同步 NTP
3. localStorage 被清 → 引导重新登录

### 6.2 模板编辑器打不开

1. 浏览器 console 看错误
2. 静态资源 404 → 检查 nginx 路径
3. CSP 阻止 → 检查 response header

## 7. 容量问题

### 7.1 磁盘满

```bash
# 找大文件
du -sh /opt/mfg/* | sort -h | tail
du -sh /var/lib/mysql/* | sort -h | tail

# 清理日志
journalctl --vacuum-size=500M
find /opt/mfg/logs -name "*.log.*" -mtime +7 -delete
```

### 7.2 CPU 100%

```bash
top -c
# 找进程
ps -eo pid,pcpu,pmem,comm --sort=-pcpu | head
```

可能原因:

- 慢查询
- 全表扫描
- 频繁 GC → 看 GC 日志
- 死循环

## 8. 应急联系方式

- 一线: 见 oncall 排班
- 二线: 见 Runbook `05-runbook.md`
