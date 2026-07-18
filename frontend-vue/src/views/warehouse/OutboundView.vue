<script setup lang="ts">
import { ref, h, computed } from 'vue'
import { useRouter } from 'vue-router'
import {
  NDataTable, NButton, NModal, NForm, NFormItem, NSelect, NInputNumber, NInput,
  NTag, NSpace, NPopconfirm, useMessage, type DataTableColumns,
} from 'naive-ui'
import {
  listOutboundOrders, createOutboundOrder, updateOutboundOrder, deleteOutboundOrder,
  confirmOutboundOrder, reviseOutboundOrder, OUTBOUND_STATUS, type OutboundOrder,
} from '@/api/warehouse'
import { listMaterials } from '@/api/purchase'
import { listWarehouses } from '@/api/warehouse'
import { useBreakpoints } from '@/composables/useBreakpoints'
import { useWorkScope, useScopeReload } from '@/composables/useWorkScope'
import { useWorkContextStore } from '@/stores/workContext'
import ImportExportToolbar from '@/components/ImportExportToolbar.vue'
import EntityCapabilityTags from '@/components/EntityCapabilityTags.vue'
import EntityLinkagePanel from '@/components/EntityLinkagePanel.vue'
import LinkageSummaryChip from '@/components/LinkageSummaryChip.vue'
import EmptyHint from '@/components/EmptyHint.vue'
import HoverInfoCard from '@/components/HoverInfoCard.vue'
import TableActions from '@/components/TableActions.vue'
import { useListTable } from '@/composables/useListTable'
import { useScrollX } from '@/composables/useScrollX'
import { useHoverInfo } from '@/composables/useHoverInfo'

const message = useMessage()
const router = useRouter()
useBreakpoints()
const { scopeParams } = useWorkScope()
const workCtx = useWorkContextStore()

const {
  hoveredItem: hoveredRow,
  cardStyle: hoverCardStyle,
  isVisible: hoverCardVisible,
  getRowProps,
  handleCardEnter,
  handleCardLeave,
} = useHoverInfo<OutboundOrder>({ cardClass: 'outbound-hover-info' })

const showForm = ref(false)
const editingId = ref<string | null>(null)
const submitting = ref(false)
const warehouses = ref<{ label: string; value: string }[]>([])
const materials = ref<{ label: string; value: string }[]>([])
const form = ref({
  material_id: null as string | null,
  warehouse_id: null as string | null,
  quantity: 1,
  lot_no: '',
  remark: '',
  correlation_id: workCtx.correlation_id ?? '',
})

const {
  loading, data: orders, total, page, pageSize,
  checkedRowKeys, hasSelection, selectedCount,
  load, handlePageChange, handlePageSizeChange, handleCheck, getRowKey, batchDelete,
} = useListTable<OutboundOrder>(
  async (params) => {
    const res = await listOutboundOrders({
      page: params.page as number,
      page_size: params.page_size as number,
      ...scopeParams.value,
    })
    return { items: res.items, total: res.total }
  },
)

const linkageCorrelationId = computed(() =>
  editingId.value
    ? orders.value.find((o) => o.id === editingId.value)?.correlation_id
    : form.value.correlation_id || workCtx.correlation_id,
)

const statusType: Record<string, 'default' | 'info' | 'success'> = {
  draft: 'default',
  confirmed: 'success',
  shipped: 'info',
}

async function handleBatchDelete() {
  await batchDelete(async (id) => {
    await deleteOutboundOrder(id as string)
  })
  load()
}

const columns: DataTableColumns<OutboundOrder> = [
  { type: 'selection' },
  { title: '出库单号', key: 'doc_no', minWidth: 150 },
  {
    title: '物料',
    key: 'material_name',
    minWidth: 180,
    render: (r) => {
      const name = r.material?.name || r.material_name || ''
      const spec = r.material?.spec || r.material_spec || ''
      if (name && spec) {
        return h('span', [
          h('span', { style: 'font-weight: 500' }, name),
          h('span', { style: 'color: var(--text-color-3); margin-left: 6px; font-size: 12px' }, spec),
        ])
      }
      return h('span', name || r.material_id)
    },
  },
  {
    title: '仓库',
    key: 'warehouse_id',
    minWidth: 120,
    render: (r) => h('span', r.warehouse?.name || r.warehouse_id),
  },
  { title: '批次', key: 'lot_no', width: 100 },
  { title: '数量', key: 'quantity', width: 80 },
  {
    title: '状态',
    key: 'status',
    width: 90,
    render: (r) => h(NTag, { type: statusType[r.status] ?? 'default' }, () => OUTBOUND_STATUS[r.status] ?? r.status),
  },
  {
    title: '链路',
    key: 'correlation_id',
    width: 130,
    render: (r) => r.correlation_id ? h(LinkageSummaryChip, { correlationId: r.correlation_id }) : h('span', '—'),
  },
  {
    title: '操作',
    key: 'actions',
    width: 280,
    render: (row) =>
      h(TableActions, {
        row,
        actions: [
          {
            key: 'detail',
            label: '详情',
            type: 'primary',
            handler: (r: OutboundOrder) => router.push({ name: 'warehouse-outbound-detail', params: { id: r.id } }),
          },
          {
            key: 'edit',
            label: '编辑',
            showWhen: (r: OutboundOrder) => r.status === 'draft',
            handler: (r: OutboundOrder) => openEdit(r),
          },
          {
            key: 'confirm',
            label: '确认出库',
            type: 'success',
            showWhen: (r: OutboundOrder) => r.status === 'draft',
            handler: (r: OutboundOrder) => handleConfirm(r),
          },
          {
            key: 'revise',
            label: '退回修正',
            type: 'warning',
            showWhen: (r: OutboundOrder) => r.status === 'confirmed',
            handler: (r: OutboundOrder) => handleRevise(r),
          },
          {
            key: 'delete',
            label: '删除',
            danger: true,
            confirmText: '确认删除该出库单？',
            showWhen: (r: OutboundOrder) => r.status === 'draft',
            handler: (r: OutboundOrder) => handleDelete(r),
          },
        ],
      }),
  },
]

