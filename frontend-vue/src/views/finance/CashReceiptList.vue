<script setup lang="ts">
/**
 * 收付款单列表
 * 可作为独立页面使用，也可嵌入到 PayableListView / ReceivableListView 的 Tab 中
 */
import { ref, h, watch } from 'vue'
import { useRouter } from 'vue-router'
import {
  NDataTable, NButton, NSpace, NTag, NPopconfirm, NModal, NDescriptions, NDescriptionsItem,
  useMessage, type DataTableColumns,
} from 'naive-ui'
import {
  listCashReceipts, deleteCashReceipt,
  CASH_RECEIPT_FUND_LABELS, CASH_RECEIPT_STATUS_LABELS,
  type CashReceipt, type CashReceiptDirection, type CashReceiptFundType,
} from '@/api/finance'
import SearchFilterBar from '@/components/SearchFilterBar.vue'
import EntityCapabilityTags from '@/components/EntityCapabilityTags.vue'
import EmptyHint from '@/components/EmptyHint.vue'
import HoverInfoCard from '@/components/HoverInfoCard.vue'
import TableActions from '@/components/TableActions.vue'
import { useBreakpoints } from '@/composables/useBreakpoints'
import { useHoverInfo } from '@/composables/useHoverInfo'
import { useListTable } from '@/composables/useListTable'
import { useScrollX } from '@/composables/useScrollX'
import { useWorkScope, useScopeReload } from '@/composables/useWorkScope'

interface Props {
  title?: string
  subtitle?: string
  direction?: CashReceiptDirection
  fundType?: CashReceiptFundType
  showCreate?: boolean
  showFilter?: boolean
}

const props = withDefaults(defineProps<Props>(), {
  title: '收款单',
  subtitle: '现金收付款流水记录',
  direction: undefined,
  fundType: undefined,
  showCreate: false,
  showFilter: false,
})

const router = useRouter()
const message = useMessage()
const { isMobile } = useBreakpoints()
const { scopeParams } = useWorkScope()

const {
  hoveredItem: hoveredRow,
  cardStyle: hoverCardStyle,
  isVisible: hoverCardVisible,
  getRowProps,
  handleCardEnter,
  handleCardLeave,
} = useHoverInfo<CashReceipt>({ cardClass: 'payable-hover-info' })

// 详情弹窗
const showDetail = ref(false)
const detailRow = ref<CashReceipt | null>(null)

const {
  loading, data, total, page, pageSize,
  checkedRowKeys, hasSelection, selectedCount, searchKeyword,
  load, handlePageChange, handlePageSizeChange, handleSearch, handleReset,
  handleCheck, getRowKey, batchDelete, clearSelection,
} = useListTable<CashReceipt>(
  async (params) => {
    const res = await listCashReceipts({
      page: params.page as number,
      page_size: params.page_size as number,
      keyword: (params.keyword as string) || undefined,
      status: (params.status as string) || undefined,
      direction: props.direction,
      fund_type: props.fundType,
      ...scopeParams.value as Record<string, string | number | undefined>,
    })
    return { items: res.items ?? [], total: res.total ?? 0 }
  },
)

