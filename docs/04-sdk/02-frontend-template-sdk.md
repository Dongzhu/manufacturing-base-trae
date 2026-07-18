# 02 前端模板 SDK

> 模板系统前端调用的完整 SDK 说明

## 1. 入口

- **API 封装**: `frontend-vue/src/api/templates.ts`, `api/template-bindings.ts`, `api/entity-types.ts`
- **Composable**: `composables/useEntityReport.ts`
- **组件**: `components/ReportActions.vue`, `components/ReportStudio.vue`

## 2. templates.ts — 模板 CRUD

```ts
import {
  listCustomTemplates,
  createCustomTemplate,
  updateCustomTemplate,
  deleteCustomTemplate,
  cloneCustomTemplate,
  publishCustomTemplate,
  deprecateCustomTemplate,
  archiveCustomTemplate,
  listTemplateVersions,
  rollbackTemplateVersion,
  renderTemplate,
  renderTemplateAdvanced,
  batchUpdateQualityTemplateActive,
  type CustomTemplate,
  type TemplateStatus,
} from '@/api/templates'
```

### 2.1 列表 + 过滤

```ts
const params = { entity_type: 'production.order', status: 'active' as TemplateStatus, page: 1, page_size: 20 }
const res = await listCustomTemplates(params)
// res: CustomTemplate[] | PageResult<CustomTemplate>
```

### 2.2 创建

```ts
const tpl = await createCustomTemplate({
  template_code: 'tpl.po.standard.v1',
  template_name: '采购订单标准模板',
  entity_type: 'purchase.order',
  category: 'standard',
  template_type: 'html',
  content: '<h1>{{.OrderNo}}</h1>',
  is_default: true,
  status: 'active',
})
```

### 2.3 生命周期

```ts
await publishCustomTemplate(id)       // draft → active
await deprecateCustomTemplate(id)     // active → deprecated
await archiveCustomTemplate(id)       // → archived
await cloneCustomTemplate(id, 'tpl.po.clone.v1')
```

### 2.4 版本与回滚

```ts
const versions = await listTemplateVersions(id)
// versions: TemplateVersion[]
// 字段: version_number, change_type, change_summary, snapshot, is_current

await rollbackTemplateVersion(id, 3)  // 回滚到 v3
```

### 2.5 渲染

```ts
const r = await renderTemplate('purchase.order', { OrderNo: 'PO-1', SupplierName: 'X' })
const r2 = await renderTemplateAdvanced({
  entity_type: 'purchase.order',
  data: { OrderNo: 'PO-1' },
  css_override: 'body { font-size: 14px }',
  theme_color: '#0E7C66',
})
// r2.data.html
```

## 3. template-bindings.ts — 业务绑定 (v1.6)

```ts
import {
  listTemplateBindings,
  getTemplateBinding,
  createTemplateBinding,
  updateTemplateBinding,
  deleteTemplateBinding,
  resolveTemplateBinding,
  previewByBinding,
  generateByBinding,
  listBusinessReports,
  type BusinessContext,
  type TemplateBinding,
  type ResolveResult,
  type RenderResult,
} from '@/api/template-bindings'
```

### 3.1 列表 / CRUD

```ts
const list = await listTemplateBindings({ entity_type: 'production.order', enabled: true })

await createTemplateBinding({
  binding_name: '高压订单-标准',
  entity_type: 'production.order',
  template_id: tpl.id,
  category: 'high_voltage',
  status: 'approved',
  priority: 200,
  enabled: true,
  required_fields: [
    { field_key: 'voltage', field_label: '电压等级', field_type: 'string', required: true, sort_order: 1 },
  ],
})
```

### 3.2 解析

```ts
const r: ResolveResult = await resolveTemplateBinding('production.order', 'PO-001', {
  project_id: 'P001',
  category: 'high_voltage',
  status: 'approved',
})
// r.binding / r.template_id / r.match_source
```

### 3.3 预览 / 生成

```ts
const preview = await previewByBinding('production.order', 'PO-001', ctx, r.binding?.id)
// preview.html, preview.template_name, preview.match_source

const result: RenderResult = await generateByBinding('production.order', 'PO-001', ctx, r.binding?.id)
// result.html + result.report_id (已落库)
```

### 3.4 报告历史

```ts
const reports = await listBusinessReports({
  entity_type: 'production.order',
  entity_id: 'PO-001',
  page: 1,
  page_size: 20,
})
```

## 4. entity-types.ts — 实体类型字典

```ts
import { listEntityTypes, type EntityType } from '@/api/entity-types'

const all = await listEntityTypes()
const enabled = await listEntityTypes({ enabled: true })
const quality = await listEntityTypes({ category: 'quality' })
```

## 5. useEntityReport — 详情页报告核心

