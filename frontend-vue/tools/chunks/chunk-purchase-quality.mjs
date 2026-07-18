export default {
'purchase/PurchaseOrderListView.vue': `<script setup lang="ts">
import { ref, onMounted, h } from 'vue'
import { useRouter } from 'vue-router'
import { NDataTable, NButton, NSelect, NTag, NSpace, NPopconfirm, useMessage, type DataTableColumns } from 'naive-ui'
import { listOrders, deleteOrder, ORDER_STATUS, type PurchaseOrder } from '@/api/purchase'
import ImportExportToolbar from '@/components/ImportExportToolbar.vue'
import EntityCapabilityTags from '@/components/EntityCapabilityTags.vue'
import EmptyHint from '@/components/EmptyHint.vue'
import { useBreakpoints } from '@/composables/useBreakpoints'
import { useWorkScope } from '@/composables/useWorkScope'
const { scopeParams, isScoped } = useWorkScope(); const router = useRouter(); const message = useMessage(); const { isMobile } = useBreakpoints()
const loading = ref(false); const status = ref<string | null>(null); const data = ref<PurchaseOrder[]>([]); const total = ref(0); const page = ref(1); const pageSize = ref(20)
const statusOptions = Object.entries(ORDER_STATUS).map(([value, { label }]) => ({ value, label }))
async function handleDelete(row: PurchaseOrder) { try { await deleteOrder(row.id); message.success('已删除'); load() } catch (e) { message.error(e instanceof Error ? e.message : '删除失败') } }
const columns: DataTableColumns<PurchaseOrder> = [
  { title: '订单号', key: 'order_no', minWidth: 140 }, { title: '供应商', key: 'supplier', minWidth: 140, render: (row) => row.supplier?.name ?? '-' },
  { title: '状态', key: 'status', width: 100, render: (row) => { const s = ORDER_STATUS[row.status] ?? { label: row.status, type: 'default' as const }; return h(NTag, { type: s.type }, () => s.label) } },
  { title: '金额', key: 'total_amount', width: 110, render: (row) => \`¥\${row.total_amount.toFixed(2)}\` },
  { title: '链路标识', key: 'correlation_id', width: 120, ellipsis: { tooltip: true }, render: (row) => row.correlation_id.slice(0, 8) + '…' },
  { title: '操作', key: 'actions', width: 160, render: (row) => h(NSpace, { size: 4 }, () => [ h(NButton, { quaternary: true, type: 'primary', onClick: () => router.push({ name: 'purchase-order-detail', params: { id: row.id } }) }, () => '详情'), row.status === 'draft' ? h(NPopconfirm, { onPositiveClick: () => handleDelete(row) }, { trigger: () => h(NButton, { quaternary: true, type: 'error' }, () => '删除'), default: () => '确认删除该采购单？' }) : null ]) },
]
async function load() { loading.value = true; try { const res = await listOrders({ page: page.value, page_size: pageSize.value, status: status.value ?? undefined, ...scopeParams.value } as Parameters<typeof listOrders>[0] & Record<string, string>); data.value = res.data.items; total.value = res.data.total } catch (e) { message.error(e instanceof Error ? e.message : '加载失败') } finally { loading.value = false } }
onMounted(load)
</script>
<template>
  <div class="page">
    <header class="page-header page-header--top"><div><h2>采购订单</h2><p class="subtitle">{{ isScoped ? '当前工作上下文内采购单' : '审批、发货、收货全链路状态跟踪' }}</p><div style="margin-top: 8px"><EntityCapabilityTags entity-key="purchase_orders" /></div></div>
      <NSpace :vertical="isMobile" class="page-actions"><NSelect v-model:value="status" :options="statusOptions" placeholder="筛选状态" clearable style="min-width: 140px" @update:value="load" /><ImportExportToolbar entity="purchase_orders" label="采购单" :importable="false" /><NButton type="primary" @click="router.push({ name: 'purchase-orders-create' })">新建采购单</NButton></NSpace>
    </header>
    <div class="glass-card table-wrap"><EmptyHint v-if="!loading && !data.length" title="暂无采购单" description="新建采购单后将在此展示" action-label="新建采购单" @action="router.push({ name: 'purchase-orders-create' })" /><NDataTable v-else :columns="columns" :data="data" :loading="loading" :scroll-x="720" :pagination="{ page, pageSize, itemCount: total, onUpdatePage: (p: number) => { page = p; load() } }" striped /></div>
  </div>
</template>
<style scoped>/* 布局样式见 styles/page.css */</style>`,
'purchase/SupplierListView.vue': `<script setup lang="ts">
import { ref, onMounted, h } from 'vue'
import { useRouter } from 'vue-router'
import { NDataTable, NButton, NInput, NTag, NSpace, useMessage, type DataTableColumns } from 'naive-ui'
import { listSuppliers, type Supplier } from '@/api/purchase'
import ImportExportToolbar from '@/components/ImportExportToolbar.vue'
import EmptyHint from '@/components/EmptyHint.vue'
import { useBreakpoints } from '@/composables/useBreakpoints'
const router = useRouter(); const message = useMessage(); const { isMobile } = useBreakpoints()
const loading = ref(false); const search = ref(''); const data = ref<Supplier[]>([]); const total = ref(0); const page = ref(1); const pageSize = ref(isMobile.value ? 10 : 20)
const columns: DataTableColumns<Supplier> = [
  { title: '编码', key: 'code', width: 100, ellipsis: { tooltip: true } }, { title: '名称', key: 'name', minWidth: 160, ellipsis: { tooltip: true } },
  { title: '联系人', key: 'contact_name', width: 100 }, { title: '电话', key: 'contact_phone', width: 120 },
  { title: '评分', key: 'rating', width: 80, render: (row) => row.rating?.toFixed(1) ?? '-' },
  { title: '状态', key: 'status', width: 90, render: (row) => h(NTag, { type: row.status === 'active' ? 'success' : 'default' }, () => row.status === 'active' ? '启用' : row.status) },
]
async function load() { loading.value = true; try { const res = await listSuppliers({ page: page.value, page_size: pageSize.value, search: search.value }); data.value = res.data.items; total.value = res.data.total } catch (e) { message.error(e instanceof Error ? e.message : '加载失败') } finally { loading.value = false } }
onMounted(load)
</script>
<template>
  <div class="page">
    <header class="page-header page-header--top"><div><h2>供应商管理</h2><p class="subtitle">维护供方档案、评分与准入状态</p></div><NSpace :vertical="isMobile" :size="8" class="page-actions"><NButton type="primary" @click="router.push({ name: 'purchase-orders-create' })">新建采购单</NButton><ImportExportToolbar entity="suppliers" label="供应商" @imported="load" /></NSpace></header>
    <div class="filter-bar glass-card"><NInput v-model:value="search" placeholder="搜索名称/编码" clearable style="flex: 1; max-width: 320px" @keyup.enter="load" /><NButton type="primary" @click="load">搜索</NButton></div>
    <div class="glass-card table-wrap"><EmptyHint v-if="!loading && !data.length" title="暂无供应商" description="导入或维护供方档案后可关联采购" /><NDataTable v-else :columns="columns" :data="data" :loading="loading" :scroll-x="isMobile ? 600 : undefined" :pagination="{ page, pageSize, itemCount: total, showSizePicker: !isMobile, onUpdatePage: (p: number) => { page = p; load() }, onUpdatePageSize: (s: number) => { pageSize = s; page = 1; load() } }" striped /></div>
  </div>
</template>
<style scoped>/* 布局样式见 styles/page.css */</style>`,
'quality/InspectionListView.vue': `<script setup lang="ts">
import { ref, onMounted, h } from 'vue'
import { useRouter } from 'vue-router'
import { NDataTable, NButton, NModal, NForm, NFormItem, NSelect, NTag, NSpace, NPopconfirm, useMessage, type DataTableColumns } from 'naive-ui'
import { listInspections, listTemplates, createInspection, deleteInspection, parseSchema, INSPECTION_RESULT, type QualityInspection } from '@/api/quality'
import ImportExportToolbar from '@/components/ImportExportToolbar.vue'
import DynamicSchemaForm from '@/components/DynamicSchemaForm.vue'
import EmptyHint from '@/components/EmptyHint.vue'
import { useBreakpoints } from '@/composables/useBreakpoints'
const router = useRouter(); const message = useMessage(); const { isMobile } = useBreakpoints()
const loading = ref(false); const data = ref<QualityInspection[]>([]); const total = ref(0); const page = ref(1); const showCreate = ref(false)
const templates = ref<{ label: string; value: string }[]>([]); const selectedTemplate = ref<string | null>(null); const measurements = ref<Record<string, unknown>>({})
const form = ref({ inspection_type: 'IQC', source_type: 'manual', source_id: '00000000-0000-0000-0000-000000000099' })
const activeSchema = ref<{ fields?: Array<{ key: string; type: string; label?: string; required?: boolean; min?: number; max?: number }> } | null>(null)
async function handleDelete(row: QualityInspection) { try { await deleteInspection(row.id); message.success('已删除'); load() } catch (e) { message.error(e instanceof Error ? e.message : '删除失败') } }
const columns: DataTableColumns<QualityInspection> = [
  { title: '检验单号', key: 'inspection_no', minWidth: 140 }, { title: '类型', key: 'inspection_type', width: 80 },
  { title: '结果', key: 'result', width: 90, render: (r) => { const s = INSPECTION_RESULT[r.result] ?? { label: r.result, type: 'default' as const }; return h(NTag, { type: s.type }, () => s.label) } },
  { title: '缺陷数', key: 'defect_count', width: 80 }, { title: '报告', key: 'report_generated', width: 70, render: (r) => (r.report_generated ? '已生成' : '—') },
  { title: '检验时间', key: 'inspection_date', width: 160, render: (r) => r.inspection_date?.slice(0, 19) },
  { title: '操作', key: 'actions', width: 160, render: (r) => h(NSpace, { size: 4 }, () => [ h(NButton, { quaternary: true, type: 'primary', onClick: () => router.push({ name: 'inspection-detail', params: { id: r.id } }) }, () => r.result === 'pending' ? '检验' : '详情'), r.result === 'pending' ? h(NPopconfirm, { onPositiveClick: () => handleDelete(r) }, { trigger: () => h(NButton, { quaternary: true, type: 'error' }, () => '删除'), default: () => '确认删除？' }) : null ]) },
]
async function load() { loading.value = true; try { const res = await listInspections({ page: page.value }); data.value = res.data.items; total.value = res.data.total } catch (e) { message.error(e instanceof Error ? e.message : '加载失败') } finally { loading.value = false } }
async function openCreate() { const res = await listTemplates('IQC'); templates.value = res.data.map((t) => ({ label: t.template_name, value: t.id })); if (templates.value.length) { selectedTemplate.value = templates.value[0].value; activeSchema.value = parseSchema(res.data[0]) }; measurements.value = {}; showCreate.value = true }
async function onTemplateChange(id: string) { const res = await listTemplates('IQC'); activeSchema.value = parseSchema(res.data.find((t) => t.id === id)); measurements.value = {} }
async function submit() { try { await createInspection({ template_id: selectedTemplate.value ?? undefined, inspection_type: form.value.inspection_type, source_type: form.value.source_type, source_id: form.value.source_id, measurements: measurements.value }); message.success('检验记录已创建'); showCreate.value = false; load() } catch (e) { message.error(e instanceof Error ? e.message : '创建失败') } }
onMounted(load)
</script>
<template>
  <div class="page">
    <header class="page-header page-header--top"><div><h2>质量检验</h2><p class="subtitle">IQC/IPQC 检验记录、模板驱动与报告生成</p></div><NSpace class="page-actions"><ImportExportToolbar entity="quality_inspections" label="检验单" @imported="load" /><NButton quaternary @click="router.push({ name: 'quality-templates' })">模板管理</NButton><NButton type="primary" @click="openCreate">新建检验</NButton></NSpace></header>
    <div class="glass-card table-wrap"><EmptyHint v-if="!loading && !data.length" title="暂无检验记录" description="新建检验后将在此展示" /><NDataTable v-else :columns="columns" :data="data" :loading="loading" :scroll-x="680" striped :pagination="{ page, itemCount: total, onUpdatePage: (p: number) => { page = p; load() } }" /></div>
    <NModal v-model:show="showCreate" preset="card" title="新建检验" :style="{ width: isMobile ? '95%' : '520px' }"><NForm label-placement="top"><NFormItem label="模板"><NSelect v-model:value="selectedTemplate" :options="templates" @update:value="onTemplateChange" /></NFormItem><DynamicSchemaForm v-if="activeSchema" :schema="activeSchema" v-model="measurements" /><NButton type="primary" block style="margin-top: 12px" @click="submit">提交检验</NButton></NForm></NModal>
  </div>
</template>
<style scoped>/* 布局样式见 styles/page.css */</style>`,
}
