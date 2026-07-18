# 19 接口文档深化与 API 查询帮助系统集成方案

> **目标**: 参照 OpenAPI 3.1 / Swagger 引擎与官方文档手册最佳实践,深化 `contracts/openapi.yaml` 与 `docs/03-api/` 的接口文档设计,并构建一套可查询、可调用、可联机的 **API 查询帮助系统 (API Help Center)**,集成到系统现有的"帮助中心"。
>
> **版本**: v1.0 (2026-06-21)
> **作者**: 平台架构组
> **关联文件**:
> - `contracts/openapi.yaml` (Swagger 主契约)
> - `docs/03-api/00-overview.md` ~ `18-audit.md` (现有 API 手册)
> - `docs/01-architecture/01-system-overview.md` (整体架构)
> - `docs/04-sdk/` (前端/后端 SDK)
> - `frontend-vue/` (主后台)、`frontend-react/` (大屏)

---

## 1. 背景与价值

### 1.1 现状盘点

| 维度 | 现状 | 痛点 |
|------|------|------|
| **OpenAPI 契约** | `contracts/openapi.yaml` 已 2 712 行,覆盖 100+ 路径,35+ Schema | 缺示例(`examples`)、缺错误响应统一规范、缺 changelog 链接、缺 `x-*` 扩展 |
| **API 手册** | `docs/03-api/` 已有 8 个分类文档(00~07),但 18 个分类列在 README 中尚未全部建好 | 分类不完整;缺统一的"端点详情"模板;无交互示例;无版本对照 |
| **帮助中心** | 尚无独立的"API 查询帮助"模块,与一般产品帮助混在一起 | 用户无法在系统内直接查 API、试调用、生成 SDK 片段 |
| **SDK** | `docs/04-sdk/` 提供前端/后端 SDK 手册 | SDK 与 API 文档相互独立,缺少"端点 → SDK 方法"反向链接 |
| **测试/联调** | 依赖外部 Postman/Insomnia 集合 | 无内置"试一试",首次集成门槛高 |

### 1.2 目标

1. **深化 OpenAPI 契约**: 补齐 `examples`、`x-codeSamples`、错误响应、changelog 链接,使 Swagger UI / Redoc 可读性、可调试性显著提升。
2. **规范化 API 手册**: 制定统一的"端点详情"模板(Endpoint Spec Card),所有模块对齐。
3. **构建 API 查询帮助系统 (API Help Center)**:
   - 站内搜索(关键词、tag、entity_type、状态机阶段)
   - 上下文联机(在业务页"?"按钮直接调出该模块的 API 清单)
   - 一键试调用(在 Swagger UI 子集中直接 `Try it out`,带当前用户 token)
   - 调用代码片段生成(curl / Go / Python / JS / Vue)
4. **集成到系统帮助中心**: 在主后台/大屏顶栏的"帮助"菜单中新增"API 文档与帮助"入口,与产品帮助、变更日志、SDK 手册联动。
5. **版本化与可演进**: 文档与代码同源(OpenAPI 单一事实源),PR/MR 钩子校验一致性。

### 1.3 收益

- **集成方接入效率提升 ≥ 50%**: 文档即沙盒,免外部工具。
- **前后端联调成本下降**: 在业务页内即可"调一下试试"。
- **API 设计规范化**: 任何接口新增必须按规范补全 example/error/状态机,降低"模糊接口"返工。
- **支持企业级多团队**: 通过 OpenAPI 单一契约 + 多视图(开发者视图/业务方视图/产品视图)按角色展示。

---

## 2. 设计原则

| 原则 | 说明 |
|------|------|
| **单一事实源 (Single Source of Truth)** | `contracts/openapi.yaml` 是 API 的唯一权威定义;`docs/03-api/*.md`、Swagger UI、API Help Center 都从它派生,不允许二次手工编辑 |
| **Deep Documentation (深化文档)** | 每个端点必须有: 概要、鉴权、Path/Query/Header/Body、响应(含错误码)、示例(成功/失败)、状态机、相关 SDK、相关端点 |
| **可发现 (Discoverable)** | 任意端点都能通过 关键词 / 业务对象 / tag / 错误码 反查 |
| **可联调 (Try-able)** | 帮助中心内置"试一试"沙盒,自动注入当前用户 token 与默认 server |
| **可演进 (Versioned)** | 契约按 `info.version` semver 演进;老版本保留 6 个月 |
| **可校验 (Verifiable)** | CI 中对契约做 lint (`swagger-cli validate`)、diff、链接检查 |
| **角色化 (Persona-aware)** | 同一端点对开发者、产品、测试展示不同侧栏 |

---

## 3. 接口文档深化方案 (OpenAPI 3.1)

### 3.1 扩展信息 (info 块)

```yaml
openapi: 3.1.0
info:
  title: 智造全链路管控系统 API
  version: 0.7.3
  summary: 智造全链路 RESTful API
  description: |
    智能制造企业全链路追踪系统统一 API 契约。

    ## 模块总览
    - [认证与用户](#tag/Auth) · [主数据](#tag/MasterData) · [采购](#tag/Purchase) · [模板引擎](#tag/Templates)
    - [生产](#tag/Production) · [质量](#tag/Quality) · [仓储](#tag/Warehouse) · [物流](#tag/Logistics)
    - [现场](#tag/Field) · [合同](#tag/Contract) · [发票](#tag/Invoice) · [数据导入导出](#tag/DataIO)
    - [搜索与追溯](#tag/Search-Trace) · [审批](#tag/Approval) · [仪表盘](#tag/Dashboard) · [文件](#tag/Files)
    - [系统设置](#tag/Settings) · [审计](#tag/Audit)

    ## 阅读路径
    1. 首次接入: 阅读 `00-overview.md` → `01-auth-and-user.md` → 业务模块
    2. 查看变更: [`CHANGELOG`](./CHANGELOG.md) · [`release notes`](https://example.com/release-notes)
  termsOfService: https://example.com/terms
  contact:
    name: 智造管控 API 支持
    url: https://example.com/api-support
    email: api-support@example.com
  license:
    name: Proprietary
    url: https://example.com/license
  x-api-id: mfg-base-api
  x-audience: internal+partner
servers:
  - url: https://api-dev.example.com/api/v1
    description: 开发环境
  - url: https://api-staging.example.com/api/v1
    description: 预发环境
  - url: https://api.example.com/api/v1
    description: 生产环境
tags:
  - name: Auth
    description: 认证、Token、用户自助
    x-menu: 帮助中心 > 接入 > 认证
  - name: Purchase
    description: 采购订单
    x-domain: 采购
    x-icon: shopping-cart
externalDocs:
  description: 完整开发文档
  url: ../docs/03-api/README.md
```

### 3.2 通用响应与错误规范

#### 3.2.1 成功响应 (ApiResponse<T>)

