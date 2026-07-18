<script setup lang="ts">
import { h } from 'vue'
import { useRouter } from 'vue-router'
import { NButton, NDataTable, NInput, NSpace, NTag, type DataTableColumns } from 'naive-ui'
import { DELIVERY_RECEIPT_STATUS, listDeliveryReceipts, type DeliveryReceipt } from '@/api/logistics'
import EntityCapabilityTags from '@/components/EntityCapabilityTags.vue'
import EmptyHint from '@/components/EmptyHint.vue'
import HoverInfoCard from '@/components/HoverInfoCard.vue'
import PagePaginator from '@/components/PagePaginator.vue'
import TableActions from '@/components/TableActions.vue'
import { useHoverInfo } from '@/composables/useHoverInfo'
import { useScrollX } from '@/composables/useScrollX'
import { useScopeReload, useWorkScope } from '@/composables/useWorkScope'
import { useListTable } from '@/composables/useListTable'
import { createDataColumn, createActionColumn } from '@/composables/useTableConfig'

const router = useRouter()
const { scopeParams, isScoped } = useWorkScope()

const {
  hoveredItem: hoveredRow,
  cardStyle: hoverCardStyle,
  isVisible: hoverCardVisible,
  getRowProps,
  handleCardEnter,
  handleCardLeave,
} = useHoverInfo<DeliveryReceipt>({ cardClass: 'delivery-receipt-hover-info' })

const {
  loading, data, total, page, pageSize,
  checkedRowKeys, hasSelection, selectedCount, searchKeyword,
  load, handlePageChange, handlePageSizeChange, handleSearch,
  handleCheck, getRowKey,
} = useListTable<DeliveryReceipt>(
  async (params) => {
    const res = await listDeliveryReceipts({
      page: params.page as number,
      page_size: params.page_size as number,
      search: (params.keyword as string) || undefined,
      ...scopeParams.value,
    })
    return { items: res?.items ?? [], total: res?.total ?? 0 }
  },
)

function statusType(status: string) {
  if (status === 'signed') return 'success'
  if (status === 'exception') return 'warning'
  if (status === 'voided') return 'error'
  return 'info'
}

const columns: DataTableColumns<DeliveryReceipt> = [
  { type: 'selection' },
  createDataColumn<DeliveryReceipt>('receipt_no', '回单位', { minWidth: 160 }),
  createDataColumn<DeliveryReceipt>('shipment.shipment_no', '发货单号', {
    minWidth: 160,
    render: (r) => {
      const text = r.shipment?.shipment_no ?? '-'
      return h('span', { title: text, style: 'display:inline-block; max-width:100%; overflow:hidden; text-overflow:ellipsis; white-space:nowrap;' }, text)
    },
  }),
  createDataColumn<DeliveryReceipt>('customer.name', '客户', {
    minWidth: 180,
    render: (r) => {
      const text = r.customer?.name ?? r.shipment?.sales_order?.customer?.name ?? '-'
      return h('span', { title: text, style: 'display:inline-block; max-width:100%; overflow:hidden; text-overflow:ellipsis; white-space:nowrap;' }, text)
    },
  }),
  createDataColumn<DeliveryReceipt>('signer_name', '签收款', { width: 140 }),
  {
    title: '状态',
    key: 'status',
    width: 110,
    render: (r) => h(NTag, { type: statusType(r.status) }, () => DELIVERY_RECEIPT_STATUS[r.status] ?? r.status),
  },
  createDataColumn<DeliveryReceipt>('signed_at', '签收时间', { width: 170, render: (r) => r.signed_at?.slice(0, 19) ?? '-'}),
  createActionColumn<DeliveryReceipt>({
    width: 100,
    render: (row) =>
      h(TableActions, {
        row,
        actions: [
          {
            key: 'detail',
            label: '详情',
            type: 'primary',
            handler: (r: DeliveryReceipt) => router.push({ name: 'delivery-receipt-detail', params: { id: r.id } }),
          },
        ],
      }),
  }),
]

