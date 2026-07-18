# 01 快速启动

> 5 分钟跑起来开发环境

## 1. 前置条件

| 工具 | 版本 | 说明 |
|------|------|------|
| Docker Desktop | Latest | 一键起 MySQL/Redis/MinIO |
| Go | 1.22+ | 主后端 |
| Node.js | 20+ | 前端 |
| Python | 3.11+ | 报告渲染/OCR |
| Git | Latest | 版本控制 |
| Make | Latest | 命令编排 (Windows 可用 PowerShell 脚本替代) |

## 2. 克隆与初始化

```bash
git clone <repo-url> manufacturing-base
cd manufacturing-base
cp .env.example .env
# 编辑 .env: 修改 JWT_SECRET, MYSQL 密码等
```

## 3. 起基础设施

```bash
docker compose -f deploy/docker-compose.dev.yml up -d
```

启动 MySQL / Redis / MinIO 三个容器。

## 4. 数据库迁移与种子

```bash
# Go 端 migration 工具 (Makefile)
make migrate

# 或 PowerShell
.\scripts\ci-backend.ps1 -Task migrate
```

迁移文件位于 `database/migrations/000NNN_xxx.up.sql`,按数字顺序执行。

种子数据:

```bash
# 必选: 导航 + 质检预设模板 + 报告模板预设
mysql mfg < database/seed_data/000016_navigation_config_seed.sql
mysql mfg < database/seed_data/025_quality_preset_templates_seed.sql
mysql mfg < database/seed_data/035_report_template_preset_seed.sql
```

## 5. 启动后端

```bash
# Go
cd backend-go
go run ./cmd/server
# :8080

# Python
cd backend-python
pip install -r requirements.txt
python -m uvicorn app.main:app --port 8083
```

## 6. 启动前端

```bash
cd frontend-vue
npm install
npm run dev
# :5173
```

## 7. 访问

- 前台: http://localhost:5173
- 后端 API: http://localhost:8080/api/v1
- Python 报告: http://localhost:8083/docs
- MinIO 控制台: http://localhost:9001 (minioadmin / minioadmin)

## 8. 测试账号

| 用户名 | 密码 | 角色 |
|--------|------|------|
| admin | admin123 | admin |
| pm01 | pm123 | 项目经理 |
| qc01 | qc123 | 质检员 |
| wh01 | wh123 | 仓库管理员 |

## 9. 烟测

```bash
# 登录
curl -X POST http://localhost:8080/api/v1/auth/login \
  -H 'Content-Type: application/json' \
  -d '{"username":"admin","password":"admin123"}'

# 列出自定义模板
curl http://localhost:8080/api/v1/templates \
  -H "Authorization: Bearer <token>"
```

## 10. 常见问题

| 问题 | 解决 |
|------|------|
| MySQL 连不上 | 检查 `MYSQL_DSN`,确认 docker 容器已起 |
| 前端 401 | 重新登录拿 token |
| 报告渲染 500 | 检查 Python 服务端口 8083 |
| 模板不显示 | 确认已执行 035_report_template_preset_seed.sql |
