# 03 报告与模板引擎架构

> 版本: v1.6.0 | 状态: 正式版
> 本文是模板系统的"事实来源",前后端实现均以此为准。

## 1. 引擎目标

- **统一**: 一套引擎支撑自定义报告、质检报告、合同、发票、现场记录、版式报告 (PDF/DOCX/XLSX)
- **可绑定**: 业务详情页 → 数据加载器 → 模板,无需重复实现
- **可演进**: 模板支持版本/克隆/发布/弃用/归档/回滚
- **可审计**: 每次渲染落 `business_object_reports`,可追溯

## 2. 组件总览

```
┌─────────────────────────────────────────────────────────────────────┐
│                          报告引擎 (Backend)                          │
│                                                                     │
│  ┌────────────────┐  ┌────────────────┐  ┌──────────────────────┐ │
│  │ CustomTemplate │  │  BindingService│  │  BindingRender       │ │
│  │ (Service)      │  │  (匹配算法)     │  │  (Resolve→Load→       │ │
│  │                │  │                │  │   Render→Persist)    │ │
│  └───────┬────────┘  └────────┬───────┘  └────────┬─────────────┘ │
│          │                    │                     │               │
│          └────────────────────┼─────────────────────┘               │
│                               ▼                                     │
│                    ┌────────────────────┐                           │
│                    │   DataLoader       │  按 entity_type 加载      │
│                    │  (loadXxx)         │  业务表数据                │
│                    └────────┬───────────┘                           │
│                             ▼                                       │
│                    ┌────────────────────┐                           │
│                    │   Renderer         │  html/template + FuncMap   │
│                    │                    │  → HTML                    │
│                    └────────┬───────────┘                           │
│                             ▼                                       │
│                    ┌────────────────────┐                           │
│                    │  Persistence       │  落 business_object_reports│
│                    │                    │  或 转发 Python 报告服务   │
│                    └────────────────────┘                           │
└─────────────────────────────────────────────────────────────────────┘
```

## 3. 状态机

```
       ┌────────┐  publish  ┌────────┐  deprecate  ┌────────────┐
draft  │        │ ────────→ │ active │ ──────────→ │ deprecated │
       │        │           │        │             │            │
       └────┬───┘           └───┬────┘             └────┬───────┘
            │                  │ archive              │ archive
            │                  ▼                      ▼
            │              ┌──────────┐            ┌──────────┐
            │              │ archived │            │ archived │
            │              └──────────┘            └──────────┘
            │
            │ rollback  (回滚到历史版本 → draft)
            ▼
       ┌──────────┐
       │ rollback │  (创建新版本,change_type=rollback)
       └──────────┘
```

- `draft`: 草稿,可编辑
- `active`: 已发布,前端可选/预览/生成
- `deprecated`: 已弃用,前端可见但不可选为默认
- `archived`: 已归档,前端不可见(只读 API)

## 4. 关键表

### 4.1 custom_templates

```sql
template_code VARCHAR(64) UNIQUE  -- 业务编码,如 "tpl.po.standard"
template_name VARCHAR(128)        -- 模板名
entity_type   VARCHAR(64)         -- 业务实体类型, 如 "production.order"
category      VARCHAR(64)         -- 业务分类
template_type VARCHAR(32)         -- "html" | "docx" | "xlsx" | "pdf"
content       LONGTEXT            -- 模板 HTML / 二进制
data_mapping  JSON                -- 数据映射声明(可选)
is_default    BOOLEAN             -- 该 entity_type 的默认模板
version       INT                 -- 当前版本号
status        VARCHAR(16)         -- draft/active/deprecated/archived
last_published_at DATETIME
last_published_by VARCHAR(64)
```

### 4.2 custom_template_versions (v1.5 引入)

```sql
template_source  VARCHAR(16)     -- "custom" | "quality"
template_id      VARCHAR(64)
version_number   INT
snapshot         LONGTEXT        -- 完整快照(content + mapping)
change_summary   TEXT
change_type      VARCHAR(16)     -- create/update/publish/deprecate/archive/rollback
is_current       BOOLEAN         -- 当前生效版本
```