```ts
import { useEntityReport } from '@/composables/useEntityReport'

// legacy 模式 (适用于已有 preview/generate 闭包的详情页)
const r = useEntityReport({
  preview: async () => htmlString,
  generate: async () => ({ report_url, file_id }),
  previewTitle: () => '采购订单报告',
  previewFilename: () => 'PO-1.html',
  generateDisabled: () => detail.value?.state !== 'approved',
})

// binding 模式 (v1.6 推荐)
const r = useEntityReport({
  mode: 'binding',
  entityType: () => 'production.order',
  entityId: () => route.params.id as string,
  businessContext: () => ({
    project_id: detail.value?.project_id,
    project_no: detail.value?.project_no,
    category: detail.value?.category,
    status: detail.value?.state,
    customer_id: detail.value?.customer_id,
  }),
})

onMounted(async () => {
  const bindings = await listTemplateBindings({ entity_type: 'production.order' })
  r.setCandidateBindings(bindings)
  await r.resolveBinding()
})

await r.onPreview()   // 打开预览 modal
await r.onGenerate()  // 生成并下载
```

### 5.1 返回值

| 名称 | 类型 | 说明 |
|------|------|------|
| showPreview / previewHtml / previewTitle / previewFilename | Ref | 预览弹窗 |
| reportUrl / pdfReportUrl | Ref<string> | 生成后的 URL |
| generating | Ref<boolean> | 加载态 |
| mode / setMode | Ref<ReportMode> | 切换 legacy/binding |
| resolveResult | Ref<ResolveResult \| null> | 解析结果 |
| candidateBindings / selectedBindingId | Ref | binding 选择 |
| setCandidateBindings | (list) => void | 注入候选 |
| resolveBinding | () => Promise | 触发解析 |
| onPreview / onGenerate | () => Promise | 统一入口 |
| showTemplateEditor / editingTemplateHtml | Ref | 模板编辑器 |

## 6. ReportActions 组件

```vue
<ReportActions
  :generating="r.generating.value"
  :report-url="r.reportUrl.value"
  binding-mode
  :candidate-bindings="r.candidateBindings.value"
  v-model:selected-binding-id="r.selectedBindingId.value"
  :resolve-result="r.resolveResult.value"
  show-edit-template
  @preview="r.onPreview()"
  @generate="r.onGenerate()"
  @edit-template="r.onEditTemplate()"
/>
```

- `binding-mode`: 显示 binding 下拉与 match_source 标签
- `candidate-bindings`: 候选 binding 列表
- `v-model:selected-binding-id`: 强制指定 binding
- `resolve-result`: 显示命中来源

## 7. 错误码 (前端可见)

| code | 含义 | 前端处理 |
|------|------|----------|
| 40000 | 参数错误 | 弹窗显示 message |
| 40100 | 未登录 | 跳 /login |
| 40300 | 无权限 | 提示 |
| 40400 | 资源不存在 | 提示 + 关闭详情 |
| 40900 | 状态冲突 | 刷新页面 |
| 42210 | binding 必填字段缺失 | 弹窗列出缺失字段 |
| 42900 | 限流 | 提示 + 倒计时 |
| 50000 | 服务异常 | 提示 + trace_id |
| 50100 | 模板渲染失败 | 跳模板编辑 |
| 50103 | Python 不可用 | 提示 + 重试 |

## 8. 完整示例 (生产订单详情)

```vue
<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useRoute } from 'vue-router'
import { useEntityReport } from '@/composables/useEntityReport'
import { listTemplateBindings } from '@/api/template-bindings'
import { fetchProductionOrder } from '@/api/production'
import ReportActions from '@/components/ReportActions.vue'

const route = useRoute()
const detail = ref<any>(null)

const report = useEntityReport({
  mode: 'binding',
  entityType: () => 'production.order',
  entityId: () => route.params.id as string,
  businessContext: () => ({
    project_id: detail.value?.project_id,
    project_no: detail.value?.project_no,
    category: detail.value?.category,
    status: detail.value?.state,
    customer_id: detail.value?.customer_id,
  }),
})

onMounted(async () => {
  detail.value = await fetchProductionOrder(route.params.id as string)
  const bindings = await listTemplateBindings({ entity_type: 'production.order' })
  report.setCandidateBindings(bindings)
  await report.resolveBinding()
})
</script>

<template>
  <div class="prod-detail">
    <h1>生产订单 {{ detail?.order_no }}</h1>
    <!-- ... 其他详情 ... -->
    <ReportActions
      :generating="report.generating.value"
      :report-url="report.reportUrl.value"
      :pdf-report-url="report.pdfReportUrl.value"
      binding-mode
      :candidate-bindings="report.candidateBindings.value"
      v-model:selected-binding-id="report.selectedBindingId.value"
      :resolve-result="report.resolveResult.value"
      show-edit-template
      @preview="report.onPreview()"
      @generate="report.onGenerate()"
      @edit-template="report.onEditTemplate()"
    />
  </div>
</template>
```
