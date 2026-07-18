# Swagger UI 官方兜底资源

本目录用于承载官方 Swagger UI 兜底通道。当前已安装官方发布包:

- 包名: `swagger-ui-dist`
- 版本: `5.32.6`
- 来源仓库: `https://github.com/swagger-api/swagger-ui`
- 许可证: Apache-2.0
- 最近同步: 2026-06-21,已确认与 npm 最新发布版本一致

## 集成策略

系统采用 **自研 Swagger 通道优先、官方 Swagger UI 兜底**:

- 自研通道: `/docs/swagger`
- 官方兜底通道: `/docs/swagger-official`
- 官方静态资源: `/docs/swagger-official-assets/*`
- OpenAPI 契约: `/openapi.yaml`

Go 后端通过 `backend-go/internal/api/handler/swagger.go` 读取 `contracts/openapi.yaml`,并将本目录下的官方资源作为兜底渲染引擎。

## 同步方式

网络允许时,执行:

```powershell
.\scripts\sync-swagger-ui.ps1
```

脚本会优先克隆官方 GitHub 仓库到 `third-party/swagger-ui`,并始终安装最新官方 `swagger-ui-dist` 发布包到本目录,保证生产运行不依赖外网。

如果 GitHub 访问失败,脚本会继续更新 npm 官方发布包。需要强制要求源码仓库同步成功时,使用:

```powershell
.\scripts\sync-swagger-ui.ps1 -StrictRepo
```

## 验证

```powershell
go test ./internal/api/handler ./cmd/swagger-server
go run ./cmd/swagger-server
```

打开:

- `http://localhost:8090/docs`
- `http://localhost:8090/docs/swagger`
- `http://localhost:8090/docs/swagger-official`