### 4.3 entity_types (v1.6 引入)

```sql
type_key     VARCHAR(64) UNIQUE  -- 规范键,如 "production.order", "quality.iqc"
type_name    VARCHAR(128)
table_ref    VARCHAR(128)        -- 物理表名
category     VARCHAR(64)         -- production/quality/logistics/...
legacy_keys  JSON                -- 历史键,兼容旧数据
icon         VARCHAR(64)
sort_order   INT
enabled      BOOLEAN
```

### 4.4 template_bindings (v1.6 引入)

```sql
binding_name VARCHAR(128)
entity_type  VARCHAR(64)          -- 关联 entity_types.type_key
template_id  VARCHAR(64)          -- 关联 custom_templates.id
-- 业务上下文(可空,空表示匹配所有)
project_id     VARCHAR(64)
project_no     VARCHAR(64)
category       VARCHAR(64)
sub_category   VARCHAR(64)
status         VARCHAR(32)
customer_id    VARCHAR(64)
custom_attrs   JSON
-- 命中规则与状态
priority       INT DEFAULT 100    -- 数字越大优先级越高
enabled        BOOLEAN DEFAULT TRUE
description    TEXT
```

### 4.5 template_required_fields (v1.6 引入)

绑定可声明必填字段,前端在生成报告前校验:

```sql
binding_id   VARCHAR(64)
field_key    VARCHAR(64)         -- 如 "voltage", "project_no"
field_label  VARCHAR(128)
field_type   VARCHAR(16)         -- string/number/date/enum
required     BOOLEAN
default_value VARCHAR(255)
sort_order   INT
```

### 4.6 business_object_reports (v1.6 引入)

```sql
entity_type    VARCHAR(64)
entity_id      VARCHAR(64)
template_id    VARCHAR(64)
template_name  VARCHAR(128)
binding_id     VARCHAR(64)        -- 命中 binding(可空)
report_no      VARCHAR(64)        -- 报告编号
title          VARCHAR(255)
file_format    VARCHAR(16)        -- html/pdf/docx/xlsx
file_id        VARCHAR(64)
file_url       VARCHAR(512)
file_size      INT
operator_user  VARCHAR(64)
status         VARCHAR(16)        -- rendered/archived/failed
error_message  TEXT
rendered_at    DATETIME
```

## 5. 解析算法 (BindingService.ResolveBinding)

```go
func ResolveBinding(ctx, entityType, bizCtx) (binding, match_source) {
  // 1. 候选 binding: WHERE entity_type=? AND enabled=TRUE
  candidates := listBindings(entityType)

  // 2. 多维匹配(AND 关系,score 加权)
  for _, c := range candidates {
    if !matchCtx(c, bizCtx) continue
    score := calcScore(c, bizCtx)  // project 命中 100, category 50, status 20, custom 5
    c.score = score
  }

  // 3. 排序: priority DESC, score DESC, updated_at DESC
  sort(candidates)

  // 4. 命中 binding
  if len(candidates) > 0 {
    return candidates[0], "binding"
  }

  // 5. 回退: is_default 模板
  if tpl := findDefault(entityType) {
    return nil-but-tpl, "default"
  }

  // 6. 兜底: 业务表 report_template_id
  if tpl := findByReportTemplateId(entityType, bizCtx.entity_id) {
    return nil-but-tpl, "report_template_id"
  }

  return none
}
```

## 6. 数据加载器 (DataLoader)

按 `entity_types.table_ref` 路由:

| entity_type | table_ref | loader |
|-------------|-----------|--------|
| production.order | production_orders | loadProductionOrder |
| purchase.order | purchase_orders | loadPurchaseOrder |
| shipment | shipments | loadShipment |
| goods.batch | goods_batches | loadGoodsBatch |
| material | materials | loadMaterial |
| quality.iqc / ipqc / fqc / oqc | quality_inspections | loadQualityInspection |
| field.acceptance / delivery / installation / asset | field_documents | loadFieldDocument |

