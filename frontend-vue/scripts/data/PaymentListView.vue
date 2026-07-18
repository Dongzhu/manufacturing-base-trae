<script setup lang="ts">
import { ref, onMounted, h } from 'vue'
import { useRouter } from 'vue-router'
import { NDataTable, NButton, NSpace, useMessage, type DataTableColumns } from 'naive-ui'
import { listPayments, type Payment } from '@/api/finance'
import EntityCapabilityTags from '@/components/EntityCapabilityTags.vue'
import ImportExportToolbar from '@/components/ImportExportToolbar.vue'
import EmptyHint from '@/components/EmptyHint.vue'

const router = useRouter()
const message = useMessage()
const loading = ref(false)
const data = ref<Payment[]>([])
const total = ref(0)
const page = ref(1)

const columns: DataTableColumns<Payment> = [
  { title: '收款单号', key: 'payment_no', minWidth: 140 },
  { title: '发票 ID', key: 'invoice_id', minWidth: 120, ellipsis: { tooltip: true } },
  { title: '金额', key: 'amount', width: 120, render: (r) => `¥${r.amount.toFixed(2)}` },
  { title: '方式', key: 'payment_method', width: 100 },
  { title: '收款时间', key: 'paid_at', width: 160, render: (r) => r.paid_at?.slice(0, 19) ?? '-' },
  {
    title: '操作',
    key: 'actions',
    width: 100,
    render: (r) =>
      h(NButton, { quaternary: true, onClick: () => router.push({ name: 'finance-invoice-detail', params: { id: r.invoice_id } }) }, () => '查看发票'),
  },
]

async function load() {
  loading.value = true
  try {
    const res = await listPayments({ page: page.value })
    data.value = res.data.items
    total.value = res.data.total
  } catch (e) {
    message.error(e instanceof Error ? e.message : '加载失败')
  } finally {
    loading.value = false
  }
}

onMounted(load)
</script>

<template>
  <div class="page">
    <header class="page-header page-header--top">
      <div>
        <h2>收款记录</h2>
        <p class="subtitle">发票收款流水与关联追溯</p>
        <div style="margin-top: 8px"><EntityCapabilityTags entity-key="payments" /></div>
      </div>
      <NSpace class="page-actions">
        <ImportExportToolbar entity="payments" label="收款" :importable="false" />
        <NButton @click="router.push({ name: 'finance-invoices' })">发票列表</NButton>
      </NSpace>
    </header>
    <div class="glass-card table-wrap">
      <EmptyHint v-if="!loading && !data.length" title="暂无收款记录" description="发票发送并登记收款后将在此展示" />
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
  </div>
</template>

<style scoped>
/* 布局样式见 styles/page.css */
</style>
