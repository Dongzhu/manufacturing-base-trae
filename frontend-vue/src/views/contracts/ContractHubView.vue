<script setup lang="ts">
import { ref, watch, computed, h } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import {
  NCard, NDataTable, NButton, NTag, NSpace, NSpin, NInput, NSelect,
  NTabs, NTabPane, NStatistic, NGrid, NGi, useMessage, type DataTableColumns,
} from 'naive-ui'
import {
  listContracts, getContractSummary, contractAction,
  CONTRACT_TYPES, CONTRACT_STATUS, CONTRACT_VIEWS, type Contract, type ContractView,
} from '@/api/contract'
import { STAGE_MAP, type ProcessStageKey } from '@/config/processFlow'
import PageHeader from '@/components/PageHeader.vue'
import ImportExportToolbar from '@/components/ImportExportToolbar.vue'
import LinkageSummaryChip from '@/components/LinkageSummaryChip.vue'
import EmptyHint from '@/components/EmptyHint.vue'
import TableActions from '@/components/TableActions.vue'
import HoverInfoCard from '@/components/HoverInfoCard.vue'
import { useWorkScope, useScopeReload } from '@/composables/useWorkScope'
import { useBreakpoints } from '@/composables/useBreakpoints'
import { useScrollX } from '@/composables/useScrollX'
import { useListTable } from '@/composables/useListTable'
import { useHoverInfo } from '@/composables/useHoverInfo'

const router = useRouter()
const route = useRoute()
const message = useMessage()
const { isMobile } = useBreakpoints()
const { scopeParams } = useWorkScope()

const activeView = ref<ContractView>('all')
const reloadSeq = ref(0)
const typeFilter = ref<string | null>(null)
const summary = ref<Awaited<ReturnType<typeof getContractSummary>> | null>(null)
const canGoBack = ref(window.history.length > 1)

const statusOptions = Object.entries(CONTRACT_STATUS).map(([value, s]) => ({ label: s.label, value }))
const typeOptions = Object.entries(CONTRACT_TYPES).map(([value, label]) => ({ label, value }))

const kpiStats = computed(() => {
  if (!summary.value) {
    return {
      total: 0,
      pendingSign: 0,
      executing: 0,
      completed: 0,
      totalAmount: 0,
    }
  }
  const byStatus = summary.value.by_status ?? {}
  return {
    total: summary.value.total ?? 0,
    pendingSign: (byStatus.draft ?? 0) + (byStatus.pending ?? 0),
    executing: (byStatus.signed ?? 0) + (byStatus.executing ?? 0),
    completed: byStatus.completed ?? 0,
    totalAmount: summary.value.total_amount ?? 0,
  }
})

const dimensionItems = computed(() => {
  if (!summary.value?.dimensions) return []
  if (activeView.value === 'all') return summary.value.dimensions.project ?? []
  return summary.value.dimensions[activeView.value] ?? []
})

const {
  loading, data, total, page, pageSize,
  checkedRowKeys, hasSelection, selectedCount, searchKeyword, statusFilter,
  load, handlePageChange, handlePageSizeChange, handleSearch, handleCheck, getRowKey,
} = useListTable<Contract>(
  async (params) => {
    const q = route.query
    const res = await listContracts({
      page: params.page as number,
      page_size: params.page_size as number,
      view: activeView.value === 'all' ? undefined : activeView.value,
      search: (params.keyword as string) || (q.search as string) || undefined,
      status: params.status as string ?? undefined,
      contract_type: (q.contract_type as string) || typeFilter.value || undefined,
      stage: (q.stage as string) || undefined,
      project_id: (q.project_id as string) || undefined,
      batch_id: (q.batch_id as string) || undefined,
      correlation_id: (q.correlation_id as string) || undefined,
      reference_type: (q.reference_type as string) || undefined,
      reference_id: (q.reference_id as string) || undefined,
      ...scopeParams.value,
    })
    return { items: res.items, total: res.total }
  },
)

