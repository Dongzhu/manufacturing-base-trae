# 04 模板引擎 API

> 模板系统完整 API: **自定义模板** + **质检模板** + **业务-模板绑定** (v1.6) + **实体类型字典**

## 1. 总览

模板引擎分四组:

1. **custom_templates** - 自定义模板 (主)
2. **quality_templates** - 质检模板 (v1.5 深化)
3. **entity_types** - 实体类型字典 (v1.6)
4. **template_bindings** - 业务-模板绑定 (v1.6)
5. **business_object_reports** - 报告历史 (v1.6)
6. **render** - 渲染相关 (含 Python 转发)

## 2. 自定义模板 (custom_templates)

### 2.1 Schema: CustomTemplate

```yaml
CustomTemplate:
  type: object
  properties:
    id: { type: string }
    template_code: { type: string }   # 业务编码, UNIQUE
    template_name: { type: string }
    description: { type: string }
    entity_type: { type: string }      # 如 production.order
    category: { type: string }
    tags: { type: string }              # 逗号分隔
    template_type: { type: string, enum: [html, docx, xlsx, pdf] }
    content: { type: string }          # HTML/LONGTEXT
    data_mapping: { type: object }
    is_default: { type: boolean }
    version: { type: integer }
    status: { type: string, enum: [draft, active, deprecated, archived] }
    last_published_at: { type: string, format: date-time }
    last_published_by: { type: string }
    created_by: { type: string }
    created_at: { type: string, format: date-time }
    updated_at: { type: string, format: date-time }
```

### 2.2 端点

| Method | Path | 说明 |
|--------|------|------|
| GET | `/templates` | 列表, 支持 `entity_type/category/status/search` |
| GET | `/templates/:id` | 详情 |
| POST | `/templates` | 创建 |
| PUT | `/templates/:id` | 更新 |
| DELETE | `/templates/:id` | 删除 (软) |
| POST | `/templates/:id/clone` | 克隆, body `{new_code?}` |
| POST | `/templates/:id/publish` | 发布为 active |
| POST | `/templates/:id/deprecate` | 弃用 |
| POST | `/templates/:id/archive` | 归档 |
| GET | `/templates/:id/versions` | 版本列表 |
| GET | `/templates/:id/versions/:v` | 查版本快照 |
| POST | `/templates/:id/versions/:v/rollback` | 回滚到版本 v (新版本, change_type=rollback) |
| POST | `/templates/render` | 基础渲染 `{entity_type, data, content?}` |
| POST | `/templates/render-advanced` | 高级渲染 `{entity_type, data, css_override, js_override, html_template, theme_color}` |

### 2.3 示例

#### 创建模板

```http
POST /api/v1/templates
Authorization: Bearer <token>
Content-Type: application/json

{
  "template_code": "tpl.po.standard.v1",
  "template_name": "采购订单标准模板",
  "entity_type": "purchase.order",
  "category": "standard",
  "template_type": "html",
  "content": "<h1>{{.OrderNo}}</h1><p>供应商: {{.SupplierName}}</p>",
  "is_default": true,
  "status": "active"
}
```

#### 渲染

```http
POST /api/v1/templates/render-advanced
{
  "entity_type": "purchase.order",
  "data": {
    "OrderNo": "PO-2026-0001",
    "SupplierName": "上海电力"
  },
  "theme_color": "#0E7C66"
}
```

返回:

```json
{ "data": { "html": "<html>...</html>" } }
```

## 3. 质检模板 (quality_templates)

### 3.1 端点

| Method | Path | 说明 |
|--------|------|------|
| GET | `/quality/templates` | 列表 |
| GET | `/quality/templates/:id` | 详情 |
| POST | `/quality/templates` | 创建 |
| PUT | `/quality/templates/:id` | 更新 |
| DELETE | `/quality/templates/:id` | 删除 |
| POST | `/quality/templates/batch-active` | 批量启停 `{ids: [...], is_active: true}` |
| POST | `/quality/templates/:id/clone` | 克隆 |
| POST | `/quality/templates/:id/publish` | 发布 |
| POST | `/quality/templates/:id/deprecate` | 弃用 |
| POST | `/quality/templates/:id/archive` | 归档 |

