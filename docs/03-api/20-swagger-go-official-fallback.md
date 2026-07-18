# 20 Go 版 Swagger 文档服务与官方兜底集成

> 版本: v1.7.1  
> 更新日期: 2026-06-21  
> 范围: `backend-go`、`contracts/openapi.yaml`、`third-party/swagger-ui-official`、`docs/04-sdk`

## 1. 交付状态

本次已完成 **Go 语言版 Swagger 文档服务** 的代码落地,并按“自研通道优先、官方 Swagger UI 兜底”方式集成:

| 能力 | 状态 | 入口 |
|------|------|------|
| OpenAPI 原始契约服务 | 已完成 | `/openapi.yaml`、`/api/v1/openapi.yaml` |
| 自研 Swagger 门户 | 已完成 | `/docs` |
| 自研 Swagger 渲染通道 | 已完成 | `/docs/swagger` |
| 官方 Swagger UI 兜底 | 已完成 | `/docs/swagger-official` |
| 官方静态资源服务 | 已完成 | `/docs/swagger-official-assets/*` |
| 文档健康检查 | 已完成 | `/docs/health` |
| 独立文档服务 | 已完成 | `go run ./cmd/swagger-server` |
| 主后端路由集成 | 已完成 | `handler.RegisterSwaggerRoutes(r)` |
| 官方资源本地化 | 已完成 | `third-party/swagger-ui-official` |
| 官方源码同步脚本 | 已完成 | `scripts/sync-swagger-ui.ps1` |

## 2. 目录与文件

| 文件/目录 | 说明 |
|-----------|------|
| `backend-go/internal/api/handler/swagger.go` | Go 版 Swagger 文档服务核心处理器 |
| `backend-go/cmd/swagger-server/main.go` | 无数据库依赖的独立 Swagger 文档服务 |
| `backend-go/internal/api/router/router.go` | 主后端已接入 Swagger 文档路由 |
| `third-party/swagger-ui-official/` | 官方 `swagger-ui-dist` 兜底资源 |
| `third-party/swagger-ui-official/node_modules/swagger-ui-dist/package.json` | 当前官方包版本: `5.32.6` |
| `scripts/sync-swagger-ui.ps1` | 同步官方源码与官方发布包的脚本;源码拉取失败时仍会继续更新 npm 官方包 |
| `docs/04-sdk/07-api-doc-sdk-examples.md` | SDK、示例和最佳实践 |

## 3. 运行方式

### 3.1 独立 Swagger 文档服务

```powershell
cd backend-go
go run ./cmd/swagger-server
```

默认端口为 `8090`,可通过环境变量调整:

```powershell
$env:SWAGGER_DOC_PORT = "8091"
go run ./cmd/swagger-server
```

启动后访问:

- `http://localhost:8090/docs`
- `http://localhost:8090/docs/swagger`
- `http://localhost:8090/docs/swagger-official`
- `http://localhost:8090/openapi.yaml`
- `http://localhost:8090/docs/health`

### 3.2 主 Go 后端内置入口

主后端启动后同样暴露以上入口:

```powershell
cd backend-go
go run ./cmd/server
```

主后端需要数据库与 Redis 等运行依赖;如果只验证文档系统,推荐使用独立文档服务。

## 4. 自研优先、官版兜底策略

```text
用户访问 /docs
  ├─ 默认进入自研门户
  ├─ 点击“自研 Swagger 通道” → /docs/swagger
  │    └─ 使用官方 dist 的 JS/CSS,但页面框架和参数由自研 Go 页面控制
  └─ 点击“官方兜底通道” → /docs/swagger-official
       └─ 使用官方 Swagger UI 的 StandaloneLayout 兜底渲染
```

这种方式兼顾:

- **可控性**: 自研通道可加入帮助中心、错误码解释、SDK 示例、审计、权限提示。
- **稳定性**: 自研页面异常时,官方 Swagger UI 仍可直接读取 `/openapi.yaml`。
- **离线可用**: 官方资源本地化在 `third-party/swagger-ui-official`,运行时不依赖外网。
- **升级可控**: 通过 `scripts/sync-swagger-ui.ps1` 更新官方版本。

## 5. 健康检查返回

`GET /docs/health` 返回:

```json
{
  "ok": true,
  "title": "智造全链路管控系统 API",
  "version": "0.7.3",
  "path_count": 100,
  "operation_count": 120,
  "schema_count": 35,
  "openapi_sha1": "...",
  "self_channel": "/docs/swagger",
  "official_fallback": "/docs/swagger-official",
  "openapi_url": "/openapi.yaml",
  "official_assets": true
}
```

实际数量以 `contracts/openapi.yaml` 当前内容为准。

## 6. 官方 Swagger 同步

```powershell
.\scripts\sync-swagger-ui.ps1
```

脚本逻辑:

1. 优先克隆或更新 `https://github.com/swagger-api/swagger-ui.git` 到 `third-party/swagger-ui`。
2. 始终安装最新官方 `swagger-ui-dist@latest` 到 `third-party/swagger-ui-official`。
3. 输出官方包版本。

说明: 当前同步结果为 `swagger-ui-dist@5.32.6`,与 npm 最新发布版本一致。当前环境访问 GitHub 时仍可能失败,脚本会记录 warning,但不会阻断 `swagger-ui-dist@latest` 更新。若必须要求官方源码仓库也同步成功,执行:

```powershell
.\scripts\sync-swagger-ui.ps1 -StrictRepo
```

本地运行兜底资源来自官方 npm 发布包,该包的 `package.json` 明确指向官方仓库并使用 Apache-2.0 许可证。

## 7. 验证结果

已执行:

```powershell
gofmt -w backend-go/internal/api/handler/swagger.go backend-go/cmd/swagger-server/main.go
go test ./internal/api/handler ./cmd/swagger-server
```

结果:

```text
ok      github.com/manufacturing-base/backend-go/internal/api/handler
?       github.com/manufacturing-base/backend-go/cmd/swagger-server [no test files]
```

仓库级 `go test ./...` 已执行,但失败项来自既有历史问题:

- 多个 `cmd/*` 工具存在 `fmt.Println` 冗余换行 vet 报错。
- `internal/service/contractextension` 与 `internal/service/invoicedesign` 的测试存在未使用 import/变量。
- `internal/test/power_grid_test.go` 存在既有业务数据断言不一致。

本次新增的 Swagger 文档服务定向编译与测试已通过。

## 8. 最佳实践

1. `contracts/openapi.yaml` 是 API 文档的唯一事实源。
2. 不在前端硬编码接口字段;前端应从 `/openapi.yaml`、SDK 或生成类型获取契约。
3. 自研入口 `/docs/swagger` 承载企业增强能力;官方入口 `/docs/swagger-official` 仅做兜底。
4. 每次 API 变更必须同步更新 `examples`、错误响应、`operationId`、SDK 示例。
5. 发布前至少执行:

```powershell
go test ./internal/api/handler ./cmd/swagger-server
go run ./cmd/swagger-server
```

6. 若官方资源需升级,只允许通过 `scripts/sync-swagger-ui.ps1` 统一更新。
