<script setup lang="ts">
/**
 * 收款记录列表
 */
import { h, computed } from 'vue'
import { useRouter } from 'vue-router'
import {
  NDataTable, NButton, NSpace, NCard, NGrid, NGi, NStatistic, NTag,
  type DataTableColumns,
} from 'naive-ui'
import { roundAmount } from '@/utils/quantityValidator'
import { listPayments, type Payment } from '@/api/finance'
import EntityCapabilityTags from '@/components/EntityCapabilityTags.vue'
import ImportExportToolbar from '@/components/ImportExportToolbar.vue'
import LinkageSummaryChip from '@/components/LinkageSummaryChip.vue'
import EmptyHint from '@/components/EmptyHint.vue'
import TableActions from '@/components/TableActions.vue'
import HoverInfoCard from '@/components/HoverInfoCard.vue'
import { useListTable } from '@/composables/useListTable'
import { useHoverInfo } from '@/composables/useHoverInfo'
import { useScrollX } from '@/composables/useScrollX'
import { useWorkScope, useScopeReload } from '@/composables/useWorkScope'

const router = useRouter()
const { scopeParams, isScoped } = useWorkScope()

const {
  hoveredItem: hoveredRow,
  cardStyle: hoverCardStyle,
  isVisible: hoverCardVisible,
  getRowProps,
  handleCardEnter,
  handleCardLeave,
} = useHoverInfo<Payment>({ cardClass: 'payment-hover-info' })

const {
  loading, data, total, page, pageSize,
  checkedRowKeys, hasSelection, selectedCount,
  load, handlePageChange, handlePageSizeChange,
  handleCheck, getRowKey,
} = useListTable<Payment>(
  async (params) => {
    const res = await listPayments({
      page: params.page as number,
      page_size: params.page_size as number,
      ...scopeParams.value as Record<string, string | number | undefined>,
    })
    return { items: res.items ?? [], total: res.total ?? 0 }
  },
)

const kpiStats = computed(() => {
  const items = data.value
  const totalCount = total.value
  const totalAmount = roundAmount(items.reduce((sum, i) => sum + (i.amount ?? 0), 0))
  return {
    totalCount,
    totalAmount,
  }
})

const columns: DataTableColumns<Payment> = [
  { type: 'selection', width: 44 },
  { title: '收款单号', key: 'payment_no', minWidth: 150, ellipsis: { tooltip: true } },
  { title: '发票号', key: 'invoice_no', minWidth: 140, ellipsis: { tooltip: true }, render: (r) => r.invoice?.invoice_no ?? '—' },
  {
    title: '金额',
    key: 'amount',
    width: 140,
    align: 'right',
    className: 'col-amount',
    render: (r) => h('span', { class: 'amount-cell', style: { color: 'var(--color-success)', fontWeight: 600, fontVariantNumeric: 'tabular-nums' } },
      `+${formatAmount(r.amount ?? 0)}`),
  },
  { title: '方式', key: 'payment_method', width: 100, render: (r) => r.payment_method ?? '-' },
  { title: '收款时间', key: 'paid_at', width: 160, render: (r) => r.paid_at?.slice(0, 19) ?? '-' },
  {
    title: '链路',
    key: 'correlation_id',
    width: 130,
    render: (r) => {
      const cid = r.invoice?.correlation_id
      return cid ? h(LinkageSummaryChip, { correlationId: cid }) : h('span', { style: { color: 'var(--text-tertiary)' } }, '—')
    },
  },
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
            key: 'view-invoice',
            label: '查看发票',
            handler: (r: Payment) => router.push({ name: 'finance-invoice-detail', params: { id: r.invoice_id } }),
          },
          {
            key: 'trace',
            label: '追溯',
            type: 'primary',
            showWhen: (r: Payment) => !!r.invoice?.correlation_id,
            handler: (r: Payment) => router.push({ name: 'trace-graph', query: { id: r.invoice!.correlation_id } }),
          },
        ],
      }),
  },
]

function formatAmount(amount: number | null | undefined): string {
  return `¥${(amount ?? 0).toLocaleString('zh-CN', { minimumFractionDigits: 2, maximumFractionDigits: 2 })}`
}

useScopeReload(load, { immediate: true })

const paymentScrollX = useScrollX(columns, { fixedRightPadding: 48 })
</script>