## 4. 实体类型字典 (entity_types, v1.6)

### 4.1 Schema: EntityType

```yaml
EntityType:
  type: object
  properties:
    id: { type: string }
    type_key: { type: string }       # 规范键 UNIQUE
    type_name: { type: string }
    description: { type: string }
    table_ref: { type: string }     # 物理表名
    category: { type: string }
    legacy_keys: { type: array, items: { type: string } }
    icon: { type: string }
    sort_order: { type: integer }
    enabled: { type: boolean }
```

### 4.2 端点

| Method | Path | 说明 |
|--------|------|------|
| GET | `/entity-types` | 列表, `?category=&enabled=` |
| GET | `/entity-types/:id` | 详情 |
| POST | `/entity-types` | 创建 |
| PUT | `/entity-types/:id` | 更新 |
| DELETE | `/entity-types/:id` | 删除 |

### 4.3 内置 18 个 type_key (000035 种子)

| type_key | category | table_ref |
|----------|----------|-----------|
| quality.iqc | quality | quality_inspections |
| quality.ipqc | quality | quality_inspections |
| quality.fqc | quality | quality_inspections |
| quality.oqc | quality | quality_inspections |
| production.order | production | production_orders |
| purchase.order | purchase | purchase_orders |
| sales.order | sales | sales_orders |
| shipment | logistics | shipments |
| goods.batch | warehouse | goods_batches |
| material | purchase | materials |
| field.acceptance | field | field_documents |
| field.delivery | field | field_documents |
| field.installation | field | field_documents |
| field.asset | field | field_documents |
| contract | contract | contracts |
| invoice | finance | invoices |
| customs.payment | finance | customs_payments |

## 5. 业务-模板绑定 (template_bindings, v1.6)

### 5.1 Schema: TemplateBinding

```yaml
TemplateBinding:
  type: object
  properties:
    id: { type: string }
    binding_name: { type: string }
    entity_type: { type: string }
    template_id: { type: string }
    template_code: { type: string }       # 反范式
    template_name: { type: string }       # 反范式
    project_id: { type: string }
    project_no: { type: string }
    category: { type: string }
    sub_category: { type: string }
    status: { type: string }
    customer_id: { type: string }
    custom_attrs: { type: object }
    priority: { type: integer, default: 100 }
    enabled: { type: boolean, default: true }
    description: { type: string }
    required_fields:
      type: array
      items: { $ref: '#/components/schemas/TemplateRequiredField' }
    created_by: { type: string }
    created_at: { type: string, format: date-time }
    updated_at: { type: string, format: date-time }
```

### 5.2 Schema: TemplateRequiredField

```yaml
TemplateRequiredField:
  type: object
  properties:
    id: { type: string }
    binding_id: { type: string }
    field_key: { type: string }
    field_label: { type: string }
    field_type: { type: string, enum: [string, number, date, enum] }
    required: { type: boolean }
    default_value: { type: string }
    sort_order: { type: integer }
```

### 5.3 端点

| Method | Path | 说明 |
|--------|------|------|
| GET | `/template-bindings` | 列表, `?entity_type=&project_id=&category=&status=&enabled=&page=&page_size=` |
| GET | `/template-bindings/:id` | 详情 |
| POST | `/template-bindings` | 创建 |
| PUT | `/template-bindings/:id` | 更新 |
| DELETE | `/template-bindings/:id` | 删除 |
| POST | `/template-bindings/resolve` | 解析最佳 binding |
| POST | `/template-bindings/preview` | 通过 binding 预览 (返回 HTML) |
| POST | `/template-bindings/generate` | 通过 binding 生成并落库 |
| GET | `/template-bindings/reports` | 报告历史 |

### 5.4 解析 (Resolve)

```http
POST /api/v1/template-bindings/resolve
{
  "entity_type": "purchase.order",
  "entity_id": "PO-2026-0001",
  "context": {
    "project_id": "P001",
    "project_no": "P-NO-001",
    "category": "high_voltage",
    "status": "approved",
    "customer_id": "C001",
    "custom_attrs": { "voltage": "10kV" }
  }
}
```

