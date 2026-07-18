<script setup lang="ts">
import { h } from 'vue'
import { useRouter } from 'vue-router'
import { NDataTable, NButton, NTag, NSpace, NPopconfirm, useMessage, type DataTableColumns } from 'naive-ui'
import { listShipments, deleteShipment, SHIPMENT_STATUS, SHIPMENT_STATUS_TYPE, type Shipment } from '@/api/logistics'
import ImportExportToolbar from '@/components/ImportExportToolbar.vue'
import EntityCapabilityTags from '@/components/EntityCapabilityTags.vue'
import EmptyHint from '@/components/EmptyHint.vue'
import HoverInfoCard from '@/components/HoverInfoCard.vue'
import TableActions from '@/components/TableActions.vue'
import { useBreakpoints } from '@/composables/useBreakpoints'
import { useHoverInfo } from '@/composables/useHoverInfo'
import { useWorkScope, useScopeReload } from '@/composables/useWorkScope'
import { useListTable } from '@/composables/useListTable'
import { useScrollX } from '@/composables/useScrollX'
import { createDataColumn, createActionColumn } from '@/composables/useTableConfig'

const router = useRouter()
const message = useMessage()
const { isMobile } = useBreakpoints()
const { scopeParams, isScoped } = useWorkScope()

const {
  hoveredItem: hoveredRow,
  cardStyle: hoverCardStyle,
  isVisible: hoverCardVisible,
  getRowProps,
  handleCardEnter,
  handleCardLeave,
} = useHoverInfo<Shipment>({ cardClass: 'shipment-hover-info' })

const {
  loading, data, total, page, pageSize,
  checkedRowKeys, hasSelection, selectedCount,
  load, handlePageChange, handlePageSizeChange,
  handleCheck, getRowKey, batchDelete,
} = useListTable<Shipment>(
  async (params) => {
    const res = await listShipments({
      page: params.page as number,
      page_size: params.page_size as number,
      ...scopeParams.value,
    })
    return { items: res.items, total: res.total }
  },
)

async function handleDelete(row: Shipment) {
  try {
    await deleteShipment(row.id)
    message.success('已删除')
    load()
  } catch (e) {
    message.error(e instanceof Error ? e.message : '删除失败')
  }
}

async function handleBatchDelete() {
  await batchDelete(async (id) => {
    await deleteShipment(id as string)
  })
  load()
}

const columns: DataTableColumns<Shipment> = [
  { type: 'selection' },
  createDataColumn<Shipment>('shipment_no', '发货单号', { minWidth: 160 }),
  createDataColumn<Shipment>('customer', '客户', {
    minWidth: 140,
    render: (r) => {
      const text = r.sales_order?.customer?.name ?? '-'
      return h('span', { title: text, style: 'display:inline-block; max-width:100%; overflow:hidden; text-overflow:ellipsis; white-space:nowrap;' }, text)
    },
  }),
  createDataColumn<Shipment>('sales_order_no', '销售订单', {
    minWidth: 140,
    render: (r) => {
      const text = r.sales_order?.order_no ?? '-'
      return h('span', { title: text, style: 'display:inline-block; max-width:100%; overflow:hidden; text-overflow:ellipsis; white-space:nowrap;' }, text)
    },
  }),
  createDataColumn<Shipment>('carrier', '承运商', { width: 120, render: (r) => r.carrier || '-' }),
  createDataColumn<Shipment>('tracking_no', '运单号', { width: 140, render: (r) => r.tracking_no || '-' }),
  createDataColumn<Shipment>('shipping_date', '发货日期', { width: 120, render: (r) => r.shipping_date?.slice(0, 10) ?? '-' }),
  {
    title: '状态', key: 'status', width: 90,
    render: (r) => h(NTag, { type: SHIPMENT_STATUS_TYPE[r.status] ?? 'default' }, () => SHIPMENT_STATUS[r.status] ?? r.status),
  },
  createActionColumn<Shipment>({
    render: (row) =>
      h(TableActions, {
        row,
        actions: [
          {
            key: 'detail',
            label: '详情',
            type: 'primary',
            handler: (r: Shipment) => router.push({ name: 'shipment-detail', params: { id: r.id } }),
          },
          {
            key: 'delete',
            label: '删除',
            danger: true,
            confirmText: '确认删除该发货单？',
            showWhen: (r: Shipment) => r.status === 'created',
            handler: (r: Shipment) => handleDelete(r),
          },
        ],
      }),
  }),
]

