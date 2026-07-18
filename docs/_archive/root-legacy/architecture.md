# 智造全链路管控系统 - 架构文档

> 版本: v1.0.0 | 状态: 正式版
> 本文档详细描述智造全链路管控系统的技术架构、模块设计和技术选型。

---

## 1. 系统架构概述

### 1.1 整体架构图

```
┌─────────────────────────────────────────────────────────────────────────────┐
│                         客户端层 (Web 3.0 / Web 4.0)                       │
├──────────────┬──────────────┬──────────────┬────────────────────────────────┤
│ Vue3 SPA     │ React 18 SPA │ Angular 17   │ H5 / PDA / 小程序 (Uni-app)    │
│ 主管理后台   │ 数据大屏+AI  │ 复杂流程表单 │ 扫码/签收/报工                 │
└──────┬───────┴──────┬───────┴──────┬───────┴───────────────┬────────────────┘
       │              │              │                       │
       └──────────────┼──────────────┼───────────────────────┘
                      ▼
┌─────────────────────────────────────────────────────────────────────────────┐
│                    API 网关 (Kong/APISIX) — Port 80/443                      │
│     JWT 认证 │ RBAC │ 限流熔断 │ 灰度路由 │ X-Trace-Id │ X-Backend-Preference│
└─────────────────────────────────────────────────────────────────────────────┘
                      │
       ┌──────────────┼──────────────┬──────────────┬──────────────┐
       ▼              ▼              ▼              ▼              ▼
┌────────────┐ ┌────────────┐ ┌────────────┐ ┌────────────┐ ┌────────────┐
│ Go 服务    │ │ Java 服务  │ │ C++ 服务   │ │ Python 服务│ │ Node 推送  │
│ :8080 核心 │ │ :8081 财务 │ │ :8082 计算 │ │ :8083 AI   │ │ :8084 WS   │
│ 采购/生产  │ │ 审批/报表  │ │ 设备/归档  │ │ OCR/预测   │ │ 实时通知   │
│ 仓储/物流  │ │ 合规审计   │ │ 视觉质检   │ │ 根因分析   │ │            │
└─────┬──────┘ └─────┬──────┘ └─────┬──────┘ └─────┬──────┘ └─────┬──────┘
      │              │              │              │              │
      └──────────────┴──────────────┴──────────────┴──────────────┘
                                    │
                      ┌─────────────┴─────────────┐
                      ▼                           ▼
              ┌───────────────┐           ┌───────────────┐
              │ Kafka 事件总线 │           │ Redis 缓存    │
              └───────┬───────┘           └───────────────┘
                      ▼
┌─────────────────────────────────────────────────────────────────────────────┐
│ PostgreSQL 16 │ TimescaleDB │ MinIO │ Elasticsearch │ ClickHouse            │
└─────────────────────────────────────────────────────────────────────────────┘
```

### 1.2 架构原则

1. **契约优先**：OpenAPI 3.1 定义全部接口，前后端及多语言后端均由此生成客户端/服务端桩代码
2. **事件驱动**：状态变更写入 `traceability_events`，经 Kafka 广播，支持 CQRS 读模型投影
3. **可插拔后端**：任一语言服务可独立承担全部 API；网关按 `X-Backend-Preference: go|java|cpp|python` 路由
4. **领域驱动**：按 14 业务域划分 Bounded Context，Go 为主实现，其他语言按专长分担或镜像实现

---

## 2. 技术栈详解

### 2.1 后端技术栈

| 层级 | 技术选型 | 说明 |
|------|----------|------|
| 主后端 | Go 1.22 + Gin + GORM + Wire | 高性能核心业务 |
| Java后端 | Spring Boot 3 + MyBatis-Plus | 财务、审批、复杂报表 |
| C++后端 | C++20 + Drogon + libpqxx | 高性能计算、设备对接、冷归档 |
| Python后端 | FastAPI + SQLAlchemy + Celery | AI、OCR、预测、报表 |
| 数据库 | PostgreSQL 16 + TimescaleDB | JSONB 支持动态模板；事件溯源 |
| 分析库 | ClickHouse | 报表/BI 分析 |
| 缓存 | Redis 7.2 Cluster | 多级缓存、分布式锁 |
| 消息队列 | Kafka 3.6 | 事件驱动、跨服务同步 |
| 对象存储 | MinIO | 文件、报告、图纸、备份 |
| 搜索 | Elasticsearch 8 | 全文检索、日志 |

### 2.2 前端技术栈

| 前端 | 框架/UI | 风格侧重 | 核心页面 |
|------|---------|----------|----------|
| Vue3 | Vite + Pinia + **Naive UI** | Web 3.0 玻璃态 | 全业务 CRUD、工作流、系统管理 |
| React | Vite + Zustand + **Ant Design Pro / Tailwind** | Web 4.0 深色大屏 | 3D 工厂、追溯图谱、AI 面板 |
| Angular | Angular 17 + NgRx + Material 3 | 企业表单 | 复杂审批、动态表单、权限配置 |

### 2.3 DevOps 技术栈

