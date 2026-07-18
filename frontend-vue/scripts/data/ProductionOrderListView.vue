<script setup lang="ts">
import { ref, h } from 'vue'
import { useRouter } from 'vue-router'
import { NDataTable, NButton, NSelect, NTag, NSpace, NPopconfirm, useMessage, type DataTableColumns } from 'naive-ui'
import { listProductionOrders, deleteProductionOrder, PRODUCTION_STATUS, type ProductionOrder } from '@/api/production'
import ImportExportToolbar from '@/components/ImportExportToolbar.vue'
import EntityCapabilityTags from '@/components/EntityCapabilityTags.vue'
import { useBreakpoints } from '@/composables/useBreakpoints'
import { useWorkScope, useScopeReload } from '@/composables/useWorkScope'
import EmptyHint from '@/components/EmptyHint.vue'

const router = useRouter()
const message = useMessage()
const { isMobile } = useBreakpoints()
const { scopeParams, isScoped } = useWorkScope()

const loading = ref(false)
const status = ref<string | null>(null)
const data = ref<ProductionOrder[]>([])
const total = ref(0)
const page = ref(1)

const statusOptions = Object.entries(PRODUCTION_STATUS).map(([value, { label }]) => ({ value, label }))

async function handleDelete(row: ProductionOrder) {
  try {
    await deleteProductionOrder(row.id)
    message.success('已删除')
    load()
  } catch (e) {
    message.error(e instanceof Error ? e.message : '删除失败')
  }
}

const columns: DataTableColumns<ProductionOrder> = [
  { title: '工单号', key: 'order_no', minWidth: 130 },
  { title: '产品', key: 'product', render: (r) => r.product?.name ?? '-' },
  {
    title: '状态',
    key: 'status',
    width: 100,
    render: (r) => {
      const s = PRODUCTION_STATUS[r.status] ?? { label: r.status, type: 'default' as const }
      return h(NTag, { type: s.type }, () => s.label)
    },
  },
  { title: '计划', key: 'planned_qty', width: 70 },
  { title: '实际', key: 'actual_qty', width: 70 },
  {
    title: '操作',
    key: 'actions',
    width: 160,
    render: (r) =>
      h(NSpace, { size: 4 }, () => [
        h(NButton, { quaternary: true, type: 'primary', onClick: () => router.push({ name: 'production-order-detail', params: { id: r.id } }) }, () => '详情'),
        r.status === 'planned'
          ? h(NPopconfirm, { onPositiveClick: () => handleDelete(r) }, {
              trigger: () => h(NButton, { quaternary: true, type: 'error' }, () => '删除'),
              default: () => '确认删除该生产工单？',
            })
          : null,
      ]),
  },
]

async function load() {
  loading.value = true
  try {
    const res = await listProductionOrders({
      page: page.value,
      status: status.value ?? undefined,
      ...scopeParams.value,
    })
    data.value = res.data.items
    total.value = res.data.total
  } catch (e) {
    message.error(e instanceof Error ? e.message : '加载失败')
  } finally {
    loading.value = false
  }
}

useScopeReload(load, { immediate: true })
</script>

<template>
  <div class="page">
    <header class="page-header page-header--top">
      <div>
        <h2>生产工单</h2>
        <p class="subtitle">{{ isScoped ? '当前工作上下文内的生产工单' : '生产制造工序工单与进度管理' }}</p>
        <div style="margin-top: 8px"><EntityCapabilityTags entity-key="production_orders" /></div>
      </div>
      <NSpace :vertical="isMobile" class="page-actions">
        <NSelect v-model:value="status" :options="statusOptions" placeholder="状态" clearable style="width: 140px" @update:value="load" />
        <ImportExportToolbar entity="production_orders" label="工单" :importable="false" />
        <NButton type="primary" @click="router.push({ name: 'production-order-create' })">新建工单</NButton>
      </NSpace>
    </header>
    <div class="glass-card table-wrap">
      <EmptyHint v-if="!loading && !data.length" title="暂无生产工单" description="创建工单后可跟踪生产进度" action-label="新建工单" @action="router.push({ name: 'production-order-create' })" />
      <NDataTable v-else :columns="columns" :data="data" :loading="loading" :scroll-x="640" striped :pagination="{ page, itemCount: total, onUpdatePage: (p: number) => { page = p; load() } }" />
    </div>
  </div>
</template>

<style scoped>
/* 样式见全局 styles/page.css */
</style>
