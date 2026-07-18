# 04 SDK 文档总览

> 前端 / 后端 / Python SDK 调用方式与样例

| 文件 | 读者 | 摘要 |
|------|------|------|
| `01-overview.md` | 全员 | 通用约定、错误处理、鉴权 |
| `02-frontend-template-sdk.md` | 前端 | **核心**:`useEntityReport` / `ReportActions` / 模板 API |
| `03-frontend-entity-sdk.md` | 前端 | 各业务域 API 调用模式 |
| `04-backend-go-sdk.md` | 后端 | service 调用、handler 写法、错误包装 |
| `05-backend-python-sdk.md` | 后端/数据 | Python 报告渲染服务 |
| `06-integration-examples.md` | 集成方 | cURL/JS/Java 集成样例 |
| `07-api-doc-sdk-examples.md` | 前后端/集成方 | API 文档入口、SDK 示例、错误处理与最佳实践 |

## 1. 客户端技术栈

- **Web**: Vue 3 + TypeScript + Naive UI (主) / React 18 + Ant Design (大屏)
- **Mobile**: H5 + Uni-app
- **后端**: Go 1.22 / Python 3.11

## 2. 鉴权

所有请求带 `Authorization: Bearer <token>`,token 通过 `POST /api/v1/auth/login` 获取,有效期 24h。刷新走 `/auth/refresh`。

## 3. 错误处理

- 401: 跳登录
- 403: 提示权限不足
- 422: 业务校验失败,展示 message
- 429: 限流,提示稍后重试
- 5xx: 通用错误,带 trace_id 给运维
