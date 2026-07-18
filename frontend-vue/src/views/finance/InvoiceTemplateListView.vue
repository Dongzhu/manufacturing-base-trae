<script setup lang="ts">
/**
 * 发票模板列表
 */
import { ref, computed, h } from 'vue'
import {
  NDataTable, NButton, NModal, NDescriptions, NDescriptionsItem, NTag, NInput, NSelect,
  NStatistic, NGrid, NGi, NSpace,
  type DataTableColumns,
} from 'naive-ui'
import request from '@/api/request'
import EntityCapabilityTags from '@/components/EntityCapabilityTags.vue'
import EmptyHint from '@/components/EmptyHint.vue'
import HoverInfoCard from '@/components/HoverInfoCard.vue'
import TableActions from '@/components/TableActions.vue'
import { useListTable } from '@/composables/useListTable'
import { useWorkScope, useScopeReload } from '@/composables/useWorkScope'
import { useHoverInfo } from '@/composables/useHoverInfo'
import { useScrollX } from '@/composables/useScrollX'
import { useBreakpoints } from '@/composables/useBreakpoints'

const { isMobile } = useBreakpoints()
const { scopeParams, isScoped } = useWorkScope()

interface InvoiceTemplate {
  id: string
  name: string
  template_type: string
  status: string
  updated_at: string
  remark?: string
  [key: string]: unknown
}

const TEMPLATE_TYPE_MAP: Record<string, { label: string; type: 'default' | 'info' | 'success' | 'warning' | 'error' }> = {
  normal: { label: '普通发票', type: 'info' },
  vat: { label: '增值税发票', type: 'primary' as any },
  special: { label: '专用发票', type: 'warning' },
}

const STATUS_MAP: Record<string, { label: string; type: 'default' | 'success' | 'warning' | 'error' | 'info' }> = {
  active: { label: '启用', type: 'success' },
  inactive: { label: '禁用', type: 'default' },
  draft: { label: '草稿', type: 'warning' },
}

const showDetail = ref(false)
const detailRow = ref<InvoiceTemplate | null>(null)

const {
  loading, data, total, page, pageSize,
  checkedRowKeys, hasSelection, selectedCount, searchKeyword, statusFilter,
  load, handlePageChange, handlePageSizeChange, handleSearch, handleCheck, getRowKey,
} = useListTable<InvoiceTemplate>(
  async (params) => {
    const res = await request.get<unknown, { items: InvoiceTemplate[]; total: number }>('/finance/invoice-templates', {
      params: {
        page: params.page,
        page_size: params.page_size,
        keyword: (params.keyword as string) || undefined,
        status: params.status as string ?? undefined,
        ...scopeParams.value,
      },
    })
    return { items: res.items ?? [], total: res.total ?? 0 }
  },
  { initialPageSize: isMobile.value ? 10 : 20 },
)

const {
  hoveredItem: hoveredRow,
  cardStyle: hoverCardStyle,
  isVisible: hoverCardVisible,
  getRowProps,
  handleCardEnter,
  handleCardLeave,
} = useHoverInfo<InvoiceTemplate>({ cardClass: 'invoice-template-hover-info' })

const kpiStats = computed(() => {
  const items = data.value
  const byType: Record<string, number> = {}
  let activeCount = 0

  items.forEach((tpl) => {
    byType[tpl.template_type] = (byType[tpl.template_type] ?? 0) + 1
    if (tpl.status === 'active') activeCount++
  })

  return {
    total: total.value,
    active: activeCount,
    normal: byType.normal ?? 0,
    vat: byType.vat ?? 0,
    special: byType.special ?? 0,
  }
})

const kpiCards = computed(() => [
  {
    key: 'total',
    label: '模板总数',
    value: kpiStats.value.total,
    color: 'var(--color-primary)',
  },
  {
    key: 'active',
    label: '启用中',
    value: kpiStats.value.active,
    color: 'var(--color-success)',
  },
  {
    key: 'vat',
    label: '增值税模板',
    value: kpiStats.value.vat,
    color: 'var(--color-info)',
  },
  {
    key: 'special',
    label: '专用发票',
    value: kpiStats.value.special,
    color: 'var(--color-warning)',
  },
])

const statusOptions = [
  { label: '启用', value: 'active' },
  { label: '禁用', value: 'inactive' },
  { label: '草稿', value: 'draft' },
]