```yaml
components:
  schemas:
    ApiResponse:
      type: object
      description: 统一成功响应包装
      required: [data]
      properties:
        data:
          oneOf:
            - $ref: "#/components/schemas/ApiDataObject"
            - $ref: "#/components/schemas/ApiDataList"
            - $ref: "#/components/schemas/ApiDataEmpty"
        trace_id:
          type: string
          format: uuid
          description: 链路追踪 ID,与请求头 X-Trace-Id 对应
        server_time:
          type: string
          format: date-time
      discriminator:
        propertyName: kind
        mapping:
          object: "#/components/schemas/ApiDataObject"
          list:   "#/components/schemas/ApiDataList"
          empty:  "#/components/schemas/ApiDataEmpty"
      examples:
        object:
          summary: 对象型
          value: { data: { id: "u-1", username: "admin" }, trace_id: "f3c...", server_time: "2026-06-21T10:30:00Z" }
        list:
          summary: 列表型
          value: { data: { items: [ {id: "p-1"} ], total: 1, page: 1, page_size: 20 }, trace_id: "f3c..." }

    ApiDataObject:
      type: object
      properties: { data: { type: object, additionalProperties: true } }
    ApiDataList:
      type: object
      properties:
        data:
          type: object
          required: [items, total, page, page_size]
          properties:
            items: { type: array, items: {} }
            total: { type: integer }
            page:  { type: integer }
            page_size: { type: integer }
    ApiDataEmpty:
      type: object
      properties: { data: { type: object, additionalProperties: false } }
```

#### 3.2.2 错误响应 (ApiError)

```yaml
    ApiError:
      type: object
      required: [code, message, trace_id]
      properties:
        code:
          type: integer
          description: |
            业务错误码(5 位)。0=成功。
            4xxxx 客户端错误,5xxxx 服务端错误。
          enum: [0, 40000, 40010, 40100, 40300, 40310, 40400, 40900, 42200, 42210, 42220, 42900, 50000, 50010, 50020, 50100]
        message:
          type: string
          description: 面向用户的错误描述(i18n key 可选)
        details:
          type: object
          additionalProperties: true
          description: 字段级错误,key 为字段路径,value 为错误描述
        trace_id:
          type: string
          format: uuid
        help_url:
          type: string
          format: uri
          description: 指向帮助中心该错误的解释页
        documentation:
          type: string
          format: uri
      examples:
        notFound:
          summary: 资源不存在
          value: { code: 40400, message: "采购订单 PO-2026-0001 不存在", trace_id: "f3c...", help_url: "https://help.example.com/errors/40400" }
        validation:
          summary: 字段校验失败
          value:
            code: 42200
            message: "参数校验失败"
            details: { "items[2].qty": "必须大于 0" }
            trace_id: "f3c..."
        rateLimit:
          summary: 限流
          value: { code: 42900, message: "请求过于频繁", trace_id: "f3c..." }
```

#### 3.2.3 错误码字典(单一事实)

| code | 名称 | HTTP | 说明 | 帮助中心 slug |
|------|------|------|------|----------------|
| 0 | OK | 2xx | 成功 | — |
| 40000 | BadRequest | 400 | 参数错误(整体) | /errors/40000 |
| 40010 | InvalidJSON | 400 | JSON 解析失败 | /errors/40010 |
| 40100 | Unauthorized | 401 | 未认证 | /errors/40100 |
| 40110 | TokenExpired | 401 | Token 过期 | /errors/40110 |
| 40300 | Forbidden | 403 | 无权限 | /errors/40300 |
| 40310 | ScopeDenied | 403 | 工作范围越权 | /errors/40310 |
| 40400 | NotFound | 404 | 资源不存在 | /errors/40400 |
| 40900 | Conflict | 409 | 状态冲突 | /errors/40900 |
| 42200 | ValidationFailed | 422 | 业务校验失败 | /errors/42200 |
| 42210 | StateMachineDenied | 422 | 状态机不允许 | /errors/42210 |
| 42220 | BusinessRuleFailed | 422 | 业务规则拦截 | /errors/42220 |
| 42900 | RateLimited | 429 | 限流 | /errors/42900 |
| 50000 | InternalError | 500 | 服务异常 | /errors/50000 |
| 50010 | DatabaseError | 500 | 数据库错误 | /errors/50010 |
| 50020 | UpstreamError | 502 | 外部服务错误 | /errors/50020 |
| 50100 | RenderFailed | 500 | 模板/报告渲染失败 | /errors/50100 |

错误码字典维护在 `contracts/errors.yaml`,CI 自动生成 OpenAPI `enum` 与帮助中心 `/errors/:slug` 页面。

### 3.3 端点深化模板 (Endpoint Spec Card)

每个端点在 OpenAPI 中按以下最小化结构补齐:

```yaml
/purchase/orders:
  post:
    tags: [Purchase]
    summary: 创建采购订单
    operationId: createPurchaseOrder
    description: |
      创建一个 **草稿 (draft)** 状态的采购订单。创建后可以:
      - 调 `POST /purchase/orders/{id}/items` 写入明细
      - 调 `POST /purchase/orders/{id}/submit` 提交审批

      > 权限: `purchase.order.create`  且 工作范围覆盖 supplier/project
    x-domain: 采购
    x-status-flow: [draft → submitted → approved → received → completed]
    x-related-entities: [supplier, project, material]
    x-sdks: [vue-report-sdk.createPurchaseOrder, go-sdk.Purchase.Create, py-sdk.purchase.create]
    security:
      - bearerAuth: []
      - scopeAuth: [purchase.order.create]
    requestBody:
      required: true
      content:
        application/json:
          schema: { $ref: "#/components/schemas/PurchaseOrderInput" }
          examples:
            minimal:
              summary: 最小化
              value: { project_id: "p-1", supplier_id: "s-1", expected_date: "2026-07-01" }
            full:
              summary: 完整
              value: { project_id: "p-1", supplier_id: "s-1", expected_date: "2026-07-01", currency: "CNY", remarks: "首批试制", items: [] }
    responses:
      "200":
        description: 创建成功
        content:
          application/json:
            schema: { $ref: "#/components/schemas/ApiResponse_PurchaseOrder" }
            examples:
              success:
                value: { data: { id: "po-1", order_no: "PO-2026-0001", state: "draft" } }
      "40000": { $ref: "#/components/responses/BadRequest" }
      "40100": { $ref: "#/components/responses/Unauthorized" }
      "40300": { $ref: "#/components/responses/Forbidden" }
      "40400": { $ref: "#/components/responses/NotFound" }
      "40900": { $ref: "#/components/responses/Conflict" }
      "42200": { $ref: "#/components/responses/ValidationFailed" }
      "50000": { $ref: "#/components/responses/InternalError" }
    x-codeSamples:
      - lang: curl
        label: curl
        source: |
          curl -X POST 'https://api.example.com/api/v1/purchase/orders' \
            -H 'Authorization: Bearer <token>' \
            -H 'Content-Type: application/json' \
            -d '{ "project_id": "p-1", "supplier_id": "s-1", "expected_date": "2026-07-01" }'
      - lang: JavaScript
        label: fetch
        source: |
          await fetch('/api/v1/purchase/orders', {
            method: 'POST',
            headers: { 'Authorization': `Bearer ${token}`, 'Content-Type': 'application/json' },
            body: JSON.stringify({ project_id: 'p-1', supplier_id: 's-1', expected_date: '2026-07-01' })
          }).then(r => r.json())
      - lang: Go
        label: Go SDK
        source: |
          cli.Purchase.Create(ctx, purchase.CreateInput{ProjectID: "p-1", SupplierID: "s-1", ExpectedDate: "2026-07-01"})
      - lang: Python
        label: Python SDK
        source: |
          from mfg_sdk import purchase
          purchase.create(token=token, project_id="p-1", supplier_id="s-1", expected_date="2026-07-01")
    x-try-it: { enabled: true, requireScope: [purchase.order.create] }
```

