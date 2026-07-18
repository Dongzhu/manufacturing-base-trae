<script setup lang="ts">
import { ref, computed, onMounted, h } from 'vue'
import { NDataTable, NButton, NTag, NSpace, NInput, NPopconfirm, NGrid, NGi, NCard, NStatistic, NSpin, useMessage, type DataTableColumns } from 'naive-ui'
import { listSeals, deleteSeal, SEAL_TYPE_LABELS, type Seal } from '@/api/signature'
import { useBreakpoints } from '@/composables/useBreakpoints'
import PageHeader from '@/components/PageHeader.vue'
import HoverInfoCard from '@/components/HoverInfoCard.vue'
import TableActions from '@/components/TableActions.vue'
import { useListTable } from '@/composables/useListTable'
import { useHoverInfo } from '@/composables/useHoverInfo'
import { useScrollX } from '@/composables/useScrollX'

const message = useMessage()
const { isMobile } = useBreakpoints()

const search = ref('')

const {
  loading, data: seals,
  checkedRowKeys, hasSelection, selectedCount,
  load, handleCheck, getRowKey, batchDelete,
} = useListTable<Seal>(
  async (params) => {
    const res = await listSeals(params.keyword ? { keyword: params.keyword as string } : {})
    const items = Array.isArray(res) ? res : (res ?? [])
    return { items, total: items.length }
  },
)

const stats = computed(() => {
  const total = seals.value.length
  const defaultCount = seals.value.filter(s => s.is_default).length
  const activeCount = seals.value.filter(s => s.is_active).length
  const inactiveCount = total - activeCount
  return { total, defaultCount, activeCount, inactiveCount }
})

const {
  hoveredItem: hoveredRow,
  cardStyle: hoverCardStyle,
  isVisible: hoverCardVisible,
  getRowProps,
  handleCardEnter,
  handleCardLeave,
} = useHoverInfo<Seal>({ cardClass: 'report-seal-hover-info' })

const columns: DataTableColumns<Seal> = [
  { type: 'selection' },
  { title: '印章名称', key: 'seal_name', minWidth: 140 },
  {
    title: '类型',
    key: 'seal_type',
    width: 100,
    render: (row) => h(NTag, { size: 'small' }, () => SEAL_TYPE_LABELS[row.seal_type] ?? row.seal_type),
  },
  {
    title: '默认',
    key: 'is_default',
    width: 80,
    render: (row) => h(NTag, { type: row.is_default ? 'success' : 'default', size: 'small' }, () => row.is_default ? '是' : '否'),
  },
  {
    title: '尺寸',
    key: 'size',
    width: 120,
    render: (row) => `${row.width} x ${row.height}`,
  },
  {
    title: '状态',
    key: 'is_active',
    width: 80,
    render: (row) => h(NTag, { type: row.is_active ? 'success' : 'default', size: 'small' }, () => row.is_active ? '启用' : '停用'),
  },
  {
    title: '操作',
    key: 'actions',
    width: 160,
    render: (row) =>
      h(TableActions, {
        row,
        actions: [
          {
            key: 'detail',
            label: '详情',
            type: 'primary',
            handler: () => message.info('详情功能开发中'),
          },
          {
            key: 'delete',
            label: '删除',
            danger: true,
            confirmText: '确认删除该印章？',
            handler: (r: Seal) => handleDelete(r),
          },
        ],
      }),
  },
]

async function handleDelete(row: Seal) {
  try {
    await deleteSeal(row.id)
    message.success('已删除')
    load()
  } catch (e) {
    message.error(e instanceof Error ? e.message : '删除失败')
  }
}

async function handleBatchDelete() {
  await batchDelete(async (id) => {
    await deleteSeal(id as string)
  }, '已删除选中印章')
  load()
}

function handleSearch() {
  load({ keyword: search.value || undefined })
}

const scrollX = useScrollX(columns as any)

onMounted(load)
</script>

