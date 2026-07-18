<script setup lang="ts">
import { ref, computed, h, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import {
  NDataTable, NButton, NTag, NPopconfirm, NInput, NSelect, NSpace, NStatistic, NGrid, NGi, useMessage,
  type DataTableColumns,
} from 'naive-ui'
import {
  listContractTemplates, deleteContractTemplate, approveContractTemplate,
  CONTRACT_TEMPLATE_TYPES, LEGAL_REVIEW_STATUS, type ContractTemplate,
} from '@/api/contractExtension'
import TableActions from '@/components/TableActions.vue'
import HoverInfoCard from '@/components/HoverInfoCard.vue'
import EmptyHint from '@/components/EmptyHint.vue'
import { useListTable } from '@/composables/useListTable'
import { useScrollX } from '@/composables/useScrollX'
import { useHoverInfo } from '@/composables/useHoverInfo'
import { useBreakpoints } from '@/composables/useBreakpoints'

const router = useRouter()
const message = useMessage()
const { isMobile } = useBreakpoints()
const canGoBack = ref(window.history.length > 1)

const {
  loading, data, total, page, pageSize,
  checkedRowKeys, hasSelection, selectedCount, searchKeyword, statusFilter,
  load, handlePageChange, handlePageSizeChange, handleSearch, handleCheck, getRowKey, batchDelete,
} = useListTable<ContractTemplate>(
  async (params) => {
    const res = await listContractTemplates({
      page: params.page as number,
      page_size: params.page_size as number,
      search: (params.keyword as string) || undefined,
      status: params.status as string ?? undefined,
    })
    return res && res.items ? { items: res.items, total: res.total ?? 0 } : { items: [], total: 0 }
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
} = useHoverInfo<ContractTemplate>({ cardClass: 'contract-template-hover-info' })

const kpiStats = computed(() => {
  const items = data.value
  const byType: Record<string, number> = {}
  let activeCount = 0
  let pendingReviewCount = 0

  items.forEach((tpl) => {
    byType[tpl.contract_type] = (byType[tpl.contract_type] ?? 0) + 1
    if (tpl.is_active) activeCount++
    if (tpl.legal_review_status === 'pending') pendingReviewCount++
  })

  return {
    total: total.value,
    active: activeCount,
    pendingReview: pendingReviewCount,
    purchase: byType.purchase ?? 0,
    sales: byType.sales ?? 0,
    service: byType.service ?? 0,
    other: byType.other ?? 0,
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
    key: 'pendingReview',
    label: '待审核',
    value: kpiStats.value.pendingReview,
    color: 'var(--color-warning)',
  },
  {
    key: 'purchase',
    label: '采购合同',
    value: kpiStats.value.purchase,
    color: 'var(--color-info)',
  },
])

const statusOptions = [
  { label: '启用', value: 'active' },
  { label: '禁用', value: 'inactive' },
]

async function handleApprove(template: ContractTemplate, status: string) {
  try {
    await approveContractTemplate(template.id, { status: status as 'approved' | 'rejected' })
    message.success('审核完成')
    load()
  } catch (e) {
    message.error(e instanceof Error ? e.message : '审核失败')
  }
}

async function handleDelete(template: ContractTemplate) {
  try {
    await deleteContractTemplate(template.id)
    message.success('已删除')
    load()
  } catch (e) {
    message.error(e instanceof Error ? e.message : '删除失败')
  }
}

async function handleBatchDelete() {
  await batchDelete(async (id) => {
    await deleteContractTemplate(id as string)
  }, '已删除选中模板')
  load()
}

function handleBack() {
  if (window.history.length > 1) {
    router.back()
  } else {
    router.push({ name: 'contracts' })
  }
}

function onSearch() {
  handleSearch()
  load()
}

const columns: DataTableColumns<ContractTemplate> = [
  { type: 'selection' },
  {
    title: '模板编码',
    key: 'template_code',
    minWidth: 120,
    ellipsis: { tooltip: true },
  },
  {
    title: '模板名称',
    key: 'template_name',
    minWidth: 150,
    ellipsis: { tooltip: true },
  },
  {
    title: '合同类型',
    key: 'contract_type',
    width: 110,
    render: (r) => {
      const label = CONTRACT_TEMPLATE_TYPES[r.contract_type] ?? r.contract_type
      return h(NTag, { type: 'info', bordered: false, size: 'small' }, () => label)
    },
  },
  {
    title: '版本',
    key: 'version',
    width: 70,
    render: (r) => `v${r.version}`,
  },
  {
    title: '法务审核',
    key: 'legal_review_status',
    width: 100,
    render: (r) => {
      const s = LEGAL_REVIEW_STATUS[r.legal_review_status] ?? { label: r.legal_review_status, type: 'default' as const }
      return h(NTag, { type: s.type, size: 'small', bordered: false }, () => s.label)
    },
  },
  {
    title: '状态',
    key: 'is_active',
    width: 80,
    render: (r) => h(NTag, { type: r.is_active ? 'success' : 'default', size: 'small', bordered: false }, () => r.is_active ? '启用' : '禁用'),
  },
  {
    title: '创建时间',
    key: 'created_at',
    width: 160,
    render: (r) => new Date(r.created_at).toLocaleString(),
  },
  {
    title: '操作',
    key: 'actions',
    width: 300,
    fixed: 'right',
    render: (row) =>
      h(TableActions, {
        row,
        actions: [
          {
            key: 'view',
            label: '查看',
            type: 'primary',
            handler: (r: ContractTemplate) => router.push({ name: 'contract-template-detail', params: { id: r.id } }),
          },
          {
            key: 'edit',
            label: '编辑',
            handler: (r: ContractTemplate) => router.push({ name: 'contract-template-edit', params: { id: r.id } }),
          },
          {
            key: 'approve',
            label: '审核通过',
            type: 'success',
            showWhen: (r: ContractTemplate) => r.legal_review_status === 'pending',
            handler: (r: ContractTemplate) => handleApprove(r, 'approved'),
          },
          {
            key: 'reject',
            label: '审核拒绝',
            type: 'warning',
            showWhen: (r: ContractTemplate) => r.legal_review_status === 'pending',
            handler: (r: ContractTemplate) => handleApprove(r, 'rejected'),
          },
          {
            key: 'create',
            label: '生成合同',
            showWhen: (r: ContractTemplate) => r.legal_review_status === 'approved',
            handler: (r: ContractTemplate) => router.push({ name: 'contract-create-from-template', query: { template_id: r.id } }),
          },
          {
            key: 'delete',
            label: '删除',
            danger: true,
            confirmText: '确认删除该合同模板？',
            handler: (r: ContractTemplate) => handleDelete(r),
          },
        ],
      }),
  },
]

onMounted(load)

const contractTemplateScrollX = useScrollX(columns, { fixedRightPadding: 48, maxWidth: 1800 })
</script>

<template>
  <div class="page contract-template-list">
    <header class="page-header page-header--top">
      <div class="page-header__left">
        <NButton v-if="canGoBack" quaternary circle @click="handleBack" class="back-btn">
          <template #icon>
            <svg viewBox="0 0 24 24" width="20" height="20" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
              <path d="M19 12H5M12 19l-7-7 7-7"/>
            </svg>
          </template>
        </NButton>
        <div>
          <h2>合同模板管理</h2>
          <p class="subtitle">管理合同模板，配置法务审核流程，快速生成合同</p>
        </div>
      </div>
      <NSpace :vertical="isMobile" :size="8" class="page-actions">
        <NButton @click="router.push({ name: 'finance-invoice-design' })" quaternary>
          <template #icon>🎨</template>
          发票设计
        </NButton>
        <NButton @click="router.push({ name: 'signature-manage' })" quaternary>
          <template #icon>✍️</template>
          签章管理
        </NButton>
        <NButton @click="router.push({ name: 'custom-templates' })" quaternary>
          <template #icon>📄</template>
          报告模板
        </NButton>
        <NButton type="primary" @click="router.push({ name: 'contract-template-create' })">新建模板</NButton>
      </NSpace>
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
        placeholder="搜索模板编码/名称"
        clearable
        style="flex: 1; max-width: 320px"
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
    </div>

    <div v-if="hasSelection" class="batch-toolbar glass-card">
      <span class="batch-info">已选 {{ selectedCount }} 项</span>
      <NPopconfirm @positive-click="handleBatchDelete">
        <template #trigger>
          <NButton type="error" ghost>批量删除</NButton>
        </template>
        确认删除选中的合同模板？
      </NPopconfirm>
    </div>

    <div class="glass-card table-wrap table-wrap--auto">
      <EmptyHint
        v-if="!loading && !data.length"
        title="暂无合同模板"
        description="创建合同模板后可在此管理，审核通过后可用于快速生成合同"
        action-label="新建模板"
        @action="router.push({ name: 'contract-template-create' })"
      />
      <NDataTable
        v-else
        :columns="columns"
        :data="data"
        :loading="loading"
        :scroll-x="contractTemplateScrollX"
        striped
        :checked-row-keys="checkedRowKeys"
        @update:checked-row-keys="handleCheck"
        :row-key="getRowKey"
        :row-props="getRowProps"
        :pagination="{
          page,
          pageSize,
          itemCount: total,
          showSizePicker: !isMobile,
          pageSizes: [10, 20, 50, 100],
          onUpdatePage: (p: number) => { handlePageChange(p); load() },
          onUpdatePageSize: (s: number) => { handlePageSizeChange(s); load() },
        }"
      />
    </div>

    <HoverInfoCard
      :visible="hoverCardVisible && !!hoveredRow"
      :style="hoverCardStyle"
      class="contract-template-hover-info"
      @mouseenter="handleCardEnter"
      @mouseleave="handleCardLeave"
    >
      <template #header>
        <span class="hover-info-card__code">{{ hoveredRow?.template_code }}</span>
        <NTag size="small" :bordered="false" :type="hoveredRow?.is_active ? 'success' : 'default'">
          {{ hoveredRow?.is_active ? '启用' : '禁用' }}
        </NTag>
      </template>
      <div class="hover-info-card__title">{{ hoveredRow?.template_name }}</div>
      <div class="hover-info-card__grid" v-if="hoveredRow">
        <div>
          <dt>合同类型</dt>
          <dd>{{ CONTRACT_TEMPLATE_TYPES[hoveredRow.contract_type] ?? hoveredRow.contract_type }}</dd>
        </div>
        <div>
          <dt>版本</dt>
          <dd>v{{ hoveredRow.version }}</dd>
        </div>
        <div>
          <dt>法务审核</dt>
          <dd>
            <NTag size="small" :bordered="false" :type="LEGAL_REVIEW_STATUS[hoveredRow.legal_review_status]?.type ?? 'default'">
              {{ LEGAL_REVIEW_STATUS[hoveredRow.legal_review_status]?.label ?? hoveredRow.legal_review_status }}
            </NTag>
          </dd>
        </div>
        <div>
          <dt>创建时间</dt>
          <dd>{{ new Date(hoveredRow.created_at).toLocaleString() }}</dd>
        </div>
        <div v-if="hoveredRow.remark" class="hover-info-card__full">
          <dt>备注</dt>
          <dd>{{ hoveredRow.remark }}</dd>
        </div>
      </div>
    </HoverInfoCard>
  </div>
</template>

<style scoped>
.contract-template-list {
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.page-header__left {
  display: flex;
  align-items: center;
  gap: 8px;
}

.back-btn {
  color: var(--text-color-2);
}

.back-btn:hover {
  color: var(--color-primary);
  background: var(--color-primary-hover, rgba(22, 93, 255, 0.06));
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
  color: var(--text-color-2);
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
  color: var(--text-color-2);
  font-size: 14px;
}

@media (max-width: 768px) {
  .page-header--top {
    flex-direction: column;
    align-items: flex-start;
    gap: 12px;
  }

  .page-actions {
    width: 100%;
  }

  .filter-bar {
    flex-wrap: wrap;
  }

  .filter-bar > * {
    flex-shrink: 0;
  }
}
</style>