### 3.4 通用响应 / 参数 组件

```yaml
components:
  responses:
    BadRequest:        { description: 参数错误, content: { application/json: { schema: { $ref: "#/components/schemas/ApiError" } } } }
    Unauthorized:      { description: 未认证,   content: { application/json: { schema: { $ref: "#/components/schemas/ApiError" } } } }
    Forbidden:         { description: 无权限,   content: { application/json: { schema: { $ref: "#/components/schemas/ApiError" } } } }
    NotFound:          { description: 资源不存在, content: { application/json: { schema: { $ref: "#/components/schemas/ApiError" } } } }
    Conflict:          { description: 状态冲突, content: { application/json: { schema: { $ref: "#/components/schemas/ApiError" } } } }
    ValidationFailed:  { description: 业务校验失败, content: { application/json: { schema: { $ref: "#/components/schemas/ApiError" } } } }
    RateLimited:       { description: 限流,     content: { application/json: { schema: { $ref: "#/components/schemas/ApiError" } } } }
    InternalError:     { description: 服务异常, content: { application/json: { schema: { $ref: "#/components/schemas/ApiError" } } } }

  parameters:
    PageParam:     { name: page,      in: query, schema: { type: integer, default: 1, minimum: 1 } }
    PageSizeParam: { name: page_size, in: query, schema: { type: integer, default: 20, minimum: 1, maximum: 200 } }
    SearchParam:   { name: search,    in: query, schema: { type: string } }
    SortByParam:   { name: sort_by,   in: query, schema: { type: string, example: "created_at" } }
    SortOrderParam:{ name: sort_order,in: query, schema: { type: string, enum: [asc, desc], default: desc } }
    TraceIdHeader: { name: X-Trace-Id, in: header, schema: { type: string, format: uuid } }
    IdempotencyKey: { name: Idempotency-Key, in: header, schema: { type: string, format: uuid } }

  securitySchemes:
    bearerAuth: { type: http, scheme: bearer, bearerFormat: JWT }
    scopeAuth:  { type: apiKey, in: header, name: X-Scope, description: 工作范围(scope)键 }
```

### 3.5 端点分页、过滤、排序规范

- 列表端点统一使用 `PageParam` + `PageSizeParam` + `SortByParam` + `SortOrderParam` + `SearchParam`(参考 §3.4)。
- 业务过滤参数使用 `x-filter: { entity: "supplier", field: "state" }` 扩展注明,Swagger UI 渲染为可点选的过滤项。

### 3.6 x-* 扩展(企业级)

| 扩展字段 | 用途 | 渲染位置 |
|----------|------|----------|
| `x-domain` | 业务域(采购/生产/质量/...) | API Help 侧栏分组 |
| `x-status-flow` | 状态机流 | API Help 卡片头 |
| `x-related-entities` | 关联实体 | "相关端点"推荐 |
| `x-sdks` | SDK 链接 | 代码片段切换器 |
| `x-menu` | 帮助中心菜单路径 | 顶栏导航生成 |
| `x-icon` | 图标 | UI 展示 |
| `x-permission` | 权限点 | 鉴权校验 |
| `x-try-it` | 是否支持在线试调 | Swagger UI "Try it" 开关 |
| `x-codeSamples` | 多语言样例 | 代码片段切换器 |
| `x-changelog` | 变更历史链接 | 卡片 "What's new" |
| `x-deprecated-since` | 弃用版本 | 顶部黄色警告条 |

### 3.7 端点全量补全清单(目标态)

| 域 | 现有 | 缺 examples | 缺错误响应 | 缺 x-codeSamples | 缺 x-domain | 优先级 |
|----|------|------------|------------|------------------|-------------|--------|
| Auth | 3 | ✅ 已补 | ⚠️ 4 个缺 | ❌ | — | P0 |
| MasterData | 12 | ⚠️ | ❌ | ❌ | ❌ | P0 |
| Purchase | 18 | ⚠️ | ❌ | ❌ | ❌ | P0 |
| Templates | 24 | ✅ | ❌ | ❌ | ❌ | P0 |
| Production | 14 | ⚠️ | ❌ | ❌ | ❌ | P1 |
| Quality | 16 | ⚠️ | ❌ | ❌ | ❌ | P1 |
| Warehouse | 12 | ⚠️ | ❌ | ❌ | ❌ | P1 |
| Logistics | 8 | ❌ | ❌ | ❌ | ❌ | P1 |
| Field | 10 | ❌ | ❌ | ❌ | ❌ | P2 |
| Contract | 14 | ❌ | ❌ | ❌ | ❌ | P2 |
| Invoice | 12 | ❌ | ❌ | ❌ | ❌ | P2 |
| DataIO | 6 | ❌ | ❌ | ❌ | ❌ | P2 |
| Search-Trace | 8 | ❌ | ❌ | ❌ | ❌ | P1 |
| Approval | 6 | ❌ | ❌ | ❌ | ❌ | P2 |
| Dashboard | 4 | ❌ | ❌ | ❌ | ❌ | P3 |
| Files | 6 | ❌ | ❌ | ❌ | ❌ | P3 |
| Settings | 8 | ❌ | ❌ | ❌ | ❌ | P3 |
| Audit | 4 | ❌ | ❌ | ❌ | ❌ | P3 |

P0 域(本周) → P1(本月) → P2(下月) → P3(长期)。

---

## 4. API 手册深化 (Markdown 视图)

### 4.1 端点详情统一模板 (Endpoint Spec Card · Markdown)

每个端点的 Markdown 章节,统一按以下顺序:

```markdown
### POST /purchase/orders · 创建采购订单

> **Tag**: Purchase · **Domain**: 采购 · **State flow**: draft → submitted → approved → received → completed
> **Permission**: `purchase.order.create` · **Try it**: ✅ 支持
> **Changelog**: [v0.5 新增](../CHANGELOG.md#v05) · [v0.7 调整字段](../CHANGELOG.md#v07)

#### 鉴权
- Bearer JWT (必填)
- Scope: `purchase.order.create`
- 工作范围: `project_id`, `supplier_id` 需在用户 scope 内

#### 请求
- Path: —
- Query: —
- Headers: `X-Trace-Id?`、`Idempotency-Key?`
- Body: [`PurchaseOrderInput`](#schema-purchaseorderinput)

##### 最小示例
​```json
{ "project_id": "p-1", "supplier_id": "s-1", "expected_date": "2026-07-01" }
​```

##### 完整示例
​```json
{ ... }
​```

#### 响应
- `200 OK` — [`ApiResponse<PurchaseOrder>`](#schema-apiresponse)
- `40000` — 参数错误
- `40100` — 未认证
- `40300` — 无权限
- `40400` — 资源不存在
- `40900` — 状态冲突
- `42200` — 业务校验失败
- `50000` — 服务异常

#### 状态机
​```
draft → submitted → approved → received → completed
                       ↓
                    rejected → draft (or cancel)
                  cancelled (from any)