async function reloadAll() {
  const seq = ++reloadSeq.value
  loading.value = true
  try {
    const summaryView = activeView.value === 'all' ? undefined : activeView.value
    const [summaryRes] = await Promise.all([
      getContractSummary({ view: summaryView, ...scopeParams.value, status: statusFilter.value ?? undefined }),
      load(),
    ])
    if (seq !== reloadSeq.value) return
    summary.value = summaryRes
  } catch (e) {
    if (seq !== reloadSeq.value) return
    summary.value = null
    message.error(e instanceof Error ? e.message : '加载失败')
  } finally {
    if (seq === reloadSeq.value) loading.value = false
  }
}

function onSearch() {
  handleSearch()
  reloadAll()
}

async function handleAction(c: Contract, action: 'submit' | 'sign' | 'execute' | 'complete' | 'terminate') {
  try {
    const res = await contractAction(c.id, action)
    if (action === 'sign' && res.report?.pdf_report_url) {
      message.success('签署成功，合同 PDF 已自动生成')
    } else {
      message.success('操作成功')
    }
    await reloadAll()
  } catch (e) {
    message.error(e instanceof Error ? e.message : '操作失败')
  }
}

function handleBack() {
  if (window.history.length > 1) {
    router.back()
  } else {
    router.push({ name: 'dashboard' })
  }
}

function filterByDimension(key: string) {
  const q: Record<string, string> = {}
  if (activeView.value === 'stage') {
    q.stage = key
  } else if (activeView.value === 'project') {
    q.project_id = key
  } else if (activeView.value === 'finance') {
    q.contract_type = key
  } else if (activeView.value === 'goods') {
    q.search = key
  } else {
    return
  }
  router.push({ name: 'contracts', query: q })
  handlePageChange(1)
}

const columns: DataTableColumns<Contract> = [
  { type: 'selection', width: 40 },
  {
    title: '合同编号',
    key: 'contract_no',
    minWidth: 130,
    width: 150,
    render: (r) =>
      h(NButton, { quaternary: true, type: 'primary', size: 'small', onClick: () => router.push({ name: 'contract-detail', params: { id: r.id } }) }, () => r.contract_no),
  },
  { title: '标题', key: 'title', ellipsis: { tooltip: true }, minWidth: 130 },
  {
    title: '类型',
    key: 'contract_type',
    width: 84,
    render: (r) => CONTRACT_TYPES[r.contract_type] ?? r.contract_type,
  },
  {
    title: '工序',
    key: 'stage',
    width: 84,
    render: (r) => (r.stage ? STAGE_MAP[r.stage as ProcessStageKey]?.label ?? r.stage : '-'),
  },
  { title: '签约方', key: 'party_name', ellipsis: { tooltip: true }, minWidth: 96 },
  { title: '货品', key: 'material_name', ellipsis: { tooltip: true }, minWidth: 84, render: (r) => r.material_name || '-' },
  { title: '金额', key: 'total_amount', width: 100, render: (r) => `¥${r.total_amount.toLocaleString()}` },
  {
    title: '状态',
    key: 'status',
    width: 76,
    render: (r) => {
      const s = CONTRACT_STATUS[r.status] ?? { label: r.status, type: 'default' as const }
      return h(NTag, { type: s.type, size: 'small' }, () => s.label)
    },
  },
  {
    title: '链路',
    key: 'correlation_id',
    width: 100,
    render: (r) => r.correlation_id ? h(LinkageSummaryChip, { correlationId: r.correlation_id }) : h('span', '—'),
  },
  {
    title: '操作',
    key: 'actions',
    width: 176,
    fixed: 'right',
    render: (row) =>
      h(TableActions, {
        row,
        actions: [
          {
            key: 'detail',
            label: '详情',
            type: 'primary',
            handler: (r: Contract) => router.push({ name: 'contract-detail', params: { id: r.id } }),
          },
          {
            key: 'submit',
            label: '提交',
            showWhen: (r: Contract) => r.status === 'draft',
            handler: (r: Contract) => handleAction(r, 'submit'),
          },
          {
            key: 'sign',
            label: '签署',
            type: 'success',
            showWhen: (r: Contract) => r.status === 'pending',
            handler: (r: Contract) => handleAction(r, 'sign'),
          },
          {
            key: 'execute',
            label: '执行',
            showWhen: (r: Contract) => r.status === 'signed',
            handler: (r: Contract) => handleAction(r, 'execute'),
          },
          {
            key: 'complete',
            label: '完成',
            showWhen: (r: Contract) => r.status === 'executing',
            handler: (r: Contract) => handleAction(r, 'complete'),
          },
          {
            key: 'terminate',
            label: '终止',
            danger: true,
            confirmText: '确认终止该合同？',
            showWhen: (r: Contract) => ['draft', 'pending', 'signed', 'executing'].includes(r.status),
            handler: (r: Contract) => handleAction(r, 'terminate'),
          },
        ],
      }),
  },
]