<template>
  <div class="page">
    <PageHeader
      title="报告印章管理"
      subtitle="管理报告中使用的电子印章与签名图章"
    >
      <template #actions>
        <NButton type="primary" @click="message.info('新建印章功能开发中')">
          <template #icon>
            <span>+</span>
          </template>
          新建印章
        </NButton>
      </template>
    </PageHeader>

    <NSpin :show="loading">
      <NGrid :cols="4" :x-gap="12" :y-gap="12" class="dashboard-kpi-grid" responsive="screen" item-responsive>
        <NGi span="4 m:2 l:1">
          <NCard class="kpi-card glass-card" :bordered="false">
            <div class="kpi-title">印章总数</div>
            <div class="kpi-value">{{ stats.total }}</div>
            <div class="kpi-trend">全部电子印章</div>
          </NCard>
        </NGi>
        <NGi span="4 m:2 l:1">
          <NCard class="kpi-card glass-card" :bordered="false">
            <div class="kpi-title">默认印章</div>
            <div class="kpi-value" style="color: var(--color-success)">{{ stats.defaultCount }}</div>
            <div class="kpi-trend">设为默认的印章</div>
          </NCard>
        </NGi>
        <NGi span="4 m:2 l:1">
          <NCard class="kpi-card glass-card" :bordered="false">
            <div class="kpi-title">已启用</div>
            <div class="kpi-value" style="color: var(--color-primary)">{{ stats.activeCount }}</div>
            <div class="kpi-trend">当前可用印章</div>
          </NCard>
        </NGi>
        <NGi span="4 m:2 l:1">
          <NCard class="kpi-card glass-card" :bordered="false">
            <div class="kpi-title">已停用</div>
            <div class="kpi-value" style="color: var(--text-tertiary)">{{ stats.inactiveCount }}</div>
            <div class="kpi-trend">暂时停用印章</div>
          </NCard>
        </NGi>
      </NGrid>

      <NCard class="glass-card mt-section" :bordered="false">
        <template #header>
          <div class="filter-bar-wrapper">
            <NSpace :wrap="isMobile ? true : false" :size="8" align="center" class="filter-bar">
              <NInput v-model:value="search" placeholder="搜索印章名称" clearable style="flex: 1; min-width: 200px; max-width: 320px" @keyup.enter="handleSearch" />
              <NSpace :size="8">
                <NButton type="primary" @click="handleSearch">搜索</NButton>
              </NSpace>
            </NSpace>
          </div>
        </template>
      </NCard>

      <div v-if="hasSelection" class="batch-toolbar">
        <span class="batch-info">已选 {{ selectedCount }} 项</span>
        <NPopconfirm @positive-click="handleBatchDelete">
          <template #trigger>
            <NButton type="error" ghost size="small">批量删除</NButton>
          </template>
          确认删除选中的印章？
        </NPopconfirm>
      </div>

      <NCard class="glass-card table-wrap mt-section" :bordered="false">
        <NDataTable
          :columns="columns"
          :data="seals"
          :loading="loading"
          :scroll-x="scrollX"
          striped
          :checked-row-keys="checkedRowKeys"
          @update:checked-row-keys="handleCheck"
          :row-key="getRowKey"
          :row-props="getRowProps"
          :pagination="false"
        />
      </NCard>
    </NSpin>

    <HoverInfoCard
      :visible="hoverCardVisible && !!hoveredRow"
      :style="hoverCardStyle"
      class="report-seal-hover-info"
      @mouseenter="handleCardEnter"
      @mouseleave="handleCardLeave"
    >
      <template #header>
        <span class="hover-info-card__code">{{ hoveredRow?.seal_name }}</span>
        <NTag size="small" :bordered="false" :type="hoveredRow?.is_default ? 'success' : 'default'">
          {{ hoveredRow?.is_default ? '默认' : '普通' }}
        </NTag>
      </template>
      <div class="hover-info-card__title">{{ SEAL_TYPE_LABELS[hoveredRow?.seal_type as string] ?? hoveredRow?.seal_type }}</div>
      <div class="hover-info-card__grid" v-if="hoveredRow">
        <div>
          <dt>印章类型</dt>
          <dd>{{ SEAL_TYPE_LABELS[hoveredRow.seal_type] ?? hoveredRow.seal_type }}</dd>
        </div>
        <div>
          <dt>尺寸</dt>
          <dd>{{ hoveredRow.width }} x {{ hoveredRow.height }}</dd>
        </div>
        <div>
          <dt>状态</dt>
          <dd>{{ hoveredRow.is_active ? '启用' : '停用' }}</dd>
        </div>
        <div>
          <dt>是否默认</dt>
          <dd>{{ hoveredRow.is_default ? '是' : '否' }}</dd>
        </div>
        <div>
          <dt>透明度</dt>
          <dd>{{ hoveredRow.opacity }}%</dd>
        </div>
        <div>
          <dt>旋转角度</dt>
          <dd>{{ hoveredRow.rotation }}°</dd>
        </div>
        <div v-if="hoveredRow.created_at">
          <dt>创建日期</dt>
          <dd>{{ hoveredRow.created_at }}</dd>
        </div>
        <div v-if="hoveredRow.updated_at">
          <dt>更新日期</dt>
          <dd>{{ hoveredRow.updated_at }}</dd>
        </div>
      </div>
    </HoverInfoCard>
  </div>
</template>

<style scoped>
.kpi-card {
  cursor: default;
  transition: transform 0.2s ease, box-shadow 0.2s ease;
  border-radius: var(--radius-md);
  overflow: hidden;
}

.kpi-card:hover {
  transform: translateY(-2px);
}

.kpi-title {
  font-size: var(--font-size-sm);
  color: var(--text-secondary);
  font-weight: 500;
}

.kpi-value {
  font-size: clamp(24px, 5vw, 32px);
  font-weight: 700;
  margin: 8px 0 4px;
  color: var(--text-primary);
}

.kpi-trend {
  font-size: var(--font-size-sm);
  color: var(--text-tertiary);
}

.filter-bar-wrapper {
  width: 100%;
}

.filter-bar {
  width: 100%;
}

.batch-toolbar {
  display: flex;
  align-items: center;
  gap: var(--space-md);
  padding: var(--space-sm) var(--space-md);
  margin: var(--space-md) 0;
  background: var(--color-primary-light);
  border: 1px solid var(--color-primary);
  border-radius: var(--radius-md);
}

.batch-info {
  color: var(--text-secondary);
  font-size: var(--font-size-sm);
}
</style>
