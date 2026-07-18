# 01 部署手册

## 1. 环境分层

| 环境 | 域名 | 数据 | 部署人 |
|------|------|------|--------|
| dev | dev.local | 测试数据 | 开发自部署 |
| test | test.example.local | 脱敏 | CI 自动 |
| staging | staging.example.com | 脱敏生产 | SRE |
| prod | app.example.com | 真实 | SRE + 业务负责人双签 |

## 2. 开发环境 (Docker Compose)

```bash
# 1. 起基础设施
docker compose -f deploy/docker-compose.dev.yml up -d

# 2. 跑迁移
cd backend-go
go run ./cmd/migrate up

# 3. 装种子
mysql -h 127.0.0.1 -uroot -pdevpass mfg < ../database/seed_data/000016_navigation_config_seed.sql
mysql -h 127.0.0.1 -uroot -pdevpass mfg < ../database/seed_data/025_quality_preset_templates_seed.sql
mysql -h 127.0.0.1 -uroot -pdevpass mfg < ../database/seed_data/035_report_template_preset_seed.sql

# 4. 启服务
go run ./cmd/server &
cd ../backend-python && python -m uvicorn app.main:app --port 8083 &
cd ../frontend-vue && npm run dev
```

## 3. 生产部署 (systemd)

### 3.1 服务器清单 (示例)

| 主机 | 角色 | IP | 规格 |
|------|------|-----|------|
| web01 | Nginx + Vue 静态 | 10.0.0.11 | 4C 8G |
| web02 | Nginx + Vue 静态 | 10.0.0.12 | 4C 8G |
| api01 | Go + Python | 10.0.0.21 | 8C 16G |
| api02 | Go + Python | 10.0.0.22 | 8C 16G |
| db-master | MySQL | 10.0.0.31 | 8C 16G SSD |
| db-slave1 | MySQL (只读) | 10.0.0.32 | 8C 16G SSD |
| db-slave2 | MySQL (只读) | 10.0.0.33 | 8C 16G SSD |
| redis01 | Redis | 10.0.0.41 | 4C 8G |
| redis02 | Redis | 10.0.0.42 | 4C 8G |
| redis03 | Redis | 10.0.0.43 | 4C 8G |
| minio01-04 | MinIO | 10.0.0.51-54 | 4C 8G |

### 3.2 安装包结构

```
/opt/mfg/
├── backend-go/
│   ├── bin/server
│   ├── configs/
│   └── .env
├── backend-python/
│   ├── venv/
│   ├── app/
│   └── requirements.txt
├── frontend-vue/
│   └── dist/   # 静态文件
├── nginx/
│   ├── conf.d/mfg.conf
│   └── certs/
└── logs/
```

### 3.3 systemd 单元

`/etc/systemd/system/mfg-go.service`:

```ini
[Unit]
Description=Mfg Go Service
After=mysql.service redis.service
Wants=mysql.service redis.service

[Service]
Type=simple
User=mfg
WorkingDirectory=/opt/mfg/backend-go
ExecStart=/opt/mfg/backend-go/bin/server
Restart=always
RestartSec=5
LimitNOFILE=65536
EnvironmentFile=/opt/mfg/backend-go/.env
StandardOutput=append:/opt/mfg/logs/go.log
StandardError=append:/opt/mfg/logs/go.err

[Install]
WantedBy=multi-user.target
```

`/etc/systemd/system/mfg-python.service` 类似。

```bash
systemctl daemon-reload
systemctl enable --now mfg-go mfg-python
```

## 4. Nginx

`/etc/nginx/conf.d/mfg.conf`:

```nginx
upstream mfg_go {
    least_conn;
    server 10.0.0.21:8080 max_fails=3 fail_timeout=30s;
    server 10.0.0.22:8080 max_fails=3 fail_timeout=30s;
    keepalive 64;
}

server {
    listen 80;
    server_name app.example.com;
    return 301 https://$host$request_uri;
}

server {
    listen 443 ssl http2;
    server_name app.example.com;

    ssl_certificate     /opt/mfg/nginx/certs/app.crt;
    ssl_certificate_key /opt/mfg/nginx/certs/app.key;
    ssl_protocols TLSv1.2 TLSv1.3;

    client_max_body_size 100m;

    # 静态 (Vue)
    location / {
        root /opt/mfg/frontend-vue/dist;
        try_files $uri $uri/ /index.html;
        expires 1h;
    }

    # API
    location /api/ {
        proxy_pass http://mfg_go;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
        proxy_set_header X-Trace-Id $request_id;
        proxy_http_version 1.1;
        proxy_read_timeout 60s;
    }

    # 限流
    limit_req_zone $binary_remote_addr zone=api:10m rate=20r/s;
    location /api/v1/auth/login {
        limit_req zone=api burst=10 nodelay;
        proxy_pass http://mfg_go;
    }
}
```

## 5. 升级流程

```bash
# 1. 备份
mysqldump -h db-master -uroot -p$PW mfg > /backup/pre-$(date +%F).sql

# 2. 拉新代码
cd /opt/mfg/backend-go && git pull && make build

# 3. 跑迁移
./bin/migrate up

# 4. 灰度
scp bin/server api01:/tmp/ && ssh api01 'sudo systemctl stop mfg-go && sudo cp /tmp/server /opt/mfg/backend-go/bin/ && sudo systemctl start mfg-go'
# 观察 5 分钟

# 5. 全量
# 同样步骤推 api02
```

## 6. 回滚

```bash
# 1. 代码回滚
ssh api01 'sudo systemctl stop mfg-go && cd /opt/mfg/backend-go && git checkout <prev-tag> && make build && sudo systemctl start mfg-go'

# 2. 数据库回滚
./bin/migrate down 1   # 回滚一个版本
```

## 7. 配置项 (env)

```
MYSQL_DSN=mfg:***@tcp(db-master:3306)/mfg?charset=utf8mb4&parseTime=True
REDIS_ADDR=redis-cluster:6379
REDIS_PASSWORD=***
MINIO_ENDPOINT=minio.example.com:9000
MINIO_ACCESS_KEY=***
MINIO_SECRET_KEY=***
MINIO_BUCKET=mfg-files
JWT_SECRET=***(32+ chars)***
LOG_LEVEL=info
GIN_MODE=release
PYTHON_RENDER_URL=http://127.0.0.1:8083
```

## 8. 健康检查

```bash
curl -s http://api01:8080/api/v1/healthz
# {"status":"ok","db":"ok","redis":"ok","minio":"ok","python":"ok"}
```
