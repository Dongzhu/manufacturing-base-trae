# 智造全链路管控系统 — 统一主设计方案

> **版本**: v1.0.0 | **状态**: 权威基准文档  
> 综合 `design_plan1.md`、`design_plan2.md`、`design_plan3.md` 全量分析，消除冲突、统一标准，可直接驱动 Cursor / TRAE 完成 100% 功能闭环。

---

## 目录

1. [项目定位与目标](#1-项目定位与目标)
2. [统一技术决策（冲突消解）](#2-统一技术决策冲突消解)
3. [系统总体架构](#3-系统总体架构)
4. [14 大业务域详细设计](#4-14-大业务域详细设计)
5. [全链路追溯与审计机制](#5-全链路追溯与审计机制)
6. [自定义模板与导入导出引擎](#6-自定义模板与导入导出引擎)
7. [UI/UX 设计规范（Web 3.0 + Web 4.0）](#7-uiux-设计规范web-30--web-40)
8. [多语言后端协作策略](#8-多语言后端协作策略)
9. [数据库统一设计](#9-数据库统一设计)
10. [API 契约与接口规范](#10-api-契约与接口规范)
11. [Monorepo 项目结构](#11-monorepo-项目结构)
12. [分阶段开发路线图](#12-分阶段开发路线图)
13. [性能、安全与运维标准](#13-性能安全与运维标准)
14. [验收场景与交付清单](#14-验收场景与交付清单)
15. [AI 驱动开发提示词库](#15-ai-驱动开发提示词库)

---

## 1. 项目定位与目标

### 1.1 系统定位

智能制造企业的**数字神经中枢**，打通从原材料/部件采购 → 生产装配 → 质量检验（含自定义模板与自动报告）→ 仓储 → 发货 → 物流跟踪 → 到货签收 → 开票 → 付款 → 项目数据存档备份 → 项目管理的**全生命周期**。

### 1.2 核心目标

| 维度 | 要求 |
|------|------|
| 可控 | 每个环节状态机驱动，审批流、权限、超时催办 |
| 可查 | 任意业务对象多维度检索、穿透查询 |
| 可追溯 | TraceID / Lot 号 / 序列号贯穿全链路 |
| 可审计 | 事件溯源 + 操作日志 + 数字签名，不可篡改 |
| 智能化 | AI 录入、异常预警、预测分析、根因分析 |
| 可定制 | 自定义模板、导入导出、字段映射、样式配置 |
| 多端 | Vue3 / React / Angular 三套完整前端 + H5/PDA |

### 1.3 非功能目标

- API P99 响应 < 200ms（读）/ < 500ms（写）
- 并发支持 ≥ 10,000 QPS（Go 主服务集群）
- 可用性 ≥ 99.9%
- 前端 Lighthouse ≥ 90
- 测试覆盖率 ≥ 80%（核心业务）

---

## 2. 统一技术决策（冲突消解）

三份文档存在部分差异，以下为本项目**唯一权威选型**：

| 决策项 | 统一选型 | 说明 |
|--------|----------|------|
| 主数据库 | **PostgreSQL 16 + TimescaleDB** | JSONB 支持动态模板；事件溯源；plan1 更完整 |
| 分析库 | **ClickHouse** | 报表/BI 分析（plan3） |
| 时序库 | **TimescaleDB**（设备数据） | 与 PG 统一栈，降低运维复杂度 |
| 缓存 | Redis 7.2 Cluster | 多级缓存、分布式锁 |
| 消息队列 | **Kafka 3.6** | 事件驱动、跨服务同步 |
| 对象存储 | MinIO | 文件、报告、图纸、备份 |
| 搜索 | Elasticsearch 8 | 全文检索、日志 |
| API 契约 | **OpenAPI 3.1** | 单一真相源，生成各语言客户端 |
| 主后端 | **Go 1.22 + Gin + GORM + Wire** | 高性能核心业务 |
| Java 后端 | Spring Boot 3 + MyBatis-Plus | 财务、审批、复杂报表 |
| C++ 后端 | C++20 + Drogon + libpqxx | 高性能计算、设备对接、冷归档 |
| Python 后端 | FastAPI + SQLAlchemy + Celery | AI、OCR、预测、报表 |
| Vue3 前端 | Vite + Pinia + **Naive UI** | 主管理端，Web 3.0 玻璃态 |
| React 前端 | Vite + Zustand + **Ant Design Pro / Tailwind** | 数据大屏 + AI 分析，Web 4.0 |
| Angular 前端 | Angular 17 + NgRx + Material 3 | 复杂表单/流程 |
| 网关 | Kong / APISIX | 认证、限流、灰度、路由 |
| 容器 | Docker Compose（开发）+ K8s + Helm（生产） | |
| 链路追踪 | OpenTelemetry + Jaeger | |
| 监控 | Prometheus + Grafana + Loki | |

---

## 3. 系统总体架构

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

### 3.1 架构原则

1. **契约优先**：OpenAPI 3.1 定义全部接口，前后端及多语言后端均由此生成客户端/服务端桩代码。
2. **事件驱动**：状态变更写入 `traceability_events`，经 Kafka 广播，支持 CQRS 读模型投影。
3. **可插拔后端**：任一语言服务可独立承担全部 API；网关按 `X-Backend-Preference: go|java|cpp|python` 路由。
4. **领域驱动**：按 14 业务域划分 Bounded Context，Go 为主实现，其他语言按专长分担或镜像实现。

---

## 4. 14 大业务域详细设计

### 4.1 供应商与采购（SRM）

**实体**：`suppliers`, `materials`, `purchase_inquiries`, `purchase_orders`, `purchase_order_items`, `goods_receipts`

**流程**：
```
询价 → 比价 → 采购单(draft) → 审批(submitted→approved) → 发送供应商
  → 到货确认 → IQC 质检 → 采购入库 → 对账 → 应付 → 付款
```

**状态机**：`draft → submitted → approved | rejected → shipped → received → closed | cancelled`

**关键能力**：
- 供应商资质、评分、黑名单
- 采购单 CRUD + 审批流 + 批量导入导出
- 自动生成 TraceID，关联 Lot 号
- 采购合同 PDF 按模板生成

### 4.2 生产装配（MES）

**实体**：`products`, `boms`, `bom_items`, `production_routings`, `routing_operations`, `production_orders`, `work_reports`, `workcenters`, `equipment`

**流程**：
```
工单创建 → BOM 分解 → 排程(APS) → 领料出库 → 工序报工(多工序)
  → IPQC → 完工 → 成品入库 → FQC/OQC
```

**状态机**：`planned → released → in_progress → quality_check → completed → closed`

**关键能力**：
- BOM 版本控制、替代料
- 甘特图排程、车间看板
- 工位终端/PDA 报工
- 序列号/批次一物一码

### 4.3 质量管理（QMS）— 核心亮点

**实体**：`quality_templates`, `quality_inspections`, `defect_records`, `capa_records`

**检验类型**：IQC（来料）、IPQC（过程）、FQC（成品）、OQC（出货）

**自定义模板 schema 示例**：
```json
{
  "fields": [
    {"key": "dimension_a", "type": "number", "label": "尺寸A(mm)", "required": true, "min": 9.8, "max": 10.2},
    {"key": "surface", "type": "select", "options": ["合格","不合格","特采"]},
    {"key": "photo", "type": "image", "maxCount": 5},
    {"key": "remark", "type": "text"}
  ],
  "judgment": {"rule": "all_pass", "failActions": ["rework","scrap","concession"]}
}
```

**关键能力**：
- 拖拽式模板设计器（前端）
- 检验数据 JSONB 存储，按模板校验
- 一键生成 PDF/Word 质检报告
- SPC 统计、不良品 CAPA、质量穿透追溯

### 4.4 仓储（WMS）

**实体**：`warehouses`, `locations`, `inventory`, `inventory_transactions`, `stocktakes`

**类型**：raw / wip / finished / defective

**关键能力**：
- 多仓库、库位、批次/序列号管理
- 入库/出库/移库/盘点/调整
- 安全库存预警
- PDA 扫码作业
- 3D 仓库可视化（React Three.js）

### 4.5 发货管理

**实体**：`sales_orders`, `shipments`, `shipment_items`, `packing_lists`

**流程**：销售订单 → 拣货 → 打包 → 发货单 → 承运商分配 → 出库扣减

### 4.6 物流跟踪

**实体**：`carriers`, `shipments`, `shipment_tracks`, `delivery_confirmations`

**对接**：快递鸟 / 17Track / 菜鸟（抽象 CarrierAdapter 接口）

**能力**：轨迹轮询/Webhook、地图展示、异常预警、ETA 预测（Python）

### 4.7 到货签收

**能力**：扫码签收、电子签名、拍照存证、异常记录、签收单回传 MinIO

### 4.8 开票与财务

**实体**：`invoices`, `payments`, `receivables`, `payables`, `reconciliations`

**流程**：发货/签收完成 → 开票申请 → 发票录入 → 应收 → 收款核销 / 应付 → 付款

### 4.9 项目管理

**实体**：`projects`, `project_milestones`, `project_tasks`, `project_documents`, `project_costs`

**能力**：立项、甘特图、成员、文档、成本归集、与工单/采购关联

### 4.10 数据存档与备份

**策略**：
- 热数据：PostgreSQL 主库（近 12 个月）
- 温数据：归档 Schema / 分区表
- 冷数据：MinIO + C++ 归档服务迁移

**能力**：定时快照、一键恢复、备份报告、保留策略配置

### 4.11 全链路追溯与审计

见 [第 5 节](#5-全链路追溯与审计机制)

### 4.12 自定义模板与报表引擎

见 [第 6 节](#6-自定义模板与导入导出引擎)

### 4.13 智能跟踪与预警

- 订单/工单状态机 + 超时规则引擎
- WebSocket 实时推送
- AI 预测：交期延迟、库存短缺、质量异常（Python）
- 通知渠道：站内信、邮件、Webhook

### 4.14 系统管理与集成

- 组织/用户/角色/权限（RBAC + 数据权限）
- SSO/OAuth2、API Key
- 操作日志、登录日志
- ERP/MES 对接（可选 REST/Webhook）

---

## 5. 全链路追溯与审计机制

### 5.1 三层追溯标识

| 标识 | 粒度 | 用途 |
|------|------|------|
| `correlation_id` (TraceID) | 业务链路 | 一次完整业务流程 |
| `lot_no` | 批次 | 物料/成品批次 |
| `serial_no` | 序列号 | 一物一码 |

### 5.2 事件溯源表

```sql
CREATE TABLE traceability_events (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    event_id        UUID NOT NULL DEFAULT gen_random_uuid(),
    event_type      VARCHAR(80) NOT NULL,
    aggregate_type  VARCHAR(50) NOT NULL,
    aggregate_id    UUID NOT NULL,
    correlation_id  UUID,
    causation_id    UUID,
    event_data      JSONB NOT NULL,
    metadata        JSONB,
    user_id         UUID,
    source_ip       INET,
    user_agent      TEXT,
    signature       TEXT,
    occurred_at     TIMESTAMPTZ DEFAULT NOW()
);
CREATE INDEX idx_trace_agg ON traceability_events(aggregate_type, aggregate_id);
CREATE INDEX idx_trace_corr ON traceability_events(correlation_id);
CREATE INDEX idx_trace_time ON traceability_events(occurred_at DESC);
```

### 5.3 追溯图谱 API

```
GET /api/v1/traceability/graph?trace_id={id}&depth=5
GET /api/v1/traceability/timeline?aggregate_type=purchase_order&aggregate_id={uuid}
GET /api/v1/traceability/penetrate?lot_no={lot}
```

### 5.4 审计要求

- 所有写操作记录 before/after 快照（metadata）
- 关键操作（质检判定、签收、付款）RSA 数字签名
- 审计报告导出 PDF，含 hash 校验链

---

## 6. 自定义模板与导入导出引擎

### 6.1 模板类型

| 类型 | 格式 | 用途 |
|------|------|------|
| form | JSON Schema | 动态表单（质检、审批） |
| document | HTML/Word | 单据、报告 |
| export | Excel/CSV | 数据导出 |
| import | Excel/CSV | 批量导入映射 |
| label | ZPL/PDF | 条码标签 |

### 6.2 核心表

```sql
CREATE TABLE custom_templates (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    template_code   VARCHAR(50) UNIQUE NOT NULL,
    template_name   VARCHAR(100) NOT NULL,
    entity_type     VARCHAR(50) NOT NULL,
    template_type   VARCHAR(20) NOT NULL,
    content         TEXT NOT NULL,
    css_style       TEXT,
    data_mapping    JSONB,
    version         INTEGER DEFAULT 1,
    is_default      BOOLEAN DEFAULT false,
    created_at      TIMESTAMPTZ DEFAULT NOW()
);

CREATE TABLE data_operations (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    operation_type  VARCHAR(10) NOT NULL,
    entity_type     VARCHAR(50) NOT NULL,
    template_id     UUID REFERENCES custom_templates(id),
    file_name       VARCHAR(255),
    file_url        TEXT,
    record_count    INTEGER,
    status          VARCHAR(20),
    error_log       TEXT,
    created_by      UUID,
    started_at      TIMESTAMPTZ,
    completed_at    TIMESTAMPTZ
);
```

### 6.3 渲染 API

```
POST /api/v1/templates/render
Body: { "template_id": "uuid", "data": {...}, "format": "pdf|excel|word|html" }
Response: application/octet-stream

POST /api/v1/data/import
Body: multipart/form-data (file + template_id + entity_type)

POST /api/v1/data/export
Body: { "template_id", "filters", "format" }
```

### 6.4 各语言实现

| 语言 | 库 |
|------|-----|
| Go | excelize, chromedp/wkhtmltopdf, unioffice |
| Java | Apache POI, JasperReports, iText |
| Python | Jinja2, WeasyPrint, openpyxl, pandas |
| C++ | libxl, wkhtmltopdf CLI |

### 6.5 AI 辅助录入

- OCR：Python + PaddleOCR / Tesseract
- 字段映射：LLM 辅助列头识别
- 接口：`POST /api/v1/ai/extract` → 结构化 JSON

---

## 7. UI/UX 设计规范（Web 3.0 + Web 4.0）

### 7.1 设计理念

- **Web 3.0**：玻璃态、渐变、3D 元素、科技感、去中心化视觉隐喻
- **Web 4.0**：AI 助手悬浮、超自动化、实时数据流、沉浸式、低代码

### 7.2 设计 Token（三前端共享 `packages/design-tokens`）

```scss
:root {
  --color-primary: #165DFF;
  --color-success: #00B42A;
  --color-warning: #FF7D00;
  --color-danger:  #F53F3F;
  --color-info:    #86909C;

  --bg-deep:       #0F172A;
  --bg-card:       rgba(30, 41, 59, 0.7);
  --text-primary:  #E2E8F0;
  --text-secondary:#94A3B8;

  --glass-bg:      rgba(255, 255, 255, 0.08);
  --glass-border:  rgba(255, 255, 255, 0.15);
  --glass-blur:    12px;
  --radius-lg:     16px;
  --radius-xl:     24px;

  --gradient-primary: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
  --neon-glow: 0 0 10px rgba(22, 93, 255, 0.5);
}
```

### 7.3 三前端分工

| 前端 | 框架/UI | 风格侧重 | 核心页面 |
|------|---------|----------|----------|
| Vue3 | Naive UI | Web 3.0 玻璃态 | 全业务 CRUD、工作流、系统管理 |
| React | Ant Design Pro + Three.js | Web 4.0 深色大屏 | 3D 工厂、追溯图谱、AI 面板 |
| Angular | Material 3 | 企业表单 | 复杂审批、动态表单、权限配置 |

### 7.4 通用布局

```
┌──────────────────────────────────────────────────┐
│ TopBar: Logo | 全局搜索 | 通知 | AI助手 | 用户    │
├────────┬─────────────────────────────────────────┤
│ Side   │  Breadcrumb                             │
│ Nav    │  ┌─────────────────────────────────┐   │
│ (折叠) │  │ 主内容区 (玻璃态卡片)            │   │
│        │  └─────────────────────────────────┘   │
└────────┴─────────────────────────────────────────┘
```

### 7.5 交互规范

- 复杂表单：步骤条（Steps）
- 关键操作：二次确认 + 审计记录
- 表格：虚拟滚动、列自定义、批量操作、Excel 导出
- 实时：WebSocket 推送状态变更
- 无障碍：WCAG 2.1 AA

### 7.6 响应式布局与多端自动适配

#### 7.6.1 断点体系（Mobile First）

| 断点 Token | 宽度 | 典型设备 | 布局策略 |
|------------|------|----------|----------|
| `xs` | < 576px | 手机竖屏 | 底部导航、单列、全宽卡片 |
| `sm` | 576–767px | 手机横屏/小平板 | 折叠侧栏、双列 KPI |
| `md` | 768–1023px | 平板 | 可折叠侧栏、表格横向滚动 |
| `lg` | 1024–1439px | 笔记本 | 标准侧栏 + 主内容 |
| `xl` | 1440–1919px | 桌面 | 宽侧栏、多列仪表盘 |
| `2xl` | ≥ 1920px | 大屏/4K | 数据大屏、多面板并列 |

```scss
// packages/design-tokens/breakpoints.scss
$breakpoints: (
  xs: 0,
  sm: 576px,
  md: 768px,
  lg: 1024px,
  xl: 1440px,
  2xl: 1920px
);
```

#### 7.6.2 自适应布局规则

| 区域 | 桌面 (lg+) | 平板 (md) | 手机 (xs-sm) |
|------|------------|-----------|--------------|
| 侧边导航 | 固定 240px，可折叠至 64px | 抽屉式 Overlay | 底部 Tab + 汉堡菜单 |
| 顶栏 | 完整：搜索/通知/AI/用户 | 隐藏搜索，保留通知 | 仅 Logo + 菜单按钮 |
| 主内容 | 12 列 Grid，间距 24px | 8 列 Grid，间距 16px | 4 列 Grid，间距 12px |
| 数据表格 | 全列展示 | 隐藏次要列，横向滚动 | 卡片列表模式 |
| 表单 | 双列布局 | 单列布局 | 单列 + 大触控目标 (≥44px) |
| 弹窗/抽屉 | Modal 居中 | Drawer 右侧 60% | Drawer 全屏 |

#### 7.6.3 多端形态与实现

| 端 | 技术方案 | 适配要点 |
|----|----------|----------|
| **PC Web** | Vue3 / React / Angular SPA | 标准响应式 Grid + 侧栏布局 |
| **平板** | 同上 + Touch 优化 | 手势滑动、更大点击区域 |
| **手机 H5** | Vue3 响应式 + Vant 移动组件（可选） | 底部导航、下拉刷新、扫码 |
| **PDA 仓储** | Vue3 精简页 + 大按钮 + 扫码 API | 横屏优先、离线队列（Phase 2） |
| **数据大屏** | React 独立路由 `/screen` | `vw/vh` 缩放、`resize` 自适应 16:9 / 32:9 |
| **小程序** | Uni-app（Phase 3） | 共享 OpenAPI 客户端 |

#### 7.6.4 技术实现清单（三前端统一）

1. **CSS**：`clamp()` 流体字号、`min()/max()` 间距、Container Queries（`@container`）
2. **Vue3**：`useBreakpoints()` composable（`matchMedia` + `resize` 监听）
3. **React**：自定义 `useMediaQuery` Hook 或 `react-responsive`
4. **Angular**：`BreakpointObserver`（CDK Layout）
5. **图片**：`srcset` + WebP、`loading="lazy"`
6. **视口**：`<meta name="viewport" content="width=device-width, initial-scale=1, viewport-fit=cover">`
7. **安全区**：`env(safe-area-inset-*)` 适配刘海屏/底部横条
8. **触控**：`touch-action`、禁用 300ms 延迟、`pointer: coarse` 媒体查询

#### 7.6.5 响应式组件规范

```
packages/design-tokens/
├── breakpoints.scss      # 断点变量
├── responsive-mixins.scss # @mixin respond-to($bp)
└── index.css             # 导出 CSS 变量

各前端 layouts/
├── AppShell.vue/tsx      # 自适应外壳（侧栏/底栏切换）
├── ResponsiveGrid.vue    # 自动列数 Grid
└── AdaptiveTable.vue     # 桌面表格 / 移动卡片自动切换
```

#### 7.6.6 验收标准

- Chrome DevTools 设备模拟：iPhone SE / iPad / 1920×1080 / 4K 无横向溢出
- Lighthouse「移动端」评分 ≥ 85
- 触控目标最小 44×44px（WCAG 2.5.5）
- 横竖屏切换布局不崩溃
- 大屏 `scale-to-fit` 数据看板不变形

---

## 8. 多语言后端协作策略

### 8.1 职责分工（推荐，可全部镜像）

| 服务 | 端口 | 主责模块 | 可独立全功能 |
|------|------|----------|--------------|
| Go | 8080 | 采购、生产、仓储、物流、追溯、模板 | ✅ |
| Java | 8081 | 财务、审批、复杂报表、合规 | ✅ |
| C++ | 8082 | 设备采集、视觉质检、冷归档、加密 | ✅ |
| Python | 8083 | AI/OCR、预测、根因、报表渲染 | ✅ |

### 8.2 协作模式

1. **独立模式**：网关 100% 路由到单一语言服务
2. **混合模式**：按模块路由（默认 Go，AI 请求 → Python）
3. **灰度模式**：同接口多实现，按权重分流 A/B

### 8.3 网关路由配置

```yaml
# 示例：Kong 路由
routes:
  - path: /api/v1/ai/*
    service: python-service
  - path: /api/v1/finance/*
    service: java-service
  - path: /api/v1/archive/*
    service: cpp-service
  - path: /api/v1/*
    service: go-service
```

### 8.4 统一响应格式

```json
{
  "code": 0,
  "message": "success",
  "data": {},
  "trace_id": "uuid",
  "timestamp": "2026-06-11T08:00:00Z"
}
```

错误遵循 **RFC 7807 Problem Details**。

---

## 9. 数据库统一设计

### 9.1 表域划分（共 60+ 表）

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

### 9.2 通用字段规范

所有业务表包含：
```sql
created_at TIMESTAMPTZ DEFAULT NOW(),
updated_at TIMESTAMPTZ DEFAULT NOW(),
created_by UUID,
updated_by UUID,
deleted_at TIMESTAMPTZ,  -- 软删除
ext_attrs JSONB DEFAULT '{}'  -- 动态扩展字段
```

### 9.3 迁移工具

- Go: golang-migrate
- Java: Flyway
- Python: Alembic
- 共享：`/database/migrations/` SQL 源文件

---

## 10. API 契约与接口规范

### 10.1 版本与路径

- 基础路径：`/api/v1`
- 认证：`Authorization: Bearer {jwt}`
- 追踪：`X-Trace-Id`, `X-Request-Id`
- 后端选择：`X-Backend-Preference: go|java|cpp|python`

### 10.2 模块路径前缀

| 前缀 | 模块 |
|------|------|
| `/auth` | 认证授权 |
| `/purchase` | 采购 |
| `/production` | 生产 |
| `/quality` | 质量 |
| `/warehouse` | 仓储 |
| `/logistics` | 物流发货 |
| `/finance` | 财务 |
| `/projects` | 项目 |
| `/templates` | 模板引擎 |
| `/data` | 导入导出 |
| `/traceability` | 追溯 |
| `/ai` | AI 服务 |
| `/system` | 系统管理 |
| `/archive` | 存档备份 |

### 10.3 OpenAPI 工作流

```
1. 编写 contracts/openapi.yaml（单一真相源）
2. make generate-api → 生成 TS/Go/Java/Python 客户端
3. CI 校验：契约变更必须同步生成物
4. 契约测试：Pact / Dredd
```

---

## 11. Monorepo 项目结构

```
manufacturing-base/
├── contracts/
│   └── openapi.yaml              # OpenAPI 3.1 契约
├── database/
│   ├── migrations/               # SQL 迁移（源）
│   └── seeds/                    # 初始化数据
├── packages/
│   └── design-tokens/            # 共享设计 Token
├── backend-go/                   # Go 主后端
│   ├── cmd/server/
│   ├── internal/{domain,infra,api}/
│   ├── migrations/
│   └── Dockerfile
├── backend-java/
├── backend-cpp/
├── backend-python/
├── frontend-vue/                 # Vue3 主管理端
├── frontend-react/               # React 大屏+AI
├── frontend-angular/             # Angular 流程表单
├── gateway/                      # Kong/APISIX 配置
├── deploy/
│   ├── docker-compose.yml
│   ├── docker-compose.dev.yml
│   └── k8s/helm/
├── scripts/
│   ├── deploy.sh
│   ├── backup.sh
│   └── generate-api.sh
├── tests/
│   ├── e2e/
│   └── load/k6/
├── docs/
│   ├── design_master_plan.md     # 本文档
│   └── api/
├── Makefile
├── .env.example
└── README.md
```

---

## 12. 分阶段开发路线图

### Phase 0 — 基础设施（Week 1-2）

- [ ] Monorepo 骨架 + docker-compose
- [ ] OpenAPI 契约 v0.1
- [ ] PostgreSQL 迁移 + RBAC 表
- [ ] Go 服务 Hello World + JWT 认证
- [ ] Vue3 登录页 + 布局框架
- [ ] CI：lint + test + build

### Phase 1 — MVP 核心链路（Week 3-8）

- [ ] 采购：供应商 + 采购单 + 审批 + 入库
- [ ] 生产：BOM + 工单 + 报工
- [ ] 质量：模板 + IQC/IPQC + 报告生成
- [ ] 仓储：入库/出库/库存
- [ ] 发货 + 基础物流状态
- [ ] 追溯：事件写入 + 时间轴
- [ ] Vue3 全模块页面
- [ ] 模板引擎 v1（Excel/PDF）

### Phase 2 — 扩展闭环（Week 9-14）

- [ ] 物流对接 + 签收 + 电子签名
- [ ] 财务：开票/付款/对账
- [ ] 项目管理
- [ ] React 大屏 + 追溯图谱
- [ ] Angular 复杂表单
- [ ] 导入导出完整流程
- [ ] WebSocket 实时推送

### Phase 3 — 多语言 + AI（Week 15-20）

- [ ] Java 财务/报表服务
- [ ] Python AI/OCR/预测
- [ ] C++ 归档/设备接口
- [ ] 网关多后端路由
- [ ] 三前端后端切换器

### Phase 4 — 生产就绪（Week 21-24）

- [ ] K8s Helm Chart
- [ ] 性能压测 + 优化（k6, pprof）
- [ ] 备份归档策略
- [ ] 安全审计 + 渗透测试
- [ ] 用户手册 + 运维手册
- [ ] E2E 验收测试

---

## 13. 性能、安全与运维标准

### 13.1 性能

| 指标 | 目标 |
|------|------|
| API P99（读） | < 200ms |
| API P99（写） | < 500ms |
| 并发 QPS | ≥ 10,000 |
| 首屏加载 | < 1.5s |
| 导入 10 万行 | < 5min（异步） |

**优化手段**：Redis 多级缓存、读写分离、Kafka 异步、连接池、索引优化、前端虚拟滚动/懒加载。

### 13.2 安全

- HTTPS 全站、JWT + Refresh Token
- RBAC + 行级数据权限
- SQL 注入/XSS/CSRF 防护
- 接口签名 + 防重放（timestamp + nonce）
- 敏感字段加密存储
- 等保二级对齐（可选）

### 13.3 运维

- Prometheus 指标 + Grafana 仪表盘
- Loki 日志 + Jaeger 链路
- 定时备份：PG pg_dump + MinIO 增量
- HPA 自动伸缩
- 告警：PagerDuty / 钉钉 Webhook

---

## 14. 验收场景与交付清单

### 14.1 端到端验收场景

**场景 A — 全链路闭环**：
1. 创建采购单 → 自动生成 TraceID
2. 审批通过 → 供应商发货 → IQC 检验 → 报告 PDF 自动生成
3. 入库 → 创建生产工单 → 领料 → 报工 → IPQC
4. 完工 → FQC → 成品入库
5. 创建发货单 → 物流轨迹实时显示
6. 客户扫码签收 → 触发开票 → 收款核销
7. 任意节点查看审计日志 + 追溯图谱
8. 数据按策略归档

**场景 B — 多后端切换**：切换 `X-Backend-Preference`，全流程无功能缺失。

**场景 C — 自定义模板**：上传 Word 质检模板 → 填入数据 → PDF 完美还原。

**场景 D — 三前端**：Vue/React/Angular 均可独立完成场景 A。

### 14.2 交付清单

1. 设计方案文档（本文档 + 子模块详设）
2. OpenAPI 3.1 契约 + Swagger UI
3. 数据库迁移脚本 + Seed 数据
4. Go/Java/C++/Python 四套后端完整源码
5. Vue3/React/Angular 三套前端完整源码
6. Docker Compose + K8s Helm
7. CI/CD 流水线配置
8. 单元/集成/E2E/压测脚本
9. 用户手册 + 管理员手册 + 运维手册

---

## 15. AI 驱动开发提示词库

> 以下提示词按执行顺序排列，可直接复制到 Cursor / TRAE。  
> **规则**：每次只执行一个提示词；完成后运行测试再继续；以 `contracts/openapi.yaml` 为契约基准。

---

### 15.0 全局上下文提示词（每次对话首条粘贴）

```markdown
你是资深系统架构师，正在开发「智造全链路管控系统」。

【强制约束】
- Monorepo 根目录：manufacturing-base/
- 数据库：PostgreSQL 16，禁止 MySQL
- API 契约：contracts/openapi.yaml（OpenAPI 3.1），所有后端必须实现
- 主后端：Go 1.22 + Gin + GORM + Wire，Clean Architecture
- 响应格式：{ code, message, data, trace_id, timestamp }
- 错误格式：RFC 7807 Problem Details
- 所有写操作写入 traceability_events 表
- 业务表含 ext_attrs JSONB、软删除 deleted_at
- 代码必须可编译运行，含测试，不省略关键实现
- 遵循 docs/design_master_plan.md 架构决策

【当前任务】
（在此填写具体任务）
```

---

### 15.1 Phase 0 — 项目初始化

```markdown
请为 manufacturing-base 创建完整 Monorepo 骨架：

1. 目录结构（见 design_master_plan.md 第 11 节）
2. contracts/openapi.yaml v0.1：health、auth/login、auth/me
3. docker-compose.dev.yml：PostgreSQL 16、Redis 7、MinIO、Kafka、Zookeeper
4. backend-go：Gin + GORM + Wire + Zap + golang-migrate，GET /health 返回 { status: "ok" }
5. frontend-vue：Vite + Vue3 + TS + Pinia + Naive UI，登录页（Web 3.0 玻璃态）
6. frontend-react：Vite + React18 + TS + Ant Design Pro 占位
7. frontend-angular：Angular 17 占位
8. Makefile：dev、test、migrate、generate-api
9. .env.example、.gitignore、README.md
10. 每个服务 Dockerfile（多阶段构建）

要求：make dev 可启动基础设施 + Go 后端 + Vue 前端。
输出所有文件完整代码，不要省略。
```

---

### 15.2 Phase 0 — 数据库全量迁移

```markdown
基于 design_master_plan.md 第 9 节，生成 PostgreSQL 完整迁移：

1. database/migrations/000001_init.up.sql：全部 60+ 表
   - 系统/RBAC、主数据、采购、生产、质量、仓储、物流、财务、项目、模板、追溯
2. 000001_init.down.sql：回滚
3. database/seeds/001_roles_permissions.sql：admin/operator/inspector 角色
4. backend-go/internal/model/：全部 GORM Model
5. 索引优化：traceability_events、inventory、purchase_orders 等高频查询

要求：含 COMMENT ON、外键、CHECK 约束、updated_at 触发器。
```

---

### 15.3 Phase 1 — Go 认证与 RBAC

```markdown
在 backend-go 实现认证授权模块：

1. POST /api/v1/auth/login → JWT access + refresh token
2. POST /api/v1/auth/refresh
3. GET /api/v1/auth/me
4. RBAC 中间件：检查 roles + permissions
5. 数据权限：按 org_id 过滤
6. 用户/角色/权限 CRUD API
7. 密码 bcrypt、登录失败锁定
8. 所有操作写 audit_logs + traceability_events
9. 单元测试 + 集成测试
10. 更新 contracts/openapi.yaml

分层：api/handler → service → repository → model
使用 Wire 依赖注入。
```

---

### 15.4 Phase 1 — Go 采购模块

```markdown
在 backend-go 实现完整采购模块（对齐 OpenAPI）：

【API】
- 供应商 CRUD + 搜索分页
- 采购单 CRUD
- POST /purchase/orders/{id}/submit|approve|reject|close
- POST /purchase/orders/import（Excel，template_id）
- POST /purchase/orders/export
- GET /purchase/traceability/{orderId}

【业务】
- 状态机：draft→submitted→approved→shipped→received→closed
- 创建时生成 correlation_id (TraceID)
- 事务 + 事件溯源
- Redis 缓存列表/详情

【测试】
- 状态流转测试、导入导出测试、追溯测试

更新 openapi.yaml、迁移脚本、Vue3 采购页面（下一步单独做）。
```

---

### 15.5 Phase 1 — Go 生产模块

```markdown
在 backend-go 实现生产模块：

1. 产品/BOM CRUD（版本控制、替代料）
2. 工艺路线 + 工序 CRUD
3. 生产工单：创建、下达、开工、报工、完工、关闭
4. 领料关联仓储出库
5. 排程 API（简化 APS：按优先级+交期）
6. 工单状态机 + 事件溯源
7. 序列号/批次号生成
8. 完整测试 + OpenAPI 更新
```

---

### 15.6 Phase 1 — Go 质量模块 + 模板引擎

```markdown
在 backend-go 实现质量模块 + 模板引擎 v1：

【质量】
- quality_templates CRUD（JSON Schema 定义字段）
- 检验单 CRUD：IQC/IPQC/FQC/OQC
- 动态校验 measurements  against schema
- 不合格品处理：返工/报废/特采
- POST /quality/inspections/{id}/generate-report → PDF

【模板引擎】
- custom_templates CRUD
- POST /templates/render { template_id, data, format }
- 支持 HTML→PDF(chromedp)、Excel(excelize)
- Word 占位符 {{field}} 替换（unioffice）
- 导入：POST /data/import
- 导出：POST /data/export
- 异步大文件：Kafka 任务 + 状态查询

含完整实现代码和测试。
```

---

### 15.7 Phase 1 — Go 仓储 + 物流

```markdown
在 backend-go 实现仓储和物流：

【仓储】
- 仓库/库位 CRUD
- 入库/出库/移库/调整/盘点
- 库存查询（按物料/批次/库位）
- 安全库存预警
- 与采购入库、生产领料/完工联动

【物流】
- 发货单 CRUD、拣货、打包
- 承运商管理
- 物流状态机 + 轨迹存储（shipment_tracks）
- CarrierAdapter 接口 + Mock 实现
- 签收确认 API（含签名图片上传 MinIO）

事件溯源 + 测试 + OpenAPI 更新。
```

---

### 15.8 Phase 1 — Vue3 主管理端（全模块）

```markdown
在 frontend-vue 实现完整管理后台：

【设计】Web 3.0 玻璃态，design-tokens，深色默认
【布局】Sidebar + TopBar + 多标签页
【页面】
- Dashboard：关键 KPI 卡片 + ECharts
- 采购：供应商列表、采购单（步骤条创建）、详情时间轴
- 生产：BOM、工单、报工、甘特图
- 质量：模板设计器（动态表单）、检验单、报告预览
- 仓储：库存表、入出库、盘点
- 物流：发货单、轨迹地图
- 追溯：输入 TraceID 展示 ECharts 关系图
- 系统：用户/角色/权限

【技术】
- Pinia 模块化、OpenAPI 生成 API 客户端
- 表格：搜索/排序/分页/列配置/导出
- WebSocket 通知
- vue-i18n 中英文
- 路由守卫 + 权限指令 v-permission

输出完整可运行代码。
```

---

### 15.9 Phase 2 — Go 财务 + 项目

```markdown
在 backend-go 实现：

【财务】
- 发票 CRUD、开票申请
- 收款/付款登记
- 应收应付、对账
- 与采购/销售/发货联动
- 发票 PDF 模板生成

【项目】
- 项目 CRUD、里程碑、任务
- 甘特图数据 API
- 项目文档上传 MinIO
- 项目成本归集（关联工单/采购）

测试 + OpenAPI + 事件溯源。
```

---

### 15.10 Phase 2 — React 数据大屏 + 追溯图谱

```markdown
在 frontend-react 实现 Web 4.0 数据大屏：

1. 全屏深色主题，粒子背景
2. Three.js 3D 工厂模型（设备状态颜色）
3. 实时 KPI：产能、合格率、库存、交付
4. React Flow 全链路追溯图（输入 TraceID）
5. AI 预警面板（调用 /api/v1/ai/alerts）
6. ECharts 实时图表（WebSocket）
7. 响应式 1920×1080 / 4K

技术：Vite + React18 + Zustand + @tanstack/react-query + Three.js + React Flow
```

---

### 15.11 Phase 2 — Angular 复杂流程

```markdown
在 frontend-angular 实现：

1. 动态表单引擎（根据 JSON Schema 渲染 ReactiveForms）
2. 审批流程配置页（节点、条件、审批人）
3. 权限矩阵配置（角色×权限网格）
4. 自定义模板编辑器（拖拽字段）
5. Material 3 + Web 3.0 主题定制

Angular 17 独立组件 + NgRx 状态管理。
```

---

### 15.12 Phase 3 — Java 后端（镜像 Go 契约）

```markdown
创建 backend-java Spring Boot 3 项目：

1. 完整实现 contracts/openapi.yaml 全部接口
2. Spring Security + OAuth2 Resource Server
3. MyBatis-Plus + PostgreSQL
4. 事件发布到 Kafka（与 Go 事件格式一致）
5. JasperReports 复杂报表
6. 重点优化：财务、审批、合规审计模块
7. Flyway 迁移（共用 database/migrations SQL）
8. Dockerfile + 测试 + SpringDoc OpenAPI

要求：可独立启动，端口 8081，与 Go 服务共享数据库。
```

---

### 15.13 Phase 3 — Python AI 服务

```markdown
创建 backend-python FastAPI 项目（端口 8083）：

1. POST /api/v1/ai/ocr/extract — 上传图片/PDF → 结构化 JSON
2. POST /api/v1/ai/quality/analyze — 缺陷根因分析
3. POST /api/v1/ai/predict/delivery — 交期预测（线性回归/指数平滑）
4. POST /api/v1/ai/predict/inventory — 库存预警
5. GET /api/v1/ai/alerts — 异常预警列表
6. Celery 定时：物流超时检查、库存预警
7. 物流 CarrierAdapter 真实对接（可 Mock）
8. Jinja2 + WeasyPrint 报表渲染
9. 消费 Kafka 事件，发布预警事件

含 requirements.txt、Dockerfile、测试、Mock 模型。
```

---

### 15.14 Phase 3 — C++ 高性能服务

```markdown
创建 backend-cpp Drogon 项目（端口 8082）：

1. 实现 /api/v1/archive/* 冷数据迁移（C++20 协程）
2. 实现 /api/v1/equipment/* 设备数据采集（Modbus TCP Mock）
3. POST /api/v1/vision/inspect — OpenCV 视觉检测接口（Mock）
4. 完整业务 API 镜像（至少 health + archive + equipment）
5. libpqxx 连接 PostgreSQL
6. CMake 构建 + Dockerfile
7. 单元测试（Google Test）

可与 Go 服务协作：Go 调用 C++ 归档 API。
```

---

### 15.15 Phase 3 — API 网关多后端路由

```markdown
配置 gateway/ 实现多后端协作：

1. Kong 或 APISIX docker-compose 配置
2. 路由规则：
   - /api/v1/ai/* → python:8083
   - /api/v1/finance/* → java:8081（可配置）
   - /api/v1/archive/* → cpp:8082
   - 默认 → go:8080
3. X-Backend-Preference 头覆盖路由
4. 三前端添加「后端版本切换」下拉框
5. JWT 统一验证插件
6. 限流：100 req/s per user
7. 链路追踪 X-Trace-Id 透传

输出完整配置文件 + 前端切换代码。
```

---

### 15.16 Phase 4 — 存档备份

```markdown
实现数据存档备份完整方案：

1. Go：备份调度 API、策略 CRUD
2. C++：冷数据迁移执行器
3. scripts/backup.sh：pg_dump + MinIO 上传
4. 保留策略：热12月/温3年/冷永久
5. POST /api/v1/archive/run — 手动触发
6. GET /api/v1/archive/reports — 备份报告
7. 恢复演练脚本 scripts/restore.sh
8. K8s CronJob 定时备份

含监控告警：备份失败 → Webhook 通知。
```

---

### 15.17 Phase 4 — 性能优化

```markdown
全系统性能优化：

1. Go：Redis 多级缓存、pprof 分析、连接池调优、N+1 消除
2. 数据库：EXPLAIN 分析、复合索引、分区表（traceability_events 按月）
3. k6 脚本：tests/load/ 覆盖核心 API，目标 10000 QPS
4. 前端：路由懒加载、虚拟滚动、图片 WebP、Lighthouse 优化
5. Kafka 异步：大导入/大导出/报告生成
6. 输出性能测试报告模板 docs/performance_report.md

给出优化前后对比数据。
```

---

### 15.18 Phase 4 — E2E 验收测试

```markdown
编写完整 E2E 验收测试：

1. tests/e2e/ 使用 Playwright
2. 场景 A 全链路：采购→生产→质检→仓储→发货→签收→开票→付款
3. 验证追溯图谱节点数量
4. 验证 PDF 报告生成
5. 验证三前端均可完成登录+采购单创建
6. 验证后端切换 go/java 响应一致
7. CI 集成：GitHub Actions / GitLab CI
8. 测试报告 HTML 输出

给出完整测试代码和 CI 配置。
```

---

### 15.19 单模块快速提示词模板

```markdown
在 manufacturing-base 的 {backend-go|frontend-vue|...} 中实现【{模块名}】：

参考：docs/design_master_plan.md 第 4.{N} 节
OpenAPI 路径：/api/v1/{prefix}/*
要求：
1. 完整 CRUD + 分页搜索
2. 状态机（如有）+ 事件溯源
3. 单元测试覆盖率 > 80%
4. 更新 contracts/openapi.yaml
5. 更新对应前端页面
6. 不要 mock 数据，连接真实 PostgreSQL

输出全部文件完整代码。
```

---

### 15.20 主提示词（一键启动全项目 — 慎用，建议分阶段）

```markdown
你是资深系统设计师、产品经理、架构师、UI/UX 设计师。
请开发「智造全链路管控系统」，严格遵循 docs/design_master_plan.md。

【必须实现】
全链路：采购→生产→质检→仓储→发货→物流→签收→开票→付款→归档→项目管理
三前端：Vue3(管理)+React(大屏)+Angular(流程)
四后端：Go(主)+Java+C+++Python，OpenAPI 契约统一，可独立可协作
核心：TraceID 追溯、事件溯源、自定义模板、导入导出、AI 录入/预警
UI：Web3.0 玻璃态 + Web4.0 AI 驱动，深色科技风

【执行顺序】
按 design_master_plan.md 第 15.1→15.18 提示词顺序，每次一个 Phase。
当前从 Phase 0 开始：创建 Monorepo 骨架。

输出可编译运行代码，含 Docker、测试、文档。不要省略。
```

---

## 附录 A：关键状态机汇总

```
采购单: draft → submitted → approved|rejected → shipped → received → closed
工单:   planned → released → in_progress → quality_check → completed → closed
检验:   pending → in_progress → pass|fail|concession
发货:   created → picked → packed → shipped → in_transit → delivered|exception
发票:   draft → sent → paid|overdue → closed
```

## 附录 B：Kafka 事件 Topic

```
manufacturing.purchase.order.created
manufacturing.production.order.completed
manufacturing.quality.inspection.failed
manufacturing.warehouse.inventory.low
manufacturing.shipment.status.changed
manufacturing.finance.invoice.created
manufacturing.ai.alert.triggered
```

## 附录 C：环境变量

```env
DB_DSN=postgres://admin:password@localhost:5432/manufacturing
REDIS_ADDR=localhost:6379
REDIS_PASSWORD=
KAFKA_BROKERS=localhost:9092
MINIO_ENDPOINT=localhost:9000
MINIO_ACCESS_KEY=
MINIO_SECRET_KEY=
JWT_SECRET=
API_GATEWAY_URL=http://localhost:80
```

---

*文档结束 — 以本文档为 AI 驱动开发唯一权威基准，与 design_plan1/2/3 冲突时以本文档为准。*