const columns: DataTableColumns<InvoiceTemplate> = [
  { type: 'selection' },
  { title: '模板名称', key: 'name', minWidth: 180, ellipsis: { tooltip: true } },
  {
    title: '类型',
    key: 'template_type',
    width: 140,
    render: (r) => {
      const t = TEMPLATE_TYPE_MAP[r.template_type ?? ''] ?? { label: r.template_type ?? '-', type: 'default' as const }
      return h(NTag, { type: t.type, size: 'small', bordered: false }, { default: () => t.label })
    },
  },
  {
    title: '状态',
    key: 'status',
    width: 100,
    render: (r) => {
      const s = STATUS_MAP[r.status ?? ''] ?? { label: r.status ?? '-', type: 'default' as const }
      return h(NTag, { type: s.type, size: 'small', bordered: false }, { default: () => s.label })
    },
  },
  { title: '更新时间', key: 'updated_at', width: 170, render: (r) => r.updated_at?.slice(0, 19) ?? '-' },
  {
    title: '操作',
    key: 'actions',
    width: 100,
    fixed: 'right',
    render: (row) =>
      h(TableActions, {
        row,
        actions: [
          {
            key: 'view',
            label: '查看',
            type: 'primary',
            handler: (r: InvoiceTemplate) => openDetail(r),
          },
        ],
      }),
  },
]

function openDetail(row: InvoiceTemplate) {
  detailRow.value = row
  showDetail.value = true
}

function onSearch() {
  handleSearch()
  load()
}

const scrollX = useScrollX(columns as any, { fixedRightPadding: 48 })

useScopeReload(() => { page.value = 1; load() }, { immediate: true })
</script>

