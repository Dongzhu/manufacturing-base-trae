# 03 前端业务 SDK

> 14 业务域的 API 调用范式

## 1. 通用模式

每个业务域对应一个 API 文件,导出若干 async 函数 + TS 接口。

```ts
// 范式
export function listXxx(params?: ListXxxParams): Promise<PageResult<Xxx>> {
  return request.get('/xxx', { params })
}
export function getXxx(id: string): Promise<Xxx> {
  return request.get(`/xxx/${id}`)
}
export function createXxx(data: XxxInput): Promise<Xxx> {
  return request.post('/xxx', data)
}
export function updateXxx(id: string, data: XxxInput): Promise<Xxx> {
  return request.put(`/xxx/${id}`, data)
}
export function deleteXxx(id: string): Promise<void> {
  return request.delete(`/xxx/${id}`)
}
```

## 2. 状态变更 (动作) API

带副作用的接口 (如审批) 走 `POST /:id/<action>`:

```ts
export function submitPurchaseOrder(id: string) {
  return request.post(`/purchase/orders/${id}/submit`)
}
export function approvePurchaseOrder(id: string, comment?: string) {
  return request.post(`/purchase/orders/${id}/approve`, { comment })
}
```

## 3. 详情页通用模式

```ts
// 1. 加载
const detail = ref<ProductionOrder | null>(null)
onMounted(async () => {
  detail.value = await getProductionOrder(route.params.id as string)
})

// 2. 联动: 报告 / 追溯 / 关联
const reports = ref<BusinessObjectReport[]>([])
async function loadReports() {
  reports.value = await listBusinessReports({
    entity_type: 'production.order',
    entity_id: route.params.id as string,
  })
}

// 3. 状态变更
const message = useMessage()
async function onStart() {
  await startProductionOrder(route.params.id as string)
  message.success('已开工')
  detail.value = await getProductionOrder(route.params.id as string)
}
```

## 4. 列表 + 过滤

```ts
const list = ref<Xxx[]>([])
const total = ref(0)
const query = ref({ page: 1, page_size: 20, search: '' })
const loading = ref(false)

async function fetchList() {
  loading.value = true
  try {
    const res = await listXxx(query.value)
    if (Array.isArray(res)) {
      list.value = res
      total.value = res.length
    } else {
      list.value = res.data
      total.value = res.total
    }
  } finally {
    loading.value = false
  }
}

watch(query, fetchList, { deep: true, immediate: true })
```

## 5. 文件下载

```ts
import { getFileDownloadUrl } from '@/api/files'

const url = getFileDownloadUrl(fileId)
window.open(url, '_blank')
```

## 6. 列表作用域 (工作范围)

```ts
// 列表请求会自动带 X-Work-Scope 头 (从 Pinia workScope 读)
import { useWorkScope } from '@/composables/useWorkScope'
const { scope } = useWorkScope()
```

## 7. 错误处理 (统一)

`request.ts` 已配置 axios 拦截器:

- 401 → 清 token + 跳 /login
- 5xx → 弹窗显示 trace_id
- 网络错误 → 重试 1 次

业务错误 (4xx) 抛到调用方,业务代码用 `useMessage` 提示。