<template>
  <div class="page dashboard payment-list-page">
    <header class="page-header page-header--top">
      <div class="page-title-block">
        <h2>收款记录</h2>
        <p class="page-subtitle">{{ isScoped ? '当前工作上下文内的收款流水' : '发票收款流水与关联追溯' }}</p>
        <div class="capability-tags"><EntityCapabilityTags entity-key="payments" /></div>
      </div>
      <NSpace class="page-actions" :wrap="true">
        <ImportExportToolbar entity="payments" label="收款" :importable="false" :export-params="scopeParams" />
        <NButton @click="router.push({ name: 'finance-invoices' })">发票列表</NButton>
      </NSpace>
    </header>

    <NGrid :cols="3" :x-gap="16" :y-gap="16" responsive="screen" item-responsive class="kpi-grid">
      <NGi span="3 m:1">
        <NCard class="kpi-card kpi-card--total glass-card" :bordered="false">
          <template #header>
            <span class="kpi-label">收款笔数</span>
          </template>
          <NStatistic :value="kpiStats.totalCount" />
          <div class="kpi-desc">全部收款记录</div>
        </NCard>
      </NGi>
      <NGi span="3 m:1">
        <NCard class="kpi-card kpi-card--amount glass-card" :bordered="false">
          <template #header>
            <span class="kpi-label">当前页金额</span>
          </template>
          <NStatistic :value="kpiStats.totalAmount">
            <template #prefix>¥</template>
          </NStatistic>
          <div class="kpi-desc">已到账金额</div>
        </NCard>
      </NGi>
      <NGi span="3 m:1">
        <NCard class="kpi-card glass-card" :bordered="false">
          <template #header>
            <span class="kpi-label">快捷操作</span>
          </template>
          <div class="quick-links">
            <NButton text type="primary" size="small" @click="router.push({ name: 'finance-invoices' })">
              发票列表 →
            </NButton>
          </div>
          <div class="kpi-desc">查看关联发票</div>
        </NCard>
      </NGi>
    </NGrid>

    <div v-if="hasSelection" class="batch-toolbar glass-card">
      <span class="batch-info">已选 {{ selectedCount }} 项</span>
    </div>

    <NCard class="glass-card table-wrap table-wrap--auto" :bordered="false">
      <EmptyHint v-if="!loading && !data.length" title="暂无收款记录" description="发票发送并登记收款后将在此展示" />
      <NDataTable
        v-else
        :columns="columns"
        :data="data"
        :loading="loading"
        :scroll-x="paymentScrollX"
        :checked-row-keys="checkedRowKeys"
        :row-props="getRowProps"
        @update:checked-row-keys="handleCheck"
        :row-key="getRowKey"
        striped
        :bordered="false"
        :single-line="false"
        size="small"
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
    </NCard>

    <HoverInfoCard
      :visible="hoverCardVisible && !!hoveredRow"
      :style="hoverCardStyle"
      class="payment-hover-info"
      @mouseenter="handleCardEnter"
      @mouseleave="handleCardLeave"
    >
      <template #header>
        <span class="hover-info-card__code">{{ hoveredRow?.payment_no }}</span>
      </template>
      <div class="hover-info-card__grid" v-if="hoveredRow">
        <div v-if="hoveredRow.invoice?.invoice_no">
          <dt>发票号</dt>
          <dd>{{ hoveredRow.invoice.invoice_no }}</dd>
        </div>
        <div>
          <dt>金额</dt>
          <dd class="amount" style="color: var(--color-success); font-weight: 600;">+{{ formatAmount(hoveredRow.amount ?? 0) }}</dd>
        </div>
        <div v-if="hoveredRow.payment_method">
          <dt>支付方式</dt>
          <dd>{{ hoveredRow.payment_method }}</dd>
        </div>
        <div v-if="hoveredRow.paid_at">
          <dt>收款时间</dt>
          <dd>{{ hoveredRow.paid_at?.slice(0, 19) }}</dd>
        </div>
        <div v-if="(hoveredRow as any).customer_name || (hoveredRow as any).counterparty_name" class="hover-info-card__full">
          <dt>客户</dt>
          <dd>{{ (hoveredRow as any).customer_name || (hoveredRow as any).counterparty_name }}</dd>
        </div>
      </div>
    </HoverInfoCard>
  </div>
</template>

<style scoped>
.payment-list-page {
  min-width: 0;
}

.kpi-grid {
  margin-bottom: var(--space-md);
}

.kpi-label {
  font-size: var(--font-size-sm);
  color: var(--text-secondary);
  font-weight: 500;
}

.kpi-desc {
  font-size: var(--font-size-sm);
  margin-top: 8px;
  color: var(--text-tertiary);
}

.quick-links {
  display: flex;
  align-items: center;
  min-height: 32px;
}

.batch-toolbar {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 8px 16px;
  margin-bottom: var(--space-md);
}

.batch-info {
  color: var(--text-color-2);
  font-size: var(--font-size-sm);
}

.amount-cell {
  font-variant-numeric: tabular-nums;
}
</style>