watch([activeView, page, pageSize, statusFilter, typeFilter], () => { void reloadAll() })
watch(() => route.query, () => {
  handlePageChange(1)
  void reloadAll()
}, { deep: true })
watch(searchKeyword, () => { handlePageChange(1); void reloadAll() })
useScopeReload(() => { void reloadAll() })
void reloadAll()

const scrollX = useScrollX(columns, { fixedRightPadding: 48, maxWidth: 1800 })

const {
  hoveredItem: hoveredContract,
  cardStyle: hoverCardStyle,
  isVisible: hoverCardVisible,
  getRowProps,
  handleCardEnter,
  handleCardLeave,
} = useHoverInfo<Contract>({ cardClass: 'contract-hub-hover-info' })

const kpiCards = computed(() => [
  {
    key: 'total',
    label: '合同总数',
    value: kpiStats.value.total,
    color: 'var(--color-primary)',
  },
  {
    key: 'pending',
    label: '待签署',
    value: kpiStats.value.pendingSign,
    color: 'var(--color-warning)',
  },
  {
    key: 'executing',
    label: '执行中',
    value: kpiStats.value.executing,
    color: 'var(--color-info)',
  },
  {
    key: 'completed',
    label: '已完成',
    value: kpiStats.value.completed,
    color: 'var(--color-success)',
  },
])
</script>

