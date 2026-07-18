<script setup lang="ts">
/**
 * 发票列表
 */
import { h, computed } from 'vue'
import { useRouter } from 'vue-router'
import {
  NDataTable, NButton, NSelect, NTag, NPopconfirm, NCard, NGrid, NGi, NStatistic, NSkeleton,
  useMessage, type DataTableColumns,
} from 'naive-ui'
import { listInvoices, deleteInvoice, INVOICE_STATUS, type Invoice } from '@/api/finance'
import EntityCapabilityTags from '@/components/EntityCapabilityTags.vue'
import EmptyHint from '@/components/EmptyHint.vue'
import HoverInfoCard from '@/components/HoverInfoCard.vue'
import TableActions from '@/components/TableActions.vue'
import { useBreakpoints } from '@/composables/useBreakpoints'
import { useHoverInfo } from '@/composables/useHoverInfo'
import { useListTable } from '@/composables/useListTable'
import { useScrollX } from '@/composables/useScrollX'
import { useWorkScope, useScopeReload } from '@/composables/useWorkScope'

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
} = useHoverInfo<Invoice>({ cardClass: 'invoice-hover-info' })

const statusOptions = Object.entries(INVOICE_STATUS).map(([value, { label }]) => ({ value, label }))

const {
  loading, data, total, page, pageSize,
  checkedRowKeys, hasSelection, selectedCount, statusFilter,
  load, handlePageChange, handlePageSizeChange,
  handleCheck, getRowKey, batchDelete,
} = useListTable<Invoice>(
  async (params) => {
    const res = await listInvoices({
      page: params.page as number,
      page_size: params.page_size as number,
      status: (params.status as string) || undefined,
      ...scopeParams.value as Record<string, string | number | undefined>,
    })
    return { items: res.items ?? [], total: res.total ?? 0 }
  },
)

const kpiStats = computed(() => {
  const items = data.value
  const totalCount = total.value
  const draftCount = items.filter(i => i.status === 'draft').length
  const paidCount = items.filter(i => i.status === 'paid').length
  const totalAmount = items.reduce((sum, i) => sum + (i.total_amount ?? 0), 0)
  const pendingAmount = items.filter(i => i.status !== 'paid').reduce((sum, i) => sum + (i.total_amount ?? 0), 0)
  return {
    totalCount,
    draftCount,
    paidCount,
    totalAmount,
    pendingAmount,
  }
})

const columns: DataTableColumns<Invoice> = [
  { type: 'selection', width: 44 },
  { title: '发票号', key: 'invoice_no', minWidth: 140, width: 180, ellipsis: { tooltip: true } },
  {
    title: '金额',
    key: 'total_amount',
    width: 140,
    className: 'col-amount',
    render: (row) => h('span', { class: 'amount-cell' }, formatAmount(row.total_amount)),
  },
  {
    title: '状态',
    key: 'status',
    width: 100,
    render: (row) => {
      const s = INVOICE_STATUS[row.status] ?? { label: row.status, type: 'default' as const }
      return h(NTag, { type: s.type, size: 'small', round: true, bordered: false }, () => s.label)
    },
  },
  { title: '开票日期', key: 'issue_date', width: 120, render: (row) => row.issue_date?.slice(0, 10) ?? '-' },
  {
    title: '操作',
    key: 'actions',
    width: 160,
    fixed: 'right',
    render: (row) =>
      h(TableActions, {
        row,
        actions: [
          {
            key: 'detail',
            label: '详情',
            type: 'primary',
            handler: (r: Invoice) => router.push({ name: 'finance-invoice-detail', params: { id: r.id } }),
          },
          {
            key: 'delete',
            label: '删除',
            danger: true,
            confirmText: '确认删除该发票？',
            showWhen: (r: Invoice) => r.status === 'draft',
            handler: (r: Invoice) => handleDelete(r),
          },
        ],
      }),
  },
]

function formatAmount(amount: number | null | undefined): string {
  return `¥${(amount ?? 0).toLocaleString('zh-CN', { minimumFractionDigits: 2, maximumFractionDigits: 2 })}`
}

async function handleDelete(row: Invoice) {
  try {
    await deleteInvoice(row.id)
    message.success('已删除')
    load()
  } catch (e) {
    message.error(e instanceof Error ? e.message : '删除失败')
  }
}

async function handleBatchDelete() {
  const ok = await batchDelete(async (id) => {
    await deleteInvoice(id as string)
  })
  if (ok) load()
}