<template>
  <div class="page invoice-template-list">
    <header class="page-header page-header--top">
      <div>
        <h2>发票模板</h2>
        <p class="subtitle">{{ isScoped ? '当前工作上下文内的发票模板' : '发票打印模板管理，支持多种发票类型配置' }}</p>
        <div class="capability-tags" style="margin-top: 8px"><EntityCapabilityTags entity-key="invoice-templates" /></div>
      </div>
    </header>

    <NGrid
      :cols="isMobile ? 2 : 4"
      :x-gap="12"
      :y-gap="12"
      responsive="screen"
      class="dashboard-kpi-grid"
    >
      <NGi v-for="kpi in kpiCards" :key="kpi.key" :span="isMobile ? (kpi.key === 'total' ? 2 : 1) : 1">
        <div class="glass-card kpi-card" :style="{ '--kpi-color': kpi.color }">
          <NStatistic :label="kpi.label" :value="kpi.value" />
        </div>
      </NGi>
    </NGrid>

    <div class="filter-bar glass-card">
      <NInput
        v-model:value="searchKeyword"
        placeholder="搜索模板名称"
        clearable
        style="flex: 1; max-width: 280px"
        @keyup.enter="onSearch"
      />
      <NSelect
        v-model:value="statusFilter"
        :options="statusOptions"
        placeholder="状态筛选"
        clearable
        style="width: 140px"
      />
      <NButton type="primary" @click="onSearch">搜索</NButton>
      <NButton @click="() => { searchKeyword = ''; statusFilter = null; onSearch() }">重置</NButton>
    </div>

    <div v-if="hasSelection" class="batch-toolbar glass-card">
      <span class="batch-info">已选 {{ selectedCount }} 项</span>
    </div>

    <div class="glass-card table-wrap table-wrap--auto">
      <EmptyHint
        v-if="!loading && !data.length"
        title="暂无发票模板"
        description="创建发票模板后可在此管理，配置不同类型的发票打印格式"
      />
      <NDataTable
        v-else
        :columns="columns"
        :data="data"
        :loading="loading"
        :scroll-x="scrollX"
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
          pageSizes: [10, 20, 50, 100],
          prefix: ({ itemCount }) => `共 ${itemCount} 条`,
          onUpdatePage: (p: number) => { handlePageChange(p); load() },
          onUpdatePageSize: (s: number) => { handlePageSizeChange(s); load() },
        }"
      />
    </div>

    <HoverInfoCard
      :visible="hoverCardVisible && !!hoveredRow"
      :style="hoverCardStyle"
      class="invoice-template-hover-info"
      @mouseenter="handleCardEnter"
      @mouseleave="handleCardLeave"
    >
      <template #header>
        <span class="hover-info-card__code">{{ hoveredRow?.name }}</span>
        <NTag size="small" :bordered="false" :type="STATUS_MAP[hoveredRow?.status ?? '']?.type ?? 'default'">
          {{ STATUS_MAP[hoveredRow?.status ?? '']?.label ?? hoveredRow?.status }}
        </NTag>
      </template>
      <div class="hover-info-card__title">
        <NTag size="small" :bordered="false" :type="TEMPLATE_TYPE_MAP[hoveredRow?.template_type ?? '']?.type ?? 'default'">
          {{ TEMPLATE_TYPE_MAP[hoveredRow?.template_type ?? '']?.label ?? hoveredRow?.template_type }}
        </NTag>
      </div>
      <div class="hover-info-card__grid" v-if="hoveredRow">
        <div>
          <dt>模板类型</dt>
          <dd>{{ TEMPLATE_TYPE_MAP[hoveredRow.template_type ?? '']?.label ?? hoveredRow.template_type ?? '-' }}</dd>
        </div>
        <div>
          <dt>状态</dt>
          <dd>
            <NTag size="small" :bordered="false" :type="STATUS_MAP[hoveredRow.status ?? '']?.type ?? 'default'">
              {{ STATUS_MAP[hoveredRow.status ?? '']?.label ?? hoveredRow.status ?? '-' }}
            </NTag>
          </dd>
        </div>
        <div>
          <dt>更新时间</dt>
          <dd>{{ hoveredRow.updated_at?.slice(0, 19) ?? '-' }}</dd>
        </div>
        <div v-if="hoveredRow.remark">
          <dt>备注</dt>
          <dd>{{ hoveredRow.remark }}</dd>
        </div>
      </div>
    </HoverInfoCard>

    <NModal v-model:show="showDetail" preset="card" title="发票模板详情" style="max-width: 520px">
      <NDescriptions v-if="detailRow" :column="1" bordered size="small">
        <NDescriptionsItem label="模板名称">{{ detailRow.name }}</NDescriptionsItem>
        <NDescriptionsItem label="类型">
          <NTag size="small" :bordered="false" :type="TEMPLATE_TYPE_MAP[detailRow.template_type ?? '']?.type ?? 'default'">
            {{ TEMPLATE_TYPE_MAP[detailRow.template_type ?? '']?.label ?? detailRow.template_type }}
          </NTag>
        </NDescriptionsItem>
        <NDescriptionsItem label="状态">
          <NTag size="small" :bordered="false" :type="STATUS_MAP[detailRow.status ?? '']?.type ?? 'default'">
            {{ STATUS_MAP[detailRow.status ?? '']?.label ?? detailRow.status }}
          </NTag>
        </NDescriptionsItem>
        <NDescriptionsItem label="更新时间">{{ detailRow.updated_at?.slice(0, 19) ?? '-' }}</NDescriptionsItem>
        <NDescriptionsItem label="备注">{{ detailRow.remark ?? '-' }}</NDescriptionsItem>
      </NDescriptions>
      <template #footer>
        <NButton @click="showDetail = false">关闭</NButton>
      </template>
    </NModal>
  </div>
</template>

<style scoped>
.invoice-template-list {
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.kpi-card {
  padding: 16px;
  position: relative;
  overflow: hidden;
}

.kpi-card::before {
  content: '';
  position: absolute;
  left: 0;
  top: 0;
  bottom: 0;
  width: 3px;
  background: var(--kpi-color);
  border-radius: 0 2px 2px 0;
}

.kpi-card :deep(.n-statistic) {
  padding-left: 8px;
}

.kpi-card :deep(.n-statistic__label) {
  font-size: 13px;
  color: var(--text-color-2, var(--text-secondary));
  margin-bottom: 4px;
}

.kpi-card :deep(.n-statistic__value) {
  font-size: 24px;
  font-weight: 600;
  color: var(--kpi-color);
}

.batch-toolbar {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 8px 16px;
}

.batch-info {
  color: var(--text-color-2, var(--text-secondary));
  font-size: 14px;
}

.filter-bar {
  display: flex;
  flex-wrap: wrap;
  gap: var(--space-sm, 8px);
  align-items: center;
  padding: var(--space-sm, 8px) var(--space-md, 16px);
  margin-bottom: 0;
}

@media (max-width: 768px) {
  .page-header--top {
    flex-direction: column;
    align-items: flex-start;
    gap: 12px;
  }

  .filter-bar {
    flex-wrap: wrap;
  }

  .filter-bar > * {
    flex-shrink: 0;
  }
}
</style>
