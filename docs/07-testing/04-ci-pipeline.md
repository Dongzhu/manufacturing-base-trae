# 04 CI 流水线

## 1. 流水线阶段

```yaml
# .github/workflows/ci.yml
name: CI
on: [push, pull_request]
jobs:
  lint:
    steps: [gofmt, golangci-lint, eslint, prettier, markdownlint]
  unit:
    steps: [go test ./... -cover, npm run test:unit]
  build:
    needs: [lint, unit]
    steps: [go build, npm run build, docker build]
  e2e:
    needs: [build]
    services: [mysql, redis, minio]
    steps: [migrate, seed, playwright, k6]
  docs:
    steps: [validate-mermaid-docs, validate-openapi]
```

## 2. 必跑门禁

- [x] Lint 通过
- [x] 单测通过, 覆盖率达标
- [x] Build 通过
- [x] E2E 主流程通过
- [x] 文档校验 (mermaid + openapi) 通过

## 3. 报告

- 测试报告: GitHub Actions Artifacts
- 覆盖率: Codecov
- 性能: k6 Cloud
- 文档: 链接在 PR 评论

## 4. 本地复跑

```bash
# 完整跑
make ci

# 单测
cd backend-go && go test ./... -v
cd frontend-vue && npm run test:unit

# E2E (需先起服务)
cd frontend-vue && npx playwright test
```

## 5. 失败处理

- Lint 失败: 自动提示修复
- 单测失败: block merge
- E2E 失败: 标红 + 通知
- 覆盖率不足: warning (不 block)

## 6. 流水线性能

- Lint: 1 min
- 单测: 3 min
- Build: 5 min
- E2E: 15 min
- 合计: ~25 min