<template>
  <div class="page contracts-hub">
    <PageHeader
      title="合同管理"
      subtitle="以项目、货品、工序、财务多维度统一管理全链路合同，支持与业务单据联动"
      entity-key="contracts"
      :back-label="canGoBack ? '返回' : undefined"
      @back="handleBack"
    >
      <template #actions>
        <NButton @click="router.push({ name: 'contract-template-list' })">
          合同模板
        </NButton>
        <NButton type="primary" @click="router.push({ name: 'contract-create' })">
          新建合同
        </NButton>
      </template>
    </PageHeader>

    <NTabs v-model:value="activeView" type="line" animated class="view-tabs">
      <NTabPane v-for="v in CONTRACT_VIEWS" :key="v.key" :name="v.key" :tab="v.label" />
    </NTabs>

    <NSpin :show="loading">
      <NGrid
        :cols="isMobile ? 2 : 4"
        :x-gap="12"
        :y-gap="12"
        responsive="screen"
        class="dashboard-kpi-grid"
      >
        <NGi v-for="kpi in kpiCards" :key="kpi.key" :span="isMobile ? (kpi.key === 'total' ? 2 : 1) : 1">
          <NCard size="small" class="glass-card kpi-card" :style="{ '--kpi-color': kpi.color }">
            <NStatistic :label="kpi.label" :value="kpi.value">
              <template v-if="kpi.key === 'total'" #suffix>
                <span class="kpi-amount">¥{{ kpiStats.totalAmount.toLocaleString() }}</span>
              </template>
            </NStatistic>
          </NCard>
        </NGi>
      </NGrid>

      <NCard
        v-if="dimensionItems.length && activeView !== 'all'"
        size="small"
        class="glass-card dimension-card"
        title="维度概览"
      >
        <div class="dimension-list">
          <NButton
            v-for="item in dimensionItems"
            :key="item.key"
            quaternary
            class="dimension-item"
            @click="filterByDimension(item.key)"
          >
            <strong>{{ item.label }}</strong>
            <span>{{ item.count }} 份 · ¥{{ item.total_amount.toLocaleString() }}</span>
            <NTag v-if="item.pending_count" size="tiny" type="warning">
              待处理 {{ item.pending_count }}
            </NTag>
          </NButton>
        </div>
      </NCard>

      <NCard size="small" class="glass-card list-card">
        <div class="filter-bar">
          <NInput
            v-model:value="searchKeyword"
            placeholder="搜索编号/标题/签约方/货品"
            clearable
            @keyup.enter="onSearch"
          />
          <NSelect
            v-model:value="statusFilter"
            :options="statusOptions"
            placeholder="状态"
            clearable
          />
          <NSelect
            v-model:value="typeFilter"
            :options="typeOptions"
            placeholder="类型"
            clearable
          />
          <div class="filter-bar__spacer" />
          <ImportExportToolbar
            entity="contracts"
            label="合同"
            :importable="false"
            :export-params="scopeParams"
            @imported="reloadAll"
          />
        </div>

        <div v-if="hasSelection" class="batch-toolbar">
          <span class="batch-info">已选 {{ selectedCount }} 项</span>
        </div>

        <div class="table-wrap table-wrap--auto">
          <NDataTable
            v-if="data.length"
            :columns="columns"
            :data="data"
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
              onUpdatePage: (p: number) => { handlePageChange(p); reloadAll() },
              onUpdatePageSize: (s: number) => { handlePageSizeChange(s); reloadAll() },
            }"
          />
          <EmptyHint
            v-else-if="!loading"
            title="暂无合同"
            description="业务单据审批/确认后将自动生成合同草稿，也可手动新建"
          >
            <template #actions>
              <NSpace justify="center">
                <NButton @click="router.push({ name: 'contract-template-list' })">
                  查看合同模板
                </NButton>
                <NButton type="primary" @click="router.push({ name: 'contract-create' })">
                  新建合同
                </NButton>
              </NSpace>
            </template>
          </EmptyHint>
        </div>
      </NCard>
    </NSpin>

    <HoverInfoCard
      :visible="hoverCardVisible && !!hoveredContract"
      :style="hoverCardStyle"
      class="contract-hub-hover-info"
      @mouseenter="handleCardEnter"
      @mouseleave="handleCardLeave"
    >
      <template #header>
        <span class="hover-info-card__code">{{ hoveredContract?.contract_no }}</span>
        <NTag
          size="small"
          :bordered="false"
          :type="CONTRACT_STATUS[hoveredContract?.status ?? '']?.type ?? 'default'"
        >
          {{ CONTRACT_STATUS[hoveredContract?.status ?? '']?.label ?? hoveredContract?.status ?? '-' }}
        </NTag>
      </template>
      <div class="hover-info-card__title">{{ hoveredContract?.title }}</div>
      <div class="hover-info-card__grid" v-if="hoveredContract">
        <div>
          <dt>合同类型</dt>
          <dd>{{ CONTRACT_TYPES[hoveredContract.contract_type] ?? hoveredContract.contract_type }}</dd>
        </div>
        <div>
          <dt>工序</dt>
          <dd>{{ hoveredContract.stage ? (STAGE_MAP[hoveredContract.stage as ProcessStageKey]?.label ?? hoveredContract.stage) : '-' }}</dd>
        </div>
        <div>
          <dt>签约方</dt>
          <dd>{{ hoveredContract.party_name ?? '-' }}</dd>
        </div>
        <div>
          <dt>货品</dt>
          <dd>{{ hoveredContract.material_name ?? '-' }}</dd>
        </div>
        <div>
          <dt>合同金额</dt>
          <dd>¥{{ hoveredContract.total_amount.toLocaleString() }}</dd>
        </div>
        <div v-if="hoveredContract.correlation_id">
          <dt>链路ID</dt>
          <dd class="hover-info-card__code">{{ hoveredContract.correlation_id }}</dd>
        </div>
      </div>
    </HoverInfoCard>
  </div>