每个 loader 返回 `map[string]any`,key 用 PascalCase,模板中用 `{{.FieldName}}` 访问。

## 7. 渲染器

### 7.1 html/template + FuncMap

```go
var FuncMap = template.FuncMap{
  "now":      time.Now,
  "toJson":   toJson,
  "eq":       eq,
  "formatNumber": formatNumber,
  "foreach":  foreach,
  "safeHTML": safeHTML,
  "upper":    strings.ToUpper,
  "lower":    strings.ToLower,
  "truncate": truncate,
}
```

### 7.2 模板语法 (示例)

```html
<h1>{{.ProjectName}} - 生产订单</h1>
<p>订单号: {{.OrderNo}}</p>
<p>金额: {{formatNumber .TotalAmount 2}} 元</p>
{{if eq .Status "completed"}}
  <p style="color:green">已完成</p>
{{else}}
  <p style="color:orange">进行中</p>
{{end}}

<table>
  {{foreach .Items}}
  <tr><td>{{.MaterialName}}</td><td>{{.Qty}}</td></tr>
  {{end}}
</table>
```

## 8. 报告输出格式

| 格式 | 引擎 | 路径 |
|------|------|------|
| HTML | Go `html/template` | `template.RenderAdvanced` → `bindingRender` |
| PDF | Python (WeasyPrint) | `POST /api/v1/python/reports/pdf` |
| DOCX | Python (python-docx) | `POST /api/v1/python/reports/docx` |
| XLSX | Python (openpyxl) | `POST /api/v1/python/reports/xlsx` |

## 9. 前端集成 (Vue3)

- **API**: `frontend-vue/src/api/templates.ts` + `api/template-bindings.ts` + `api/entity-types.ts`
- **Composable**: `useEntityReport` (双模式 legacy/binding)
- **组件**: `ReportActions` (含 binding 选择器与 match_source 标签)
- **可视化编辑**: `ReportStudio` + `RichCodeEditor`

详情页挂载 (binding 模式示例):

```ts
const report = useEntityReport({
  mode: 'binding',
  entityType: () => 'production.order',
  entityId: () => route.params.id,
  businessContext: () => ({
    project_id: detail.value?.project_id,
    category: detail.value?.category,
    status: detail.value?.status,
  }),
})

onMounted(async () => {
  const r = await report.resolveBinding()
  if (r?.template_id) {
    // 预解析成功,允许用户直接预览/生成
  }
})
```

## 10. 端到端示例

```bash
# 1. 创建模板 (v1.6: 任意 HTML)
POST /api/v1/templates
{
  "template_code": "tpl.po.standard.v1",
  "template_name": "采购订单标准模板",
  "entity_type": "purchase.order",
  "template_type": "html",
  "content": "<h1>{{.OrderNo}}</h1>...",
  "is_default": true
}

# 2. 创建 binding
POST /api/v1/template-bindings
{
  "binding_name": "高压订单-标准模板",
  "entity_type": "purchase.order",
  "template_id": "<id from step 1>",
  "category": "high_voltage",
  "status": "approved",
  "priority": 100
}

# 3. 详情页预览
POST /api/v1/template-bindings/preview
{
  "entity_type": "purchase.order",
  "entity_id": "PO-2026-0001",
  "context": { "category": "high_voltage", "status": "approved" }
}
→ { html, template_name, binding_id, match_source: "binding" }
```

## 11. 演进路线

| 版本 | 能力 |
|------|------|
| v1.4 | 自定义模板 CRUD + 基础渲染 |
| v1.5 | 模板版本/克隆/发布/弃用/归档 + 质检批量启停 |
| v1.6 | **业务-模板 binding** (本文) + entity_types 字典 + 业务表 report_template_id 兜底 |
| v1.7 | **模板样例工作台** (5 张新表 + 19 个端点 + Studio UI + 公式/数据源绑定) |
| v1.8(规划) | 模板 A/B 测试 + 命中率统计 + 智能推荐 |


## 12. 模板样例工作台 (v1.7, 新增)

样例工作台是"模板→实例化→微调"的关键中间层,让一线业务不修改模板本体即可沉淀范本。

