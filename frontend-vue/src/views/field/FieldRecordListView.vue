﻿﻿<script setup lang="ts">
import { computed, h, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { NDataTable, NButton, NTag, NSpace, NPopconfirm, NInput, NSelect, NGrid, NGi, NStatistic, useMessage, type DataTableColumns } from 'naive-ui'
import { listFieldRecords, deleteFieldRecord, FIELD_STATUS, type FieldRecord } from '@/api/field'
import { getFieldModule } from '@/config/fieldModules'
import { getFieldModuleCapability, capabilityTags } from '@/config/entityCapabilities'
import ImportExportToolbar from '@/components/ImportExportToolbar.vue'
import EmptyHint from '@/components/EmptyHint.vue'
import LinkageSummaryChip from '@/components/LinkageSummaryChip.vue'
import TableActions from '@/components/TableActions.vue'
import HoverInfoCard from '@/components/HoverInfoCard.vue'
import { useBreakpoints } from '@/composables/useBreakpoints'
import { useWorkScope, useScopeReload } from '@/composables/useWorkScope'
import { useListTable } from '@/composables/useListTable'
import { useScrollX } from '@/composables/useScrollX'
import { useHoverInfo } from '@/composables/useHoverInfo'

const route = useRoute()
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
} = useHoverInfo<FieldRecord>({ cardClass: 'field-record-hover-info' })

const moduleKey = computed(() => String(route.meta.fieldModuleKey ?? ''))
const mod = computed(() => getFieldModule(moduleKey.value))
const cap = computed(() => getFieldModuleCapability(moduleKey.value))
const capTags = computed(() => (cap.value ? capabilityTags(cap.value) : []))

const {
  loading, data, total, page, pageSize,
  checkedRowKeys, hasSelection, selectedCount, searchKeyword, statusFilter,
  load, handlePageChange, handlePageSizeChange, handleCheck, getRowKey, batchDelete, handleSearch, handleReset,
} = useListTable<FieldRecord>(
  async (params) => {
    if (!moduleKey.value) return { items: [], total: 0 }
    const res = await listFieldRecords(moduleKey.value, {
      ...params,
      ...scopeParams.value,
    })
    return { items: res.items, total: res.total }
  },
)

const statusOptions = computed(() => [
  { label: '草稿', value: 'draft' },
  { label: '待处理', value: 'pending' },
  { label: '进行中', value: 'in_progress' },
  { label: '已完成', value: 'completed' },
  { label: '已取消', value: 'cancelled' },
])

const kpiStats = computed(() => {
  const items = data.value
  let pendingCount = 0
  let approvedCount = 0
  let exceptionCount = 0

  items.forEach((item) => {
    if (['draft', 'planned', 'pending'].includes(item.status)) {
      pendingCount++
    }
    if (['confirmed', 'received', 'completed', 'accepted', 'active'].includes(item.status)) {
      approvedCount++
    }
    if (['cancelled'].includes(item.status)) {
      exceptionCount++
    }
  })

  return {
    total: total.value,
    pending: pendingCount,
    approved: approvedCount,
    exception: exceptionCount,
  }
})

const kpiCards = computed(() => [
  {
    key: 'total',
    label: '记录总数',
    value: kpiStats.value.total,
    color: 'var(--color-primary)',
  },
  {
    key: 'pending',
    label: '待提交/处理',
    value: kpiStats.value.pending,
    color: 'var(--color-warning)',
  },
  {
    key: 'approved',
    label: '已审核完成',
    value: kpiStats.value.approved,
    color: 'var(--color-success)',
  },
  {
    key: 'exception',
    label: '异常/取消',
    value: kpiStats.value.exception,
    color: 'var(--color-error)',
  },
])

async function handleDelete(row: FieldRecord) {
  try {
    await deleteFieldRecord(moduleKey.value, row.id)
    message.success('已删除')
    load()
  } catch (e) {
    message.error(e instanceof Error ? e.message : '删除失败')
  }
}

async function handleBatchDelete() {
  await batchDelete(async (id) => {
    await deleteFieldRecord(moduleKey.value, id as string)
  })
  load()
}

function onSearch() {
  handleSearch()
  load()
}

function onReset() {
  handleReset()
  load()
}

const columns = computed<DataTableColumns<FieldRecord>>(() => [
  { type: 'selection' },
  { title: '单号', key: 'doc_no', minWidth: 150 },
  { title: '状态', key: 'status', width: 110, render: (r) => h(NTag, { type: statusType[r.status] ?? 'default', size: 'small', bordered: false }, () => FIELD_STATUS[r.status] ?? r.status) },
  {
    title: '链路',
    key: 'correlation_id',
    width: 130,
    render: (r) => r.correlation_id ? h(LinkageSummaryChip, { correlationId: r.correlation_id }) : h('span', '—'),
  },
  { title: '创建时间', key: 'created_at', width: 160, render: (r) => r.created_at?.slice(0, 19) ?? '-' },
  {
    title: '操作', key: 'actions', width: 240, fixed: 'right',
    render: (row) =>
      h(TableActions, {
        row,
        actions: [
          {
            key: 'detail',
            label: '详情',
            type: 'primary',
            handler: (r: FieldRecord) => router.push({ name: mod.value.detailRoute, params: { id: r.id } }),
          },
          {
            key: 'edit',
            label: '编辑',
            showWhen: (r: FieldRecord) => ['draft', 'planned', 'pending'].includes(r.status),
            handler: (r: FieldRecord) => router.push({ name: mod.value.editRoute, params: { id: r.id } }),
          },
          {
            key: 'delete',
            label: '删除',
            danger: true,
            confirmText: '确认删除该记录？',
            showWhen: (r: FieldRecord) => ['draft', 'planned', 'pending', 'cancelled'].includes(r.status),
            handler: (r: FieldRecord) => handleDelete(r),
          },
        ],
      }),
  },
])

