<script setup lang="ts">
import { ref, h, computed } from 'vue'
import { useRouter } from 'vue-router'
import {
  NDataTable, NButton, NSpace, NInput, NModal, NForm, NFormItem, NTag, useMessage, type DataTableColumns,
} from 'naive-ui'
import { listProducts, createProduct, updateProduct, deleteProduct, type Product } from '@/api/production'
import EntityCapabilityTags from '@/components/EntityCapabilityTags.vue'
import EmptyHint from '@/components/EmptyHint.vue'
import TableActions from '@/components/TableActions.vue'
import HoverInfoCard from '@/components/HoverInfoCard.vue'
import type { TableActionConfig } from '@/components/types/componentTypes'
import { formatUnit } from '@/config/displayLabels'
import { useEntityPermission } from '@/composables/useEntityPermission'
import { useListTable } from '@/composables/useListTable'
import { useHoverInfo } from '@/composables/useHoverInfo'
import { useWorkScope, useScopeReload } from '@/composables/useWorkScope'
import { useScrollX } from '@/composables/useScrollX'
import { createDataColumn, createActionColumn } from '@/composables/useTableConfig'

const router = useRouter()
const message = useMessage()
const { canEditCapability } = useEntityPermission()
const { scopeParams } = useWorkScope()

const {
  hoveredItem: hoveredRow,
  cardStyle: hoverCardStyle,
  isVisible: hoverCardVisible,
  getRowProps,
  handleCardEnter,
  handleCardLeave,
} = useHoverInfo<Product>({ cardClass: 'product-hover-info' })

const showForm = ref(false)
const editingId = ref<string | null>(null)
const form = ref({ code: '', name: '', spec: '', unit: '件', category: '' })

const canEdit = computed(() => canEditCapability('products'))

const {
  loading,
  data,
  total,
  page,
  checkedRowKeys,
  hasSelection,
  selectedCount,
  searchKeyword,
  load,
  handlePageChange,
  handleCheck,
  getRowKey,
  clearSelection,
  batchDelete,
} = useListTable<Product>(async (params) => {
  const res = await listProducts({
    page: params.page as number,
    page_size: params.page_size as number,
    search: (params.keyword as string) || undefined,
    ...scopeParams.value,
  })
  return { items: res.items, total: res.total }
})

// 操作列配置
const actions = computed<TableActionConfig<Product>[]>(() => [
  {
    key: 'detail',
    label: '详情',
    type: 'primary',
    handler: (row) => router.push({ name: 'production-product-detail', params: { id: row.id } }),
  },
  {
    key: 'bom',
    label: 'BOM',
    type: 'default',
    handler: (row) => router.push({ name: 'production-boms', query: { product_id: row.id } }),
  },
  {
    key: 'edit',
    label: '编辑',
    type: 'default',
    handler: (row) => openEdit(row),
    showWhen: () => canEdit.value,
  },
  {
    key: 'delete',
    label: '删除',
    danger: true,
    confirmText: '确认删除该产品？若已被工单或 BOM 引用将无法删除。',
    handler: (row) => handleDelete(row),
    showWhen: () => canEdit.value,
  },
])

const columns = computed<DataTableColumns<Product>>(() => [
  { type: 'selection' },
  createDataColumn<Product>('code', '编码', { width: 120 }),
  createDataColumn<Product>('name', '名称', { minWidth: 160 }),
  createDataColumn<Product>('spec', '规格', { minWidth: 120 }),
  createDataColumn<Product>('unit', '单位', { width: 70, render: (r) => formatUnit(r.unit) }),
  createDataColumn<Product>('category', '分类', { width: 100 }),
  createActionColumn<Product>({
    width: canEdit.value ? 280 : 200,
    render: (row) => h(TableActions, { row, actions: actions.value }),
  }),
])

function openCreate() {
  editingId.value = null
  form.value = { code: '', name: '', spec: '', unit: '件', category: '' }
  showForm.value = true
}

function openEdit(row: Product) {
  editingId.value = row.id
  form.value = { code: row.code, name: row.name, spec: row.spec ?? '', unit: row.unit, category: row.category ?? '' }
  showForm.value = true
}

async function submitForm() {
  if (!form.value.code || !form.value.name) {
    message.warning('编码和名称必填')
    return
  }
  try {
    if (editingId.value) {
      await updateProduct(editingId.value, form.value)
      message.success('已更新')
    } else {
      await createProduct(form.value)
      message.success('已创建')
    }
    showForm.value = false
    load()
  } catch (e) {
    message.error(e instanceof Error ? e.message : '保存失败')
  }
}

