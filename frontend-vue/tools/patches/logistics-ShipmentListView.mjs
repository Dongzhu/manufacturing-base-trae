export default `<script setup lang="ts">
import { ref, onMounted, h } from 'vue'
import { useRouter } from 'vue-router'
import { NDataTable, NButton, NTag, NSpace, NPopconfirm, useMessage, type DataTableColumns } from 'naive-ui'
import { listShipments, deleteShipment, SHIPMENT_STATUS, type Shipment } from '@/api/logistics'
import ImportExportToolbar from '@/components/ImportExportToolbar.vue'
import EntityCapabilityTags from '@/components/EntityCapabilityTags.vue'
import EmptyHint from '@/components/EmptyHint.vue'

const router = useRouter()
const message = useMessage()
const loading = ref(false)
const data = ref<Shipment[]>([])
const total = ref(0)
const page = ref(1)

async function handleDelete(row: Shipment) {
  try {
    await deleteShipment(row.id)
    message.success('已删除')
    load()
  } catch (e) {
    message.error(e instanceof Error ? e.message : '删除失败')
  }
}

const columns: DataTableColumns<Shipment> = [
  { title: '发货单号', key: 'shipment_no', minWidth: 130 },
  { title: '承运商', key: 'carrier', width: 100 },
  { title: '运单号', key: 'tracking_no', width: 120 },
  { title: '状态', key: 'status', width: 90, render: (r) => h(NTag, {}, () => SHIPMENT_STATUS[r.status] ?? r.status) },
  {
    title: '操作', key: 'actions', width: 160,
    render: (r) => h(NSpace, { size: 4 }, () => [
      h(NButton, { quaternary: true, type: 'primary', onClick: () => router.push({ name: 'shipment-detail', params: { id: r.id } }) }, () => '详情'),
      r.status === 'created' ? h(NPopconfirm, { onPositiveClick: () => handleDelete(r) }, { trigger: () => h(NButton, { quaternary: true, type: 'error' }, () => '删除'), default: () => '确认删除？' }) : null,
    ]),
  },
]

async function load() {
  loading.value = true
  try {
    const res = await listShipments({ page: page.value })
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
        <h2>物流发货</h2>
        <p class="subtitle">承运商运单、在途轨迹与客户签收</p>
        <EntityCapabilityTags entity-key="shipments" style="margin-top: 8px" />
      </div>
      <NSpace class="page-actions">
        <ImportExportToolbar entity="shipments" label="发货单" :importable="false" @imported="load" />
        <NButton type="primary" @click="router.push({ name: 'shipment-create' })">新建发货单</NButton>
      </NSpace>
    </header>
    <div class="glass-card table-wrap">
      <EmptyHint v-if="!loading && !data.length" title="暂无发货单" description="创建发货单后将在此展示" action-label="新建发货单" @action="router.push({ name: 'shipment-create' })" />
      <NDataTable v-else :columns="columns" :data="data" :loading="loading" :scroll-x="560" striped :pagination="{ page, itemCount: total, onUpdatePage: (p: number) => { page = p; load() } }" />
    </div>
  </div>
</template>

<style scoped>
/* 布局样式见 styles/page.css */
</style>
`