​```

#### 代码片段
<Tabs>
<Tab title="curl">...</Tab>
<Tab title="JavaScript">...</Tab>
<Tab title="Go">...</Tab>
<Tab title="Python">...</Tab>
</Tabs>

#### 相关端点
- `GET  /purchase/orders/{id}` — 详情
- `POST /purchase/orders/{id}/submit` — 提交
- `GET  /purchase/orders/{id}/items` — 明细

#### 相关 SDK
- 前端: `useEntityReport('purchase.order')` (`docs/04-sdk/02-frontend-template-sdk.md`)
- Go: `cli.Purchase.Create` (`docs/04-sdk/04-backend-go-sdk.md`)
- Python: `mfg_sdk.purchase.create` (`docs/04-sdk/05-backend-python-sdk.md`)
```

### 4.2 Schema 章节规范

每个 `Schema` 单独成 H3 章节,包含:

- 名称、用途一句话
- 字段表格(列: 字段、类型、必填、说明、约束、示例、x-扩展)
- 状态机(若有)
- 引用关系(谁引用了这个 Schema)

### 4.3 README 索引自动生成

`docs/03-api/README.md` 不再手工维护目录,改用脚本 `scripts/gen-api-index.py` 从 OpenAPI 派生:

- 按 tag 自动分组
- 每个 tag 显示端点数量、平均响应时间(SLO 标签)
- 端点表格带 HTTP 方法颜色徽章

---

## 5. API 查询帮助系统 (API Help Center) 架构

### 5.1 总体架构图

```
┌────────────────────────────────────────────────────────────────────┐
│                       浏览器 / 主后台 / 大屏                          │
│  ┌──────────────────────────────────────────────────────────────┐  │
│  │  应用页面 (Vue/React)                                          │  │
│  │   └─ <HelpButton context="purchase.order" />   ← 上下文感知   │  │
│  │   └─ <ApiDocDrawer />                          ← 抽屉式打开   │  │
│  │   └─ <ApiExplorer />                           ← Swagger UI   │  │
│  │   └─ <CodeGenerator lang="go" />               ← 代码生成      │  │
│  └──────────────────────────────────────────────────────────────┘  │
└─────────────┬──────────────────────────────────────┬───────────────┘
              │                                      │
              ▼                                      ▼
   ┌────────────────────┐                ┌────────────────────┐
   │  api-help (前端)   │                │  swagger-ui 子集   │
   │  Vue 3 组件库       │                │  嵌入业务页          │
   │  · HelpButton      │                │  · /api/v1/docs/*   │
   │  · ApiDocDrawer    │                │  · /api/v1/openapi  │
   │  · ApiSearch       │                └────────┬───────────┘
   │  · CodeGen         │                         │
   └────────┬───────────┘                         │
            │  REST                               │ static (redoc/swagger-ui)
            ▼                                     ▼
   ┌─────────────────────────────────────────────────────────────┐
   │  Go 后端 (api-help router)                                    │
   │  /api/v1/help/*       — 帮助内容、错误码、状态机、教程          │
   │  /api/v1/api-doc/*    — 端点元数据、索引、搜索                  │
   │  /api/v1/sdk-gen/*    — 代码生成(go / py / js / curl / vue)    │
   │  /api/v1/try-it/*     — 代发请求(在服务端代理,带用户 token)    │
   │  /api/v1/changelog/*  — 变更日志                                 │
   └────────────┬─────────────────────────────────────┬────────────┘
                │                                     │
                ▼                                     ▼
       ┌────────────────────┐               ┌────────────────────┐
       │  MySQL              │              │  Redis (缓存)        │
       │  help_articles      │              │  openapi 缓存        │
       │  help_errors        │              │  search index        │
       │  help_tutorials     │              │  hot endpoint QPS    │
       │  help_faq            │              └────────────────────┘
       │  changelog_entries   │
       └────────────────────┘
                ▲
                │  CI 注入(单源)
                │
       ┌────────┴─────────────────────────────────────────────────┐
       │  contracts/openapi.yaml + contracts/errors.yaml            │
       │  ──► scripts/build-help-index.py                            │
       │     · 端点索引 → search index                               │
       │     · 错误码 → help_errors 表                               │
       │     · x-changelog → changelog_entries                       │
       │     · x-codeSamples → SDK 生成模板                          │
       └────────────────────────────────────────────────────────────┘
```

### 5.2 模块组成

| 模块 | 路径 | 职责 |
|------|------|------|
| **api-help-frontend** | `frontend-vue/src/components/api-help/` | Vue 3 组件库(HelpButton / ApiDocDrawer / ApiSearch / CodeGen) |
| **api-help-explorer** | 同上,基于 swagger-ui-react 包 | 嵌入 Swagger UI 子集,过滤到当前域 |
| **api-help-backend** | `backend-go/internal/api_help/` | 帮助中心 REST API、OpenAPI 静态服务、代码生成、try-it 代理 |
| **api-help-indexer** | `scripts/build-help-index.py` + `backend-go/cmd/help-indexer` | 从 OpenAPI 派生帮助索引/搜索索引 |
| **api-help-content** | `docs/03-api/19-api-help-center.md` (本文) + `docs/03-api/help-content/*.md` | 帮助文章、教程、FAQ |
| **api-help-sdk** | `sdk-codegen/` (Go + Python + Node) | 从 OpenAPI 生成 SDK 片段 |

### 5.3 核心组件

#### 5.3.1 HelpButton 组件

```vue
<!-- frontend-vue/src/components/api-help/HelpButton.vue -->
<template>
  <n-popover trigger="click" placement="left-start" :width="520">
    <template #trigger>
      <n-button circle quaternary @click="open" :aria-label="`关于 ${context}`">
        <template #icon><n-icon><QuestionCircleOutlined /></n-icon></template>
      </n-button>
    </template>
    <ApiDocPanel :context="context" :endpoint="endpoint" />
  </n-popover>
</template>

<script setup lang="ts">
import { useApiHelp } from '@/composables/useApiHelp'
const props = defineProps<{ context: string; endpoint?: string }>()
const { open, current } = useApiHelp(props.context)
</script>
```

#### 5.3.2 ApiDocPanel(主面板)

显示内容:

1. **面包屑**: 业务域 > 模块 > 端点
2. **标题**: 端点名 + HTTP 方法 + 路径
3. **摘要卡片**: Tag、Domain、State flow、Permission、Try it 状态、Changelog 链接
4. **Tab**:
   - **接口规范**: Path / Query / Header / Body / Response / 错误码
   - **示例**: 最小/完整/失败 三组
   - **状态机**: 流程图(Mermaid)
   - **代码片段**: curl/Go/Python/JS/Vue 五选一
   - **试一试**: 嵌入式 Swagger UI 子集(过滤到该端点)
   - **SDK**: 跳到 SDK 文档相关章节
   - **相关端点**: 列表
5. **底部**: "没解决? 提 Issue / 联系 API 支持"

#### 5.3.3 ApiSearch(全局搜索)

```ts
// frontend-vue/src/composables/useApiSearch.ts
export function useApiSearch() {
  const router = useRouter()
  const search = (kw: string) => api.get('/api/v1/api-doc/search', { params: { q: kw } })
  return { search }
}
```

后端 `/api/v1/api-doc/search?q=` 支持:

- 端点路径(method + path)
- 端点 summary / description
- 错误码
- tag / domain
- Schema 名 / 字段名

### 5.4 后端 API 设计

