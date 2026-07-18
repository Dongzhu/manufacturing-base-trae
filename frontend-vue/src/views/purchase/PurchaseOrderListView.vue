<script setup lang="ts">
import { h } from 'vue'
import { useRouter } from 'vue-router'
import { NDataTable, NButton, NSelect, NTag, NSpace, NPopconfirm, useMessage, type DataTableColumns } from 'naive-ui'
import { listOrders, deleteOrder, ORDER_STATUS, type PurchaseOrder } from '@/api/purchase'
import ImportExportToolbar from '@/components/ImportExportToolbar.vue'
import EntityCapabilityTags from '@/components/EntityCapabilityTags.vue'
import EmptyHint from '@/components/EmptyHint.vue'
import HoverInfoCard from '@/components/HoverInfoCard.vue'
import TableActions from '@/components/TableActions.vue'
import { useBreakpoints } from '@/composables/useBreakpoints'
import { useListTable } from '@/composables/useListTable'
import { useScrollX } from '@/composables/useScrollX'
import { useWorkScope, useScopeReload } from '@/composables/useWorkScope'
import { useHoverInfo } from '@/composables/useHoverInfo'
import { createDataColumn, createActionColumn } from '@/composables/useTableConfig'

const { scopeParams, isScoped } = useWorkScope()
const router = useRouter()
const message = useMessage()
const { isMobile } = useBreakpoints()

const {
  hoveredItem: hoveredRow,
  cardStyle: hoverCardStyle,
  isVisible: hoverCardVisible,
  getRowProps,
  handleCardEnter,
  handleCardLeave,
} = useHoverInfo<PurchaseOrder>({ cardClass: 'purchase-order-hover-info' })

const statusOptions = Object.entries(ORDER_STATUS).map(([value, { label }]) => ({ value, label }))

const {
  loading, data, total, page, pageSize,
  checkedRowKeys, hasSelection, selectedCount, statusFilter,
  load, handlePageChange, handlePageSizeChange,
  handleCheck, getRowKey, batchDelete,
} = useListTable<PurchaseOrder>(
  async (params) => {
    const res = await listOrders({
      page: params.page as number,
      page_size: params.page_size as number,
      status: (params.status as string) || undefined,
      ...scopeParams.value,
    } as Parameters<typeof listOrders>[0] & Record<string, string>)
    return { items: res.items, total: res.total }
  },
)

async function handleDelete(row: PurchaseOrder) {
  try {
    await deleteOrder(row.id)
    message.success('已删除')
    load()
  } catch (e) {
    message.error(e instanceof Error ? e.message : '删除失败')
  }
}

async function handleBatchDelete() {
  await batchDelete(async (id) => {
    await deleteOrder(id as string)
  })
  load()
}

const columns: DataTableColumns<PurchaseOrder> = [
  { type: 'selection' },
  createDataColumn<PurchaseOrder>('order_no', '采购单号', { minWidth: 160 }),
  createDataColumn<PurchaseOrder>('supplier', '供应商', {
    minWidth: 160,
    render: (row) => {
      const text = row.supplier?.name ?? '-'
      return h('span', { title: text, style: 'display:inline-block; max-width:100%; overflow:hidden; text-overflow:ellipsis; white-space:nowrap;' }, text)
    },
  }),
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
  createActionColumn<PurchaseOrder>({
    render: (row) =>
      h(TableActions, {
        row,
        actions: [
          {
            key: 'detail',
            label: '详情',
            type: 'primary',
            handler: (r: PurchaseOrder) => router.push({ name: 'purchase-order-detail', params: { id: r.id } }),
          },
          {
            key: 'delete',
            label: '删除',
            danger: true,
            confirmText: '确认删除该采购单？',
            showWhen: (r: PurchaseOrder) => r.status === 'draft',
            handler: (r: PurchaseOrder) => handleDelete(r),
          },
        ],
      }),
  }),
]

const purchaseOrderScrollX = useScrollX(columns as any, { fixedRightPadding: 48 })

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
        <NSelect v-model:value="statusFilter" :options="statusOptions" placeholder="筛选状态" clearable style="min-width: 140px" @update:value="() => { page = 1; load() }" />
        <ImportExportToolbar entity="purchase_orders" label="采购" :importable="false" />
        <NButton type="primary" @click="router.push({ name: 'purchase-orders-create' })">新建采购单</NButton>
      </NSpace>
    </header>

    <div v-if="hasSelection" class="batch-toolbar glass-card">
      <span class="batch-info">已选 {{ selectedCount }} 项</span>
      <NPopconfirm @positive-click="handleBatchDelete">
        <template #trigger>
          <NButton type="error" ghost>批量删除</NButton>
        </template>
        确认删除选中的采购单？
      </NPopconfirm>
    </div>

    <div class="glass-card table-wrap table-wrap--auto">
      <EmptyHint v-if="!loading && !data.length" title="暂无采购单" description="创建采购单后可走审批与收货流程" action-label="新建采购单" @action="router.push({ name: 'purchase-orders-create' })" />
      <NDataTable
        v-else
        :columns="columns"
        :data="data"
        :loading="loading"
        :scroll-x="purchaseOrderScrollX"
        :checked-row-keys="checkedRowKeys"
        @update:checked-row-keys="handleCheck"
        :row-key="getRowKey"
        :row-props="getRowProps"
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
      class="purchase-order-hover-info"
      @mouseenter="handleCardEnter"
      @mouseleave="handleCardLeave"
    >
      <template #header>
        <span class="hover-info-card__code">{{ hoveredRow?.order_no }}</span>
        <NTag
          v-if="hoveredRow"
          size="small"
          :bordered="false"
          :type="(ORDER_STATUS[hoveredRow.status]?.type || 'default')"
        >
          {{ ORDER_STATUS[hoveredRow.status]?.label || hoveredRow.status }}
        </NTag>
      </template>
      <div class="hover-info-card__title">{{ hoveredRow?.supplier?.name || '-' }}</div>
      <div class="hover-info-card__grid" v-if="hoveredRow">
        <div>
          <dt>订单金额</dt>
          <dd>{{ hoveredRow.currency }} {{ hoveredRow.total_amount.toFixed(2) }}</dd>
        </div>
        <div>
          <dt>订单日期</dt>
          <dd>{{ hoveredRow.order_date }}</dd>
        </div>
        <div v-if="hoveredRow.expected_date">
          <dt>预计到货</dt>
          <dd>{{ hoveredRow.expected_date }}</dd>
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