async function openCreate() {
  editingId.value = null
  form.value = {
    material_id: null, warehouse_id: null, quantity: 1, lot_no: '',
    remark: '', correlation_id: workCtx.correlation_id ?? '',
  }
  await loadOptions()
  showForm.value = true
}

const outboundScrollX = useScrollX(columns, { fixedRightPadding: 48, maxWidth: 1800 })

async function openEdit(row: OutboundOrder) {
  editingId.value = row.id
  form.value = {
    material_id: row.material_id,
    warehouse_id: row.warehouse_id,
    quantity: row.quantity,
    lot_no: row.lot_no,
    remark: row.remark ?? '',
    correlation_id: row.correlation_id,
  }
  await loadOptions()
  showForm.value = true
}

async function loadOptions() {
  const [wh, mat] = await Promise.all([listWarehouses(), listMaterials({ page: 1, page_size: 100 })])
  warehouses.value = wh.map((w) => ({ label: w.name, value: w.id }))
  materials.value = mat.items.map((m) => ({ label: m.name, value: m.id }))
}

async function submitForm() {
  if (!form.value.material_id || !form.value.warehouse_id) {
    message.warning('请选择物料和仓库')
    return
  }
  submitting.value = true
  const mat = materials.value.find((m) => m.value === form.value.material_id)
  const payload = {
    material_id: form.value.material_id,
    material_name: mat?.label,
    warehouse_id: form.value.warehouse_id,
    quantity: form.value.quantity,
    lot_no: form.value.lot_no,
    remark: form.value.remark,
    correlation_id: form.value.correlation_id || undefined,
    ...scopeParams.value,
  }
  try {
    if (editingId.value) {
      await updateOutboundOrder(editingId.value, payload)
      message.success('已更新')
    } else {
      await createOutboundOrder(payload)
      message.success('出库单已创建')
    }
    showForm.value = false
    form.value = {
      material_id: null,
      warehouse_id: null,
      quantity: 1,
      lot_no: '',
      remark: '',
      correlation_id: workCtx.correlation_id ?? '',
    }
    load()
  } catch (e) {
    message.error(e instanceof Error ? e.message : '操作失败')
  } finally {
    submitting.value = false
  }
}

async function handleConfirm(row: OutboundOrder) {
  try {
    await confirmOutboundOrder(row.id)
    message.success('已确认出库，库存已扣减')
    load()
  } catch (e) {
    message.error(e instanceof Error ? e.message : '确认失败')
  }
}

async function handleDelete(row: OutboundOrder) {
  try {
    await deleteOutboundOrder(row.id)
    message.success('已删除')
    load()
  } catch (e) {
    message.error(e instanceof Error ? e.message : '删除失败')
  }
}

async function handleRevise(row: OutboundOrder) {
  try {
    await reviseOutboundOrder(row.id, '退回修正')
    message.success('已退回草稿')
    load()
  } catch (e) {
    message.error(e instanceof Error ? e.message : '退回失败')
  }
}

useScopeReload(() => {
  handlePageChange(1)
  load()
}, { immediate: true })
</script>