const scrollX = useScrollX(columns)

function doSearch() {
  handleSearch()
  load()
}

function onPageChange(p: number) {
  if (p === page.value) return
  handlePageChange(p)
  load()
}

function onPageSizeChange(s: number) {
  handlePageSizeChange(s)
  load()
}

useScopeReload(() => {
  handlePageChange(1)
  load()
}, { immediate: true })
</script>

<template>
  <div class="page">
    <header class="page-header page-header--top">
      <div>
        <h2>签收回单</h2>
        <p class="subtitle">{{ isScoped ? '当前工作上下文内的客户签收回空': '管理客户签收、异常签收和交付凭证闭环'}}</p>
        <EntityCapabilityTags entity-key="delivery_receipt" style="margin-top: 8px" />
      </div>
      <NSpace class="page-actions" :wrap="true" :size="12">
        <NInput v-model:value="searchKeyword" placeholder="搜索回单号、发货单号、签收人" clearable style="width: 260px" @keyup.enter="doSearch" />
        <NButton @click="doSearch">查询</NButton>
      </NSpace>
    </header>

    <div v-if="hasSelection" class="batch-toolbar glass-card">
      <span class="batch-info">已选 {{ selectedCount }} 项</span>
    </div>

    <div class="glass-card table-wrap">
      <EmptyHint v-if="!loading && !data.length" title="暂无签收回单" description="在发货单详情中办理客户签收后会自动生成回空" />
      <NDataTable v-else
        :columns="columns"
        :data="data"
        :loading="loading"
        :scroll-x="scrollX"
        :checked-row-keys="checkedRowKeys"
        :row-props="getRowProps"
        @update:checked-row-keys="handleCheck"
        :row-key="getRowKey"
        striped
        :pagination="false"
      />
      <div class="pagination-wrap">
        <PagePaginator
          :page="page"
          :page-size="pageSize"
          :item-count="total"
          @update:page="onPageChange"
          @update:pageSize="onPageSizeChange"
        />
      </div>
    </div>

    <HoverInfoCard
      :visible="hoverCardVisible && !!hoveredRow"
      :style="hoverCardStyle"
      class="delivery-receipt-hover-info"
      @mouseenter="handleCardEnter"
      @mouseleave="handleCardLeave"
    >
      <template #header>
        <span class="hover-info-card__code">{{ hoveredRow?.receipt_no }}</span>
        <NTag
          v-if="hoveredRow"
          size="small"
          :bordered="false"
          :type="statusType(hoveredRow.status)"
        >
          {{ DELIVERY_RECEIPT_STATUS[hoveredRow.status] || hoveredRow.status }}
        </NTag>
      </template>
      <div class="hover-info-card__title">{{ hoveredRow?.customer?.name || hoveredRow?.shipment?.sales_order?.customer?.name || '—' }}</div>
      <div class="hover-info-card__grid" v-if="hoveredRow">
        <div>
          <dt>发货单号</dt>
          <dd>{{ hoveredRow.shipment?.shipment_no || '—' }}</dd>
        </div>
        <div>
          <dt>签收人</dt>
          <dd>{{ hoveredRow.signer_name || '—' }}</dd>
        </div>
        <div>
          <dt>签收时间</dt>
          <dd>{{ hoveredRow.signed_at?.slice(0, 19) || '—' }}</dd>
        </div>
        <div v-if="hoveredRow.package_count !== undefined && hoveredRow.package_count !== null">
          <dt>件数</dt>
          <dd>{{ hoveredRow.package_count }}</dd>
        </div>
        <div v-if="hoveredRow.exception_reason" class="hover-info-card__full">
          <dt>异常原因</dt>
          <dd :title="hoveredRow.exception_reason">{{ hoveredRow.exception_reason }}</dd>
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
.pagination-wrap {
  border-top: 1px solid rgba(148, 163, 184, 0.2);
  padding-top: 12px;
  margin-top: 8px;
}
</style>
