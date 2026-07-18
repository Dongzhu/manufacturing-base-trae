.PHONY: dev dev-infra dev-go dev-vue dev-python build-vue build-all stop migrate test help

help:
	@echo "智造系统开发命令:"
	@echo "  make dev-infra   - 启动基础设施 (MySQL/Redis/MinIO/Kafka/Python-OCR)"
	@echo "  make dev-go      - 启动 Go 后端"
	@echo "  make dev-vue     - 启动 Vue3 前端"
	@echo "  make dev-react   - 启动 React 数据大屏 (3001)"
	@echo "  make dev-angular - 启动 Angular 流程中心 (4200)"
	@echo "  make dev-python  - 本地启动 Python OCR/PDF 服务"
	@echo "  make dev         - 启动基础设施 + 提示手动启动前后端"
	@echo "  make build-vue   - 构建 Vue 前端"
	@echo "  make build-all   - 构建前端 + Go 后端"
	@echo "  make migrate     - 运行数据库迁移"
	@echo "  make test        - 运行 Go 测试"
	@echo "  make stop        - 停止 Docker 基础设施"

dev-infra:
	docker compose -f deploy/docker-compose.dev.yml up -d

dev-go:
	cd backend-go && go run ./cmd/server

dev-vue:
	cd frontend-vue && npm run dev

dev-react:
	cd frontend-react && npm run dev

dev-angular:
	cd frontend-angular && npm start

dev-python:
	cd backend-python && pip install -r requirements.txt && uvicorn app.main:app --host 0.0.0.0 --port 8083 --reload

build-vue:
	cd frontend-vue && npm run build

build-all: build-vue
	cd backend-go && go build -o bin/server ./cmd/server

dev: dev-infra
	@echo "基础设施已启动。请另开终端运行:"
	@echo "  make dev-go"
	@echo "  make dev-vue"

migrate:
	bash scripts/ci-setup-db.sh

migrate-seed:
	cd backend-go && go run ./cmd/migrate

ci-setup-db:
	bash scripts/ci-setup-db.sh

test:
	cd backend-go && go test ./...

stop:
	docker compose -f deploy/docker-compose.dev.yml down