| 组件 | 技术 | 说明 |
|------|------|------|
| 容器 | Docker Compose（开发）+ K8s + Helm（生产） | |
| 网关 | Kong / APISIX | 认证、限流、灰度、路由 |
| 链路追踪 | OpenTelemetry + Jaeger | |
| 监控 | Prometheus + Grafana + Loki | |
| CI/CD | GitHub Actions / GitLab CI | |

---

## 3. 项目结构

```
manufacturing-base/
├── contracts/
│   └── openapi.yaml              # OpenAPI 3.1 契约（单一真相源）
├── database/
│   ├── migrations/               # SQL 迁移（源）
│   └── seeds/                    # 初始化数据
├── packages/
│   └── design-tokens/            # 共享设计 Token
├── backend-go/                   # Go 主后端
│   ├── cmd/
│   │   ├── server/              # 主服务入口
│   │   ├── migrate/             # 迁移工具
│   │   └── simulate/           # 模拟工具
│   ├── internal/
│   │   ├── api/
│   │   │   ├── handler/         # HTTP 处理层
│   │   │   ├── middleware/      # 中间件
│   │   │   ├── response/        # 响应封装
│   │   │   └── router/         # 路由配置
│   │   ├── domain/              # 领域模型（状态机）
│   │   ├── model/               # 数据模型
│   │   ├── pkg/                 # 公共包
│   │   └── service/             # 业务服务层
│   └── Dockerfile
├── backend-python/              # Python AI 服务
│   ├── app/
│   │   ├── main.py
│   │   ├── ocr_extractor.py
│   │   └── pdf_generator.py
│   └── Dockerfile
├── frontend-vue/               # Vue3 主管理端
│   ├── src/
│   │   ├── api/               # API 调用
│   │   ├── components/        # 公共组件
│   │   ├── composables/       # 组合式函数
│   │   ├── domain/            # 领域模型
│   │   ├── layouts/          # 布局组件
│   │   ├── router/           # 路由配置
│   │   ├── stores/           # Pinia 状态管理
│   │   ├── styles/           # 样式
│   │   ├── utils/            # 工具函数
│   │   └── views/            # 页面视图
│   └── Dockerfile
├── frontend-react/             # React 大屏+AI
├── frontend-angular/           # Angular 流程表单
├── deploy/
│   ├── docker-compose.dev.yml
│   └── docker-compose.yml
├── docs/
│   ├── design_master_plan.md  # 主设计方案
│   ├── design_plan1.md
│   ├── design_plan2.md
│   └── design_plan3.md
├── Makefile
└── README.md
```

---

## 4. 模块关系图

### 4.1 核心模块依赖关系

```
                    ┌─────────────┐
                    │   Gateway   │
                    └──────┬──────┘
                           │
         ┌─────────────────┼─────────────────┐
         │                 │                 │
    ┌────▼────┐       ┌────▼────┐       ┌────▼────┐
    │   Go    │       │  Java   │       │ Python  │
    │  Core   │       │ Finance │       │   AI    │
    └────┬────┘       └────┬────┘       └────┬────┘
         │                 │                 │
         └────────┬────────┴────────┬────────┘
                  │                 │
           ┌──────▼──────┐   ┌──────▼──────┐
           │ PostgreSQL  │   │    Kafka    │
           │   + Redis   │   │             │
           └─────────────┘   └──────┬──────┘
                                    │
                           ┌────────▼────────┐
                           │  Event Bus      │
                           │ traceability_* │
                           └─────────────────┘
```

### 4.2 业务模块层次

```
┌────────────────────────────────────────────────────────┐
│                   表现层 (Presentation)                 │
│  Vue3 SPA  │  React SPA  │  Angular SPA  │  H5/PDA  │
└────────────────────────────┬───────────────────────────┘
                           │
┌────────────────────────────▼───────────────────────────┐
│                   API 网关层 (API Gateway)              │
│         Kong/APISIX  │  JWT  │  RBAC  │  限流       │
└────────────────────────────┬───────────────────────────┘
                           │
┌────────────────────────────▼───────────────────────────┐
│                   业务服务层 (Business)                │
│  ┌─────────┐ ┌─────────┐ ┌─────────┐ ┌─────────┐   │
│  │ 采购模块 │ │ 生产模块 │ │ 质量模块 │ │ 仓储模块 │   │
│  └─────────┘ └─────────┘ └─────────┘ └─────────┘   │
│  ┌─────────┐ ┌─────────┐ ┌─────────┐ ┌─────────┐   │
│  │ 物流模块 │ │ 财务模块 │ │ 项目模块 │ │ 合同模块 │   │
│  └─────────┘ └─────────┘ └─────────┘ └─────────┘   │
└────────────────────────────┬───────────────────────────┘
                           │
┌────────────────────────────▼───────────────────────────┐
│                   数据访问层 (Data Access)              │
│     PostgreSQL  │  Redis  │  MinIO  │  Elasticsearch │
└────────────────────────────────────────────────────────┘
```

---

## 5. API 路由设计

### 5.1 模块路径前缀

