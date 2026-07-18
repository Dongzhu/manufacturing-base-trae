# 03 备份与恢复

## 1. 备份对象

| 对象 | 频率 | 保留 | 方式 |
|------|------|------|------|
| MySQL 全量 | 每日 02:00 | 30 天 | mysqldump |
| MySQL binlog | 实时 | 7 天 | 主库 binlog 保留 |
| Redis | 每日 04:00 | 7 天 | RDB 快照 |
| MinIO 元数据 | 每日 03:00 | 30 天 | mc mirror 到冷存储 |
| 配置文件 | 每次变更 | 永久 | Git |
| 代码 | 每次提交 | 永久 | Git |

## 2. MySQL 全量备份

`/opt/scripts/backup-mysql.sh`:

```bash
#!/bin/bash
set -e
DATE=$(date +%F)
PW=$(cat /opt/secrets/mysql_root)
DIR=/backup/mysql/$DATE
mkdir -p $DIR

mysqldump -h db-master -uroot -p"$PW" \
  --single-transaction --quick --routines --triggers --events \
  --master-data=2 \
  --databases mfg \
  > $DIR/mfg.sql

gpg --batch --yes --passphrase-file /opt/secrets/backup-gpg \
  -c $DIR/mfg.sql

rm $DIR/mfg.sql

# 推 OSS
/usr/local/bin/mc cp $DIR/mfg.sql.gpg oss/backup/mysql/
```

cron:

```
0 2 * * * /opt/scripts/backup-mysql.sh >> /var/log/backup.log 2>&1
```

## 3. binlog 备份

主库配置:

```ini
[mysqld]
log-bin = /var/lib/mysql/mysql-bin
expire_logs_days = 7
sync_binlog = 1
```

每 6 小时打包推 OSS:

```bash
mysqlbinlog --read-from-remote-server --host=db-master --user=repl --password=$PW \
  --raw --since-datetime="$(date -d '6 hours ago' '+%F %T')" \
  --result-file=/backup/binlog/ mysql-bin.* | mc pipe oss/backup/binlog/
```

## 4. Redis 备份

`/opt/scripts/backup-redis.sh`:

```bash
#!/bin/bash
DATE=$(date +%F)
redis-cli -h redis01 BGSAVE
sleep 30
mc cp /var/lib/redis/dump.rdb oss/backup/redis/$DATE.rdb
```

## 5. MinIO 备份

```bash
mc mirror --remove --overwrite source/backup target/cold
```

或用 `mc ilm` 配置生命周期,旧文件自动转到冷存储。

## 6. 恢复演练

### 6.1 MySQL

```bash
# 1. 拉取
mc cp oss/backup/mysql/2026-06-20/mfg.sql.gpg /tmp/
gpg -d /tmp/mfg.sql.gpg > /tmp/mfg.sql

# 2. 在新实例恢复
mysql -h 127.0.0.1 -uroot -p$PW < /tmp/mfg.sql
```

### 6.2 验证

```bash
# 1. 关键表行数
mysql -h 127.0.0.1 -uroot -p$PW mfg -e "
  SELECT 'users' k, COUNT(*) c FROM users UNION
  SELECT 'custom_templates', COUNT(*) FROM custom_templates UNION
  SELECT 'template_bindings', COUNT(*) FROM template_bindings UNION
  SELECT 'business_object_reports', COUNT(*) FROM business_object_reports;
"

# 2. 启动服务,跑烟测
curl -s http://localhost:8080/api/v1/healthz
```

### 6.3 演练频率

- 季度一次 (实际恢复)
- 每月一次 (校验备份完整性,不解压)

## 7. 备份完整性

- 文件大小检查: 0 字节报警
- 校验和: `sha256sum` 存档
- 解压测试: 抽 10% 解压 + 全表 count

## 8. 备份保留策略

| 类型 | 保留 |
|------|------|
| 日备份 | 30 天 |
| 周备份 | 12 周 |
| 月备份 | 12 月 (年度合规) |
| 年备份 | 永久 (冷归档) |
