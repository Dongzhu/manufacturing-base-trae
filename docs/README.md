# 智造全链路管控系统 - 文档中心

> **版本**: v1.6.0 | **最后更新**: 2026-06-21
> 本目录是智造全链路管控系统(Manufacturing Base)的统一文档入口,覆盖架构、API、SDK、运维、开发、设计、测试七大主题。

---

## 1. 目录结构

```
docs/
├── README.md                   ← 本文件 (文档总索引)
├── 01-architecture/            ← 架构文档 (系统/数据/部署/集成)
├── 02-development/             ← 开发文档 (规范/数据模型/模块/扩展)
├── 03-api/                     ← API 文档 (OpenAPI 全量说明)
├── 04-sdk/                     ← SDK 文档 (前端/后端/调用样例)
├── 05-operations/              ← 运维文档 (部署/监控/备份/故障排查)
├── 06-design/                  ← 设计文档 (业务设计/状态机/追溯)
├── 07-testing/                 ← 测试文档 (测试计划/测试报告/数据规范)
└── _archive/                   ← 历史归档 (v2.0 旧版、架构设计旧版等)
```

## 2. 文档矩阵

| 主题 | 路径 | 目标读者 | 内容摘要 |
|------|------|----------|----------|
| 系统架构 | `01-architecture/` | 架构师、技术负责人 | 整体架构图、模块依赖、数据流、技术选型、与新模板绑定系统 |
| 开发规范 | `02-development/` | 后端、前端开发 | 环境搭建、编码规范、Git 流程、模块结构、扩展指南 |
| API 文档 | `03-api/` | 前后端、集成方 | OpenAPI 路径、Schema、错误码、鉴权、版本、限流 |
| SDK 文档 | `04-sdk/` | 业务开发 | 前端/后端 SDK 用法、典型调用样例、错误处理 |
| 运维手册 | `05-operations/` | 运维、SRE | 部署拓扑、监控告警、备份恢复、故障排查、灾备 |
| 设计文档 | `06-design/` | 产品、架构 | 业务流、状态机、追溯体系、领域模型 |
| 测试文档 | `07-testing/` | QA、开发 | 测试计划、测试报告、测试数据规范 |

## 3. 系统速览

- **业务定位**: 覆盖电网/电力场景下的 采购→生产→仓储→物流→现场 全链路管控。
- **技术栈**:
  - 后端: Go 1.22 + Gin + GORM(主) | Python 3.11 + FastAPI(报告/OCR/AI)
  - 前端: Vue 3 + Naive UI(主后台) | React 18 + Ant Design Pro(大屏/AI)
  - 数据库: MySQL 8 (主存) + Redis 7(缓存)
  - 容器化: Docker + docker-compose
- **核心能力**:
  - 14 大业务域 (采购/生产/质量/仓储/物流/现场/财务/合同/发票…)
  - 模板与报告深度集成 (业务-模板 binding 体系)
  - 追溯与状态机驱动 (traceability_events)
  - 多语言后端并存 (Go 主导,Python 兜底)
  - **API 帮助中心**(v1.7 新增): OpenAPI 深化 + 端点搜索 + 试一试 + SDK 生成

## 4. 关键子系统文档

### 4.1 报告与模板引擎

- **架构**: `01-architecture/03-report-template-engine.md`
- **API**: `03-api/04-template-api.md` (custom + quality + binding)
- **SDK**: `04-sdk/02-frontend-template-sdk.md` (`useEntityReport`、`ReportActions`)

### 4.2 业务-模板绑定 (v1.6 新增)

- **设计**: `06-design/05-business-template-binding.md`
- **数据模型**: `02-development/03-data-model.md` (entity_types / template_bindings / business_object_reports)
- **API**: `03-api/04-template-api.md` 中的 binding 部分

### 4.3 追溯与状态机

- **设计**: `06-design/03-traceability-and-state-machine.md`
- **数据**: `02-development/03-data-model.md`

### 4.4 API 帮助中心 (v1.7 新增)

- **方案**: `03-api/19-api-help-center.md`
- **Go 版 Swagger 落地**: `03-api/20-swagger-go-official-fallback.md`
- **新手说明**: `03-api/21-api-docs-readable-guide.md`
- **规则、编码与更新效果**: `03-api/22-api-rules-codes-and-change-effects.md`
- **SDK 示例**: `04-sdk/07-api-doc-sdk-examples.md`
- **OpenAPI 契约**: `contracts/openapi.yaml` (单一事实源)
- **官方兜底资源**: `third-party/swagger-ui-official` (`swagger-ui-dist@5.32.6`,已同步至 npm 最新发布版本)
- **同步脚本**: `scripts/sync-swagger-ui.ps1`
- **后端入口**: `backend-go/internal/api/handler/swagger.go`、`backend-go/cmd/swagger-server`

## 5. 阅读路径建议

- **新加入开发者**: `01-architecture/01-system-overview.md` → `02-development/01-quickstart.md` → `02-development/02-coding-standards.md` → `02-development/03-data-model.md`
- **前端开发**: `04-sdk/01-overview.md` → `04-sdk/02-frontend-template-sdk.md` → `03-api/`
- **后端开发**: `02-development/04-backend-modules.md` → `03-api/` → `02-development/05-extension-guide.md`
- **运维/SRE**: `05-operations/01-deployment.md` → `05-operations/02-monitoring.md` → `05-operations/04-troubleshooting.md`
- **产品/架构**: `06-design/01-business-flow.md` → `01-architecture/` → `06-design/05-business-template-binding.md`
- **第一次接 API 的同事**: `03-api/21-api-docs-readable-guide.md` → `04-sdk/07-api-doc-sdk-examples.md` → `/docs/swagger`
- **接口规范评审**: `03-api/22-api-rules-codes-and-change-effects.md` → `03-api/00-overview.md` → `contracts/openapi.yaml`
- **API 维护者 / 平台组**: `03-api/00-overview.md` → `03-api/19-api-help-center.md` → `03-api/20-swagger-go-official-fallback.md` → `contracts/openapi.yaml`

## 6. 文档维护

- **版本节奏**: 每个 Sprint 至少更新一次,与代码同步
- **变更规则**: 任何接口/数据模型变更必须同步更新 API 文档与架构图
- **Mermaid 校验**: `scripts/validate-mermaid-docs.py` 必须通过
- **PR 检查**: `.github/workflows/ci.yml` 包含 markdown lint 与 mermaid 校验

## 7. 反馈

- 文档问题: 在 GitHub 提 Issue(标签 `documentation`)
- 内部反馈: 企业 IM "智造管控-文档组" 群
