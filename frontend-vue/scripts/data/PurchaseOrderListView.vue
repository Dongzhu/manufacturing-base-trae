<script setup lang="ts">
import { ref, h } from 'vue'
import { useRouter } from 'vue-router'
import { NDataTable, NButton, NSelect, NTag, NSpace, NPopconfirm, useMessage, type DataTableColumns } from 'naive-ui'
import { listOrders, deleteOrder, ORDER_STATUS, type PurchaseOrder } from '@/api/purchase'
import ImportExportToolbar from '@/components/ImportExportToolbar.vue'
import EntityCapabilityTags from '@/components/EntityCapabilityTags.vue'
import EmptyHint from '@/components/EmptyHint.vue'
import { useBreakpoints } from '@/composables/useBreakpoints'
import { useWorkScope, useScopeReload } from '@/composables/useWorkScope'

const { scopeParams, isScoped } = useWorkScope()
const router = useRouter()
const message = useMessage()
const { isMobile } = useBreakpoints()
const loading = ref(false)
const status = ref<string | null>(null)
const data = ref<PurchaseOrder[]>([])
const total = ref(0)
const page = ref(1)
const pageSize = ref(20)
const statusOptions = Object.entries(ORDER_STATUS).map(([value, { label }]) => ({ value, label }))

async function handleDelete(row: PurchaseOrder) {
  try {
    await deleteOrder(row.id)
    message.success('已删除')
    load()
  } catch (e) {
    message.error(e instanceof Error ? e.message : '删除失败')
  }
}

const columns: DataTableColumns<PurchaseOrder> = [
  { title: '采购单号', key: 'order_no', minWidth: 140 },
  { title: '供应商', key: 'supplier', minWidth: 140, render: (row) => row.supplier?.name ?? '-' },
  {
    title: '状态',
    key: 'status',
    width: 100,
    render: (row) => {
      const s = ORDER_STATUS[row.status] ?? { label: row.status, type: 'default' as const }
      return h(NTag, { type: s.type }, () => s.label)
    },
  },
  { title: '金额', key: 'total_amount', width: 110, render: (row) => `¥${row.total_amount.toFixed(2)}` },
  { title: '链路标识', key: 'correlation_id', width: 120, ellipsis: { tooltip: true }, render: (row) => row.correlation_id.slice(0, 8) + '…' },
  {
    title: '操作',
    key: 'actions',
    width: 160,
    render: (row) =>
      h(NSpace, { size: 4 }, () => [
        h(NButton, { quaternary: true, type: 'primary', onClick: () => router.push({ name: 'purchase-order-detail', params: { id: row.id } }) }, () => '详情'),
        row.status === 'draft'
          ? h(NPopconfirm, { onPositiveClick: () => handleDelete(row) }, {
              trigger: () => h(NButton, { quaternary: true, type: 'error' }, () => '删除'),
              default: () => '确认删除该采购单？',
            })
          : null,
      ]),
  },
]

async function load() {
  loading.value = true
  try {
    const res = await listOrders({
      page: page.value,
      page_size: pageSize.value,
      status: status.value ?? undefined,
      ...scopeParams.value,
    } as Parameters<typeof listOrders>[0] & Record<string, string>)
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
        <h2>采购订单</h2>
        <p class="subtitle">{{ isScoped ? '当前工作上下文内的采购记录' : '原料采购与供应商订单全流程管理' }}</p>
        <div style="margin-top: 8px"><EntityCapabilityTags entity-key="purchase_orders" /></div>
      </div>
      <NSpace :vertical="isMobile" class="page-actions">
        <NSelect v-model:value="status" :options="statusOptions" placeholder="筛选状态" clearable style="min-width: 140px" @update:value="load" />
        <ImportExportToolbar entity="purchase_orders" label="采购" :importable="false" />
        <NButton type="primary" @click="router.push({ name: 'purchase-orders-create' })">新建采购单</NButton>
      </NSpace>
    </header>
    <div class="glass-card table-wrap">
      <EmptyHint v-if="!loading && !data.length" title="暂无采购单" description="创建采购单后可走审批与收货流程" action-label="新建采购单" @action="router.push({ name: 'purchase-orders-create' })" />
      <NDataTable v-else :columns="columns" :data="data" :loading="loading" :scroll-x="720" :pagination="{ page, pageSize, itemCount: total, onUpdatePage: (p: number) => { page = p; load() } }" striped />
    </div>
  </div>
</template>

<style scoped>
/* 样式见全局 styles/page.css */
</style>