```yaml
paths:
  /api-doc/search:
    get:
      tags: [ApiHelp]
      summary: 全局搜索(端点/Schema/错误码/文章)
      parameters:
        - { name: q,   in: query, required: true, schema: { type: string, minLength: 2 } }
        - { name: tag, in: query, schema: { type: string } }
        - { name: domain, in: query, schema: { type: string } }
        - { name: kind, in: query, schema: { type: string, enum: [endpoint, schema, error, article, all], default: all } }
      responses:
        "200": { $ref: "#/components/responses/ApiSearchResult" }

  /api-doc/endpoints:
    get:
      tags: [ApiHelp]
      summary: 列出端点(分页、按 tag/domain 过滤)
      parameters:
        - $ref: "#/components/parameters/PageParam"
        - $ref: "#/components/parameters/PageSizeParam"
        - { name: tag,    in: query, schema: { type: string } }
        - { name: domain, in: query, schema: { type: string } }
        - { name: deprecated, in: query, schema: { type: boolean } }

  /api-doc/endpoints/{id}:
    get:
      tags: [ApiHelp]
      summary: 端点详情(全量)
      parameters: [{ name: id, in: path, required: true, schema: { type: string, description: "operationId 或 hash" } }]
      responses:
        "200":
          description: 端点完整定义
          content:
            application/json:
              schema: { $ref: "#/components/schemas/EndpointSpec" }

  /api-doc/errors/{code}:
    get:
      tags: [ApiHelp]
      summary: 错误码详情
      parameters: [{ name: code, in: path, required: true, schema: { type: integer } }]

  /api-doc/changelog:
    get:
      tags: [ApiHelp]
      summary: API 变更日志
      parameters:
        - { name: since,  in: query, schema: { type: string, format: date } }
        - { name: tag,    in: query, schema: { type: string } }
        - { name: breaking, in: query, schema: { type: boolean } }

  /sdk-gen:
    post:
      tags: [ApiHelp]
      summary: 生成代码片段
      requestBody:
        content:
          application/json:
            schema:
              type: object
              required: [endpoint, lang]
              properties:
                endpoint: { type: string, description: "operationId" }
                lang:     { type: string, enum: [curl, javascript, typescript, go, python, vue, java] }
                inputs:   { type: object, additionalProperties: true, description: "示例入参" }
      responses:
        "200": { description: 代码片段 }

  /try-it:
    post:
      tags: [ApiHelp]
      summary: 代发请求(沙盒)
      description: |
        帮助中心在服务端用当前用户 token 真实调用目标接口,避免 CORS / 跨域 cookie。
        仅允许指向同一 API 网关内的端点,且仅对有 `api.help.try-it` 权限的用户开放。
      requestBody:
        required: true
        content:
          application/json:
            schema:
              type: object
              required: [method, path]
              properties:
                method: { type: string, enum: [GET, POST, PUT, DELETE, PATCH] }
                path:   { type: string }
                query:  { type: object, additionalProperties: true }
                headers:{ type: object, additionalProperties: true }
                body:   {}
      responses:
        "200": { description: 透传目标响应 }
        "40300": { description: 无 `api.help.try-it` 权限 }
        "42900": { description: 限流(帮助中心配额 5 req/min/user) }
```

### 5.5 数据库设计(帮助中心)

```sql
-- 帮助文章(教程/FAQ/概念)
CREATE TABLE help_articles (
  id            CHAR(36) PRIMARY KEY,
  slug          VARCHAR(120) UNIQUE NOT NULL,
  title         VARCHAR(200) NOT NULL,
  category      VARCHAR(60)  NOT NULL,    -- tutorial / faq / concept / troubleshooting
  domain        VARCHAR(60),              -- 业务域
  tags          JSON,
  content_md    MEDIUMTEXT NOT NULL,      -- Markdown 源
  content_html  MEDIUMTEXT NOT NULL,      -- 渲染后 HTML(缓存)
  author        CHAR(36),
  status        VARCHAR(20) NOT NULL DEFAULT 'draft', -- draft/published/archived
  view_count    INT NOT NULL DEFAULT 0,
  helpful_yes   INT NOT NULL DEFAULT 0,
  helpful_no    INT NOT NULL DEFAULT 0,
  created_at    DATETIME NOT NULL,
  updated_at    DATETIME NOT NULL,
  published_at  DATETIME,
  INDEX idx_domain (domain),
  INDEX idx_category (category),
  INDEX idx_status (status)
);

-- 错误码字典(从 contracts/errors.yaml 注入)
CREATE TABLE help_errors (
  code         INT PRIMARY KEY,
  name         VARCHAR(60) NOT NULL,
  http_status  INT NOT NULL,
  description  VARCHAR(500) NOT NULL,
  cause_md     MEDIUMTEXT,
  solution_md  MEDIUMTEXT,
  related_endpoints JSON,
  updated_at   DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
);

-- 教程(分步指南,可关联端点)
CREATE TABLE help_tutorials (
  id            CHAR(36) PRIMARY KEY,
  slug          VARCHAR(120) UNIQUE NOT NULL,
  title         VARCHAR(200) NOT NULL,
  difficulty    VARCHAR(20) NOT NULL,    -- beginner/intermediate/advanced
  estimated_minutes INT,
  steps         JSON NOT NULL,           -- [{title, content_md, endpoint_refs:[...]}]
  created_at    DATETIME NOT NULL,
  updated_at    DATETIME NOT NULL
);

-- 变更日志(从 x-changelog 注入)
CREATE TABLE changelog_entries (
  id            INT AUTO_INCREMENT PRIMARY KEY,
  version       VARCHAR(40) NOT NULL,     -- v0.7.3
  release_date  DATE NOT NULL,
  tag           VARCHAR(60),              -- Purchase / Templates
  endpoint      VARCHAR(200),             -- operationId 或 path
  change_type   VARCHAR(20) NOT NULL,     -- added/changed/fixed/deprecated/removed
  breaking      TINYINT(1) NOT NULL DEFAULT 0,
  summary       VARCHAR(500) NOT NULL,
  detail_md     MEDIUMTEXT,
  INDEX idx_version (version),
  INDEX idx_endpoint (endpoint)
);

-- 端点搜索索引(从 openapi.yaml 派生)
CREATE TABLE api_endpoint_index (
  id            CHAR(36) PRIMARY KEY,     -- hash(operationId)
  operation_id  VARCHAR(200) UNIQUE NOT NULL,
  method        VARCHAR(10) NOT NULL,
  path          VARCHAR(300) NOT NULL,
  tag           VARCHAR(60),
  domain        VARCHAR(60),
  summary       VARCHAR(500),
  description   TEXT,
  permission    VARCHAR(120),
  deprecated    TINYINT(1) NOT NULL DEFAULT 0,
  try_it        TINYINT(1) NOT NULL DEFAULT 0,
  raw_spec      JSON NOT NULL,            -- 端点完整定义
  updated_at    DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  FULLTEXT KEY ft_search (summary, description, path)
);

-- 反馈(用户对帮助内容的"有用/无用")
CREATE TABLE help_feedback (
  id            BIGINT AUTO_INCREMENT PRIMARY KEY,
  article_id    CHAR(36),
  endpoint_id   CHAR(36),
  user_id       CHAR(36) NOT NULL,
  helpful       TINYINT(1) NOT NULL,      -- 1=yes, 0=no
  comment       VARCHAR(500),
  created_at    DATETIME NOT NULL,
  INDEX idx_article (article_id),
  INDEX idx_endpoint (endpoint_id)
);
```