function handleStatusChange(val: string | null) {
  statusFilter.value = val
  load()
}

function handleKpiClick(status?: string) {
  statusFilter.value = status
  load()
}

useScopeReload(load, { immediate: true })

const invoiceScrollX = useScrollX(columns, { fixedRightPadding: 48 })
</script>

<template>
  <div class="page invoice-list-page">
    <header class="page-header page-header--top">
      <div class="page-title-block">
        <h2>发票管理</h2>
        <p class="page-subtitle">{{ isScoped ? '当前工作上下文内的发票' : '销售发票管理与收款跟踪' }}</p>
        <div class="capability-tags"><EntityCapabilityTags entity-key="invoices" /></div>
      </div>
    </header>

    <NGrid :cols="4" :x-gap="16" :y-gap="16" responsive="screen" item-responsive class="kpi-grid">
      <NGi span="4 m:2 l:1">
        <NCard class="kpi-card kpi-card--total" :bordered="false" @click="handleKpiClick()">
          <template #header>
            <span class="kpi-label">发票总数</span>
          </template>
          <NStatistic v-if="!loading" :value="kpiStats.totalCount" />
          <NSkeleton v-else text :repeat="1" class="kpi-skeleton" />
          <div class="kpi-desc">全部发票记录</div>
        </NCard>
      </NGi>
      <NGi span="4 m:2 l:1">
        <NCard class="kpi-card kpi-card--draft" :bordered="false" @click="handleKpiClick('draft')">
          <template #header>
            <span class="kpi-label">待开票</span>
          </template>
          <NStatistic v-if="!loading" :value="kpiStats.draftCount" />
          <NSkeleton v-else text :repeat="1" class="kpi-skeleton" />
          <div class="kpi-desc">草稿状态</div>
        </NCard>
      </NGi>
      <NGi span="4 m:2 l:1">
        <NCard class="kpi-card kpi-card--paid" :bordered="false" @click="handleKpiClick('paid')">
          <template #header>
            <span class="kpi-label">已开票</span>
          </template>
          <NStatistic v-if="!loading" :value="kpiStats.paidCount" />
          <NSkeleton v-else text :repeat="1" class="kpi-skeleton" />
          <div class="kpi-desc">已付款完成</div>
        </NCard>
      </NGi>
      <NGi span="4 m:2 l:1">
        <NCard class="kpi-card kpi-card--amount" :bordered="false">
          <template #header>
            <span class="kpi-label">待收金额</span>
          </template>
          <NStatistic v-if="!loading" :value="kpiStats.pendingAmount">
            <template #prefix>¥</template>
          </NStatistic>
          <NSkeleton v-else text :repeat="1" class="kpi-skeleton" />
          <div class="kpi-desc">总金额: {{ formatAmount(kpiStats.totalAmount) }}</div>
        </NCard>
      </NGi>
    </NGrid>

    <div class="filter-bar glass-card">
      <NSelect
        :value="statusFilter"
        :options="statusOptions"
        placeholder="筛选状态"
        clearable
        class="filter-select"
        @update:value="handleStatusChange"
      />
      <div class="filter-spacer"></div>
      <span v-if="hasSelection" class="filter-selection-info">已选 {{ selectedCount }} 项</span>
      <NPopconfirm v-if="hasSelection" @positive-click="handleBatchDelete">
        <template #trigger>
          <NButton type="error" ghost size="small">批量删除</NButton>
        </template>
        确认删除选中的发票？（仅草稿状态可删除）
      </NPopconfirm>
    </div>

    <div class="glass-card table-wrap table-wrap--auto">
      <EmptyHint v-if="!loading && !data.length" title="暂无发票" description="创建发票后可发送并跟踪收款" />
      <NDataTable
        v-else
        :columns="columns"
        :data="data"
        :loading="loading"
        :scroll-x="invoiceScrollX"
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
      class="invoice-hover-info"
      @mouseenter="handleCardEnter"
      @mouseleave="handleCardLeave"
    >
      <template #header>
        <span class="hover-info-card__code">{{ hoveredRow?.invoice_no }}</span>
        <NTag
          v-if="hoveredRow"
          size="small"
          :bordered="false"
          :type="INVOICE_STATUS[hoveredRow.status]?.type || 'default'"
          round
        >
          {{ INVOICE_STATUS[hoveredRow.status]?.label || hoveredRow.status }}
        </NTag>
      </template>
      <div class="hover-info-card__title">{{ hoveredRow?.customer?.name || '—' }}</div>
      <div class="hover-info-card__grid" v-if="hoveredRow">
        <div>
          <dt>发票金额</dt>
          <dd>{{ formatAmount(hoveredRow.total_amount) }}</dd>
        </div>
        <div>
          <dt>税额</dt>
          <dd>{{ formatAmount(hoveredRow.tax_amount) }}</dd>
        </div>
        <div>
          <dt>开票日期</dt>
          <dd>{{ hoveredRow.issue_date?.slice(0, 10) || '—' }}</dd>
        </div>
        <div v-if="hoveredRow.due_date">
          <dt>到期日</dt>
          <dd>{{ hoveredRow.due_date.slice(0, 10) }}</dd>
        </div>
        <div class="hover-info-card__full">
          <dt>创建时间</dt>
          <dd>{{ hoveredRow.created_at?.slice(0, 10) || '—' }}</dd>
        </div>
      </div>
    </HoverInfoCard>
  </div>
