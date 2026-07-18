<script setup lang="ts">
import { ref, h } from 'vue'
import { useRouter } from 'vue-router'
import {
  NDataTable, NButton, NInput, NTag, NSpace, NModal, NForm, NFormItem, NInputNumber, NSelect, NPopconfirm,
  useMessage, type DataTableColumns,
} from 'naive-ui'
import { listSuppliers, createSupplier, updateSupplier, deleteSupplier, type Supplier } from '@/api/purchase'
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
} = useHoverInfo<Supplier>({ cardClass: 'supplier-hover-info' })

const showForm = ref(false)
const editingId = ref<string | null>(null)
const form = ref({
  code: '', name: '', contact_name: '', contact_phone: '', contact_email: '', address: '', rating: 4.0, status: 'active',
})

const statusOptions = [
  { label: '启用', value: 'active' },
  { label: '停用', value: 'inactive' },
]

const {
  loading, data, total, page, pageSize,
  checkedRowKeys, hasSelection, selectedCount, searchKeyword,
  load, handlePageChange, handlePageSizeChange, handleSearch,
  handleCheck, getRowKey, batchDelete,
} = useListTable<Supplier>(
  async (params) => {
    const res = await listSuppliers({
      page: params.page as number,
      page_size: params.page_size as number,
      search: (params.keyword as string) || '',
      ...scopeParams.value,
    })
    return { items: res.items, total: res.total }
  },
  { initialPageSize: isMobile.value ? 10 : 20 },
)

const columns: DataTableColumns<Supplier> = [
  { type: 'selection' },
  { title: '编码', key: 'code', width: 100, ellipsis: { tooltip: true } },
  { title: '名称', key: 'name', minWidth: 160, ellipsis: { tooltip: true } },
  { title: '联系人', key: 'contact_name', width: 100 },
  { title: '电话', key: 'contact_phone', width: 120 },
  { title: '评分', key: 'rating', width: 80, render: (row) => row.rating?.toFixed(1) ?? '-' },
  { title: '状态', key: 'status', width: 90, render: (row) => h(NTag, { type: row.status === 'active' ? 'success' : 'default' }, () => (row.status === 'active' ? '启用' : row.status)) },
  {
    title: '操作',
    key: 'actions',
    width: 200,
    render: (row) =>
      h(TableActions, {
        row,
        actions: [
          {
            key: 'detail',
            label: '详情',
            type: 'primary',
            handler: (r: Supplier) => router.push({ name: 'purchase-supplier-detail', params: { id: r.id } }),
          },
          {
            key: 'edit',
            label: '编辑',
            handler: (r: Supplier) => openEdit(r),
          },
          {
            key: 'delete',
            label: '删除',
            danger: true,
            confirmText: '确认删除该供应商？',
            handler: (r: Supplier) => handleDelete(r),
          },
        ],
      }),
  },
]

function openCreate() {
  editingId.value = null
  form.value = { code: '', name: '', contact_name: '', contact_phone: '', contact_email: '', address: '', rating: 4.0, status: 'active' }
  showForm.value = true
}

function openEdit(row: Supplier) {
  editingId.value = row.id
  form.value = {
    code: row.code, name: row.name, contact_name: row.contact_name ?? '', contact_phone: row.contact_phone ?? '',
    contact_email: row.contact_email ?? '', address: row.address ?? '', rating: row.rating ?? 4, status: row.status,
  }
  showForm.value = true
}

async function submitForm() {
  if (!form.value.code || !form.value.name) {
    message.warning('编码和名称必填')
    return
  }
  try {
    if (editingId.value) {
      await updateSupplier(editingId.value, form.value)
      message.success('已更新')
    } else {
      await createSupplier(form.value)
      message.success('已创建')
    }
    showForm.value = false
    load()
  } catch (e) {
    message.error(e instanceof Error ? e.message : '操作失败')
  }
}

async function handleDelete(row: Supplier) {
  try {
    await deleteSupplier(row.id)
    message.success('已删除')
    load()
  } catch (e) {
    message.error(e instanceof Error ? e.message : '删除失败')
  }
}