### 5.6 索引构建 (单源一致性)

```python
# scripts/build-help-index.py
"""
从 contracts/openapi.yaml + contracts/errors.yaml + docs/03-api/help-content/*.md
派生:
  - api_endpoint_index
  - help_errors
  - changelog_entries
  - help_articles (status=published)
  - search index (Meilisearch / 内置 ngram)
"""
import yaml, json, hashlib, frontmatter, re
from pathlib import Path

def endpoint_id(method: str, path: str) -> str:
    return hashlib.sha1(f"{method.upper()} {path}".encode()).hexdigest()

def build(openapi_path: str, errors_path: str, content_dir: str):
    spec = yaml.safe_load(Path(openapi_path).read_text(encoding="utf-8"))
    errors = yaml.safe_load(Path(errors_path).read_text(encoding="utf-8"))

    endpoints = []
    for path, item in spec.get("paths", {}).items():
        for method, op in item.items():
            if method.startswith("x-") or method not in ("get","post","put","delete","patch"):
                continue
            endpoints.append({
                "id": endpoint_id(method, path),
                "operation_id": op.get("operationId"),
                "method": method.upper(),
                "path": path,
                "tag": (op.get("tags") or ["Untagged"])[0],
                "domain": op.get("x-domain", ""),
                "summary": op.get("summary", ""),
                "description": op.get("description", ""),
                "permission": (op.get("x-permission") or {}).get("code"),
                "deprecated": op.get("deprecated", False) or bool(op.get("x-deprecated-since")),
                "try_it": bool((op.get("x-try-it") or {}).get("enabled", True)),
                "raw_spec": op,
            })

    # errors
    err_rows = [
        {
            "code": e["code"], "name": e["name"], "http_status": e["http"],
            "description": e.get("description", ""),
            "cause_md": e.get("cause_md"), "solution_md": e.get("solution_md"),
        }
        for e in errors.get("errors", [])
    ]

    # content
    articles = []
    for md in Path(content_dir).rglob("*.md"):
        post = frontmatter.load(md)
        if post.get("status") != "published":
            continue
        articles.append({
            "slug": post["slug"], "title": post["title"],
            "category": post["category"], "domain": post.get("domain"),
            "tags": post.get("tags", []),
            "content_md": post.content,
        })

    return {"endpoints": endpoints, "errors": err_rows, "articles": articles}
```

CI 流程:

```
.github/workflows/api-help-index.yml
  on:
    push:
      paths: ['contracts/**', 'docs/03-api/help-content/**']
  jobs:
    build:
      steps:
        - uses: actions/checkout@v4
        - run: pip install pyyaml python-frontmatter
        - run: python scripts/build-help-index.py > dist/help-index.json
        - run: curl -X POST $HELP_INDEXER_URL/api/v1/help-indexer/sync -d @dist/help-index.json
```

### 5.7 与系统帮助中心的集成

#### 5.7.1 顶栏入口

主后台顶栏"帮助"菜单新增子项:

```
┌─ 帮助 ─────────────────────────────┐
│  · 产品手册                       │
│  · 操作视频                       │
│  · 快捷键                         │
│  · 状态机图谱                     │
│  ─────────────────────────────    │
│  · 📘 API 文档与帮助         ★    │  ← 新增(标记)
│  · 🧪 试一试 (Try it)             │  ← 新增
│  · 🔧 SDK 下载                   │  ← 新增
│  · 📜 变更日志                   │  ← 新增
│  · 🐞 报告问题 / 提 Issue        │
└────────────────────────────────────┘
```

#### 5.7.2 业务页上下文入口

任何业务页(订单详情、模板编辑、报告生成等)右上角都有"?"按钮。点击后:

1. 根据当前路由 + `x-domain` 自动定位业务域
2. 弹出 ApiDocDrawer,显示该业务域常用端点
3. 顶部 Tab:"本页用到的 API / 相关端点 / 错误码 / 教程"

#### 5.7.3 帮助中心主页布局

```
┌─ 帮助中心 ─────────────────────────────────────────────────┐
│  🔍 [ 搜索 API、错误码、教程...                       ] 🔎  │
├──────────────────────────────────────────────────────────────┤
│  ┌─ 业务域导航 ──┐ ┌─ 精选教程 ───────────────────────────┐ │
│  │ 📦 采购       │ │ • 快速接入: 5 分钟跑通第一个 API      │ │
│  │ 🏭 生产       │ │ • 模板引擎: 自定义一份采购订单报告      │ │
│  │ ✅ 质量       │ │ • 追溯图: 从项目到资产全链路查询        │ │
│  │ 🏬 仓储       │ │ • 错误码 42210: 状态机不允许怎么办      │ │
│  │ 🚚 物流       │ └────────────────────────────────────────┘ │
│  │ 📄 合同       │ ┌─ 变更日志(近 7 天)────────────────────┐ │
│  │ 🧾 发票       │ │ v0.7.3 补全 dataio 导入导出枚举         │ │
│  │ 🔍 追溯       │ │ v0.7.2 新增 /traceability/links        │ │
│  │ ⚙️ 系统       │ │ ...                                     │ │
│  └───────────────┘ └────────────────────────────────────────┘ │
│  ┌─ 端点目录(按 tag) ─────────────────────────────────────┐  │
│  │ Auth [3] · MasterData [12] · Purchase [18] · ...        │  │
│  │ [GET]  /auth/login         登录                          │  │
│  │ [POST] /purchase/orders    创建采购订单  [New] [Try it] │  │
│  │ ...                                                     │  │
│  └─────────────────────────────────────────────────────────┘  │
└──────────────────────────────────────────────────────────────┘
```

#### 5.7.4 路由规划

- `/help` — 帮助中心主页
- `/help/api` — API 文档入口(端点目录 + 搜索)
- `/help/api/endpoint/:operationId` — 端点详情
- `/help/errors/:code` — 错误码详情
- `/help/tutorials/:slug` — 教程详情
- `/help/changelog` — 变更日志
- `/help/sdk` — SDK 下载/链接
- `/help/try-it` — 全屏 Swagger UI
- `/help/article/:slug` — 普通帮助文章

### 5.8 搜索实现

| 方案 | 适用 | 选型 |
|------|------|------|
| 简单 | < 1000 端点 | MySQL `FULLTEXT`(中文用 `ngram` parser) |
| 中等 | 1000~10000 | Meilisearch(自部署) |
| 大型 | > 10000 | Elasticsearch(复用既有) |

推荐 **Meilisearch**: 轻量、毫秒级、模糊匹配好、对中文友好。

```yaml
# docker-compose.dev.yml 追加
meilisearch:
  image: getmeili/meilisearch:v1.6
  environment:
    - MEILI_MASTER_KEY=${MEILI_MASTER_KEY}
  volumes:
    - meili_data:/meili_data
  ports: ["7700:7700"]
```

索引结构:

```json
{
  "id": "POST:/purchase/orders",
  "kind": "endpoint",
  "title": "创建采购订单",
  "method": "POST",
  "path": "/purchase/orders",
  "summary": "...",
  "description": "...",
  "tags": ["Purchase"],
  "domain": "采购",
  "permission": "purchase.order.create",
  "deprecated": false,
  "url": "/help/api/endpoint/createPurchaseOrder"
}
```

搜索权重:

| 字段 | 权重 |
|------|------|
| title | 5 |
| summary | 3 |
| path | 3 |
| description | 1 |
| tag/domain | 2 |

### 5.9 权限模型

| 资源 | 默认可见 | 额外权限 |
|------|----------|----------|
| OpenAPI 文档 | 登录用户 | — |
| 帮助文章 | 登录用户 | 草稿仅管理员 |
| 错误码 | 登录用户 | — |
| 教程 | 登录用户 | — |
| 变更日志 | 登录用户 | — |
| **Try it(代发)** | 登录用户 | `api.help.try-it`(审计开启) |
| **代码生成** | 登录用户 | — |
| 反馈数据 | 文章作者 / 管理员 | — |

`try-it` 必须审计,日志包括: user、target endpoint、req 摘要、resp 状态、trace_id。`/api/v1/try-it/*` 限流 5 req/min/user。

### 5.10 国际化

- OpenAPI `description` 用中文(主用户)
- 帮助文章: `content_zh` + `content_en`,根据 `Accept-Language` 选
- 错误消息 key: `errors.40400.notFound` 等支持 i18n
- 代码生成: 不翻译,源码语言

### 5.11 可观测性

- 端点点击量 → `api_endpoint_view` 事件(可热力图展示"哪些 API 难用")
- 搜索热词 → `api_search_query` 事件
- Try it 调用 → `try_it_call` 事件
- 帮助文章阅读时长、跳出率
- "有用/无用" 反馈 → 用于帮助文章/端点质量评估

埋点 schema:

```ts
interface ApiHelpEvent {
  user_id: string
  event: 'view' | 'search' | 'try_it' | 'code_gen' | 'feedback'
  target_type: 'endpoint' | 'error' | 'article' | 'tutorial'
  target_id: string
  meta: Record<string, unknown>
  ts: string  // ISO
}
```

事件接入现有 `traceability_events` 表(新增 `event_type IN ('api_help.*')`)。

---

## 6. SDK 与代码生成

### 6.1 多语言代码片段生成

针对每个端点,根据 `x-codeSamples` 优先级:

1. 优先用 OpenAPI 内 `x-codeSamples`(人工写的,质量高)
2. 自动 fallback: 由 `openapi-generator-cli` 生成(Java/PHP/TypeScript)
3. 手写覆盖: `sdk-codegen/templates/*.tpl` 用于 Go/Python(已存在)

```ts
// sdk-codegen/src/codegen.ts
import openapiTS from 'openapi-typescript-codegen'
export async function genClient(specUrl: string, outDir: string, lang: string) {
  await openapiTS.generate({
    input: specUrl,
    output: outDir,
    httpClient: 'axios',
    client: 'fetch',
  })
}
```

### 6.2 SDK 反向链接

在 `docs/04-sdk/02-frontend-template-sdk.md` 等每章末尾,加自动生成的"覆盖的端点"列表:

```markdown
## 覆盖的端点

- `POST /purchase/orders` → `useEntityReport('purchase.order')`
- `POST /templates` → `useTemplate()`
- ...
```

由 `scripts/build-sdk-link.py` 从 SDK 源码 + OpenAPI 派生。

---

## 7. CI / CD 流程

### 7.1 文档校验

```yaml
# .github/workflows/api-docs.yml
name: api-docs
on: [pull_request]
jobs:
  lint:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      - uses: redocly/cli-action@v1
        with:
          apis: contracts/openapi.yaml
          commands: lint
      - uses: ibm-developer/generate-ibmcloud-openapi-cli@v1   # 备用
      - run: pip install pyyaml python-frontmatter
      - run: python scripts/build-help-index.py --check     # 校验可派生
      - run: python scripts/validate-mermaid-docs.py        # 已有
      - run: node scripts/validate-mermaid-focus.py         # 已有
      - run: curl -X POST $HELP_INDEXER/api/v1/help-indexer/dry-run -d @dist/help-index.json
```

校验规则:

- 每个端点必须有 `summary` ≤ 80 字
- 每个端点必须有 `description` ≥ 20 字
- 每个端点至少 1 个 example
- 错误响应覆盖 400/401/403/404/422/429/500(根据 method)
- `x-codeSamples` 至少 curl + 一门语言
- `operationId` 唯一 + camelCase
- `tag` 必须在 `tags` 数组中存在
- 所有 `summary` 不得包含 "TODO"/"FIXME"

### 7.2 索引同步

- 推 `contracts/**` → 自动构建索引 → 部署到预发
- 打 tag(如 `v0.7.4`)→ 自动构建索引 → 部署到生产 + 发版公告

### 7.3 文档预览

- 推 PR → Vercel/IGA Pages 部署 `docs/03-api/19-api-help-center.md` 渲染版 + Swagger UI
- 评审者可在 PR 评论里点链接看实时效果

---

## 8. 落地计划

| 阶段 | 时间 | 交付物 | 负责 |
|------|------|--------|------|
| **P0 准备** | 第 1 周 | OpenAPI `info` 块补全、错误响应规范、`ApiError` schema；`errors.yaml` 落地 | 后端 |
| | 第 1 周 | `help_errors` / `help_articles` / `changelog_entries` / `api_endpoint_index` 表迁移脚本 | 后端 |
| | 第 1 周 | `scripts/build-help-index.py` 初版 | 后端 |
| **P1 文档深化** | 第 2-3 周 | P0 域端点补 examples + 错误响应 + x-codeSamples；按 Endpoint Spec Card 重写 `docs/03-api/01~07` | 后端 + 文档 |
| | 第 3 周 | `api-doc` 路由(`/search` `/endpoints` `/endpoints/{id}` `/errors/{code}` `/changelog`) | 后端 |
| | 第 3 周 | Meilisearch 接入 + 全量索引构建 | 后端 |
| **P2 帮助中心前端** | 第 4-5 周 | `api-help` 组件库(HelpButton / ApiDocDrawer / ApiSearch / CodeGen) | 前端 |
| | 第 5 周 | 顶栏"帮助"菜单新条目 + 主页 `/help` | 前端 |
| | 第 5 周 | 业务页"?"按钮接入 3 个种子页(采购订单详情、模板编辑、报告生成) | 前端 |
| **P3 联调 & 试调** | 第 6 周 | `try-it` 路由 + 服务端代理 + 审计 + 限流 | 后端 |
| | 第 6 周 | Swagger UI 子集嵌入 + 多语言代码生成 | 前端 |
| **P4 内容 & 上线** | 第 7 周 | 教程 5 篇(快速接入、模板引擎、追溯图、错误码、权限 scope) | 产品 + 后端 |
| | 第 7 周 | 灰度上线(只对内部用户)+ 收集反馈 | 全员 |
| | 第 8 周 | 全量上线 + 培训 | 全员 |

### 关键里程碑

- **M1 (W2)**: OpenAPI 通过 `redocly lint` 0 error；`build-help-index.py` 跑通
- **M2 (W4)**: 帮助中心 alpha(只读,无 Try it)对内部开放
- **M3 (W6)**: Try it 灰度
- **M4 (W8)**: 全量上线 + 教学视频 2 条

