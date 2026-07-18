<script setup lang="ts">
import { ref, h } from 'vue'
import { useRouter } from 'vue-router'
import {
  NDataTable, NButton, NInput, NSpace, NModal, NForm, NFormItem, NPopconfirm, NTag, useMessage, type DataTableColumns,
} from 'naive-ui'
import { formatUnit } from '@/config/displayLabels'
import { listMaterials, createMaterial, updateMaterial, deleteMaterial, type Material } from '@/api/purchase'
import ImportExportToolbar from '@/components/ImportExportToolbar.vue'
import EntityCapabilityTags from '@/components/EntityCapabilityTags.vue'
import EmptyHint from '@/components/EmptyHint.vue'
import TableActions from '@/components/TableActions.vue'
import HoverInfoCard from '@/components/HoverInfoCard.vue'
import { useBreakpoints } from '@/composables/useBreakpoints'
import { useListTable } from '@/composables/useListTable'
import { useHoverInfo } from '@/composables/useHoverInfo'
import { useScrollX } from '@/composables/useScrollX'
import { useWorkScope, useScopeReload } from '@/composables/useWorkScope'

const message = useMessage()
const router = useRouter()
const { isMobile } = useBreakpoints()
const { scopeParams } = useWorkScope()

const {
  hoveredItem: hoveredRow,
  cardStyle: hoverCardStyle,
  isVisible: hoverCardVisible,
  getRowProps,
  handleCardEnter,
  handleCardLeave,
} = useHoverInfo<Material>({ cardClass: 'material-hover-info' })

const showForm = ref(false)
const editingId = ref<string | null>(null)
const form = ref({ code: '', name: '', spec: '', unit: '件', category: '' })

const {
  loading, data, total, page, pageSize,
  checkedRowKeys, hasSelection, selectedCount, searchKeyword,
  load, handlePageChange, handlePageSizeChange, handleSearch,
  handleCheck, getRowKey, batchDelete,
} = useListTable<Material>(
  async (params) => {
    const res = await listMaterials({
      page: params.page as number,
      page_size: params.page_size as number,
      search: (params.keyword as string) || undefined,
      ...scopeParams.value,
    })
    return { items: res.items, total: res.total }
  },
)

const columns: DataTableColumns<Material> = [
  { type: 'selection' },
  { title: '编码', key: 'code', width: 120 },
  { title: '名称', key: 'name', minWidth: 160 },
  { title: '规格', key: 'spec', minWidth: 120 },
  { title: '单位', key: 'unit', width: 70, render: (r) => formatUnit(r.unit) },
  { title: '分类', key: 'category', width: 100 },
  {
    title: '操作',
    key: 'actions',
    width: 180,
    render: (row) =>
      h(TableActions, {
        row,
        actions: [
          {
            key: 'detail',
            label: '详情',
            type: 'primary',
            handler: (r: Material) => router.push({ name: 'purchase-material-detail', params: { id: r.id } }),
          },
          {
            key: 'edit',
            label: '编辑',
            handler: (r: Material) => openEdit(r),
          },
          {
            key: 'delete',
            label: '删除',
            danger: true,
            confirmText: '确认删除该物料？',
            handler: (r: Material) => handleDelete(r),
          },
        ],
      }),
  },
]

function openCreate() {
  editingId.value = null
  form.value = { code: '', name: '', spec: '', unit: '件', category: '' }
  showForm.value = true
}

function openEdit(row: Material) {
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
      await updateMaterial(editingId.value, form.value)
      message.success('已更新')
    } else {
      await createMaterial(form.value)
      message.success('已创建')
    }
    showForm.value = false
    load()
  } catch (e) {
    message.error(e instanceof Error ? e.message : '保存失败')
  }
}

async function handleDelete(row: Material) {
  try {
    await deleteMaterial(row.id)
    message.success('已删除')
    load()
  } catch (e) {
    message.error(e instanceof Error ? e.message : '删除失败')
  }
}

async function handleBatchDelete() {
  await batchDelete(async (id) => {
    await deleteMaterial(id as string)
  })
  load()
}

function onSearch() {
  handleSearch()
  load()
}

useScopeReload(load, { immediate: true })

const materialScrollX = useScrollX(columns as any, { fixedRightPadding: 48 })
</script>

<template>
  <div class="page">
    <header class="page-header page-header--top">
      <div>
        <h2>物料主数据</h2>
        <p class="subtitle">采购、生产、库存共用物料编码 · 支持表格导入导出</p>
        <EntityCapabilityTags entity-key="materials" />
      </div>
      <NSpace :vertical="isMobile" class="page-actions">
        <NButton type="primary" @click="openCreate">新建物料</NButton>
        <ImportExportToolbar entity="materials" label="物料" @imported="load" />
      </NSpace>
    </header>

    <div class="filter-bar glass-card">
      <NInput v-model:value="searchKeyword" placeholder="搜索编码/名称" clearable style="flex: 1; max-width: 320px" @keyup.enter="onSearch" />
      <NButton type="primary" @click="onSearch">搜索</NButton>
    </div>

    <div v-if="hasSelection" class="batch-toolbar glass-card">
      <span class="batch-info">已选 {{ selectedCount }} 项</span>
      <NPopconfirm @positive-click="handleBatchDelete">
        <template #trigger>
          <NButton type="error" ghost>批量删除</NButton>
        </template>
        确认删除选中的物料？
      </NPopconfirm>
    </div>

    <div class="glass-card table-wrap table-wrap--auto">
      <EmptyHint v-if="!loading && !data.length" title="暂无物料" description="新建或导入物料主数据" action-label="新建物料" @action="openCreate" />
      <NDataTable
        v-else
        :columns="columns"
        :data="data"
        :loading="loading"
        :scroll-x="materialScrollX"
        :checked-row-keys="checkedRowKeys"
        :row-props="getRowProps"
        @update:checked-row-keys="handleCheck"
        :row-key="getRowKey"
        striped
        :pagination="{
          page,
          pageSize,
          itemCount: total,
          showSizePicker: !isMobile,
          onUpdatePage: (p: number) => { handlePageChange(p); load() },
          onUpdatePageSize: (s: number) => { handlePageSizeChange(s); load() },
        }"
      />
    </div>

    <HoverInfoCard
      :visible="hoverCardVisible && !!hoveredRow"
      :style="hoverCardStyle"
      class="material-hover-info"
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

    <NModal v-model:show="showForm" preset="card" :title="editingId ? '编辑物料' : '新建物料'" style="max-width: 480px">
      <NForm label-placement="top">
        <NFormItem label="编码"><NInput v-model:value="form.code" :disabled="!!editingId" /></NFormItem>
        <NFormItem label="名称"><NInput v-model:value="form.name" /></NFormItem>
        <NFormItem label="规格"><NInput v-model:value="form.spec" /></NFormItem>
        <NFormItem label="单位"><NInput v-model:value="form.unit" placeholder="如 件、千克" /></NFormItem>
        <NFormItem label="分类"><NInput v-model:value="form.category" /></NFormItem>
      </NForm>
      <template #footer>
        <NButton @click="showForm = false">取消</NButton>
        <NButton type="primary" @click="submitForm">保存</NButton>
      </template>
    </NModal>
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
</style>
