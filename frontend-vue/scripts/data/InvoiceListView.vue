<script setup lang="ts">
import { ref, onMounted, h } from 'vue'
import { useRouter } from 'vue-router'
import {
  NDataTable, NButton, NTag, NSpace, NPopconfirm, NModal, NForm, NFormItem, NInputNumber, NSelect, useMessage,
  type DataTableColumns,
} from 'naive-ui'
import {
  listInvoices, sendInvoice, recordPayment, deleteInvoice, createInvoice, updateInvoice,
  INVOICE_STATUS, type Invoice,
} from '@/api/finance'
import { listCustomers } from '@/api/logistics'
import EmptyHint from '@/components/EmptyHint.vue'
import EntityCapabilityTags from '@/components/EntityCapabilityTags.vue'
import ImportExportToolbar from '@/components/ImportExportToolbar.vue'
import { useWorkScope, useScopeReload } from '@/composables/useWorkScope'
import { useBreakpoints } from '@/composables/useBreakpoints'

const router = useRouter()
const message = useMessage()
const { isMobile } = useBreakpoints()
const { scopeParams, isScoped } = useWorkScope()

const loading = ref(false)
const data = ref<Invoice[]>([])
const total = ref(0)
const page = ref(1)
const showForm = ref(false)
const editingId = ref<string | null>(null)
const customerOptions = ref<{ label: string; value: string }[]>([])
const form = ref({ customer_id: '', total_amount: 0 })

async function handleDelete(inv: Invoice) {
  try {
    await deleteInvoice(inv.id)
    message.success('已删除')
    load()
  } catch (e) {
    message.error(e instanceof Error ? e.message : '删除失败')
  }
}

const columns: DataTableColumns<Invoice> = [
  {
    title: '发票号',
    key: 'invoice_no',
    minWidth: 140,
    render: (r) =>
      h(NButton, { quaternary: true, type: 'primary', onClick: () => router.push({ name: 'finance-invoice-detail', params: { id: r.id } }) }, () => r.invoice_no),
  },
  { title: '客户', key: 'customer', render: (r) => r.customer?.name ?? '-' },
  { title: '金额', key: 'total_amount', render: (r) => `¥${r.total_amount.toFixed(2)}` },
  {
    title: '状态',
    key: 'status',
    width: 90,
    render: (r) => {
      const s = INVOICE_STATUS[r.status] ?? { label: r.status, type: 'default' as const }
      return h(NTag, { type: s.type }, () => s.label)
    },
  },
  {
    title: '操作',
    key: 'actions',
    width: 280,
    render: (r) =>
      h(NSpace, { size: 4 }, () => [
        r.status === 'draft' ? h(NButton, { quaternary: true, onClick: () => openEdit(r) }, () => '编辑') : null,
        r.status === 'draft' ? h(NButton, { onClick: () => handleSend(r) }, () => '发送') : null,
        r.status === 'sent' ? h(NButton, { type: 'primary', onClick: () => handlePay(r) }, () => '收款') : null,
        r.status === 'draft'
          ? h(NPopconfirm, { onPositiveClick: () => handleDelete(r) }, {
              trigger: () => h(NButton, { quaternary: true, type: 'error' }, () => '删除'),
              default: () => '确认删除？',
            })
          : null,
        h(NButton, { quaternary: true, onClick: () => router.push({ name: 'trace-graph', query: { id: r.correlation_id } }) }, () => '追溯'),
      ]),
  },
]

async function load() {
  loading.value = true
  try {
    const res = await listInvoices({ page: page.value, ...scopeParams.value })
    data.value = res.data.items
    total.value = res.data.total
  } catch (e) {
    message.error(e instanceof Error ? e.message : '加载失败')
  } finally {
    loading.value = false
  }
}

async function loadCustomers() {
  const res = await listCustomers()
  customerOptions.value = res.data.map((c) => ({ label: c.name, value: c.id }))
}

function openCreate() {
  editingId.value = null
  form.value = { customer_id: customerOptions.value[0]?.value ?? '', total_amount: 10000 }
  showForm.value = true
}

function openEdit(inv: Invoice) {
  editingId.value = inv.id
  form.value = {
    customer_id: (inv as Invoice & { customer_id?: string }).customer_id ?? customerOptions.value[0]?.value ?? '',
    total_amount: inv.total_amount,
  }
  showForm.value = true
}

async function submitForm() {
  try {
    if (editingId.value) {
      await updateInvoice(editingId.value, { total_amount: form.value.total_amount })
      message.success('已保存')
    } else {
      await createInvoice({ ...form.value, ...scopeParams.value })
      message.success('发票已创建')
    }
    showForm.value = false
    load()
  } catch (e) {
    message.error(e instanceof Error ? e.message : '保存失败')
  }
}

async function handleSend(inv: Invoice) {
  await sendInvoice(inv.id)
  message.success('发票已发送')
  load()
}

async function handlePay(inv: Invoice) {
  await recordPayment(inv.id, { amount: inv.total_amount })
  message.success('收款已登记')
  load()
}

onMounted(loadCustomers)
useScopeReload(load, { immediate: true })
</script>

<template>
  <div class="page">
    <header class="page-header page-header--top">
      <div>
        <h2>财务发票</h2>
        <p class="subtitle">{{ isScoped ? '当前上下文下的发票' : '签收后自动生成发票，支持手工创建' }}</p>
        <div style="margin-top: 8px">
          <EntityCapabilityTags entity-key="invoices" />
        </div>
      </div>
      <NSpace class="page-actions">
        <ImportExportToolbar entity="invoices" label="发票" :importable="false" @imported="load" />
        <NButton @click="router.push({ name: 'finance-payments' })">收款记录</NButton>
        <NButton quaternary @click="router.push({ name: 'trace-graph' })">追溯图谱</NButton>
        <NButton type="primary" @click="openCreate">新建发票</NButton>
      </NSpace>
    </header>
    <div class="glass-card table-wrap">
      <EmptyHint
        v-if="!loading && !data.length"
        title="暂无发票"
        description="发货签收完成后将自动生成，也可手工创建"
        action-label="新建发票"
        @action="openCreate"
      />
      <NDataTable
        v-else
        :columns="columns"
        :data="data"
        :loading="loading"
        :scroll-x="720"
        striped
        :pagination="{ page, itemCount: total, onUpdatePage: (p: number) => { page = p; load() } }"
      />
    </div>
    <NModal v-model:show="showForm" preset="card" :title="editingId ? '编辑发票' : '新建发票'" :style="{ width: isMobile ? '95%' : '420px' }">
      <NForm label-placement="top">
        <NFormItem v-if="!editingId" label="客户">
          <NSelect v-model:value="form.customer_id" :options="customerOptions" placeholder="选择客户" />
        </NFormItem>
        <NFormItem label="金额">
          <NInputNumber v-model:value="form.total_amount" :min="0" :precision="2" style="width: 100%" />
        </NFormItem>
        <NButton type="primary" block @click="submitForm">保存</NButton>
      </NForm>
    </NModal>
  </div>
</template>