| 前缀 | 模块 | 说明 |
|------|------|------|
| `/auth` | 认证授权 | 登录、刷新、用户信息 |
| `/purchase` | 采购 | 供应商、物料、采购订单 |
| `/production` | 生产 | BOM、工单、报工 |
| `/quality` | 质量 | 模板、检验、报告 |
| `/warehouse` | 仓储 | 入库、出库、库存 |
| `/logistics` | 物流 | 客户、销售订单、发货 |
| `/finance` | 财务 | 发票、收款、付款 |
| `/projects` | 项目 | 项目、批次 |
| `/templates` | 模板 | 自定义模板 |
| `/data` | 数据 | 导入导出 |
| `/traceability` | 追溯 | 事件、图谱 |
| `/ai` | AI | OCR、预测 |
| `/system` | 系统 | 用户、角色、权限 |
| `/files` | 文件 | 上传、下载 |

### 5.2 统一响应格式

```json
{
  "code": 0,
  "message": "success",
  "data": {},
  "trace_id": "uuid",
  "timestamp": "2026-06-11T08:00:00Z"
}
```

### 5.3 错误格式 (RFC 7807)

```json
{
  "type": "about:blank",
  "title": "Not Found",
  "status": 404,
  "detail": "The requested resource was not found",
  "instance": "/purchase/orders/123"
}
```

---

## 6. 数据模型设计

### 6.1 核心表结构

| 域 | 核心表 |
|----|--------|
| 系统 | users, roles, permissions, role_permissions, orgs, audit_logs |
| 主数据 | suppliers, customers, materials, products, carriers |
| 采购 | purchase_inquiries, purchase_orders, purchase_order_items, goods_receipts |
| 生产 | boms, bom_items, production_routings, routing_operations, production_orders, work_reports |
| 质量 | quality_templates, quality_inspections, defect_records, capa_records |
| 仓储 | warehouses, locations, inventory, inventory_transactions, stocktakes |
| 销售物流 | sales_orders, shipments, shipment_items, shipment_tracks, delivery_confirmations |
| 财务 | invoices, invoice_items, payments, receivables, payables |
| 项目 | projects, project_milestones, project_tasks, project_documents |
| 模板 | custom_templates, template_field_mappings, data_operations |
| 追溯 | traceability_events, traceability_links, serial_numbers |

### 6.2 通用字段规范

所有业务表包含：
```sql
created_at TIMESTAMPTZ DEFAULT NOW(),
updated_at TIMESTAMPTZ DEFAULT NOW(),
created_by UUID,
updated_by UUID,
deleted_at TIMESTAMPTZ,  -- 软删除
ext_attrs JSONB DEFAULT '{}'  -- 动态扩展字段
```

### 6.3 三层追溯标识

| 标识 | 粒度 | 用途 |
|------|------|------|
| `correlation_id` (TraceID) | 业务链路 | 一次完整业务流程 |
| `lot_no` | 批次 | 物料/成品批次 |
| `serial_no` | 序列号 | 一物一码 |

---

## 7. 状态机设计

### 7.1 采购单状态机

```
draft → submitted → approved|rejected → shipped → received → closed
                                                      ↓
                                                   cancelled
```

### 7.2 工单状态机

```
planned → released → in_progress → quality_check → completed → closed
                ↓                 ↓
              paused           scrapped
```

### 7.3 检验状态机

```
pending → in_progress → pass|fail|concession
```

### 7.4 发货状态机

```
created → picked → packed → shipped → in_transit → delivered|exception
                                                        ↓
                                                      closed
```

### 7.5 发票状态机

```
draft → sent → paid|overdue → closed
```

---

## 8. 部署架构

### 8.1 开发环境

```yaml
# docker-compose.dev.yml
services:
  postgres:
    image: postgres:16
    environment:
      POSTGRES_DB: manufacturing
      POSTGRES_USER: admin
      POSTGRES_PASSWORD: password
    ports:
      - "5432:5432"

  redis:
    image: redis:7-alpine
    ports:
      - "6379:6379"

  minio:
    image: minio/minio
    ports:
      - "9000:9000"

  backend-go:
    build: ./backend-go
    ports:
      - "8088:8088"
    depends_on:
      - postgres
      - redis

  frontend-vue:
    build: ./frontend-vue
    ports:
      - "3000:3000"
```

### 8.2 生产环境建议

- 使用 Kubernetes 进行容器编排
- PostgreSQL 主从复制
- Redis Cluster 模式
- MinIO 分布式模式
- Kafka 集群部署
- 前端 CDN 加速

---

## 9. 性能指标

| 指标 | 目标 |
|------|------|
| API P99（读） | < 200ms |
| API P99（写） | < 500ms |
| 并发 QPS | ≥ 10,000 |
| 首屏加载 | < 1.5s |
| 导入 10 万行 | < 5min（异步） |

---

## 10. 安全设计

- HTTPS 全站加密
- JWT + Refresh Token 认证
- RBAC + 行级数据权限
- SQL 注入/XSS/CSRF 防护
- 接口签名 + 防重放（timestamp + nonce）
- 敏感字段加密存储
- 操作日志完整记录

---

*文档版本: v1.0.0 | 最后更新: 2026-06-16*