<template>
  <div class="page">
    <header class="page-header page-header--top">
      <div>
        <h2>出库备运</h2>
        <p class="subtitle">FQC 通过后成品拣配出库，确认后自动扣减库存并衔接物流发货</p>
        <div style="margin-top: 8px"><EntityCapabilityTags entity-key="outbound_orders" /></div>
      </div>
      <NSpace class="page-actions">
        <ImportExportToolbar entity="outbound_orders" label="出库单" :importable="false" @imported="load" />
        <NButton type="primary" @click="openCreate">新建出库单</NButton>
      </NSpace>
    </header>
    <div v-if="hasSelection" class="batch-toolbar glass-card">
      <span class="batch-info">已选 {{ selectedCount }} 项</span>
      <NPopconfirm @positive-click="handleBatchDelete">
        <template #trigger>
          <NButton type="error" ghost>批量删除</NButton>
        </template>
        确认删除选中的出库单？（仅草稿状态可删除）
      </NPopconfirm>
    </div>
    <div class="glass-card table-wrap table-wrap--auto">
      <EmptyHint v-if="!loading && !orders.length" title="暂无出库单" description="创建出库单后可确认扣减库存" action-label="新建出库单" @action="openCreate" />
      <NDataTable
        v-else
        :columns="columns"
        :data="orders"
        :loading="loading"
        :scroll-x="outboundScrollX"
        :row-props="getRowProps"
        striped
        :checked-row-keys="checkedRowKeys"
        @update:checked-row-keys="handleCheck"
        :row-key="getRowKey"
        :pagination="{
          page,
          pageSize,
          itemCount: total,
          onUpdatePage: (p: number) => { handlePageChange(p); load() },
          onUpdatePageSize: (s: number) => { handlePageSizeChange(s); load() },
        }"
      />
    </div>

    <HoverInfoCard
      :visible="hoverCardVisible && !!hoveredRow"
      :style="hoverCardStyle"
      class="outbound-hover-info"
      @mouseenter="handleCardEnter"
      @mouseleave="handleCardLeave"
    >
      <template #header>
        <span class="hover-info-card__code">{{ hoveredRow?.doc_no }}</span>
        <NTag
          v-if="hoveredRow"
          size="small"
          :bordered="false"
          :type="statusType[hoveredRow.status] || 'default'"
        >
          {{ OUTBOUND_STATUS[hoveredRow.status] || hoveredRow.status }}
        </NTag>
      </template>
      <div class="hover-info-card__title">
        <span style="font-weight: 600">{{ hoveredRow?.material?.name || hoveredRow?.material_name || '—' }}</span>
        <span v-if="hoveredRow?.material?.spec || hoveredRow?.material_spec" style="color: var(--text-color-3); margin-left: 8px; font-size: 12px; font-weight: 400">
          {{ hoveredRow?.material?.spec || hoveredRow?.material_spec }}
        </span>
      </div>
      <div class="hover-info-card__grid" v-if="hoveredRow">
        <div>
          <dt>仓库</dt>
          <dd>{{ hoveredRow.warehouse?.name || '—' }}</dd>
        </div>
        <div>
          <dt>批次号</dt>
          <dd>{{ hoveredRow.lot_no || '—' }}</dd>
        </div>
        <div>
          <dt>数量</dt>
          <dd>{{ hoveredRow.quantity }}</dd>
        </div>
        <div>
          <dt>创建时间</dt>
          <dd>{{ hoveredRow.created_at?.slice(0, 10) || '—' }}</dd>
        </div>
        <div v-if="hoveredRow.updated_at">
          <dt>更新时间</dt>
          <dd>{{ hoveredRow.updated_at.slice(0, 10) }}</dd>
        </div>
        <div v-if="hoveredRow.shipment_id">
          <dt>发货单</dt>
          <dd>{{ hoveredRow.shipment_id }}</dd>
        </div>
        <div v-if="hoveredRow.remark" class="hover-info-card__full">
          <dt>备注</dt>
          <dd>{{ hoveredRow.remark }}</dd>
        </div>
      </div>
    </HoverInfoCard>

    <NModal v-model:show="showForm" preset="card" :title="editingId ? '编辑出库单' : '新建出库单'" style="max-width: 480px">
      <NForm label-placement="top">
        <NFormItem label="物料"><NSelect v-model:value="form.material_id" :options="materials" placeholder="选择物料" :disabled="!!editingId" /></NFormItem>
        <NFormItem label="仓库"><NSelect v-model:value="form.warehouse_id" :options="warehouses" placeholder="选择仓库" :disabled="!!editingId" /></NFormItem>
        <NFormItem label="批次号"><NInput v-model:value="form.lot_no" /></NFormItem>
        <NFormItem label="数量"><NInputNumber v-model:value="form.quantity" :min="0.001" style="width: 100%" /></NFormItem>
        <NFormItem label="链路标识"><NInput v-model:value="form.correlation_id" placeholder="默认继承项目/批次上下文" /></NFormItem>
        <NFormItem label="备注"><NInput v-model:value="form.remark" type="textarea" :rows="2" /></NFormItem>
      </NForm>
      <template #footer>
        <NButton @click="showForm = false">取消</NButton>
        <NButton type="primary" :loading="submitting" @click="submitForm">保存</NButton>
      </template>
      <EntityLinkagePanel v-if="linkageCorrelationId && showForm" :correlation-id="linkageCorrelationId" compact class="mt-section" />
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