</template>

<style scoped>
.invoice-list-page {
  display: flex;
  flex-direction: column;
  gap: var(--space-md);
}

.kpi-grid {
  margin-bottom: 0;
}

.kpi-card {
  cursor: pointer;
  transition: transform 0.2s ease, box-shadow 0.2s ease;
  border-radius: var(--radius-md);
  overflow: hidden;
}

.kpi-card:hover {
  transform: translateY(-2px);
}

.kpi-card :deep(.n-card__header) {
  padding: var(--space-sm) var(--space-md);
  padding-bottom: var(--space-xs);
}

.kpi-card :deep(.n-card__content) {
  padding: 0 var(--space-md) var(--space-md);
}

.kpi-label {
  font-size: var(--font-size-sm);
  color: var(--text-secondary);
  font-weight: 500;
}

.kpi-desc {
  font-size: var(--font-size-xs, 12px);
  color: var(--text-tertiary, var(--text-secondary));
  margin-top: var(--space-xs);
  opacity: 0.8;
}

.kpi-skeleton {
  margin: 8px 0;
}

.kpi-card--total {
  border-top: 3px solid var(--color-primary);
}

.kpi-card--draft {
  border-top: 3px solid var(--color-warning);
}

.kpi-card--paid {
  border-top: 3px solid var(--color-success);
}

.kpi-card--amount {
  border-top: 3px solid var(--color-info, var(--color-primary));
}

.kpi-card :deep(.n-statistic-value) {
  font-size: clamp(20px, 4vw, 28px);
  font-weight: 700;
  color: var(--text-primary);
}

.filter-bar {
  display: flex;
  flex-wrap: wrap;
  gap: var(--space-sm);
  align-items: center;
  padding: var(--space-sm) var(--space-md);
  margin-bottom: 0;
  border-radius: var(--radius-md);
}

.filter-select {
  min-width: 160px;
  max-width: 240px;
}

.filter-spacer {
  flex: 1;
}

.filter-selection-info {
  font-size: var(--font-size-sm);
  color: var(--text-secondary);
  padding: 0 var(--space-xs);
}

.table-wrap {
  position: relative;
  border-radius: var(--radius-md);
}

.table-wrap :deep(.n-data-table-th) {
  background: var(--color-bg-hover);
}

.table-wrap :deep(.n-data-table-table) {
  border-radius: var(--radius-sm);
}

.amount-cell {
  font-family: var(--font-mono, monospace);
  font-weight: 600;
  color: var(--color-primary);
}

.col-amount {
  text-align: right;
}

.col-amount :deep(.n-data-table-td__ellipsis) {
  justify-content: flex-end;
}

.hover-info-card__code {
  font-family: var(--font-mono, monospace);
  font-weight: 600;
}

.hover-info-card__grid {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: var(--space-sm) var(--space-md);
}

.hover-info-card__grid dt {
  font-size: var(--font-size-sm);
  color: var(--text-secondary);
  margin: 0;
}

.hover-info-card__grid dd {
  margin: 2px 0 0;
  font-weight: 500;
  color: var(--text-primary);
}

.hover-info-card__full {
  grid-column: 1 / -1;
}

@media (max-width: 767px) {
  .filter-bar {
    flex-direction: column;
    align-items: stretch;
  }

  .filter-select {
    max-width: 100%;
  }

  .filter-spacer {
    display: none;
  }

  .hover-info-card__grid {
    grid-template-columns: 1fr;
  }
}
</style>
