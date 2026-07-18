export default {
  'production/BOMListView.vue': `<script setup lang="ts">
import { ref, onMounted, h } from 'vue'
import { NDataTable, NButton, NModal, NForm, NFormItem, NSelect, NInput, NInputNumber, NTag, NSpace, useMessage, type DataTableColumns } from 'naive-ui'
import { listProducts, listBOMs, createBOM, activateBOM, type BOM } from '@/api/production'
import { listMaterials } from '@/api/purchase'
import ImportExportToolbar from '@/components/ImportExportToolbar.vue'
import EmptyHint from '@/components/EmptyHint.vue'
import { useBreakpoints } from '@/composables/useBreakpoints'

const message = useMessage()
const { isMobile } = useBreakpoints()
const loading = ref(false)
const boms = ref<BOM[]>([])
const products = ref<{ label: string; value: string }[]>([])
const materials = ref<{ label: string; value: string }[]>([])
const selectedProduct = ref<string | null>(null)
const showCreate = ref(false)
const form = ref({ product_id: null as string | null, version: '1.0', remark: '', is_active: true, items: [{ material_id: null as string | null, quantity: 1, unit: 'pcs' }] })

const columns: DataTableColumns<BOM> = [
  { title: '版本', key: 'version', width: 80 },
  { title: '状态', key: 'is_active', width: 90, render: (r) => h(NTag, { type: r.is_active ? 'success' : 'default' }, () => r.is_active ? '生效' : '历史') },
  { title: '物料清单', key: 'items', minWidth: 240, render: (r) => (r.items ?? []).map((i) => \`\${i.material?.name ?? i.material_id}×\${i.quantity}\`).join('、') || '—' },
  { title: '操作', key: 'actions', width: 120, render: (r) => !r.is_active ? h(NButton, { quaternary: true, type: 'primary', onClick: () => onActivate(r.id) }, () => '激活') : '—' },
]

async function loadProducts() {
  const res = await listProducts({ page: 1, page_size: 100 })
  products.value = res.data.items.map((p) => ({ label: \`\${p.code} \${p.name}\`, value: p.id }))
  if (!selectedProduct.value && products.value.length) { selectedProduct.value = products.value[0].value; loadBOMs() }
}
async function loadBOMs() {
  if (!selectedProduct.value) return
  loading.value = true
  try { boms.value = (await listBOMs(selectedProduct.value)).data } catch (e) { message.error(e instanceof Error ? e.message : '加载失败') } finally { loading.value = false }
}
async function openCreate() {
  materials.value = (await listMaterials({ page: 1, page_size: 100 })).data.items.map((m) => ({ label: m.name, value: m.id }))
  form.value.product_id = selectedProduct.value
  showCreate.value = true
}
function addItem() { form.value.items.push({ material_id: null, quantity: 1, unit: 'pcs' }) }
async function submit() {
  if (!form.value.product_id || form.value.items.some((i) => !i.material_id)) return message.warning('请完善产品和物料')
  try {
    await createBOM({ product_id: form.value.product_id, version: form.value.version, remark: form.value.remark, is_active: form.value.is_active, items: form.value.items.map((i) => ({ material_id: i.material_id!, quantity: i.quantity, unit: i.unit })) })
    message.success('BOM 已创建'); showCreate.value = false; loadBOMs()
  } catch (e) { message.error(e instanceof Error ? e.message : '创建失败') }
}
async function onActivate(id: string) {
  try { await activateBOM(id); message.success('已激活'); loadBOMs() } catch (e) { message.error(e instanceof Error ? e.message : '操作失败') }
}
onMounted(loadProducts)
</script>
<template>
  <div class="page">
    <header class="page-header page-header--top">
      <div><h2>产品 BOM 管理</h2><p class="subtitle">版本管理 · 激活切换 · 生产领料闭环</p></div>
      <NSpace class="page-actions"><ImportExportToolbar entity="boms" label="BOM" @imported="loadBOMs" /><NButton type="primary" @click="openCreate">新建 BOM</NButton></NSpace>
    </header>
    <div class="glass-card section" style="margin-bottom: var(--space-md)"><NFormItem label="选择产品" label-placement="left" style="margin-bottom: 0"><NSelect v-model:value="selectedProduct" :options="products" style="min-width: 280px" @update:value="loadBOMs" /></NFormItem></div>
    <div class="glass-card table-wrap"><EmptyHint v-if="!loading && !boms.length" title="暂无 BOM" description="选择产品后新建或导入 BOM" /><NDataTable v-else :columns="columns" :data="boms" :loading="loading" :scroll-x="isMobile ? 560 : undefined" striped /></div>
    <NModal v-model:show="showCreate" preset="card" title="新建 BOM" style="max-width: 560px">
      <NForm label-placement="top">
        <NFormItem label="产品"><NSelect v-model:value="form.product_id" :options="products" /></NFormItem>
        <NFormItem label="版本"><NInput v-model:value="form.version" /></NFormItem>
        <NFormItem label="备注"><NInput v-model:value="form.remark" /></NFormItem>
        <div v-for="(item, idx) in form.items" :key="idx" class="bom-item-row"><NFormItem label="物料" style="flex:1"><NSelect v-model:value="item.material_id" :options="materials" /></NFormItem><NFormItem label="用量" style="width:120px"><NInputNumber v-model:value="item.quantity" :min="0.001" style="width:100%" /></NFormItem></div>
        <NButton dashed block @click="addItem">+ 添加物料</NButton>
      </NForm>
      <template #footer><NButton @click="showCreate = false">取消</NButton><NButton type="primary" @click="submit">保存</NButton></template>
    </NModal>
  </div>
</template>
<style scoped>.bom-item-row { display: flex; gap: var(--space-sm); align-items: flex-end; }</style>`,
  'production/ProductionOrderListView.vue': `<script setup lang="ts">
import { ref, onMounted, h } from 'vue'
import { useRouter } from 'vue-router'
import { NDataTable, NButton, NSelect, NTag, NSpace, NPopconfirm, useMessage, type DataTableColumns } from 'naive-ui'
import { listProductionOrders, deleteProductionOrder, PRODUCTION_STATUS, type ProductionOrder } from '@/api/production'
import ImportExportToolbar from '@/components/ImportExportToolbar.vue'
import { useBreakpoints } from '@/composables/useBreakpoints'
import EmptyHint from '@/components/EmptyHint.vue'
const router = useRouter(); const message = useMessage(); const { isMobile } = useBreakpoints()
const loading = ref(false); const status = ref<string | null>(null); const data = ref<ProductionOrder[]>([]); const total = ref(0); const page = ref(1)
const statusOptions = Object.entries(PRODUCTION_STATUS).map(([value, { label }]) => ({ value, label }))
async function handleDelete(row: ProductionOrder) { try { await deleteProductionOrder(row.id); message.success('已删除'); load() } catch (e) { message.error(e instanceof Error ? e.message : '删除失败') } }
const columns: DataTableColumns<ProductionOrder> = [
  { title: '工单号', key: 'order_no', minWidth: 130 }, { title: '产品', key: 'product', render: (r) => r.product?.name ?? '-' },
  { title: '状态', key: 'status', width: 100, render: (r) => { const s = PRODUCTION_STATUS[r.status] ?? { label: r.status, type: 'default' as const }; return h(NTag, { type: s.type }, () => s.label) } },
  { title: '计划', key: 'planned_qty', width: 70 }, { title: '实际', key: 'actual_qty', width: 70 },
  { title: '操作', key: 'actions', width: 160, render: (r) => h(NSpace, { size: 4 }, () => [ h(NButton, { quaternary: true, type: 'primary', onClick: () => router.push({ name: 'production-order-detail', params: { id: r.id } }) }, () => '详情'), r.status === 'planned' ? h(NPopconfirm, { onPositiveClick: () => handleDelete(r) }, { trigger: () => h(NButton, { quaternary: true, type: 'error' }, () => '删除'), default: () => '确认删除该工单？' }) : null ]) },
]
async function load() { loading.value = true; try { const res = await listProductionOrders({ page: page.value, status: status.value ?? undefined }); data.value = res.data.items; total.value = res.data.total } catch (e) { message.error(e instanceof Error ? e.message : '加载失败') } finally { loading.value = false } }
onMounted(load)
</script>
<template>
  <div class="page">
    <header class="page-header page-header--top"><div><h2>生产工单</h2><p class="subtitle">下达、报工、送检与完工闭环</p></div>
      <NSpace :vertical="isMobile" class="page-actions"><NSelect v-model:value="status" :options="statusOptions" placeholder="状态" clearable style="width: 140px" @update:value="load" /><ImportExportToolbar entity="production_orders" label="工单" :importable="false" /><NButton type="primary" @click="router.push({ name: 'production-order-create' })">新建工单</NButton></NSpace>
    </header>
    <div class="glass-card table-wrap"><EmptyHint v-if="!loading && !data.length" title="暂无生产工单" description="下达工单后将在此展示" action-label="新建工单" @action="router.push({ name: 'production-order-create' })" /><NDataTable v-else :columns="columns" :data="data" :loading="loading" :scroll-x="640" striped :pagination="{ page, itemCount: total, onUpdatePage: (p: number) => { page = p; load() } }" /></div>
  </div>
</template>
<style scoped>/* 布局样式见 styles/page.css */</style>`,
}