响应:

```json
{
  "data": {
    "entity_type": "purchase.order",
    "entity_id": "PO-2026-0001",
    "binding": { "id": "b-1", "binding_name": "...", "priority": 200 },
    "template_id": "t-1",
    "template_code": "tpl.po.high_voltage",
    "template_name": "高压采购订单模板",
    "match_source": "binding",
    "rule_snapshot": { ... }
  }
}
```

`match_source` 取值:
- `binding`: 命中 template_bindings
- `default`: 该 entity_type 的 `is_default` 模板
- `report_template_id`: 业务表的 `report_template_id` 字段
- `none`: 无

### 5.5 预览 (Preview)

```http
POST /api/v1/template-bindings/preview
{
  "entity_type": "purchase.order",
  "entity_id": "PO-2026-0001",
  "context": { "category": "high_voltage" },
  "binding_id": "b-1"  // 可选, 强制使用
}
```

响应:

```json
{
  "data": {
    "html": "<html>...</html>",
    "template_name": "...",
    "binding_id": "b-1",
    "match_source": "binding"
  }
}
```

Content-Type: `application/json` (HTML 在 data.html)

### 5.6 生成 (Generate)

```http
POST /api/v1/template-bindings/generate
{
  "entity_type": "purchase.order",
  "entity_id": "PO-2026-0001",
  "context": { "category": "high_voltage" }
}
```

响应: `RenderResult`

```yaml
RenderResult:
  type: object
  properties:
    entity_type: { type: string }
    entity_id: { type: string }
    template_id: { type: string }
    template_name: { type: string }
    binding_id: { type: string }
    match_source: { type: string }
    html: { type: string }
    data: { type: object }
    report_id: { type: string }
    rendered_at: { type: string, format: date-time }
```

行为: 落 `business_object_reports` (status=rendered)。

## 6. 报告历史 (business_object_reports)

### 6.1 Schema: BusinessObjectReport

```yaml
BusinessObjectReport:
  type: object
  properties:
    id: { type: string }
    entity_type: { type: string }
    entity_id: { type: string }
    template_id: { type: string }
    template_name: { type: string }
    binding_id: { type: string }
    report_no: { type: string }
    title: { type: string }
    file_format: { type: string, enum: [html, pdf, docx, xlsx] }
    file_id: { type: string }
    file_url: { type: string }
    file_size: { type: integer }
    operator_user: { type: string }
    status: { type: string, enum: [rendered, archived, failed] }
    error_message: { type: string }
    rendered_at: { type: string, format: date-time }
```

### 6.2 端点

| Method | Path | 说明 |
|--------|------|------|
| GET | `/template-bindings/reports` | 列表, `?entity_type=&entity_id=&page=&page_size=` |
| GET | `/business-object-reports/:id` | 详情 (含下载链接) |
| POST | `/business-object-reports/:id/archive` | 归档 |

## 7. 业务表新增字段 (v1.6)

下列 6 表新增 2 列,用于"业务表回写模板"模式:

| 表 | 新增列 |
|----|--------|
| production_orders | `report_template_id VARCHAR(64) NULL`, `last_report_at DATETIME NULL` |
| purchase_orders | 同上 |
| shipments | 同上 |
| goods_batches | 同上 |
| materials | 同上 |
| field_documents | 同上 |

## 8. 端到端示例 (前端)

```ts
import { resolveTemplateBinding, previewByBinding, generateByBinding } from '@/api/template-bindings'

// 1. 详情加载时预解析
const r = await resolveTemplateBinding('production.order', route.params.id, {
  project_id: detail.project_id,
  category: detail.category,
  status: detail.state,
})
if (r.match_source === 'none') {
  message.warning('该业务无匹配模板')
}

// 2. 预览
const preview = await previewByBinding('production.order', route.params.id, ctx, r.binding?.id)
openPreviewModal(preview.html)

// 3. 生成
const result = await generateByBinding('production.order', route.params.id, ctx, r.binding?.id)
window.open(result.html) // 或下载 file
```