</template>

<style scoped>
.contracts-hub {
  display: flex;
  flex-direction: column;
  gap: var(--space-md);
}

.view-tabs {
  margin: 0;
}

.kpi-card {
  cursor: pointer;
  transition: transform 0.15s ease, box-shadow 0.15s ease;
  position: relative;
  overflow: hidden;
}

.kpi-card::before {
  content: '';
  position: absolute;
  top: 0;
  left: 0;
  right: 0;
  height: 3px;
  background: var(--kpi-color, var(--color-primary));
  opacity: 0.8;
}

.kpi-card:hover {
  transform: translateY(-2px);
}

.kpi-amount {
  font-size: var(--font-size-sm);
  color: var(--text-secondary);
  font-weight: 400;
  margin-left: var(--space-xs);
}

.dimension-card {
  margin-bottom: 0;
}

.dimension-list {
  display: flex;
  flex-wrap: wrap;
  gap: var(--space-sm);
}

.dimension-item {
  display: flex;
  flex-direction: column;
  align-items: flex-start;
  gap: 2px;
  padding: var(--space-sm) var(--space-md);
  border: 1px solid var(--border-color);
  border-radius: var(--radius-md);
  transition: all 0.15s ease;
}

.dimension-item:hover {
  border-color: var(--color-primary);
  background: var(--color-primary-light);
}

.filter-bar {
  display: flex;
  flex-wrap: wrap;
  gap: var(--space-sm);
  align-items: center;
  margin-bottom: var(--space-md);
}

.filter-bar :deep(.n-input),
.filter-bar :deep(.n-select) {
  min-width: 180px;
}

.filter-bar__spacer {
  flex: 1;
}

@media (max-width: 767px) {
  .filter-bar :deep(.n-input),
  .filter-bar :deep(.n-select) {
    min-width: 0;
    flex: 1 1 140px;
  }

  .filter-bar__spacer {
    display: none;
  }
}

.batch-toolbar {
  display: flex;
  align-items: center;
  gap: var(--space-md);
  padding: var(--space-sm) 0;
  margin-bottom: var(--space-sm);
  border-bottom: 1px solid var(--border-color);
}

.batch-info {
  color: var(--text-secondary);
  font-size: var(--font-size-base);
}

.table-wrap {
  padding: 0;
}

.hover-info-card__code {
  font-family: var(--font-mono, monospace);
  font-size: var(--font-size-sm);
}

.hover-info-card__title {
  font-weight: 600;
  font-size: var(--font-size-base);
  color: var(--text-primary);
  margin-bottom: var(--space-sm);
  line-height: 1.4;
}

.hover-info-card__grid {
  display: grid;
  grid-template-columns: repeat(2, 1fr);
  gap: var(--space-sm) var(--space-md);
}

.hover-info-card__grid dt {
  font-size: var(--font-size-sm);
  color: var(--text-secondary);
  margin: 0 0 2px;
}

.hover-info-card__grid dd {
  margin: 0;
  font-size: var(--font-size-base);
  color: var(--text-primary);
  word-break: break-all;
}

@media (max-width: 767px) {
  .hover-info-card__grid {
    grid-template-columns: 1fr;
  }
}
</style>
