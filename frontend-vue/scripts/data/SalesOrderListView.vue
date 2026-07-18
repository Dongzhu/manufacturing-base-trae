<script setup lang="ts">
import { ref, h } from 'vue'
import { useRouter } from 'vue-router'
import { NDataTable, NButton, NTag, NSpace, useMessage, type DataTableColumns } from 'naive-ui'
import { listSalesOrders, SALES_ORDER_STATUS, type SalesOrder } from '@/api/logistics'
import EntityCapabilityTags from '@/components/EntityCapabilityTags.vue'
import EmptyHint from '@/components/EmptyHint.vue'
import LinkageSummaryChip from '@/components/LinkageSummaryChip.vue'
import { useBreakpoints } from '@/composables/useBreakpoints'
import { useWorkScope, useScopeReload } from '@/composables/useWorkScope'

const router = useRouter()
const message = useMessage()
const { isMobile } = useBreakpoints()
const { scopeParams } = useWorkScope()

const loading = ref(false)
const data = ref<SalesOrder[]>([])
const total = ref(0)
const page = ref(1)

const columns: DataTableColumns<SalesOrder> = [
  { title: '销售单号', key: 'order_no', minWidth: 150 },
  { title: '客户', key: 'customer', minWidth: 140, render: (r) => r.customer?.name ?? '—' },
  {
    title: '状态',
    key: 'status',
    width: 100,
    render: (r) => h(NTag, { type: 'info' }, () => SALES_ORDER_STATUS[r.status] ?? r.status),
  },
  { title: '金额', key: 'total_amount', width: 110, render: (r) => `¥${r.total_amount.toFixed(2)}` },
  {
    title: '链路',
    key: 'correlation_id',
    width: 130,
    render: (r) => h(LinkageSummaryChip, { correlationId: r.correlation_id }),
  },
  {
    title: '操作',
    key: 'actions',
    width: 240,
    render: (r) =>
      h(NSpace, { size: 4 }, () => [
        h(NButton, { quaternary: true, type: 'primary', onClick: () => router.push({ name: 'sales-order-detail', params: { id: r.id } }) }, () => '详情'),
        ['confirmed', 'shipped'].includes(r.status)
          ? h(NButton, { quaternary: true, onClick: () => router.push({ name: 'shipment-create', query: { sales_order_id: r.id } }) }, () => '创建发货')
          : null,
        h(NButton, { quaternary: true, onClick: () => router.push({ name: 'trace-graph', query: { id: r.correlation_id } }) }, () => '追溯'),
      ]),
  },
]

async function load() {
  loading.value = true
  try {
    const res = await listSalesOrders({ page: page.value, page_size: 20, ...scopeParams.value })
    data.value = res.data.items
    total.value = res.data.total
  } catch (e) {
    message.error(e instanceof Error ? e.message : '加载失败')
  } finally {
    loading.value = false
  }
}

useScopeReload(() => {
  page.value = 1
  load()
}, { immediate: true })
</script>

<template>
  <div class="page">
    <header class="page-header page-header--top">
      <div>
        <h2>销售订单</h2>
        <p class="subtitle">客户下单后生成销售订单，衔接物流发货与财务开票</p>
        <div style="margin-top: 8px"><EntityCapabilityTags entity-key="sales_orders" /></div>
      </div>
      <NSpace :vertical="isMobile" class="page-actions">
        <NButton type="primary" @click="router.push({ name: 'sales-orders-create' })">新建销售订单</NButton>
      </NSpace>
    </header>
    <div class="glass-card table-wrap">
      <EmptyHint v-if="!loading && !data.length" title="暂无销售订单" description="创建销售订单后可关联发货单" action-label="新建销售订单" @action="router.push({ name: 'sales-orders-create' })" />
      <NDataTable
        v-else
        :columns="columns"
        :data="data"
        :loading="loading"
        :scroll-x="720"
        striped
        :pagination="{ page, itemCount: total, onUpdatePage: (p: number) => { page = p; load() } }"
      />
    </div>
  </div>
</template>
