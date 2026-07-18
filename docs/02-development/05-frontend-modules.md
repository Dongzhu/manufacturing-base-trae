# 05 前端模块 (Vue 3)

## 1. 目录结构

```
frontend-vue/
├── public/
├── src/
│   ├── api/                   # 后端 API 封装 (每个域一个文件)
│   │   ├── auth.ts
│   │   ├── templates.ts
│   │   ├── template-bindings.ts   # v1.6 新增
│   │   ├── template-samples.ts    # v1.7 新增 (样例 + 数据源)
│   │   ├── entity-types.ts        # v1.6 新增
│   │   ├── purchase.ts
│   │   ├── production.ts
│   │   ├── quality.ts
│   │   └── request.ts             # axios 实例
│   ├── components/            # 通用组件
│   │   ├── ReportActions.vue      # v1.6 升级 (含 binding UI)
│   │   ├── ReportStudio.vue
│   │   ├── ReportPreviewModal.vue
│   │   └── ...
│   ├── composables/           # 业务可复用逻辑
│   │   ├── useEntityReport.ts     # v1.6 升级 (双模式)
│   │   ├── useReportPreview.ts
│   │   ├── useWorkScope.ts
│   │   └── ...
│   ├── views/                 # 路由页面
│   │   ├── production/
│   │   ├── purchase/
│   │   ├── quality/
│   │   ├── templates/
│   │   └── ...
│   ├── router/                # 路由表
│   ├── store/                 # Pinia
│   ├── utils/
│   ├── types/
│   ├── App.vue
│   └── main.ts
├── tests/                     # Playwright E2E
├── vite.config.ts
├── package.json
└── Dockerfile
```

## 2. API 封装规范

- 每个域一个文件,导出若干 async 函数
- 返回类型: 与后端 JSON 对齐的 TS 接口
- 错误: `request.ts` 统一拦截,弹 `message.error`
- 文件命名: `<domain>.ts` (purchase.ts) / `<domain>-<sub>.ts` (template-bindings.ts)

模板 API 示例:

```ts
// api/templates.ts
export interface CustomTemplate { /* ... */ }
export function listCustomTemplates(params?: ListTemplatesParams) {
  return request.get('/templates', { params })
}
```

## 3. Composable 规范

- `useXxx` 命名
- 返回响应式状态 + 操作方法 (对象)
- 内部用 `ref` / `computed` / `useMessage`

`useEntityReport` 是关键 composable,提供 `legacy` 与 `binding` 双模式。

## 4. 组件规范

- `<script setup lang="ts">` 必选
- 单一职责
- 复杂逻辑下沉到 composable
- 模板 ≤ 200 行, 超过拆子组件
- 复用组件放 `src/components/`, 业务组件就近放

## 5. 路由与菜单

- 静态路由: `router/index.ts`
- 动态菜单: 后端 `GET /api/v1/navigation/menu`
- 路由 meta: `{ title, icon, requiresAuth, roles? }`

## 6. 状态管理

- 全局: Pinia (auth, work_scope, preferences)
- 局部: 组件内 ref

## 7. 详情页接入模板 (v1.6 推荐)

以"采购订单详情"为例:

```vue
<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useRoute } from 'vue-router'
import { useEntityReport } from '@/composables/useEntityReport'
import { listTemplateBindings } from '@/api/template-bindings'
import ReportActions from '@/components/ReportActions.vue'

const route = useRoute()
const detail = ref<any>(null)

const report = useEntityReport({
  mode: 'binding',
  entityType: () => 'purchase.order',
  entityId: () => route.params.id as string,
  businessContext: () => ({
    project_id: detail.value?.project_id,
    project_no: detail.value?.project_no,
    category: detail.value?.category,
    status: detail.value?.state,
    customer_id: detail.value?.supplier_id,
  }),
})

onMounted(async () => {
  detail.value = await fetchDetail(route.params.id)
  const bindings = await listTemplateBindings({ entity_type: 'purchase.order' })
  report.setCandidateBindings(bindings.data ?? bindings)
  await report.resolveBinding()
})
</script>

<template>
  <div>
    <!-- 详情其他内容 -->
    <ReportActions
      :generating="report.generating.value"
      :report-url="report.reportUrl.value"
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

## 8. 测试

- 单测: Vitest (`tests/unit/**`)
- 组件测: `@vue/test-utils`
- E2E: Playwright (`playwright.config.ts`)
- 测试数据: `tests/fixtures/`
