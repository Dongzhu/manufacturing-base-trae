<script setup lang="ts">
import { h } from 'vue'
import { useRouter } from 'vue-router'
import { NDataTable, NButton, NSelect, NTag, NSpace, useMessage, type DataTableColumns } from 'naive-ui'
import { listProductionOrders, deleteProductionOrder, PRODUCTION_STATUS, type ProductionOrder } from '@/api/production'
import ImportExportToolbar from '@/components/ImportExportToolbar.vue'
import EntityCapabilityTags from '@/components/EntityCapabilityTags.vue'
import EmptyHint from '@/components/EmptyHint.vue'
import TableActions from '@/components/TableActions.vue'
import HoverInfoCard from '@/components/HoverInfoCard.vue'
import type { TableActionConfig } from '@/components/types/componentTypes'
import { useBreakpoints } from '@/composables/useBreakpoints'
import { useWorkScope, useScopeReload } from '@/composables/useWorkScope'
import { useListTable } from '@/composables/useListTable'
import { useHoverInfo } from '@/composables/useHoverInfo'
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
} = useHoverInfo<ProductionOrder>({ cardClass: 'production-order-hover-info' })

const statusOptions = Object.entries(PRODUCTION_STATUS).map(([value, { label }]) => ({ value, label }))

const {
  loading,
  data,
  total,
  page,
  checkedRowKeys,
  hasSelection,
  selectedCount,
  statusFilter,
  load,
  handlePageChange,
  handleCheck,
  getRowKey,
  clearSelection,
  batchDelete,
} = useListTable<ProductionOrder>(async (params) => {
  const res = await listProductionOrders({
    page: params.page as number,
    page_size: params.page_size as number,
    status: (params.status as string) || undefined,
    ...(params.project_id ? { project_id: params.project_id as string } : {}),
    ...(params.batch_id ? { batch_id: params.batch_id as string } : {}),
    ...(params.correlation_id ? { correlation_id: params.correlation_id as string } : {}),
    ...(params.keyword ? { keyword: params.keyword as string } : {}),
  })
  return { items: res.items, total: res.total }
})

// 操作列配置
const actions: TableActionConfig<ProductionOrder>[] = [
  {
    key: 'detail',
    label: '详情',
    type: 'primary',
    handler: (row) => router.push({ name: 'production-order-detail', params: { id: row.id } }),
  },
  {
    key: 'delete',
    label: '删除',
    danger: true,
    confirmText: '确认删除该生产工单？',
    handler: (row) => handleDelete(row),
    showWhen: (row) => row.status === 'planned',
  },
]

const columns: DataTableColumns<ProductionOrder> = [
  { type: 'selection', width: 44 },
  createDataColumn<ProductionOrder>('order_no', '工单号', { minWidth: 130, width: 160 }),
  createDataColumn<ProductionOrder>('product', '产品', {
    minWidth: 140,
    render: (r) => r.product?.name ?? '-',
  }),
  {
    title: '状态',
    key: 'status',
    width: 90,
    render: (r) => {
      const s = PRODUCTION_STATUS[r.status] ?? { label: r.status, type: 'default' as const }
      return h(NTag, { type: s.type, size: 'small' }, () => s.label)
    },
  },
  createDataColumn<ProductionOrder>('planned_qty', '计划', { width: 70, align: 'right' }),
  createDataColumn<ProductionOrder>('actual_qty', '实际', { width: 70, align: 'right' }),
  createActionColumn<ProductionOrder>({
    width: 150,
    render: (row) => h(TableActions, { row, actions }),
  }),
]

async function handleDelete(row: ProductionOrder) {
  try {
    await deleteProductionOrder(row.id)
    message.success('已删除')
    clearSelection()
    scopedLoad()
  } catch (e) {
    message.error(e instanceof Error ? e.message : '删除失败')
  }
}

async function handleBatchDelete() {
  const ok = await batchDelete(async (id) => {
    await deleteProductionOrder(id as string)
  })
  if (ok) {
    scopedLoad()
  }
}

function handleStatusChange() {
  page.value = 1
  scopedLoad()
}

function handlePageChangeAndReload(p: number) {
  handlePageChange(p)
  scopedLoad()
}

/** 带工作范围参数的加载函数 */
function scopedLoad() {
  return load({ ...scopeParams.value })
}

// 工作范围变化时自动刷新
useScopeReload(scopedLoad, { immediate: true })

const productionOrderScrollX = useScrollX(columns as any, { fixedRightPadding: 48 })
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
        <NSelect v-model:value="statusFilter" :options="statusOptions" placeholder="状态" clearable style="width: 140px" @update:value="handleStatusChange" />
        <ImportExportToolbar entity="production_orders" label="工单" :importable="false" />
        <NButton type="primary" @click="router.push({ name: 'production-order-create' })">新建工单</NButton>
      </NSpace>
    </header>
    <div v-if="hasSelection" class="batch-bar glass-card">
      <span class="batch-info">已选 {{ selectedCount }} 项</span>
      <NSpace>
        <NButton type="error" ghost @click="handleBatchDelete">批量删除</NButton>
        <NButton @click="clearSelection">取消选择</NButton>
      </NSpace>
    </div>
    <div class="glass-card table-wrap table-wrap--auto">
      <EmptyHint v-if="!loading && !data.length" title="暂无生产工单" description="创建工单后可跟踪生产进度" action-label="新建工单" @action="router.push({ name: 'production-order-create' })" />
      <NDataTable
        v-else
        :columns="columns"
        :data="data"
        :loading="loading"
        :row-key="getRowKey"
        :checked-row-keys="checkedRowKeys"
        :row-props="getRowProps"
        @update:checked-row-keys="handleCheck"
        :scroll-x="productionOrderScrollX"
        striped
        :pagination="{ page, itemCount: total, onUpdatePage: handlePageChangeAndReload }"
      />
    </div>

    <HoverInfoCard
      :visible="hoverCardVisible && !!hoveredRow"
      :style="hoverCardStyle"
      class="production-order-hover-info"
      @mouseenter="handleCardEnter"
      @mouseleave="handleCardLeave"
    >
      <template #header>
        <span class="hover-info-card__code">{{ hoveredRow?.order_no }}</span>
        <NTag
          v-if="hoveredRow"
          size="small"
          :bordered="false"
          :type="(PRODUCTION_STATUS[hoveredRow.status]?.type || 'default')"
        >
          {{ PRODUCTION_STATUS[hoveredRow.status]?.label || hoveredRow.status }}
        </NTag>
      </template>
      <div class="hover-info-card__title">{{ hoveredRow?.product?.name || '-' }}</div>
      <div class="hover-info-card__grid" v-if="hoveredRow">
        <div>
          <dt>计划数量</dt>
          <dd>{{ hoveredRow.planned_qty }}</dd>
        </div>
        <div>
          <dt>实际数量</dt>
          <dd>{{ hoveredRow.actual_qty ?? 0 }}</dd>
        </div>
      </div>
    </HoverInfoCard>
  </div>
</template>

<style scoped>
.batch-bar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 8px 16px;
  margin-top: 12px;
}
.batch-info {
  font-size: 14px;
  color: var(--text-color-2);
}
</style>
