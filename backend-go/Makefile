# 制造业基座 Go 后端 Makefile
# 默认在 Windows + PowerShell 环境下通过 cmd.exe 执行规则

GO          ?= go
BIN         := server.exe
PKG         := ./...
COVER_OUT   := coverage.out
COVER_HTML  := coverage.html
MIN_COVER   := 80

.PHONY: build run test test-cover test-race lint vet fmt tidy \
        migrate-up migrate-down auto-migrate clean help

help: ## 显示所有可用目标
	@echo "可用目标:"
	@echo "  build        编译 server.exe"
	@echo "  run          直接 go run 启动服务（不编译产物）"
	@echo "  test         运行全部单元测试（sqlite in-memory）"
	@echo "  test-race    开启 -race 检测运行测试"
	@echo "  test-cover   生成覆盖率报告（coverage.out + coverage.html）"
	@echo "  lint         运行 golangci-lint"
	@echo "  vet          运行 go vet"
	@echo "  fmt          运行 go fmt"
	@echo "  tidy         运行 go mod tidy"
	@echo "  migrate-up   执行数据库迁移 cmd/migrate up"
	@echo "  migrate-down 回滚数据库迁移 cmd/migrate down"
	@echo "  auto-migrate 启动服务并开启 AutoMigrate（开发用）"
	@echo "  clean        清理编译产物与覆盖率文件"

build: ## 编译 server.exe
	$(GO) build -o $(BIN) ./cmd/server

run: ## 直接启动服务（默认关闭 AutoMigrate）
	$(GO) run ./cmd/server

auto-migrate: ## 启动服务并开启 AutoMigrate（开发用）
	$(GO) run ./cmd/server --auto-migrate

test: ## 运行全部单元测试
	$(GO) test -count=1 $(PKG)

test-race: ## 开启 -race 检测运行测试
	$(GO) test -race -count=1 $(PKG)

test-cover: ## 生成覆盖率报告
	$(GO) test -race -count=1 -coverprofile=$(COVER_OUT) $(PKG)
	$(GO) tool cover -func=$(COVER_OUT) | findstr /R "total:"
	$(GO) tool cover -html=$(COVER_OUT) -o $(COVER_HTML)
	@echo HTML 报告已生成: $(COVER_HTML)

lint: ## 运行 golangci-lint
	@where golangci-lint >nul 2>&1 || (echo golangci-lint 未安装，请运行: go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest && exit /b 1)
	golangci-lint run ./...

vet: ## 运行 go vet
	$(GO) vet ./...

fmt: ## 格式化代码
	$(GO) fmt ./...

tidy: ## 整理依赖
	$(GO) mod tidy

migrate-up: ## 执行数据库迁移
	$(GO) run ./cmd/migrate up

migrate-down: ## 回滚数据库迁移
	$(GO) run ./cmd/migrate down

clean: ## 清理产物
	@if exist $(BIN) del /q $(BIN)
	@if exist $(COVER_OUT) del /q $(COVER_OUT)
	@if exist $(COVER_HTML) del /q $(COVER_HTML)
	@echo 清理完成
