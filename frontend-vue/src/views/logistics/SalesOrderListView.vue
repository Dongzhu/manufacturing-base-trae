<script setup lang="ts">
import { h } from 'vue'
import { useRouter } from 'vue-router'
import { NDataTable, NButton, NTag, NSpace, type DataTableColumns } from 'naive-ui'
import { listSalesOrders, SALES_ORDER_STATUS, type SalesOrder } from '@/api/logistics'
import ImportExportToolbar from '@/components/ImportExportToolbar.vue'
import EntityCapabilityTags from '@/components/EntityCapabilityTags.vue'
import EmptyHint from '@/components/EmptyHint.vue'
import HoverInfoCard from '@/components/HoverInfoCard.vue'
import LinkageSummaryChip from '@/components/LinkageSummaryChip.vue'
import TableActions from '@/components/TableActions.vue'
import { useBreakpoints } from '@/composables/useBreakpoints'
import { useHoverInfo } from '@/composables/useHoverInfo'
import { useWorkScope, useScopeReload } from '@/composables/useWorkScope'
import { useListTable } from '@/composables/useListTable'
import { createDataColumn, createActionColumn } from '@/composables/useTableConfig'

const router = useRouter()
const { isMobile } = useBreakpoints()
const { scopeParams } = useWorkScope()

const {
  hoveredItem: hoveredRow,
  cardStyle: hoverCardStyle,
  isVisible: hoverCardVisible,
  getRowProps,
  handleCardEnter,
  handleCardLeave,
} = useHoverInfo<SalesOrder>({ cardClass: 'sales-order-hover-info' })

const {
  loading, data, total, page, pageSize,
  checkedRowKeys, hasSelection, selectedCount,
  load, handlePageChange, handlePageSizeChange,
  handleCheck, getRowKey,
} = useListTable<SalesOrder>(
  async (params) => {
    const res = await listSalesOrders({
      page: params.page as number,
      page_size: params.page_size as number,
      ...scopeParams.value,
    })
    return { items: res.items, total: res.total }
  },
)

const SALES_ORDER_STATUS_TYPE: Record<string, 'default' | 'info' | 'success' | 'warning' | 'error'> = {
  draft: 'default',
  confirmed: 'info',
  shipped: 'success',
  closed: 'default',
  cancelled: 'warning',
}

const columns: DataTableColumns<SalesOrder> = [
  { type: 'selection' },
  createDataColumn<SalesOrder>('order_no', '销售单号', { minWidth: 160 }),
  createDataColumn<SalesOrder>('customer', '客户', {
    minWidth: 160,
    render: (r) => {
      const text = r.customer?.name ?? '—'
      return h('span', { title: text, style: 'display:inline-block; max-width:100%; overflow:hidden; text-overflow:ellipsis; white-space:nowrap;' }, text)
    },
  }),
  {
    title: '状态',
    key: 'status',
    width: 100,
    render: (r) => h(NTag, { type: SALES_ORDER_STATUS_TYPE[r.status] ?? 'default', size: 'small' }, () => SALES_ORDER_STATUS[r.status] ?? r.status),
  },
  { title: '金额', key: 'total_amount', width: 110, render: (r) => `¥${r.total_amount.toFixed(2)}` },
  {
    title: '链路',
    key: 'correlation_id',
    width: 130,
    render: (r) => h(LinkageSummaryChip, { correlationId: r.correlation_id }),
  },
  createActionColumn<SalesOrder>({
    width: 240,
    render: (row) =>
      h(TableActions, {
        row,
        actions: [
          {
            key: 'detail',
            label: '详情',
            type: 'primary',
            handler: (r: SalesOrder) => router.push({ name: 'sales-order-detail', params: { id: r.id } }),
          },
          {
            key: 'create-shipment',
            label: '创建发货',
            showWhen: (r: SalesOrder) => ['confirmed', 'shipped'].includes(r.status),
            handler: (r: SalesOrder) => router.push({ name: 'shipment-create', query: { sales_order_id: r.id } }),
          },
          {
            key: 'trace',
            label: '追溯',
            handler: (r: SalesOrder) => router.push({ name: 'trace-graph', query: { id: r.correlation_id } }),
          },
        ],
      }),
  }),
]

useScopeReload(() => {
  handlePageChange(1)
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
        <ImportExportToolbar entity="sales_orders" label="销售订单" :importable="false" :export-params="scopeParams" @imported="load" />
        <NButton type="primary" @click="router.push({ name: 'sales-orders-create' })">新建销售订单</NButton>
      </NSpace>
    </header>

    <div v-if="hasSelection" class="batch-toolbar glass-card">
      <span class="batch-info">已选 {{ selectedCount }} 项</span>
    </div>

    <div class="glass-card table-wrap">
      <EmptyHint v-if="!loading && !data.length" title="暂无销售订单" description="创建销售订单后可关联发货单" action-label="新建销售订单" @action="router.push({ name: 'sales-orders-create' })" />
      <NDataTable
        v-else
        :columns="columns"
        :data="data"
        :loading="loading"
        :scroll-x="720"
        :checked-row-keys="checkedRowKeys"
        :row-props="getRowProps"
        @update:checked-row-keys="handleCheck"
        :row-key="getRowKey"
        striped
        :pagination="{
          page,
          pageSize,
          itemCount: total,
          showSizePicker: true,
          pageSizes: [10, 20, 50, 100],
          onUpdatePage: (p: number) => { handlePageChange(p); load() },
          onUpdatePageSize: (s: number) => { handlePageSizeChange(s); load() },
        }"
      />
    </div>

    <HoverInfoCard
      :visible="hoverCardVisible && !!hoveredRow"
      :style="hoverCardStyle"
      class="sales-order-hover-info"
      @mouseenter="handleCardEnter"
      @mouseleave="handleCardLeave"
    >
      <template #header>
        <span class="hover-info-card__code">{{ hoveredRow?.order_no }}</span>
        <NTag
          v-if="hoveredRow"
          size="small"
          :bordered="false"
          :type="SALES_ORDER_STATUS_TYPE[hoveredRow.status] || 'default'"
        >
          {{ SALES_ORDER_STATUS[hoveredRow.status] || hoveredRow.status }}
        </NTag>
      </template>
      <div class="hover-info-card__title">{{ hoveredRow?.customer?.name || '—' }}</div>
      <div class="hover-info-card__grid" v-if="hoveredRow">
        <div>
          <dt>订单金额</dt>
          <dd>¥{{ hoveredRow.total_amount.toFixed(2) }}</dd>
        </div>
        <div>
          <dt>创建日期</dt>
          <dd>{{ hoveredRow.created_at?.slice(0, 10) || '—' }}</dd>
        </div>
        <div v-if="hoveredRow.remark" class="hover-info-card__full">
          <dt>备注</dt>
          <dd :title="hoveredRow.remark">{{ hoveredRow.remark }}</dd>
        </div>
      </div>
    </HoverInfoCard>
  </div>
</template>

<style scoped>
.batch-toolbar {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 8px 16px;
  margin-bottom: 12px;
}
.batch-info {
  color: var(--text-color-2);
  font-size: 14px;
}
</style>
