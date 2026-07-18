# 05 业务-模板 Binding 设计 (v1.6)

> 详细设计文档 — 把"详情→数据→报告"打通

## 1. 设计目标

- 业务详情页能"自动"用对模板
- 支持多维匹配 (项目/分类/状态/客户 …)
- 可手动覆盖 (binding 列表中选一个)
- 有兜底 (默认模板 → 业务表回写)
- 全程可审计 (business_object_reports)

## 2. 核心设计

### 2.1 实体类型字典 (entity_types)

将"业务实体"抽象成 `type_key` 命名空间,统一前后端:

| type_key | 业务表 |
|----------|--------|
| `quality.iqc` / `quality.ipqc` / `quality.fqc` / `quality.oqc` | quality_inspections |
| `production.order` | production_orders |
| `purchase.order` | purchase_orders |
| `shipment` | shipments |
| `goods.batch` | goods_batches |
| `material` | materials |
| `field.acceptance` / `field.delivery` / `field.installation` / `field.asset` | field_documents |
| `contract` / `invoice` / `customs.payment` | contracts / invoices / customs_payments |

`legacy_keys` 兼容旧数据(如 `quality_report` → `quality.iqc`)。

### 2.2 绑定 (template_bindings)

每条 binding 是一组规则:

```
WHERE entity_type = ? AND enabled = TRUE
  AND (project_id IS NULL OR project_id = $project_id)
  AND (category IS NULL OR category = $category)
  AND (status IS NULL OR status = $status)
  AND (customer_id IS NULL OR customer_id = $customer_id)
  AND (custom_attrs IS NULL OR ... 匹配)
ORDER BY priority DESC, updated_at DESC
LIMIT 1
```

### 2.3 解析优先级

```
[1] 命中的 binding (按 priority + 多维匹配 score)
[2] 该 entity_type 的 is_default=true 模板
[3] 业务表 report_template_id 字段
[4] none (用户可手动选 binding)
```

`match_source` 字段反映命中位置。

### 2.4 数据加载 (DataLoader)

按 `entity_types.table_ref` 路由:

```go
func (dl *DataLoader) Load(entityType, entityID string) (map[string]any, error) {
  switch entityType {
  case "purchase.order":       return dl.loadPurchaseOrder(entityID)
  case "production.order":     return dl.loadProductionOrder(entityID)
  case "quality.iqc":          return dl.loadQualityInspection(entityID, "iqc")
  // ... 18 个 case
  }
}
```

每个 loader 返回 PascalCase key 字典,模板中用 `{{.OrderNo}}`。

### 2.5 渲染管线

```
[ResolveBinding] → best binding (或默认)
   ↓
[DataLoader.Load] → 业务数据
   ↓
[TemplateService.RenderAdvanced] → html
   ↓
[BindingRender.GenerateByBinding] → RenderResult + 落 business_object_reports
   ↓
[可选] Python 渲染 (PDF/DOCX/XLSX)
   ↓
[返回] { html, report_id, file_id, match_source }
```

## 3. 业务表回写 (report_template_id 兜底)

为支持"指定这个 PO 用某个特定模板"的场景,业务表加:

```sql
ALTER TABLE purchase_orders ADD COLUMN report_template_id VARCHAR(64) NULL;
ALTER TABLE purchase_orders ADD COLUMN last_report_at DATETIME NULL;
```

回写时机:

- 用户在详情页手动选了 binding
- 用户上传了一个针对该单据的模板

## 4. 必填字段校验

binding 可声明 `required_fields`,前端在生成前必须填,否则 `42210 binding 必填字段缺失`。

## 5. 误命中防护

- 同 entity_type 下 priority 必须唯一(可空,后端校验)
- `enabled=false` 立即停用
- 软删除 binding (实际是 `enabled=false`)

## 6. 性能

- 索引: `(entity_type, enabled, priority DESC)`
- 候选 binding 一般 < 100 条,全表内存排序可接受
- DataLoader 单 SQL, < 50ms
- 整体解析 + 渲染 < 1s

## 7. 演进

| 版本 | 计划 |
|------|------|
| v1.6 | 当前: 多维 binding + 兜底 |
| v1.7 | 模板 A/B + 命中率统计 |
| v1.8 | 智能推荐 (基于历史) |
| v1.9 | 跨域 binding (按上下游联动) |

## 8. 失败模式与降级

| 场景 | 行为 |
|------|------|
| 无匹配 binding | 返回 `match_source=none`,前端允许手动选 |
| DataLoader 找不到 | 报 `50102 数据加载失败`,展示错误 |
| Python 不可用 | Go 端直接给 HTML,不转 PDF |
| 模板语法错 | 报 `50101 模板解析失败`,提示编辑 |


## 9. 与模板样例工作台 (v1.7) 的关系

业务-模板 Binding (v1.6) 解决"详情用哪个模板",模板样例工作台 (v1.7) 解决"用这个模板时字段怎么填、怎么微调"。两者是上下游关系。

### 9.1 关系图

```
                Binding 层 (v1.6)
   ┌──────────────────────────────────────┐
   │ entity_type + context  →  解析最佳 binding  │
   │                       →  template_id          │
   └──────────────────┬───────────────────────┘
                      │
                      v
                Sample 层 (v1.7)
   ┌──────────────────────────────────────┐
   │ template_id  →  选 Sample (默认 / 指定)   │
   │             →  加载 fields + bindings     │
   │             →  resolve  →  preview     │
   └──────────────────────────────────────┘
```

### 9.2 Sample 的可选性

- **无 Sample**: 直接用模板渲染 (旧行为)
- **有 Sample**: 用 Sample 的 fields/bindings + content_override 覆盖
- **多 Sample**: 通过 `template_id + binding_id` 选最优

### 9.3 字段约束透传

`template_required_fields` (v1.6) 声明"该 binding 必填",前端可在 Sample 字段表中
自动带出 "required=true" 的字段,避免漏配。

### 9.4 报告历史双写

未来 Sample 触发的渲染也可写 `business_object_reports` (待 v1.8 联动),
当前 v1.7 仅返回 HTML, 不落库, 由调用方决定是否持久化。