async function handleBatchDelete() {
  await batchDelete(async (id) => {
    await deleteSupplier(id as string)
  })
  load()
}

function onSearch() {
  handleSearch()
  load()
}

useScopeReload(load, { immediate: true })

const supplierScrollX = useScrollX(columns as any, { fixedRightPadding: 48 })
</script>

<template>
  <div class="page">
    <header class="page-header page-header--top">
      <div>
        <h2>供应商管理</h2>
        <p class="subtitle">维护供应商主数据，供采购单引用</p>
        <div style="margin-top: 8px"><EntityCapabilityTags entity-key="suppliers" /></div>
      </div>
      <NSpace :vertical="isMobile" :size="8" class="page-actions">
        <NButton type="primary" @click="openCreate">新建供应商</NButton>
        <NButton @click="router.push({ name: 'purchase-orders-create' })">新建采购单</NButton>
        <ImportExportToolbar entity="suppliers" label="供应商" @imported="load" />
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
        确认删除选中的供应商？
      </NPopconfirm>
    </div>
    <div class="glass-card table-wrap table-wrap--auto">
      <EmptyHint v-if="!loading && !data.length" title="暂无供应商" description="添加供应商后可创建采购订单" action-label="新建供应商" @action="openCreate" />
      <NDataTable
        v-else
        :columns="columns"
        :data="data"
        :loading="loading"
        :scroll-x="supplierScrollX"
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
      class="supplier-hover-info"
      @mouseenter="handleCardEnter"
      @mouseleave="handleCardLeave"
    >
      <template #header>
        <span class="hover-info-card__code">{{ hoveredRow?.code }}</span>
        <NTag size="small" :bordered="false" :type="hoveredRow?.status === 'active' ? 'success' : 'default'">
          {{ hoveredRow?.status === 'active' ? '启用' : '停用' }}
        </NTag>
      </template>
      <div class="hover-info-card__title">{{ hoveredRow?.name }}</div>
      <div class="hover-info-card__grid" v-if="hoveredRow">
        <div v-if="hoveredRow.contact_name">
          <dt>联系人</dt>
          <dd>{{ hoveredRow.contact_name }}</dd>
        </div>
        <div v-if="hoveredRow.contact_phone">
          <dt>电话</dt>
          <dd>{{ hoveredRow.contact_phone }}</dd>
        </div>
        <div v-if="hoveredRow.contact_email">
          <dt>邮箱</dt>
          <dd>{{ hoveredRow.contact_email }}</dd>
        </div>
        <div v-if="hoveredRow.rating !== undefined && hoveredRow.rating !== null">
          <dt>评分</dt>
          <dd>{{ hoveredRow.rating.toFixed(1) }}</dd>
        </div>
        <div v-if="hoveredRow.address" class="hover-info-card__full">
          <dt>地址</dt>
          <dd :title="hoveredRow.address">{{ hoveredRow.address }}</dd>
        </div>
      </div>
    </HoverInfoCard>

    <NModal v-model:show="showForm" preset="card" :title="editingId ? '编辑供应商' : '新建供应商'" style="max-width: 520px">
      <NForm label-placement="top">
        <NFormItem label="编码"><NInput v-model:value="form.code" :disabled="!!editingId" /></NFormItem>
        <NFormItem label="名称"><NInput v-model:value="form.name" /></NFormItem>
        <NFormItem label="联系人"><NInput v-model:value="form.contact_name" /></NFormItem>
        <NFormItem label="电话"><NInput v-model:value="form.contact_phone" /></NFormItem>
        <NFormItem label="邮箱"><NInput v-model:value="form.contact_email" /></NFormItem>
        <NFormItem label="地址"><NInput v-model:value="form.address" type="textarea" :rows="2" /></NFormItem>
        <NFormItem label="评分"><NInputNumber v-model:value="form.rating" :min="0" :max="5" :step="0.1" style="width: 100%" /></NFormItem>
        <NFormItem label="状态"><NSelect v-model:value="form.status" :options="statusOptions" /></NFormItem>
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
