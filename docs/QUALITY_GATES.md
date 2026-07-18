# CI 质量门禁规范

本文档描述制造业基座项目的 CI 质量门禁规格与本地复现命令。

## 门禁总览

| # | 门禁 | 工具 | 阈值 | 所在 Job |
|---|------|------|------|----------|
| 1 | Go lint | golangci-lint v1.62 | 零 error | `backend-quality` |
| 2 | Go 覆盖率 | `go test -coverprofile` | ≥ 80% | `backend-quality` |
| 3 | Go 漏洞扫描 | govulncheck | 零 High/Critical | `backend-security` |
| 4 | Go SAST | gosec | 零 Critical | `backend-security` |
| 5 | 前端 lint | eslint | 零 error, 零 warning | `frontend-quality` |
| 6 | 前端类型检查 | vue-tsc --noEmit | 零 error | `frontend-quality` |
| 7 | 前端覆盖率 | vitest --coverage | ≥ 80% lines | `frontend-quality` |
| 8 | 前端依赖审计 | npm audit | 零 High | `frontend-quality` |
| 9 | 密钥扫描 | gitleaks | 零命中 | `secret-scan` |
| 10 | OpenAPI 契约 | openapi-diff | 无破坏性变更 | `openapi` |
| 11 | 前端构建 | vite build | 成功 | `frontend-build` |
| 12 | Go 构建 | go build ./... | 成功 | `backend-quality` |

## 本地复现命令

### 前端（在 `frontend-vue/` 目录下）

```bash
# 类型检查
npm run typecheck

# Lint（零 error, 零 warning）
npm run lint

# 单元测试 + 覆盖率（≥ 80% lines）
npm run test:coverage

# 构建
npm run build

# 依赖审计（零 High）
npm audit --audit-level=high
```

### 后端（在 `backend-go/` 目录下）

```bash
# Lint（零 error）
make lint

# 覆盖率（≥ 80%）
make test-cover

# 构建
make build

# 漏洞扫描
go install golang.org/x/vuln/cmd/govulncheck@latest
govulncheck ./...

# SAST
go install github.com/securego/gosec/v2/cmd/gosec@latest
gosec ./...
```

### 密钥扫描（在项目根目录）

```bash
# gitleaks（零命中）
gitleaks detect --source . --no-banner
```

## CI 密钥处理

- `DB_DSN` 不再硬编码密码，使用 GitHub Secret `CI_DB_PASSWORD` 拼接
- MySQL service password 引用 `secrets.CI_DB_PASSWORD`
- `.env` 不在 git 跟踪中（P2 已完成）
- JWT 密钥启动时强制校验非空（P2 已完成）

## 分支保护规则

- `main` / `master` / `develop` 分支启用状态检查
- PR 合并前所有门禁必须通过
- 要求 1 个 review approval
- 要求分支与目标分支保持最新

## 覆盖率阈值配置

### 前端（`frontend-vue/vitest.config.ts`）

```typescript
coverage: {
  thresholds: {
    lines: 80,
    statements: 80,
    functions: 75,
    branches: 70,
  },
}
```

### 后端（`backend-go/Makefile`）

```makefile
MIN_COVER := 80
```

## 门禁失败处理

| 门禁失败 | 处理方式 |
|----------|----------|
| Go lint error | 修复代码风格/错误 |
| Go 覆盖率 < 80% | 补充测试用例 |
| govulncheck High/Critical | 升级依赖版本 |
| gosec Critical | 修复安全问题 |
| eslint error/warning | 修复代码风格 |
| vue-tsc error | 修复类型错误 |
| vitest 覆盖率 < 80% | 补充测试用例 |
| npm audit High | 升级依赖版本 |
| gitleaks 命中 | 轮换泄露的凭据并从 git 历史移除 |
| openapi-diff 破坏性变更 | 协调 API 版本升级 |
