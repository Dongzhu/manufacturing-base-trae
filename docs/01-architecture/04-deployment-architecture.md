# 04 部署架构

## 1. 部署拓扑 (生产)

```
                        ┌────────────────────┐
                        │   阿里云 SLB/WAF   │
                        └─────────┬──────────┘
                                  │
                        ┌─────────▼──────────┐
                        │  Nginx (网关层)    │
                        │  :80 / :443        │
                        │  反代 + 限流       │
                        └─────────┬──────────┘
                                  │
        ┌─────────────────────────┼─────────────────────────┐
        ▼                         ▼                         ▼
┌──────────────┐          ┌──────────────┐          ┌──────────────┐
│ Vue3 静态    │          │ Go 主服务     │          │ Python 服务   │
│ Nginx        │          │ :8080 × 2     │          │ :8083 × 2     │
│ (CDN 加速)   │          │ (systemd)     │          │ (systemd)     │
└──────────────┘          └──────┬───────┘          └──────┬───────┘
                                 │                         │
                                 └──────────┬──────────────┘
                                            ▼
                                ┌──────────────────────┐
                                │   MySQL 8 主从       │
                                │   :3306              │
                                │   Master × 1         │
                                │   Slave × 2          │
                                └──────────┬───────────┘
                                           │
                                ┌──────────▼───────────┐
                                │  Redis 7 Cluster     │
                                │  :6379 (3 主 3 从)   │
                                └──────────────────────┘

                ┌──────────────────────────────────┐
                │  MinIO 分布式 (4 节点)            │
                │  文件 / 报告 / 备份               │
                └──────────────────────────────────┘
```

## 2. 环境分层

| 环境 | 用途 | 数据 | 域名示例 |
|------|------|------|----------|
| dev | 本地开发 | 测试数据 | dev.example.local |
| test | 集成测试 | 脱敏数据 | test.example.local |
| staging | 准生产 | 脱敏生产数据 | staging.example.com |
| prod | 生产 | 真实数据 | app.example.com |

## 3. 容器化

### 3.1 docker-compose.dev.yml

```yaml
version: '3.8'
services:
  mysql:
    image: mysql:8
    environment:
      MYSQL_ROOT_PASSWORD: devpass
      MYSQL_DATABASE: mfg
    ports: ['3306:3306']
    volumes: ['mysql_data:/var/lib/mysql', './database/init:/docker-entrypoint-initdb.d']
  redis:
    image: redis:7-alpine
    ports: ['6379:6379']
  minio:
    image: minio/minio
    command: server /data --console-address ":9001"
    ports: ['9000:9000', '9001:9001']
  backend-go:
    build: ./backend-go
    ports: ['8080:8080']
    depends_on: [mysql, redis, minio]
    env_file: .env
  backend-python:
    build: ./backend-python
    ports: ['8083:8083']
    depends_on: [mysql]
  frontend-vue:
    build: ./frontend-vue
    ports: ['5173:80']
volumes:
  mysql_data:
```

## 4. 进程管理 (systemd 单元示例)

`/etc/systemd/system/mfg-go.service`:

```ini
[Unit]
Description=Mfg Go Service
After=mysql.service redis.service

[Service]
Type=simple
User=mfg
WorkingDirectory=/opt/mfg/backend-go
ExecStart=/opt/mfg/backend-go/bin/server
Restart=always
RestartSec=5
EnvironmentFile=/opt/mfg/.env

[Install]
WantedBy=multi-user.target
```

## 5. 关键环境变量

| 变量 | 用途 | 默认 |
|------|------|------|
| `MYSQL_DSN` | MySQL 连接串 | `mfg:mfgpass@tcp(127.0.0.1:3306)/mfg?charset=utf8mb4&parseTime=True` |
| `REDIS_ADDR` | Redis 地址 | `127.0.0.1:6379` |
| `MINIO_ENDPOINT` | MinIO 端点 | `127.0.0.1:9000` |
| `MINIO_BUCKET` | 默认桶 | `mfg-files` |
| `JWT_SECRET` | JWT 签名密钥 | (必填,≥32 字符) |
| `LOG_LEVEL` | 日志级别 | `info` |
| `PYTHON_RENDER_URL` | Python 报告服务 | `http://127.0.0.1:8083` |
| `GIN_MODE` | Gin 模式 | `release` |

## 6. 容量规划 (基线)

| 资源 | 单实例 | 数量 | 说明 |
|------|--------|------|------|
| Go 服务 | 2C 4G | 2 | 主备,水平扩展 |
| Python 服务 | 4C 8G | 2 | 报告渲染较重 |
| MySQL Master | 8C 16G | 1 | SSD 500G |
| MySQL Slave | 8C 16G | 2 | 只读 |
| Redis | 4C 8G | 3 | 集群 |
| MinIO | 4C 8G ×4 节点 | 4 | 分布式,16 盘位 |

支持: 50 QPS, 200 并发用户, 10 万级数据行/主表。
