#!/usr/bin/env bash
# CI / 本地：完整初始化 MySQL（schema + 迁移 + E2E 种子）
set -euo pipefail
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
cd "$ROOT"

DB_HOST="${DB_HOST:-127.0.0.1}"
DB_PORT="${DB_PORT:-3306}"
DB_USER="${DB_USER:-root}"
DB_PASSWORD="${DB_PASSWORD:-123456}"
DB_NAME="${DB_NAME:-manufacturing}"
export DB_DSN="${DB_DSN:-${DB_USER}:${DB_PASSWORD}@tcp(${DB_HOST}:${DB_PORT})/${DB_NAME}?charset=utf8mb4&parseTime=True&loc=Local&multiStatements=true}"

if [ ! -f .env ]; then
  cp .env.example .env
fi

echo "=== 等待 MySQL (${DB_HOST}:${DB_PORT}) ==="
for i in $(seq 1 60); do
  if mysql -h"$DB_HOST" -P"$DB_PORT" -u"$DB_USER" -p"$DB_PASSWORD" -e "SELECT 1" >/dev/null 2>&1; then
    echo "MySQL 就绪"
    break
  fi
  if [ "$i" -eq 60 ]; then
    echo "MySQL 连接超时" >&2
    exit 1
  fi
  sleep 2
done

echo "=== setupdb（init-database.sql）==="
(cd backend-go && go run ./cmd/setupdb)

echo "=== migrate-sql（字段重命名）==="
(cd backend-go && go run ./cmd/migrate-sql)

echo "=== applymigrations（007–024）==="
(cd backend-go && go run ./cmd/applymigrations)

echo "=== 导航 / 配置种子 ==="
(cd backend-go && go run ./cmd/loadtestdata ../database/seed_data/000016_navigation_config_seed.sql)

echo "=== CI E2E 演示种子 ==="
(cd backend-go && go run ./cmd/loadtestdata ../database/seed_data/ci_e2e_seed.sql)

echo "=== 电力项目骨架（UUID）==="
(cd backend-go && go run ./cmd/loadtestdata ../database/test-data/power-grid-projects-uuid.sql)
(cd backend-go && go run ./cmd/loadtestdata ../database/test-data/power-grid-projects-remainder.sql)

echo "=== 电力全链路业务数据 ==="
(cd backend-go && go run ./cmd/loadtestdata ../database/test-data/power-grid-reload.sql)

echo "=== PWR-101 UI 补充 ==="
(cd backend-go && go run ./cmd/loadtestdata ../database/seed_data/ci_pwr_extras.sql)

echo "=== Go 种子（幂等）==="
(cd backend-go && go run ./cmd/migrate)

echo "=== 数据库初始化完成 ==="