const statusType: Record<string, 'default' | 'info' | 'warning' | 'success' | 'error'> = {
  draft: 'default',
  planned: 'default',
  pending: 'warning',
  in_progress: 'info',
  confirmed: 'success',
  received: 'success',
  completed: 'success',
  passed: 'success',
  accepted: 'success',
  active: 'success',
  cancelled: 'error',
}

useScopeReload(() => { handlePageChange(1); load() }, { immediate: true })

watch(moduleKey, () => {
  handlePageChange(1)
  load()
})

const fieldRecordScrollX = useScrollX(columns as any, { fixedRightPadding: 48 })
</script>

<template>
  <div class="page field-record-list">
    <header class="page-header page-header--top">
      <div>
        <h2>{{ mod.title }}</h2>
        <p class="subtitle">{{ mod.description }}</p>
        <NSpace v-if="capTags.length" class="capability-tags" :size="8">
          <NTag v-for="tag in capTags" :key="tag" :bordered="false">{{ tag }}</NTag>
        </NSpace>
      </div>
      <NSpace class="page-actions" :wrap="true">
        <ImportExportToolbar v-if="cap?.data_io_key" :entity="cap.data_io_key" :label="mod.title" :importable="cap.import" :exportable="cap.export" :export-params="scopeParams" @imported="load" />
        <NButton type="primary" @click="router.push({ name: mod.createRoute })">新建</NButton>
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
        placeholder="搜索单号"
        clearable
        style="flex: 1; min-width: 180px; max-width: 280px"
        @keyup.enter="onSearch"
      />
      <NSelect
        v-model:value="statusFilter"
        :options="statusOptions"
        placeholder="状态筛选"
        clearable
        style="width: 160px"
      />
      <NButton type="primary" @click="onSearch">搜索</NButton>
      <NButton @click="onReset">重置</NButton>
    </div>

    <div v-if="hasSelection" class="batch-toolbar glass-card">
      <span class="batch-info">已选 {{ selectedCount }} 项</span>
      <NPopconfirm @positive-click="handleBatchDelete">
        <template #trigger>
          <NButton type="error" ghost>批量删除</NButton>
        </template>
        确认删除选中的记录？（仅草稿/待处理状态可删除）
      </NPopconfirm>
    </div>

    <div class="glass-card table-wrap table-wrap--auto">
      <EmptyHint v-if="!loading && !data.length" title="暂无记录" :description="`点击右上角新建${mod.title}记录`" action-label="新建" @action="router.push({ name: mod.createRoute })" />
      <NDataTable
        v-else
        :columns="columns"
        :data="data"
        :loading="loading"
        :scroll-x="fieldRecordScrollX"
        striped
        :checked-row-keys="checkedRowKeys"
        :row-props="getRowProps"
        @update:checked-row-keys="handleCheck"
        :row-key="getRowKey"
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
      class="field-record-hover-info"
      @mouseenter="handleCardEnter"
      @mouseleave="handleCardLeave"
    >
      <template #header>
        <span class="hover-info-card__code">{{ hoveredRow?.doc_no }}</span>
        <NTag
          v-if="hoveredRow"
          size="small"
          :bordered="false"
          :type="statusType[hoveredRow.status] ?? 'default'"
        >
          {{ FIELD_STATUS[hoveredRow.status] ?? hoveredRow.status }}
        </NTag>
      </template>
      <div class="hover-info-card__title">{{ mod.title }}</div>
      <div class="hover-info-card__grid" v-if="hoveredRow">
        <div v-if="hoveredRow.project_id">
          <dt>项目</dt>
          <dd :title="String(hoveredRow.project_id)">{{ hoveredRow.project_id }}</dd>
        </div>
        <div v-if="hoveredRow.batch_id">
          <dt>批次</dt>
          <dd :title="String(hoveredRow.batch_id)">{{ hoveredRow.batch_id }}</dd>
        </div>
        <div v-if="(hoveredRow as any).created_by || (hoveredRow as any).creator">
          <dt>记录人</dt>
          <dd>{{ String((hoveredRow as any).created_by ?? (hoveredRow as any).creator ?? '—') }}</dd>
        </div>
        <div>
          <dt>日期</dt>
          <dd>{{ hoveredRow.created_at?.slice(0, 19) ?? '—' }}</dd>
        </div>
        <div v-if="hoveredRow.correlation_id">
          <dt>链路ID</dt>
          <dd class="hover-info-card__code" style="font-size: 12px">{{ hoveredRow.correlation_id }}</dd>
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
.field-record-list {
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
  color: var(--text-secondary);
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
  margin-bottom: 0;
}

.batch-info {
  color: var(--text-secondary);
  font-size: 14px;
}

.filter-bar {
  display: flex;
  flex-wrap: wrap;
  gap: var(--space-sm);
  align-items: center;
  padding: var(--space-sm) var(--space-md);
  margin-bottom: 0;
}

@media (max-width: 768px) {
  .filter-bar {
    flex-direction: column;
    align-items: stretch;
  }

  .filter-bar > * {
    width: 100% !important;
    max-width: none !important;
    min-width: 0 !important;
  }
}
</style>