const columns: DataTableColumns<CashReceipt> = [
  { type: 'selection' },
  { title: '单号', key: 'receipt_no', minWidth: 150 },
  {
    title: '方向',
    key: 'direction',
    width: 80,
    render: (r) => h(NTag, { type: r.direction === 'receivable' ? 'success' : 'warning', size: 'small' },
      () => r.direction === 'receivable' ? '收款' : '付款'),
  },
  {
    title: '资金性质',
    key: 'fund_type',
    width: 100,
    render: (r) => CASH_RECEIPT_FUND_LABELS[r.fund_type] ?? r.fund_type,
  },
  { title: '金额', key: 'amount', width: 120, render: (r) => `¥${(r.amount ?? 0).toFixed(2)}` },
  { title: '收付款方式', key: 'payment_method', width: 110, render: (r) => r.payment_method ?? '-' },
  {
    title: '状态',
    key: 'status',
    width: 100,
    render: (r) => {
      const s = CASH_RECEIPT_STATUS_LABELS[r.status] ?? { label: r.status, type: 'default' as const }
      return h(NTag, { type: s.type, size: 'small' }, () => s.label)
    },
  },
  { title: '日期', key: 'receipt_date', width: 110, render: (r) => r.receipt_date?.slice(0, 10) ?? '-' },
  {
    title: '操作',
    key: 'actions',
    width: 140,
    render: (row) =>
      h(TableActions, {
        row,
        actions: [
          {
            key: 'view',
            label: '详情',
            type: 'primary',
            handler: (r: CashReceipt) => openDetail(r),
          },
          {
            key: 'delete',
            label: '删除',
            danger: true,
            confirmText: '确认删除该单据？',
            handler: (r: CashReceipt) => handleDelete(r),
          },
        ],
      }),
  },
]

function openDetail(row: CashReceipt) {
  detailRow.value = row
  showDetail.value = true
}

async function handleDelete(row: CashReceipt) {
  try {
    await deleteCashReceipt(row.id)
    message.success('已删除')
    load()
  } catch (e) {
    message.error(e instanceof Error ? e.message : '删除失败')
  }
}

async function handleBatchDelete() {
  const ok = await batchDelete(async (id) => {
    await deleteCashReceipt(id as string)
  })
  if (ok) load()
}

function onSearch() {
  handleSearch()
  load()
}

function onReset() {
  handleReset()
  load()
}

// 当 direction/fundType props 变化时重新加载
watch(() => [props.direction, props.fundType], () => {
  clearSelection()
  load()
})

useScopeReload(load, { immediate: true })

const cashReceiptListScrollX = useScrollX(columns as any, { fixedRightPadding: 48 })
</script>

