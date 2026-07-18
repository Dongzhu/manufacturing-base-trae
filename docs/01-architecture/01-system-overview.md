# 01 系统整体架构

> 版本: v1.6.0 | 状态: 正式版

## 1. 架构分层

```
┌──────────────────────────────────────────────────────────────────────────────┐
│                              客户端层                                       │
│  ┌──────────┐  ┌──────────┐  ┌──────────┐  ┌──────────┐  ┌──────────┐         │
│  │ Vue3 SPA │  │ React 18 │  │ Angular  │  │  H5/PDA  │  │  小程序  │         │
│  │ 后台     │  │ 大屏+AI  │  │ 流程表单 │  │ 扫码签收 │  │ Uni-app  │         │
│  └────┬─────┘  └────┬─────┘  └────┬─────┘  └────┬─────┘  └────┬─────┘         │
└───────┼──────────────┼──────────────┼──────────────┼──────────────┼────────────┘
        │              │              │              │              │
        └──────────────┴──────┬───────┴──────────────┴──────────────┘
                               ▼
┌──────────────────────────────────────────────────────────────────────────────┐
│                       API 网关 (Nginx + 自研网关)                            │
│  JWT │ RBAC │ 限流 │ 熔断 │ X-Trace-Id │ 灰度路由                              │
└──────────────────────────────────────────────────────────────────────────────┘
                               │
       ┌───────────────────────┼───────────────────────┐
       ▼                       ▼                       ▼
┌────────────────┐    ┌────────────────┐    ┌────────────────┐
│ Go 主服务      │    │ Python 服务    │    │ (可选) Java/C++│
│ :8080          │    │ :8083          │    │  :8081 / :8082 │
│ 14 业务域核心  │    │ OCR / AI /     │    │  财务/计算     │
│ 模板引擎       │    │ 版式报告生成   │    │  (可选扩展)    │
│ 状态机         │    │                │    │                │
└────────┬───────┘    └────────┬───────┘    └────────┬───────┘
         │                     │                     │
         └─────────────────────┼─────────────────────┘
                               ▼
┌──────────────────────────────────────────────────────────────────────────────┐
│  MySQL 8 主存 │ Redis 7 缓存 │ MinIO 对象存储 │  (可选 Kafka)               │
└──────────────────────────────────────────────────────────────────────────────┘
```

## 2. 架构原则

| # | 原则 | 说明 |
|---|------|------|
| 1 | 契约优先 | OpenAPI 3.1 定义全部接口,前后端及多语言后端均由此生成客户端/服务端 |
| 2 | 事件驱动 | 状态变更落 `traceability_events`,触发追溯链路与下游通知 |
| 3 | 可插拔后端 | 任一语言服务可独立承担全部 API;网关按 `X-Backend-Preference: go\|python` 路由 |
| 4 | 领域驱动 | 14 业务域 (Bounded Context) 严格分层,跨域调用走 service 总线 |
| 5 | 配置即数据 | 模板/流程/导航等通过数据库配置,避免硬编码 |

## 3. 技术选型

### 3.1 后端

| 层级 | 选型 | 说明 |
|------|------|------|
| 主后端 | Go 1.22 + Gin + GORM | 14 业务域核心、模板引擎、状态机 |
| 辅助后端 | Python 3.11 + FastAPI | OCR、版式报告生成 (PDF/DOCX/XLSX) |
| 数据库 | MySQL 8 | 主存,迁移化管理 (database/migrations) |
| 缓存 | Redis 7 | 鉴权会话、限流计数、字典缓存 |
| 对象存储 | MinIO | 文件、报告、图纸 |

### 3.2 前端

| 前端 | 框架/UI | 风格 | 核心页面 |
|------|---------|------|----------|
| Vue3 | Vite + Pinia + Naive UI | 玻璃态 | 全业务 CRUD、工作流、系统管理 |
| React | Vite + Zustand + Ant Design Pro | 深色大屏 | 3D 工厂、追溯图谱、AI 面板 |
| Angular | ng17 + Material | 严格表单 | 复杂审批表单 |

## 4. 模块总览

14 业务域按内部依赖分层:

```
[基础]        auth, user, role, work_scope, system_settings
   │
[主数据]      material, supplier, customer, project, batch, product, bom
   │
[业务核心]    purchase_order ─→ production_order ─→ shipment
              quality (IQC/IPQC/FQC/OQC) ─→ acceptance
              field_record ─→ installation ─→ asset
              goods_batch ─→ warehouse (inbound/outbound)
   │
[文档]        contract, invoice, custom, customs_payment
   │
[追溯/模板]   traceability_events, custom_templates, template_bindings
   │
[集成]        dataio (导入导出), approval, search, dashboard
```

## 5. 关键子系统

| 子系统 | 文档 | 关键能力 |
|--------|------|----------|
| 模板引擎 | `03-report-template-engine.md` | 自定义/套用/版本/回滚/绑定 |
| 业务-模板绑定 | `03-report-template-engine.md` §6 | entity_type + 多维上下文自动解析 |
| 状态机 | `06-design/03-traceability-and-state-machine.md` | 14 域 30+ 状态机 |
| 追溯体系 | `06-design/03-traceability-and-state-machine.md` | 跨节点正向/反向追溯 |
| 鉴权 RBAC | `06-security-architecture.md` | 用户/角色/工作范围 三元组 |

## 6. v1.6 重大变化 (本次)

- 引入 **业务-模板 binding** 体系 (`entity_types` + `template_bindings` + `business_object_reports`),打通"详情→数据→报告"链路
- `useEntityReport` composable 升级,支持 `legacy / binding` 双模式
- 6 个核心业务详情页接入 `ReportActions` binding 模式
- 模板状态机升级为 `draft → active → deprecated → archived`
- 新增模板版本快照与回滚