---

## 9. 风险与对策

| 风险 | 影响 | 对策 |
|------|------|------|
| OpenAPI 改错,前后端不兼容 | 高 | CI 强校验 + 版本 semver + 老版本保留 6 个月 |
| 端点补全工作量巨大 | 中 | 优先级分批;只 P0 域强制 x-codeSamples,其余 follow-up |
| Try it 代理被滥用 | 中 | 限流 + 审计 + 权限点 + 仅允许同源 API + 不支持 SSE/上传大文件 |
| Meilisearch 中文分词不准 | 低 | 关闭 `chinese` segmentation;用 `ngram` + 拼音字段双索引 |
| 帮助文章陈旧 | 中 | "最后更新 > 90 天"显示 warning,提示 owner 更新 |
| 前端组件库性能(打开抽屉慢) | 低 | 端点详情按需加载;首屏只渲染 摘要 + Tab 切换再加载 |
| OpenAPI 文件超大(> 5000 行) | 低 | 拆 `paths/*.yaml` + `openapi.yaml` 顶层 `$ref` 聚合 |

---

## 10. 成功度量

| 指标 | 基线 | 目标(M4) |
|------|------|----------|
| OpenAPI `redocly lint` 警告数 | ~120 | ≤ 10 |
| 端点带 `examples` 比例 | ~30% | ≥ 95% |
| 端点带 `x-codeSamples` 比例 | 0% | ≥ 80% |
| 帮助中心周活用户 | — | ≥ 60% 登录用户 |
| 集成方首次接入平均时长 | 2 天 | ≤ 4 小时 |
| 试调用周调用次数 | — | ≥ 500 |
| 帮助文章"有用"率 | — | ≥ 80% |
| 错误码搜索命中率 | — | ≥ 70% |

---

## 11. 附录

### 11.1 关联文档

- `docs/01-architecture/01-system-overview.md` — 系统整体架构
- `docs/02-development/02-coding-standards.md` — 编码规范
- `docs/03-api/00-overview.md` ~ `18-audit.md` — 各模块 API
- `docs/04-sdk/` — SDK 用法
- `docs/05-operations/05-runbook.md` — 运维 runbook
- `docs/06-design/02-state-machines.md` — 状态机设计

### 11.2 工具链

| 工具 | 用途 | 链接 |
|------|------|------|
| Redocly CLI | OpenAPI lint / 拼装 / diff | https://redocly.com/docs/cli |
| Swagger UI | 文档展示与试调用 | https://swagger.io/tools/swagger-ui/ |
| Swagger Editor | 规范编辑器 | https://editor.swagger.io/ |
| OpenAPI Generator | 多语言 SDK 生成 | https://openapi-generator.tech/ |
| Meilisearch | 帮助搜索 | https://www.meilisearch.com/ |
| Mermaid | 状态机 / 时序图 | https://mermaid.js.org/ |
| oasdiff | OpenAPI diff(版本对比) | https://github.com/oasdiff/oasdiff |

### 11.3 OpenAPI 3.1 规范要点(参考)

- `info.version` 用 semver,OpenAPI 规范自身用 `openapi: 3.1.0`
- `description` 支持 CommonMark 0.27+ Markdown
- `examples` 字段(对象 map)在 OpenAPI 3.1 中替代了 3.0 的 `example`(单数)
- Schema 完全对齐 JSON Schema Draft 2020-12
- `$ref` 支持相对引用、跨文件引用
- `components` 是可复用对象(Schema/Parameter/Response/Example/RequestBody/Header/SecurityScheme/Link/Callback)
- `securitySchemes` 支持 http / apiKey / oauth2 / openIdConnect
- 规范扩展 `x-*` 任意命名,推荐企业内统一前缀(`x-mfg-*`)

### 11.4 端点 Spec Card 渲染示意

```text
┌─ [POST] /purchase/orders ───────────────────────────────────┐
│  创建采购订单                                                  │
│  Tag: Purchase  ·  Domain: 采购  ·  Try it: ✅               │
│  Permission: purchase.order.create                            │
│  State flow: draft → submitted → approved → received → done   │
│  Changelog: v0.5 新增 · v0.7 调整 items 字段                 │
├──────────────────────────────────────────────────────────────┤
│  [接口规范] [示例] [状态机] [代码] [试一试] [相关]              │
│  ┌─ 鉴权 ─────────────────────────────────────────────────┐  │
│  │ Authorization: Bearer <token>                           │  │
│  │ X-Scope: purchase.order.create                          │  │
│  └────────────────────────────────────────────────────────┘  │
│  ┌─ Body (application/json) ──────────────────────────────┐   │
│  │ PurchaseOrderInput                                     │   │
│  │  {                                                     │   │
│  │   "project_id": "p-1",                                 │   │
│  │   "supplier_id": "s-1",                                │   │
│  │   "expected_date": "2026-07-01"                        │   │
│  │  }                                                     │   │
│  └────────────────────────────────────────────────────────┘   │
│  ┌─ 响应 ────────────────────────────────────────────────┐   │
│  │ 200 ApiResponse<PurchaseOrder>                         │   │
│  │ 40000 参数错误 · 40100 未认证 · 40300 无权限          │   │
│  │ 40400 不存在 · 42200 校验失败 · 50000 服务异常         │   │
│  └────────────────────────────────────────────────────────┘   │
└──────────────────────────────────────────────────────────────┘
```

### 11.5 changelog 注入示例(OpenAPI → DB)

```yaml
# contracts/openapi.yaml 中某个端点的变更记录
/purchase/orders:
  post:
    x-changelog:
      - version: v0.5.0
        date: 2026-03-01
        change: added
        summary: 新增创建采购订单端点
      - version: v0.7.0
        date: 2026-05-15
        change: changed
        summary: items 字段支持嵌套;返回 doc_no
        breaking: false
      - version: v0.8.0
        date: 2026-07-01
        change: deprecated
        summary: items 将迁移到独立表,本字段 v1.0 移除
        breaking: true
        migration: "见 /purchase/orders/{id}/items"
```

`build-help-index.py` 解析后写入 `changelog_entries` 表 + 在帮助中心端点页头部显示 "What's new"。

---

## 12. 结语

本方案以 **OpenAPI 3.1 单一事实源** 为核心,通过 **深化端点规范** + **API 查询帮助系统** + **与系统帮助中心深度集成** 三步走,将"接口文档"从静态手册升级为"可搜索、可联调、可反馈、可演进"的活体知识库。

关键收获:

- **开发者**: 一站式查阅 + 试调,免外部工具
- **集成方**: 5 分钟接入,显著缩短 onboarding
- **平台团队**: 通过 CI 校验保证 API 设计与实现一致性
- **业务方**: 上下文入口,边用边学
- **产品**: 端点点击热力图、错误码查询率等数据反哺产品决策

后续可演进方向:

- **AI Copilot**: 接入 LLM,根据自然语言描述推荐端点 / 生成代码 / 解释错误
- **Mock Server**: 自动从 OpenAPI 启动 mock,前端并行开发
- **契约测试**: Pact / Spectral 规则强制接口字段、状态机、错误码一致
- **多版本 API**: `/api/v1` `/api/v2` 并存,文档与 SDK 自动分流
