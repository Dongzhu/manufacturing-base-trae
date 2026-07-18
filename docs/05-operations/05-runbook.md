# 05 Runbook

> 应急操作清单,值班人手一份

## 1. 一线响应 (15 分钟内)

1. **确认告警**: 通道 (钉钉/电话/邮件), 找对应服务
2. **初步止损**:
   - 5xx 飙高 → 看上游依赖是否挂, 必要时重启服务
   - 数据库慢 → 看活跃查询, 必要时 kill
   - 磁盘满 → 紧急清理日志
3. **记录**: 时间 / 现象 / 处置 / trace_id (至少 3 个样本)
4. **升级** (满足任一):
   - 15 分钟无法止损
   - 影响生产用户
   - 数据可能丢失

## 2. 服务重启 (Go)

```bash
ssh api01
sudo systemctl restart mfg-go
sudo systemctl status mfg-go
curl -s http://localhost:8080/api/v1/healthz
```

## 3. 服务重启 (Python)

```bash
sudo systemctl restart mfg-python
curl -s http://localhost:8083/healthz
```

## 4. 数据库只读切换

主库故障时:

```bash
# 1. 提升 slave1
ssh db-slave1
sudo systemctl stop mfg-go  # 防止双写
mysql -uroot -p
> STOP SLAVE;
> RESET SLAVE ALL;
> SET GLOBAL read_only = 0;
> FLUSH TABLES WITH READ LOCK;
```

修改 .env 的 `MYSQL_DSN` 指向新主, 重启 Go。

## 5. 启用备用 MinIO

```bash
# 修改 .env 的 MINIO_ENDPOINT 指向备用集群
ssh api01 'sudo systemctl restart mfg-go'
```

## 6. 数据库紧急扩容

仅磁盘满:

```bash
# 1. 清理 binlog
mysql -uroot -p -e "PURGE BINARY LOGS BEFORE DATE_SUB(NOW(), INTERVAL 1 DAY)"

# 2. 清理慢日志
> /var/lib/mysql/slow.log

# 3. 收缩系统表空间
mysql -uroot -p -e "OPTIMIZE TABLE mysql.user"
```

## 7. 流量切换

Nginx upstream 摘除故障节点:

```nginx
upstream mfg_go {
    server 10.0.0.21:8080 down;   # 暂时摘除
    server 10.0.0.22:8080;
}
```

```bash
sudo nginx -s reload
```

## 8. 启用只读模式 (极端)

如果后端大面积异常, 启用只读避免数据不一致:

```bash
# Go 加 env
echo "READ_ONLY=true" >> /opt/mfg/backend-go/.env
sudo systemctl restart mfg-go
```

## 9. 重大故障通报模板

```
【智造管控 - P0 故障】

发生时间: 2026-06-21 10:30
影响范围: 全部用户无法登录
当前状态: 已定位,正在恢复
负责人: 张三
预计恢复: 11:00
进展:
  10:30 监控告警,登录 5xx
  10:35 定位 Redis 集群故障
  10:45 切换备用 Redis
  11:00 预计恢复
```

发布到: 钉钉全员群 / 客户群 / 邮件。