## 9. 错误码 (模板专属)

| code | 含义 |
|------|------|
| 40001 | 模板内容为空 |
| 40002 | FuncMap 函数未注册 |
| 40003 | data_mapping 字段缺失 |
| 42210 | binding 必填字段缺失 |
| 50100 | 渲染异常 |
| 50101 | 模板解析失败 |
| 50102 | 数据加载失败 |
| 50103 | Python 报告服务不可用 |

## 10. 模板样例工作台 (template_samples, v1.7)

模板样例 = 模板的"实例化样张"：在某张 `custom_template` 之上叠加 **自定义字段 + 数据源绑定 + 微调覆盖**，
让一线业务可以在不修改模板本体的情况下，沉淀某个项目/批次的"范本"。

### 10.1 Schema

```yaml
TemplateSample:
  id: string (uuid)
  template_id: string                    # 关联 custom_templates.id
  binding_id: string? (uuid)              # 关联 template_bindings.id (可选)
  sample_code: string                    # 业务编码 UNIQUE
  sample_name: string
  description: string?
  content_override: string?              # 微调后的 HTML
  css_override: string?                  # 追加 CSS
  style_override: object?                # 主题色等样式键值
  variable_override: object?             # 模板变量覆盖
  status: [draft, active, archived]
  source: [preset, custom, imported]
  source_ref: string?
  version: integer
  from_preset_id: string?                # 派生自哪个 preset
  fields: TemplateField[]                # 自定义字段
  bindings: TemplateFieldBinding[]       # 字段 -> 数据源 映射
  created_by / created_at / updated_at / published_at
```

```yaml
TemplateField:
  id / sample_id
  field_key: string           # 字段标识
  field_label: string         # 显示名
  field_type: [string, number, date, datetime, bool, enum, formula, aggregate]
  field_group: string?        # 分组(如"基本信息"/"明细")
  required: boolean
  default_value: any
  options: [{label, value}]   # 枚举
  formula: string?            # 公式: 支持 {{ .a }} + {{ .b }}
  aggregate_source: string?   # 聚合数据源 code
  sort_order: integer
  description: string?
```

```yaml
TemplateFieldBinding:
  id / sample_id
  field_key: string
  data_source_id: string (uuid)
  data_source_code: string?   # 反范式, 便于阅读
  source_path: string?        # 点号路径, 例 rows.0.name
  parameters: object?         # 传给数据源的参数(可含 from_field)
  transform: string?          # 转换函数, 例 toFixed(2), toUpper()
  fallback_value: any
  sort_order: integer
```

```yaml
SampleRevision:
  id / sample_id
  revision: integer                # 自增
  change_type: [create, update, micro_adjust, publish, archive, rollback, clone]
  change_summary: string
  diff: object[]                   # 字段级 diff
  snapshot: object                 # 整样例快照
  operator: string
  created_at: datetime
```

### 10.2 端点 (20+)

| Method | Path | 说明 |
|--------|------|------|
| GET    | `/template-samples` | 列表, `?template_id=&binding_id=&status=&source=&search=&page=&page_size=` |
| GET    | `/template-samples/{id}` | 详情 |
| POST   | `/template-samples` | 创建 |
| PUT    | `/template-samples/{id}` | 全量更新(同时持久化 fields + bindings) |
| DELETE | `/template-samples/{id}` | 软删除 |
| POST   | `/template-samples/{id}/micro-adjust` | 局部微调 (内容/CSS 覆盖) |
| POST   | `/template-samples/{id}/clone` | 克隆, body `{sample_code, sample_name}` |
| POST   | `/template-samples/{id}/publish` | 发布 (draft→active) |
| POST   | `/template-samples/{id}/archive` | 归档 |
| GET    | `/template-samples/{id}/fields` | 列出字段 |
| POST   | `/template-samples/{id}/fields` | 新增字段 |
| PUT    | `/template-samples/{id}/fields/{fid}` | 更新字段 |
| DELETE | `/template-samples/{id}/fields/{fid}` | 删除字段 |
| GET    | `/template-samples/{id}/bindings` | 列出字段绑定 |
| POST   | `/template-samples/{id}/resolve` | 解析所有绑定 -> `Map<field_key, value>` |
| POST   | `/template-samples/{id}/preview` | 渲染 HTML (Content-Type: text/html) |
| GET    | `/template-samples/{id}/revisions` | 修订历史 |
| GET    | `/template-samples/{id}/revisions/{r}` | 单个修订详情 |
| POST   | `/template-samples/{id}/revisions/{r}/rollback` | 回滚到版本 r |