### 12.1 核心对象

```
custom_templates        -- 模板(只读) --+
                                       |
report_template_samples -- 样例(可写) -+   # 5 张新表
  |-- report_template_fields            #   8 种字段类型
  |-- report_field_bindings              #   字段 -> 数据源
  +-- report_sample_revisions            #   修订历史
report_field_data_sources               # 5 种数据源 (内置 5 个)
```

### 12.2 数据流

```
用户新建样例
    |
    +-- 定义 fields (string/number/formula/aggregate/...)
    +-- 定义 bindings (field_key -> data_source_id, source_path, transform)
    +-- 内容覆盖 (content_override / css_override)
                |
                v
POST /template-samples  -- 写库 -->  写 revisions (change_type=create)
                |
   后续编辑/微调
                |
                v
PUT  /template-samples/{id}           -- 写 revisions (change_type=update)
POST /template-samples/{id}/micro-adjust -- 写 revisions (change_type=micro_adjust)
                |
   解析/预览
                |
                v
POST /template-samples/{id}/resolve    -- 解析所有 bindings -> {field_key: value}
POST /template-samples/{id}/preview    -- 解析 + 模板替换 + HTML 输出
                |
   回滚
                |
                v
POST /template-samples/{id}/revisions/{n}/rollback  -- 从 snapshot 重建 + 新 revision
```

### 12.3 公式引擎 (formula)

`{{ .FieldKey }}` 占位 + 简单四则运算 + 括号, 自带 infix 解析器, 无外部依赖:

```
输入:  {{ .price }} * {{ .qty }} - {{ .discount }}
步骤1: 替换变量 -> 100 * 5 - 10
步骤2: infix 解析 -> 490
```

- 优先级: 括号 > 乘除 > 加减
- 一元负号: `-5 + 8 = 3`
- 缺变量视为 0
- 除零钳制为 0 (避免 NaN)
- 性能: O(n) 单遍扫描, 1000 字段 < 1ms

### 12.4 数据源执行 (5 种)

| 类型 | 引擎 | 典型 config |
|------|------|-------------|
| `constant` | 进程内 | `{ kind: "now" }` / `{ kind: "literal", value: "..." }` |
| `db_table` | GORM | `{ table, where, limit, order_by, columns }` |
| `db_query` | GORM raw | `{ sql, params }` (参数化, 防注入) |
| `aggregate` | 进程内 | 调其它数据源, sum/count/avg/min/max |
| `api`     | net/http | `{ url, method, headers, body, json_path }` |

### 12.5 路径提取 (source_path)

点号路径 + 数组下标:

```
{ "data": { "rows": [ {"name": "foo"}, {"name": "bar"} ] } }
"data.rows.1.name"  ->  "bar"
"data.rows.0"        ->  {"name": "foo"}
"data.missing"       ->  nil
```

### 12.6 转换函数 (transform)

```
toString(v)         -> "123"
toNumber(v)         -> 123
toUpper(v)          -> "ABC"
toLower(v)          -> "abc"
toDate(v)           -> 字符串
toFixed(v, 2)       -> "3.14"
```

### 12.7 前端 Studio (TemplateSampleStudio.vue)

- 左侧: 筛选 + 数据源快捷入口
- 右侧: 样例列表 (DataTable + 分页)
- 编辑抽屉: 5 Tab (基础/字段/绑定/预览/修订)
- 数据源管理: 独立页 TemplateDataSourceManager.vue

### 12.8 性能与可靠性

- 修订历史用 JSON diff 而非整行复制, 1000 修订 < 5MB
- bindings resolve 走 prepared statement, 防 SQL 注入
- 公式解析是纯函数, 无副作用
- 数据源执行 timeout = 5s (默认), 超时返回 fallback_value

### 12.9 安全

- 所有路由经 `middleware.RequireModule("templates")`
- 软删除, audit 字段 (created_by/operator)
- 字段 key 唯一约束 + 字符白名单 (字母数字下划线)
- 内置数据源不可删除 (is_builtin=true)
