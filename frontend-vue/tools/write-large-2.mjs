import fs from 'node:fs'
import path from 'node:path'
import { fileURLToPath } from 'node:url'

const viewsRoot = path.join(path.dirname(fileURLToPath(import.meta.url)), '..', 'src', 'views')

const outbound = `<script setup lang="ts">
import { ref, onMounted, h, computed } from 'vue'
import { NDataTable, NButton, NModal, NForm, NFormItem, NSelect, NInputNumber, NInput, NTag, NSpace, NPopconfirm, useMessage, type DataTableColumns } from 'naive-ui'
import { listOutboundOrders, createOutboundOrder, updateOutboundOrder, deleteOutboundOrder, confirmOutboundOrder, OUTBOUND_STATUS, type OutboundOrder } from '@/api/warehouse'
import { listMaterials } from '@/api/purchase'
import { listWarehouses } from '@/api/warehouse'
import { useBreakpoints } from '@/composables/useBreakpoints'
import { useWorkScope, useScopeReload } from '@/composables/useWorkScope'
import { useWorkContextStore } from '@/stores/workContext'
import ImportExportToolbar from '@/components/ImportExportToolbar.vue'
import EntityCapabilityTags from '@/components/EntityCapabilityTags.vue'
import EntityLinkagePanel from '@/components/EntityLinkagePanel.vue'

const message = useMessage()
const { isMobile } = useBreakpoints()
const { scopeParams } = useWorkScope()
const workCtx = useWorkContextStore()
const loading = ref(false)
const orders = ref<OutboundOrder[]>([])
const total = ref(0)
const page = ref(1)
const showForm = ref(false)
const editingId = ref<string | null>(null)
const warehouses = ref<{ label: string; value: string }[]>([])
const materials = ref<{ label: string; value: string }[]>([])
const form = ref({ material_id: null as string | null, warehouse_id: null as string | null, quantity: 1, lot_no: 'LOT-DEMO', remark: '', correlation_id: workCtx.correlation_id ?? '' })
const linkageCorrelationId = computed(() => editingId.value ? orders.value.find((o) => o.id === editingId.value)?.correlation_id : form.value.correlation_id || workCtx.correlation_id)
const statusType: Record<string, 'default' | 'info' | 'success'> = { draft: 'default', confirmed: 'success', shipped: 'info' }
const columns: DataTableColumns<OutboundOrder> = [
  { title: '出库单号', key: 'doc_no', minWidth: 150 }, { title: '物料', key: 'material_name', minWidth: 120, render: (r) => r.material_name ?? r.material_id },
  { title: '批次', key: 'lot_no', width: 100 }, { title: '数量', key: 'quantity', width: 80 },
  { title: '状态', key: 'status', width: 90, render: (r) => h(NTag, { type: statusType[r.status] ?? 'default' }, () => OUTBOUND_STATUS[r.status] ?? r.status) },
  { title: '操作', key: 'actions', width: 260, render: (r) => h(NSpace, { size: 4 }, () => [
    r.status === 'draft' ? h(NButton, { quaternary: true, onClick: () => openEdit(r) }, () => '编辑') : null,
    r.status === 'draft' ? h(NButton, { type: 'primary', onClick: () => handleConfirm(r) }, () => '确认出库') : null,
    r.status === 'draft' ? h(NPopconfirm, { onPositiveClick: () => handleDelete(r) }, { trigger: () => h(NButton, { quaternary: true, type: 'error' }, () => '删除'), default: () => '确认删除？' }) : null,
  ]) },
]
async function load() { loading.value = true; try { const res = await listOutboundOrders({ page: page.value, page_size: 20, ...scopeParams.value }); orders.value = res.data.items; total.value = res.data.total } catch (e) { message.error(e instanceof Error ? e.message : '加载失败') } finally { loading.value = false } }
async function openCreate() { editingId.value = null; form.value = { material_id: null, warehouse_id: null, quantity: 1, lot_no: 'LOT-DEMO', remark: '', correlation_id: workCtx.correlation_id ?? '' }; await loadOptions(); showForm.value = true }
async function openEdit(row: OutboundOrder) { editingId.value = row.id; form.value = { material_id: row.material_id, warehouse_id: row.warehouse_id, quantity: row.quantity, lot_no: row.lot_no, remark: row.remark ?? '', correlation_id: row.correlation_id }; await loadOptions(); showForm.value = true }
async function loadOptions() { const [wh, mat] = await Promise.all([listWarehouses(), listMaterials({ page: 1, page_size: 100 })]); warehouses.value = wh.data.map((w) => ({ label: w.name, value: w.id })); materials.value = mat.data.items.map((m) => ({ label: m.name, value: m.id })) }
async function submitForm() { if (!form.value.material_id || !form.value.warehouse_id) { message.warning('请选择物料和仓库'); return }; const mat = materials.value.find((m) => m.value === form.value.material_id); const payload = { material_id: form.value.material_id, material_name: mat?.label, warehouse_id: form.value.warehouse_id, quantity: form.value.quantity, lot_no: form.value.lot_no, remark: form.value.remark, correlation_id: form.value.correlation_id || undefined, ...scopeParams.value }; try { if (editingId.value) { await updateOutboundOrder(editingId.value, payload); message.success('已保存') } else { await createOutboundOrder(payload); message.success('出库单已创建') }; showForm.value = false; load() } catch (e) { message.error(e instanceof Error ? e.message : '保存失败') } }
async function handleConfirm(row: OutboundOrder) { try { await confirmOutboundOrder(row.id); message.success('出库已确认，将自动创建发货单'); load() } catch (e) { message.error(e instanceof Error ? e.message : '确认失败') } }
async function handleDelete(row: OutboundOrder) { try { await deleteOutboundOrder(row.id); message.success('已删除'); load() } catch (e) { message.error(e instanceof Error ? e.message : '删除失败') } }
onMounted(load); useScopeReload(() => { page.value = 1; load() })
</script>
<template>
  <div class="page">
    <header class="page-header page-header--top"><div><h2>📤 出库备运</h2><p class="subtitle">成品拣配出库，确认后自动扣减库存并衔接物流发货</p><div style="margin-top: 8px"><EntityCapabilityTags entity-key="outbound_orders" /></div></div><NSpace class="page-actions"><ImportExportToolbar entity="outbound_orders" label="出库单" :importable="false" @imported="load" /><NButton type="primary" @click="openCreate">新建出库单</NButton></NSpace></header>
    <div class="glass-card table-wrap"><NDataTable :columns="columns" :data="orders" :loading="loading" :scroll-x="isMobile ? 720 : undefined" striped :pagination="{ page, itemCount: total, onUpdatePage: (p: number) => { page = p; load() } }" /></div>
    <NModal v-model:show="showForm" preset="card" :title="editingId ? '编辑出库单' : '新建出库单'" style="max-width: 480px">
      <NForm label-placement="top"><NFormItem label="物料"><NSelect v-model:value="form.material_id" :options="materials" placeholder="选择物料" :disabled="!!editingId" /></NFormItem><NFormItem label="仓库"><NSelect v-model:value="form.warehouse_id" :options="warehouses" placeholder="选择仓库" :disabled="!!editingId" /></NFormItem><NFormItem label="批次号"><NInput v-model:value="form.lot_no" /></NFormItem><NFormItem label="数量"><NInputNumber v-model:value="form.quantity" :min="0.001" style="width: 100%" /></NFormItem><NFormItem label="链路 ID"><NInput v-model:value="form.correlation_id" placeholder="留空则继承项目/批次 scope" /></NFormItem><NFormItem label="备注"><NInput v-model:value="form.remark" type="textarea" :rows="2" /></NFormItem></NForm>
      <template #footer><NButton @click="showForm = false">取消</NButton><NButton type="primary" @click="submitForm">保存</NButton></template>
      <EntityLinkagePanel v-if="linkageCorrelationId && showForm" :correlation-id="linkageCorrelationId" compact class="mt-section" />
    </NModal>
  </div>
</template>
<style scoped>/* 布局样式见 styles/page.css */</style>`

fs.writeFileSync(path.join(viewsRoot, 'warehouse/OutboundView.vue'), outbound, 'utf8')
console.log('OK warehouse/OutboundView.vue', !fs.readFileSync(path.join(viewsRoot, 'warehouse/OutboundView.vue'), 'utf8').includes('????'))