async function handleDelete(row: Product) {
  try {
    await deleteProduct(row.id)
    message.success('已删除')
    clearSelection()
    load()
  } catch (e) {
    message.error(e instanceof Error ? e.message : '删除失败')
  }
}

async function handleBatchDelete() {
  const ok = await batchDelete(async (id) => {
    await deleteProduct(id as string)
  })
  if (ok) {
    load()
  }
}

function handleSearch() {
  page.value = 1
  load()
}

function handlePageChangeAndReload(p: number) {
  handlePageChange(p)
  load()
}

useScopeReload(load, { immediate: true })

const productScrollX = useScrollX(columns as any, { fixedRightPadding: 48, maxWidth: 1200 })
</script>

<template>
  <div class="page">
    <header class="page-header page-header--top">
      <div>
        <h2>产品主数据</h2>
        <p class="subtitle">查看产品档案、BOM 组成及反向业务引用</p>
        <EntityCapabilityTags entity-key="products" />
      </div>
      <NSpace v-if="canEdit" size="small">
        <NButton type="primary" @click="openCreate">新建产品</NButton>
      </NSpace>
    </header>

    <div class="filter-bar glass-card">
      <NInput v-model:value="searchKeyword" placeholder="搜索产品编码/名称" clearable style="flex: 1; max-width: 320px" @keyup.enter="handleSearch" />
      <NButton type="primary" @click="handleSearch">搜索</NButton>
    </div>

    <div v-if="hasSelection" class="batch-bar glass-card">
      <span class="batch-info">已选 {{ selectedCount }} 项</span>
      <NSpace>
        <NButton type="error" ghost @click="handleBatchDelete">批量删除</NButton>
        <NButton @click="clearSelection">取消选择</NButton>
      </NSpace>
    </div>

    <div class="glass-card mt-section">
      <div class="table-wrap table-wrap--auto">
        <NDataTable
          :columns="columns"
          :data="data"
          :loading="loading"
          :row-key="getRowKey"
          :checked-row-keys="checkedRowKeys"
          :row-props="getRowProps"
          @update:checked-row-keys="handleCheck"
          :remote="true"
          :scroll-x="productScrollX"
          :pagination="{ page, pageSize: 20, itemCount: total, showSizePicker: false, onChange: handlePageChangeAndReload }"
        />
      </div>
      <EmptyHint v-if="!loading && data.length === 0" />
    </div>

    <HoverInfoCard
      :visible="hoverCardVisible && !!hoveredRow"
      :style="hoverCardStyle"
      class="product-hover-info"
      @mouseenter="handleCardEnter"
      @mouseleave="handleCardLeave"
    >
      <template #header>
        <span class="hover-info-card__code">{{ hoveredRow?.code }}</span>
        <NTag v-if="hoveredRow?.category" size="small" :bordered="false">{{ hoveredRow.category }}</NTag>
      </template>
      <div class="hover-info-card__title">{{ hoveredRow?.name }}</div>
      <div class="hover-info-card__grid" v-if="hoveredRow">
        <div v-if="hoveredRow.spec">
          <dt>规格</dt>
          <dd :title="hoveredRow.spec">{{ hoveredRow.spec }}</dd>
        </div>
        <div>
          <dt>单位</dt>
          <dd>{{ formatUnit(hoveredRow.unit) }}</dd>
        </div>
      </div>
    </HoverInfoCard>

    <NModal v-model:show="showForm" preset="dialog" :title="editingId ? '编辑产品' : '新建产品'" style="width: 480px">
      <NForm label-placement="left" label-width="60">
        <NFormItem label="编码" required>
          <NInput v-model:value="form.code" placeholder="如 CP-001" />
        </NFormItem>
        <NFormItem label="名称" required>
          <NInput v-model:value="form.name" placeholder="产品名称" />
        </NFormItem>
        <NFormItem label="规格">
          <NInput v-model:value="form.spec" placeholder="型号/规格" />
        </NFormItem>
        <NFormItem label="单位">
          <NInput v-model:value="form.unit" placeholder="件" />
        </NFormItem>
        <NFormItem label="分类">
          <NInput v-model:value="form.category" placeholder="产品分类" />
        </NFormItem>
      </NForm>
      <template #action>
        <NSpace>
          <NButton @click="showForm = false">取消</NButton>
          <NButton type="primary" @click="submitForm">保存</NButton>
        </NSpace>
      </template>
    </NModal>
  </div>
</template>

<style scoped>
.batch-bar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 8px 16px;
  margin-top: 12px;
}
.batch-info {
  font-size: 14px;
  color: var(--text-color-2);
}
</style>
