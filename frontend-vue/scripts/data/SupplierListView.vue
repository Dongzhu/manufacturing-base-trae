<script setup lang="ts">
import { ref, onMounted, h } from 'vue'
import { useRouter } from 'vue-router'
import {
  NDataTable, NButton, NInput, NTag, NSpace, NModal, NForm, NFormItem, NInputNumber, NSelect, NPopconfirm,
  useMessage, type DataTableColumns,
} from 'naive-ui'
import { listSuppliers, createSupplier, updateSupplier, deleteSupplier, type Supplier } from '@/api/purchase'
import ImportExportToolbar from '@/components/ImportExportToolbar.vue'
import EntityCapabilityTags from '@/components/EntityCapabilityTags.vue'
import EmptyHint from '@/components/EmptyHint.vue'
import { useBreakpoints } from '@/composables/useBreakpoints'

const router = useRouter()
const message = useMessage()
const { isMobile } = useBreakpoints()

const loading = ref(false)
const search = ref('')
const data = ref<Supplier[]>([])
const total = ref(0)
const page = ref(1)
const pageSize = ref(isMobile.value ? 10 : 20)
const showForm = ref(false)
const editingId = ref<string | null>(null)
const form = ref({
  code: '', name: '', contact_name: '', contact_phone: '', contact_email: '', address: '', rating: 4.0, status: 'active',
})

const statusOptions = [
  { label: '启用', value: 'active' },
  { label: '停用', value: 'inactive' },
]

const columns: DataTableColumns<Supplier> = [
  { title: '编码', key: 'code', width: 100, ellipsis: { tooltip: true } },
  { title: '名称', key: 'name', minWidth: 160, ellipsis: { tooltip: true } },
  { title: '联系人', key: 'contact_name', width: 100 },
  { title: '电话', key: 'contact_phone', width: 120 },
  { title: '评分', key: 'rating', width: 80, render: (row) => row.rating?.toFixed(1) ?? '-' },
  { title: '状态', key: 'status', width: 90, render: (row) => h(NTag, { type: row.status === 'active' ? 'success' : 'default' }, () => (row.status === 'active' ? '启用' : row.status)) },
  {
    title: '操作',
    key: 'actions',
    width: 140,
    render: (row) =>
      h(NSpace, { size: 4 }, () => [
        h(NButton, { quaternary: true, type: 'primary', onClick: () => openEdit(row) }, () => '编辑'),
        h(NPopconfirm, { onPositiveClick: () => handleDelete(row) }, {
          trigger: () => h(NButton, { quaternary: true, type: 'error' }, () => '删除'),
          default: () => '确认删除该供应商？',
        }),
      ]),
  },
]

async function load() {
  loading.value = true
  try {
    const res = await listSuppliers({ page: page.value, page_size: pageSize.value, search: search.value })
    data.value = res.data.items
    total.value = res.data.total
  } catch (e) {
    message.error(e instanceof Error ? e.message : '加载失败')
  } finally {
    loading.value = false
  }
}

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

onMounted(load)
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
      <NInput v-model:value="search" placeholder="搜索编码/名称" clearable style="flex: 1; max-width: 320px" @keyup.enter="load" />
      <NButton type="primary" @click="load">搜索</NButton>
    </div>
    <div class="glass-card table-wrap">
      <EmptyHint v-if="!loading && !data.length" title="暂无供应商" description="添加供应商后可创建采购订单" action-label="新建供应商" @action="openCreate" />
      <NDataTable
        v-else
        :columns="columns"
        :data="data"
        :loading="loading"
        :scroll-x="760"
        :pagination="{ page, pageSize, itemCount: total, showSizePicker: !isMobile, onUpdatePage: (p: number) => { page = p; load() }, onUpdatePageSize: (s: number) => { pageSize = s; page = 1; load() } }"
        striped
      />
    </div>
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
/* 样式见全局 styles/page.css */
</style>
