<script setup lang="ts">
import { ref, h } from 'vue'
import { useRouter } from 'vue-router'
import { NDataTable, NButton, NTag, NSpace, NInput, useMessage, type DataTableColumns } from 'naive-ui'
import { listProducts, listBOMs, deleteBOM, type BOM, type Product } from '@/api/production'
import ImportExportToolbar from '@/components/ImportExportToolbar.vue'
import EmptyHint from '@/components/EmptyHint.vue'
import TableActions from '@/components/TableActions.vue'
import HoverInfoCard from '@/components/HoverInfoCard.vue'
import type { TableActionConfig } from '@/components/types/componentTypes'
import { useBreakpoints } from '@/composables/useBreakpoints'
import { useListTable } from '@/composables/useListTable'
import { useScrollX } from '@/composables/useScrollX'
import { useHoverInfo } from '@/composables/useHoverInfo'
import { useWorkScope, useScopeReload } from '@/composables/useWorkScope'
import { createDataColumn, createActionColumn } from '@/composables/useTableConfig'

type BomRow = BOM & { product_name?: string; item_count?: number }

const router = useRouter()
const message = useMessage()
const { isMobile } = useBreakpoints()
const { scopeParams, isScoped, label: scopeLabel } = useWorkScope()

const {
  hoveredItem: hoveredRow,
  cardStyle: hoverCardStyle,
  isVisible: hoverCardVisible,
  getRowProps,
  handleCardEnter,
  handleCardLeave,
} = useHoverInfo<BomRow>({ cardClass: 'bom-list-hover-info' })

const products = ref<Product[]>([])

const {
  loading,
  data: boms,
  checkedRowKeys,
  hasSelection,
  selectedCount,
  searchKeyword,
  load,
  handleCheck,
  getRowKey,
  clearSelection,
  batchDelete,
} = useListTable<BomRow>(async (params) => {
  // 先获取产品列表
  const prodRes = await listProducts({ page: 1, page_size: 200, ...scopeParams.value })
  products.value = prodRes.items
  const allBoms: BomRow[] = []
  for (const p of products.value) {
    const bomRes = await listBOMs(p.id, { ...scopeParams.value })
    for (const b of bomRes) {
      allBoms.push({ ...b, product_name: p.name, item_count: b.items?.length ?? 0 })
    }
  }
  // 客户端搜索过滤
  const keyword = (params.keyword as string)?.trim().toLowerCase()
  const filtered = keyword
    ? allBoms.filter(b =>
        (b.product_name ?? '').toLowerCase().includes(keyword) ||
        (b.version ?? '').toLowerCase().includes(keyword),
      )
    : allBoms
  return { items: filtered, total: filtered.length }
}, { initialPageSize: 9999 })

// 操作列配置
const actions: TableActionConfig<BomRow>[] = [
  {
    key: 'detail',
    label: '详情',
    type: 'primary',
    handler: (row) => router.push({ name: 'production-bom-detail', params: { id: row.id } }),
  },
  {
    key: 'delete',
    label: '删除',
    danger: true,
    confirmText: '确认删除该BOM？',
    handler: (row) => handleDelete(row),
  },
]

const columns: DataTableColumns<BomRow> = [
  { type: 'selection' },
  createDataColumn<BomRow>('name', '名称', {
    minWidth: 140,
    render: (row) => row.product_name ?? row.product_id,
  }),
  createDataColumn<BomRow>('version', '版本', { width: 100 }),
  {
    title: '状态',
    key: 'is_active',
    width: 100,
    render: (row) => h(NTag, { type: row.is_active ? 'success' : 'default' }, () => row.is_active ? '启用' : '停用'),
  },
  createDataColumn<BomRow>('item_count', '物料数', {
    width: 90,
    render: (row) => row.items?.length ?? 0,
  }),
  createActionColumn<BomRow>({
    width: 180,
    render: (row) => h(TableActions, { row, actions }),
  }),
]

async function handleDelete(row: BomRow) {
  try {
    await deleteBOM(row.id)
    message.success('已删除')
    clearSelection()
    load()
  } catch (e) {
    message.error(e instanceof Error ? e.message : '删除失败')
  }
}

async function handleBatchDelete() {
  const ok = await batchDelete(async (id) => {
    await deleteBOM(id as string)
  })
  if (ok) {
    load()
  }
}

function handleSearch() {
  load()
}

useScopeReload(load, { immediate: true })

const bomScrollX = useScrollX(columns as any, { fixedRightPadding: 48 })
</script>

<template>
  <div class="page">
    <header class="page-header page-header--top">
      <div>
        <h2>BOM管理</h2>
        <p class="subtitle">
          <template v-if="isScoped">当前视图：{{ scopeLabel }} · 仅显示该项目相关的产品与BOM清单</template>
          <template v-else>产品物料清单，定义产品组成结构</template>
        </p>
      </div>
      <NSpace :vertical="isMobile" :size="8" class="page-actions">
        <NButton type="primary" @click="router.push({ name: 'production-products' })">新建BOM</NButton>
        <ImportExportToolbar entity="boms" label="BOM" :importable="false" />
      </NSpace>
    </header>
    <div class="filter-bar glass-card">
      <NInput v-model:value="searchKeyword" placeholder="搜索BOM名称/版本" clearable style="flex: 1; max-width: 320px" @keyup.enter="handleSearch" />
      <NButton type="primary" @click="handleSearch">搜索</NButton>
    </div>
    <div v-if="hasSelection" class="batch-bar glass-card">
      <span class="batch-info">已选 {{ selectedCount }} 项</span>
      <NSpace>
        <NButton type="error" ghost @click="handleBatchDelete">批量删除</NButton>
        <NButton @click="clearSelection">取消选择</NButton>
      </NSpace>
    </div>
    <div class="glass-card table-wrap table-wrap--auto">
      <EmptyHint v-if="!loading && !boms.length" title="暂无BOM" description="创建产品后可为其配置物料清单" />
      <NDataTable
        v-else
        :columns="columns"
        :data="boms"
        :loading="loading"
        :row-key="getRowKey"
        :checked-row-keys="checkedRowKeys"
        :row-props="getRowProps"
        @update:checked-row-keys="handleCheck"
        :scroll-x="bomScrollX"
        striped
      />
    </div>

    <HoverInfoCard
      :visible="hoverCardVisible && !!hoveredRow"
      :style="hoverCardStyle"
      class="bom-list-hover-info"
      @mouseenter="handleCardEnter"
      @mouseleave="handleCardLeave"
    >
      <template #header>
        <span class="hover-info-card__title">{{ hoveredRow?.product_name }}</span>
        <NTag size="small" :type="hoveredRow?.is_active ? 'success' : 'default'" :bordered="false">
          {{ hoveredRow?.is_active ? '启用' : '停用' }}
        </NTag>
      </template>
      <div class="hover-info-card__grid" v-if="hoveredRow">
        <div>
          <dt>版本</dt>
          <dd>{{ hoveredRow.version }}</dd>
        </div>
        <div>
          <dt>物料数</dt>
          <dd>{{ hoveredRow.items?.length ?? 0 }}</dd>
        </div>
        <div v-if="hoveredRow.remark">
          <dt>备注</dt>
          <dd :title="hoveredRow.remark">{{ hoveredRow.remark }}</dd>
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
}
.batch-info {
  font-size: 14px;
  color: var(--text-color-2);
}
</style>
