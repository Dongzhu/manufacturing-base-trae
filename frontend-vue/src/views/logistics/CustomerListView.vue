<script setup lang="ts">
import { ref, h } from 'vue'
import { useRouter } from 'vue-router'
import {
  NDataTable, NButton, NInput, NSpace, NModal, NForm, NFormItem, NPopconfirm,
  useMessage, type DataTableColumns,
} from 'naive-ui'
import { listCustomers, createCustomer, updateCustomer, deleteCustomer, type Customer } from '@/api/logistics'
import SearchFilterBar from '@/components/SearchFilterBar.vue'
import EntityCapabilityTags from '@/components/EntityCapabilityTags.vue'
import EmptyHint from '@/components/EmptyHint.vue'
import HoverInfoCard from '@/components/HoverInfoCard.vue'
import TableActions from '@/components/TableActions.vue'
import { useBreakpoints } from '@/composables/useBreakpoints'
import { useHoverInfo } from '@/composables/useHoverInfo'
import { useScrollX } from '@/composables/useScrollX'
import { useListTable } from '@/composables/useListTable'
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
} = useHoverInfo<Customer>({ cardClass: 'customer-hover-info' })

const showForm = ref(false)
const editingId = ref<string | null>(null)
const form = ref({
  code: '', name: '', contact_name: '', contact_phone: '', contact_email: '', address: '',
})

const {
  loading, data, total, page, pageSize,
  checkedRowKeys, hasSelection, selectedCount, searchKeyword,
  load, handlePageChange, handlePageSizeChange, handleSearch, handleReset,
  handleCheck, getRowKey, batchDelete,
} = useListTable<Customer>(
  async (params) => {
    return await listCustomers({
      page: params.page as number,
      page_size: params.page_size as number,
      keyword: params.keyword as string,
      ...scopeParams.value,
    })
  },
)

const columns: DataTableColumns<Customer> = [
  { type: 'selection' },
  { title: '编码', key: 'code', width: 120, ellipsis: { tooltip: true } },
  { title: '名称', key: 'name', minWidth: 160, ellipsis: { tooltip: true } },
  { title: '联系人', key: 'contact_name', width: 100, render: (row) => row.contact_name ?? '-' },
  { title: '电话', key: 'contact_phone', width: 130, render: (row) => row.contact_phone ?? '-' },
  { title: '邮箱', key: 'contact_email', width: 180, render: (row) => row.contact_email ?? '-' },
  { title: '地址', key: 'address', minWidth: 200, ellipsis: { tooltip: true }, render: (row) => row.address ?? '-' },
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
            handler: (r: Customer) => router.push({ name: 'logistics-customer-detail', params: { id: r.id } }),
          },
          {
            key: 'edit',
            label: '编辑',
            handler: (r: Customer) => openEdit(r),
          },
          {
            key: 'delete',
            label: '删除',
            danger: true,
            confirmText: '确认删除该客户？',
            handler: (r: Customer) => handleDelete(r),
          },
        ],
      }),
  },
]

function openCreate() {
  editingId.value = null
  form.value = { code: '', name: '', contact_name: '', contact_phone: '', contact_email: '', address: '' }
  showForm.value = true
}

function openEdit(row: Customer) {
  editingId.value = row.id
  form.value = {
    code: row.code ?? '', name: row.name ?? '', contact_name: row.contact_name ?? '',
    contact_phone: row.contact_phone ?? '', contact_email: row.contact_email ?? '', address: row.address ?? '',
  }
  showForm.value = true
}

async function submitForm() {
  if (!form.value.name) {
    message.warning('名称必填')
    return
  }
  try {
    if (editingId.value) {
      await updateCustomer(editingId.value, form.value)
      message.success('已更新')
    } else {
      await createCustomer(form.value)
      message.success('已创建')
    }
    showForm.value = false
    load()
  } catch (e) {
    message.error(e instanceof Error ? e.message : '操作失败')
  }
}

async function handleDelete(row: Customer) {
  try {
    await deleteCustomer(row.id)
    message.success('已删除')
    load()
  } catch (e) {
    message.error(e instanceof Error ? e.message : '删除失败')
  }
}

async function handleBatchDelete() {
  await batchDelete(async (id) => {
    await deleteCustomer(id as string)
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

useScopeReload(load, { immediate: true })
const scrollX = useScrollX(columns)
</script>

<template>
  <div class="page">
    <header class="page-header page-header--top">
      <div>
        <h2>客户管理</h2>
        <p class="subtitle">维护客户主数据，供销售订单引用</p>
        <div style="margin-top: 8px"><EntityCapabilityTags entity-key="customers" /></div>
      </div>
      <NSpace :vertical="isMobile" :size="8" class="page-actions">
        <NButton type="primary" @click="openCreate">新建客户</NButton>
        <NButton @click="router.push({ name: 'sales-orders-create' })">新建销售订单</NButton>
      </NSpace>
    </header>
    <SearchFilterBar :fields="[]" v-model:search="searchKeyword" @search="onSearch" @reset="onReset" />

    <div v-if="hasSelection" class="batch-toolbar glass-card">
      <span class="batch-info">已选 {{ selectedCount }} 项</span>
      <NPopconfirm @positive-click="handleBatchDelete">
        <template #trigger>
          <NButton type="error" ghost>批量删除</NButton>
        </template>
        确认删除选中的客户？
      </NPopconfirm>
    </div>

    <div class="glass-card table-wrap table-wrap--auto">
      <EmptyHint v-if="!loading && !data.length" title="暂无客户" description="添加客户后可创建销售订单" action-label="新建客户" @action="openCreate" />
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
          showSizePicker: true,
          pageSizes: [10, 20, 50, 100],
          onUpdatePage: (p: number) => { handlePageChange(p); load() },
          onUpdatePageSize: (s: number) => { handlePageSizeChange(s); load() },
        }"
      />
    </div>

    <HoverInfoCard
      :visible="hoverCardVisible && !!hoveredRow"
      :style="hoverCardStyle"
      class="customer-hover-info"
      @mouseenter="handleCardEnter"
      @mouseleave="handleCardLeave"
    >
      <template #header>
        <span class="hover-info-card__code">{{ hoveredRow?.code }}</span>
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
        <div v-if="hoveredRow.address" class="hover-info-card__full">
          <dt>地址</dt>
          <dd :title="hoveredRow.address">{{ hoveredRow.address }}</dd>
        </div>
      </div>
    </HoverInfoCard>

    <NModal v-model:show="showForm" preset="card" :title="editingId ? '编辑客户' : '新建客户'" style="max-width: 520px">
      <NForm label-placement="top">
        <NFormItem label="编码"><NInput v-model:value="form.code" :disabled="!!editingId" /></NFormItem>
        <NFormItem label="名称"><NInput v-model:value="form.name" /></NFormItem>
        <NFormItem label="联系人"><NInput v-model:value="form.contact_name" /></NFormItem>
        <NFormItem label="电话"><NInput v-model:value="form.contact_phone" /></NFormItem>
        <NFormItem label="邮箱"><NInput v-model:value="form.contact_email" /></NFormItem>
        <NFormItem label="地址"><NInput v-model:value="form.address" type="textarea" :rows="2" /></NFormItem>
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