const shipmentScrollX = useScrollX(columns)

useScopeReload(() => {
  handlePageChange(1)
  load()
}, { immediate: true })
</script>

<template>
  <div class="page">
    <header class="page-header page-header--top">
      <div>
        <h2>物流发货</h2>
        <p class="subtitle">{{ isScoped ? '当前工作上下文内的发货记录' : '出库后物流发货与运单跟踪管理' }}</p>
        <EntityCapabilityTags entity-key="shipments" style="margin-top: 8px" />
      </div>
      <NSpace class="page-actions">
        <ImportExportToolbar entity="shipments" label="发货" :importable="false" @imported="load" />
        <NButton type="primary" @click="router.push({ name: 'shipment-create' })">新建发货单</NButton>
      </NSpace>
    </header>

    <div v-if="hasSelection" class="batch-toolbar glass-card">
      <span class="batch-info">已选 {{ selectedCount }} 项</span>
      <NPopconfirm @positive-click="handleBatchDelete">
        <template #trigger>
          <NButton type="error" ghost>批量删除</NButton>
        </template>
        确认删除选中的发货单？
      </NPopconfirm>
    </div>

    <div class="glass-card table-wrap table-wrap--auto">
      <EmptyHint v-if="!loading && !data.length" title="暂无发货单" description="创建发货单后可跟踪物流状态" action-label="新建发货单" @action="router.push({ name: 'shipment-create' })" />
      <NDataTable
        v-else
        :columns="columns"
        :data="data"
        :loading="loading"
        :scroll-x="shipmentScrollX"
        :checked-row-keys="checkedRowKeys"
        :row-props="getRowProps"
        @update:checked-row-keys="handleCheck"
        :row-key="getRowKey"
        striped
        :pagination="{
          page,
          pageSize,
          itemCount: total,
          showSizePicker: !isMobile,
          onUpdatePage: (p: number) => { handlePageChange(p); load() },
          onUpdatePageSize: (s: number) => { handlePageSizeChange(s); load() },
        }"
      />
    </div>

    <HoverInfoCard
      :visible="hoverCardVisible && !!hoveredRow"
      :style="hoverCardStyle"
      class="shipment-hover-info"
      @mouseenter="handleCardEnter"
      @mouseleave="handleCardLeave"
    >
      <template #header>
        <span class="hover-info-card__code">{{ hoveredRow?.shipment_no }}</span>
        <NTag
          v-if="hoveredRow"
          size="small"
          :bordered="false"
          :type="SHIPMENT_STATUS_TYPE[hoveredRow.status] || 'default'"
        >
          {{ SHIPMENT_STATUS[hoveredRow.status] || hoveredRow.status }}
        </NTag>
      </template>
      <div class="hover-info-card__title">{{ hoveredRow?.sales_order?.customer?.name || '—' }}</div>
      <div class="hover-info-card__grid" v-if="hoveredRow">
        <div>
          <dt>销售订单</dt>
          <dd>{{ hoveredRow.sales_order?.order_no || '—' }}</dd>
        </div>
        <div>
          <dt>发货日期</dt>
          <dd>{{ hoveredRow.shipping_date?.slice(0, 10) || '—' }}</dd>
        </div>
        <div>
          <dt>承运商</dt>
          <dd>{{ hoveredRow.carrier || '—' }}</dd>
        </div>
        <div>
          <dt>运单号</dt>
          <dd>{{ hoveredRow.tracking_no || '—' }}</dd>
        </div>
        <div v-if="hoveredRow.estimated_arrival">
          <dt>预计到达</dt>
          <dd>{{ hoveredRow.estimated_arrival.slice(0, 10) }}</dd>
        </div>
        <div v-if="hoveredRow.actual_arrival">
          <dt>实际到达</dt>
          <dd>{{ hoveredRow.actual_arrival.slice(0, 10) }}</dd>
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