<template>
  <div class="cash-receipt-list">
    <!-- 独立使用时显示页面头部（嵌入 Tab 时由父组件提供头部） -->
    <header v-if="!direction" class="page-header page-header--top">
      <div>
        <h2>{{ title }}</h2>
        <p class="subtitle">{{ subtitle }}</p>
        <div style="margin-top: 8px"><EntityCapabilityTags entity-key="cash-receipts" /></div>
      </div>
      <NSpace :vertical="isMobile" class="page-actions">
        <NButton v-if="showCreate" type="primary" @click="router.push({ name: 'finance-invoices' })">新建单据</NButton>
        <NButton @click="router.push({ name: 'finance-invoices' })">发票列表</NButton>
      </NSpace>
    </header>

    <!-- 筛选栏 -->
    <SearchFilterBar v-if="showFilter || !direction" :fields="[]" v-model:search="searchKeyword" @search="onSearch" @reset="onReset" />

    <!-- 批量操作工具栏 -->
    <div v-if="hasSelection" class="batch-toolbar glass-card">
      <span class="batch-info">已选 {{ selectedCount }} 项</span>
      <NPopconfirm @positive-click="handleBatchDelete">
        <template #trigger>
          <NButton type="error" ghost>批量删除</NButton>
        </template>
        确认删除选中的单据？
      </NPopconfirm>
    </div>

    <div class="glass-card table-wrap table-wrap--auto">
      <EmptyHint v-if="!loading && !data.length" title="暂无单据" description="登记收付款后将在此展示" />
      <NDataTable
        v-else
        :columns="columns"
        :data="data"
        :loading="loading"
        :scroll-x="cashReceiptListScrollX"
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
      class="payable-hover-info"
      @mouseenter="handleCardEnter"
      @mouseleave="handleCardLeave"
    >
      <template #header>
        <span class="hover-info-card__code">{{ hoveredRow?.receipt_no }}</span>
        <NTag
          v-if="hoveredRow"
          size="small"
          :bordered="false"
          :type="CASH_RECEIPT_STATUS_LABELS[hoveredRow.status]?.type ?? 'default'"
        >
          {{ CASH_RECEIPT_STATUS_LABELS[hoveredRow.status]?.label ?? hoveredRow.status }}
        </NTag>
      </template>
      <div class="hover-info-card__title">
        ¥{{ (hoveredRow?.amount ?? 0).toFixed(2) }}
        <NTag
          v-if="hoveredRow"
          size="small"
          :bordered="false"
          :type="hoveredRow.direction === 'receivable' ? 'success' : 'warning'"
          style="margin-left: 8px"
        >
          {{ hoveredRow.direction === 'receivable' ? '收款' : '付款' }}
        </NTag>
      </div>
      <div class="hover-info-card__grid" v-if="hoveredRow">
        <div v-if="hoveredRow.counterparty_name">
          <dt>往来单位</dt>
          <dd>{{ hoveredRow.counterparty_name }}</dd>
        </div>
        <div>
          <dt>资金性质</dt>
          <dd>{{ CASH_RECEIPT_FUND_LABELS[hoveredRow.fund_type] ?? hoveredRow.fund_type }}</dd>
        </div>
        <div v-if="hoveredRow.payment_method">
          <dt>收付款方式</dt>
          <dd>{{ hoveredRow.payment_method }}</dd>
        </div>
        <div>
          <dt>日期</dt>
          <dd>{{ hoveredRow.receipt_date?.slice(0, 10) ?? '-' }}</dd>
        </div>
        <div v-if="hoveredRow.remark" class="hover-info-card__full">
          <dt>备注</dt>
          <dd :title="hoveredRow.remark">{{ hoveredRow.remark }}</dd>
        </div>
      </div>
    </HoverInfoCard>

    <!-- 详情弹窗 -->
    <NModal v-model:show="showDetail" preset="card" title="单据详情" style="max-width: 560px">
      <NDescriptions v-if="detailRow" :column="1" bordered size="small">
        <NDescriptionsItem label="单号">{{ detailRow.receipt_no }}</NDescriptionsItem>
        <NDescriptionsItem label="方向">
          <NTag :type="detailRow.direction === 'receivable' ? 'success' : 'warning'" size="small">
            {{ detailRow.direction === 'receivable' ? '收款' : '付款' }}
          </NTag>
        </NDescriptionsItem>
        <NDescriptionsItem label="资金性质">{{ CASH_RECEIPT_FUND_LABELS[detailRow.fund_type] ?? detailRow.fund_type }}</NDescriptionsItem>
        <NDescriptionsItem label="金额">¥{{ (detailRow.amount ?? 0).toFixed(2) }}</NDescriptionsItem>
        <NDescriptionsItem label="收付款方式">{{ detailRow.payment_method ?? '-' }}</NDescriptionsItem>
        <NDescriptionsItem label="状态">
          <NTag :type="(CASH_RECEIPT_STATUS_LABELS[detailRow.status]?.type ?? 'default')" size="small">
            {{ CASH_RECEIPT_STATUS_LABELS[detailRow.status]?.label ?? detailRow.status }}
          </NTag>
        </NDescriptionsItem>
        <NDescriptionsItem label="往来单位">{{ detailRow.counterparty_name ?? '-' }}</NDescriptionsItem>
        <NDescriptionsItem label="日期">{{ detailRow.receipt_date?.slice(0, 10) ?? '-' }}</NDescriptionsItem>
        <NDescriptionsItem label="备注">{{ detailRow.remark ?? '-' }}</NDescriptionsItem>
      </NDescriptions>
      <template #footer>
        <NButton @click="showDetail = false">关闭</NButton>
      </template>
    </NModal>
  </div>
</template>

<style scoped>
.cash-receipt-list {
  display: flex;
  flex-direction: column;
  gap: 12px;
}
.batch-toolbar {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 8px 16px;
}
.batch-info {
  color: var(--text-color-2);
  font-size: 14px;
}
</style>