### 10.3 数据源 (5 种)

| 类型 | config 关键字段 | 说明 |
|------|----------------|------|
| `constant` | `{ value, kind?: "now"\|"user"\|"literal" }` | 常量 / 当前时间 / 当前用户 |
| `db_table` | `{ table, where?, limit?, order_by?, columns? }` | 读单表 |
| `db_query` | `{ sql, params? }` | 自定义 SQL (参数化) |
| `aggregate` | `{ source, op: "sum"\|"count"\|"avg"\|"min"\|"max", field, group_by? }` | 聚合 |
| `api`     | `{ url, method, headers?, body?, json_path? }` | HTTP 调用 |

### 10.4 路径提取与转换

绑定 `source_path` 支持点号 + 数组下标:
```
{ "data": { "rows": [ {"name": "foo"}, {"name": "bar"} ] } }
"rows.1.name"  -> "bar"
```

`transform` 是函数调用语法, 内置:
- `toString(v)` / `toNumber(v)` / `toUpper(v)` / `toLower(v)` / `toDate(v)`
- `toFixed(v, n)` - 浮点固定小数位

### 10.5 公式字段 (formula)

`{{ .FieldKey }}` 占位 + 简单四则运算, 无外部依赖, 自带 infix 解析器:

```
{{ .price }} * {{ .qty }} - {{ .discount }}
```

缺变量视为 `0`。除零钳制为 0, 避免 NaN。

### 10.6 完整示例

```http
# 1) 创建样例 + 字段 + 绑定
POST /api/v1/template-samples
{
  "template_id": "tpl.quality_report",
  "sample_code": "qual.sample.standard.v1",
  "sample_name": "标准检验样例",
  "status": "draft",
  "source": "custom",
  "fields": [
    { "field_key": "InspectionNo", "field_label": "单号", "field_type": "string", "required": true },
    { "field_key": "Total",        "field_label": "合计",   "field_type": "formula", "formula": "{{ .Subtotal }} * 1.13" }
  ],
  "bindings": [
    { "field_key": "InspectionNo", "data_source_id": "<ds_const_now>" },
    { "field_key": "ProjectName",  "data_source_id": "<ds_db_projects>", "source_path": "rows.0.name" }
  ]
}

# 2) 解析绑定
POST /api/v1/template-samples/{id}/resolve
{ "project_id": "P001" }
# { "values": { "InspectionNo": "...", "ProjectName": "..." } }

# 3) 渲染预览
POST /api/v1/template-samples/{id}/preview
{ "project_id": "P001" }
# 返回 text/html 文档
```

### 10.7 前端集成

```ts
import { listTemplateSamples, previewSample, rollbackSample } from '@/api/template-samples'

const { items, total } = await listTemplateSamples({ template_id: 'tpl.q', status: 'active' })
const html = await previewSample(items[0].id, { project_id: 'P001' })
renderInIframe(html)
await rollbackSample(items[0].id, 3) // 回滚到版本 3
```

### 10.8 数据库表 (v1.7)

| 表 | 说明 |
|----|------|
| `report_template_samples` | 样例主表 (含 deleted_at) |
| `report_template_fields` | 字段 (8 种类型) |
| `report_field_data_sources` | 数据源 (5 种类型) |
| `report_field_bindings` | 字段绑定 (含 path/transform) |
| `report_sample_revisions` | 修订历史 (含 diff JSON) |

迁移文件: `database/migrations/000036_template_sample_workspace.{up,down}.sql`
