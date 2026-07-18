<script setup lang="ts">
import { ref, h } from 'vue'
import { useRouter } from 'vue-router'
import { NDataTable, NButton, NModal, NForm, NFormItem, NSelect, NInputNumber, NInput, NTabs, NTabPane, NTag, useMessage, type DataTableColumns } from 'naive-ui'
import { formatTransactionType, formatUnit } from '@/config/displayLabels'
import { listInventory, listTransactions, listWarehouses, receipt, issue, type InventoryRow, type InventoryTransaction } from '@/api/warehouse'
import { listMaterials } from '@/api/purchase'
import ImportExportToolbar from '@/components/ImportExportToolbar.vue'
import EntityCapabilityTags from '@/components/EntityCapabilityTags.vue'
import EmptyHint from '@/components/EmptyHint.vue'
import TableActions from '@/components/TableActions.vue'
import HoverInfoCard from '@/components/HoverInfoCard.vue'
import { useBreakpoints } from '@/composables/useBreakpoints'
import { useWorkScope, useScopeReload } from '@/composables/useWorkScope'
import { useWorkContextStore } from '@/stores/workContext'
import { useListTable } from '@/composables/useListTable'
import { useHoverInfo } from '@/composables/useHoverInfo'
import { createDataColumn, createActionColumn, calcScrollX } from '@/composables/useTableConfig'

const message = useMessage()
const router = useRouter()
const { isMobile } = useBreakpoints()
const { scopeParams, isScoped } = useWorkScope()
const workCtx = useWorkContextStore()

const {
  hoveredItem: hoveredInv,
  cardStyle: invCardStyle,
  isVisible: invCardVisible,
  getRowProps: getInvRowProps,
  handleCardEnter: handleInvCardEnter,
  handleCardLeave: handleInvCardLeave,
} = useHoverInfo<InventoryRow>({ cardClass: 'inventory-hover-info' })

const {
  hoveredItem: hoveredTx,
  cardStyle: txCardStyle,
  isVisible: txCardVisible,
  getRowProps: getTxRowProps,
  handleCardEnter: handleTxCardEnter,
  handleCardLeave: handleTxCardLeave,
} = useHoverInfo<InventoryTransaction>({ cardClass: 'transaction-hover-info' })

const tab = ref('inventory')
const showMove = ref(false)
const moveType = ref<'receipt' | 'issue'>('receipt')
const warehouses = ref<{ label: string; value: string }[]>([])
const materials = ref<{ label: string; value: string }[]>([])
const form = ref({ material_id: null as string | null, warehouse_id: null as string | null, quantity: 1, lot_no: '' })

// 库存表格
const {
  loading: invLoading, data: inventory, total: invTotal, page: invPage, pageSize: invPageSize,
  checkedRowKeys: invCheckedRowKeys, hasSelection: invHasSelection, selectedCount: invSelectedCount,
  load: loadInventory, handlePageChange: handleInvPageChange, handlePageSizeChange: handleInvPageSizeChange,
  handleCheck: handleInvCheck, getRowKey: getInvRowKey,
} = useListTable<InventoryRow>(
  async (params) => {
    const res = await listInventory({ page: params.page as number, page_size: params.page_size as number, ...scopeParams.value })
    return { items: res.items, total: res.total }
  },
  { initialPageSize: 50 },
)

// 流水表格
const {
  loading: txLoading, data: transactions, total: txTotal, page: txPage, pageSize: txPageSize,
  checkedRowKeys: txCheckedRowKeys, hasSelection: txHasSelection, selectedCount: txSelectedCount,
  load: loadTransactions, handlePageChange: handleTxPageChange, handlePageSizeChange: handleTxPageSizeChange,
  handleCheck: handleTxCheck, getRowKey: getTxRowKey,
} = useListTable<InventoryTransaction>(
  async (params) => {
    const res = await listTransactions({ page: params.page as number, page_size: params.page_size as number, ...scopeParams.value })
    return { items: res.items, total: res.total }
  },
)

function viewInventoryDetail(row: InventoryRow) {
  message.info(`库存详情：${row.material?.name ?? row.material_id} · ${row.warehouse?.name ?? row.warehouse_id} · 数量 ${row.quantity}`)
}

function viewTransactionDetail(row: InventoryTransaction) {
  message.info(`流水详情：${row.transaction_no} · ${formatTransactionType(row.transaction_type)} · 数量 ${row.quantity}`)
}

const invColumns: DataTableColumns<InventoryRow> = [
  { type: 'selection' },
  createDataColumn<InventoryRow>('material', '物料', {
    minWidth: 200,
    render: (r) => {
      const name = r.material?.name ?? '-'
      const spec = r.material?.spec ?? ''
      const title = spec ? `${name} ${spec}` : name
      return h('span', { title, style: 'display:inline-flex; align-items:center; max-width:100%; overflow:hidden;' }, [
        h('span', { style: 'font-weight:500; overflow:hidden; text-overflow:ellipsis; white-space:nowrap;' }, name),
        spec ? h('span', { style: 'color:var(--text-color-3); font-size:12px; margin-left:6px; flex-shrink:0;' }, spec) : null,
      ])
    },
  }),
  createDataColumn<InventoryRow>('warehouse', '仓库', {
    minWidth: 160,
    render: (r) => {
      const text = r.warehouse?.name ?? '-'
      return h('span', { title: text, style: 'display:inline-block; max-width:100%; overflow:hidden; text-overflow:ellipsis; white-space:nowrap;' }, text)
    },
  }),
  createDataColumn<InventoryRow>('lot_no', '批次', { minWidth: 140 }),
  createDataColumn<InventoryRow>('quantity', '数量', { width: 100, align: 'right' }),
  createActionColumn<InventoryRow>({
    render: (row) =>
      h(TableActions, {
        row,
        actions: [
          {
            key: 'detail',
            label: '详情',
            type: 'primary',
            handler: (r: InventoryRow) => viewInventoryDetail(r),
          },
        ],
      }),
  }),
]

const txColumns: DataTableColumns<InventoryTransaction> = [
  { type: 'selection' },
  createDataColumn<InventoryTransaction>('transaction_no', '单号', { minWidth: 160 }),
  createDataColumn<InventoryTransaction>('transaction_type', '类型', {
    width: 100,
    render: (r) => formatTransactionType(r.transaction_type),
  }),
  createDataColumn<InventoryTransaction>('material', '物料', {
    minWidth: 200,
    render: (r) => {
      const name = r.material?.name ?? '-'
      const spec = r.material?.spec ?? ''
      const title = spec ? `${name} ${spec}` : name
      return h('span', { title, style: 'display:inline-flex; align-items:center; max-width:100%; overflow:hidden;' }, [
        h('span', { style: 'font-weight:500; overflow:hidden; text-overflow:ellipsis; white-space:nowrap;' }, name),
        spec ? h('span', { style: 'color:var(--text-color-3); font-size:12px; margin-left:6px; flex-shrink:0;' }, spec) : null,
      ])
    },
  }),
  createDataColumn<InventoryTransaction>('quantity', '数量', { width: 100, align: 'right' }),
  createDataColumn<InventoryTransaction>('created_at', '时间', {
    minWidth: 160,
    render: (r) => r.created_at?.slice(0, 19),
  }),
  createActionColumn<InventoryTransaction>({
    render: (row) =>
      h(TableActions, {
        row,
        actions: [
          {
            key: 'detail',
            label: '详情',
            type: 'primary',
            handler: (r: InventoryTransaction) => viewTransactionDetail(r),
          },
        ],
      }),
  }),
]

// 库存表 6 列：selection + 4 数据 + 操作列
const invScrollX = calcScrollX(6, 130)
// 流水表 7 列：selection + 5 数据 + 操作列；用工厂估算
const txScrollX = calcScrollX(7, 130)

async function openMove(type: 'receipt' | 'issue') {
  moveType.value = type
  const [wh, mat] = await Promise.all([listWarehouses(), listMaterials({ page: 1, page_size: 100 })])
  warehouses.value = wh.map((w) => ({ label: w.name, value: w.id }))
  materials.value = mat.items.map((m) => ({ label: m.name, value: m.id }))
  if (warehouses.value.length) form.value.warehouse_id = warehouses.value[0].value
  form.value.lot_no = workCtx.mode === 'batch' ? workCtx.label.split(' · ')[0] ?? '' : ''
  showMove.value = true
}

async function submitMove() {
  if (!form.value.material_id || !form.value.warehouse_id) return message.warning('请选择物料和仓库')
  const payload = {
    material_id: form.value.material_id,
    warehouse_id: form.value.warehouse_id,
    quantity: form.value.quantity,
    lot_no: form.value.lot_no || undefined,
    ...scopeParams.value,
    correlation_id: workCtx.correlation_id || undefined,
  }
  try {
    if (moveType.value === 'receipt') await receipt(payload)
    else await issue(payload)
    const verb = moveType.value === 'receipt' ? '入库' : '出库'
    if (workCtx.correlation_id) {
      message.success(`${verb}成功，已写入当前链路追溯`)
    } else {
      message.success(`${verb}成功`)
    }
    showMove.value = false
    loadInventory()
    loadTransactions()
  } catch (e) {
    message.error(e instanceof Error ? e.message : '操作失败')
  }
}

useScopeReload(() => {
  invPage.value = 1
  txPage.value = 1
  loadInventory()
  loadTransactions()
}, { immediate: true })
</script>

<template>
  <div class="page">
    <header class="page-header page-header--top">
      <div>
        <h2>仓储管理</h2>
        <p class="subtitle">库存批次查询与出入库流水{{ isScoped ? ' · 当前工作上下文' : '' }}</p>
        <EntityCapabilityTags entity-key="inventory" />
      </div>
      <div class="actions page-actions">
        <NButton
          v-if="workCtx.correlation_id"
          quaternary
          type="primary"
          @click="router.push({ name: 'trace-graph', query: { id: workCtx.correlation_id } })"
        >
          追溯时间轴
        </NButton>
        <ImportExportToolbar entity="inventory" label="库存" :importable="false" :export-params="scopeParams" />
        <NButton type="primary" @click="openMove('receipt')">入库</NButton>
        <NButton @click="openMove('issue')">出库</NButton>
      </div>
    </header>

    <NTabs v-model:value="tab" type="line" class="page-tabs">
      <NTabPane name="inventory" tab="库存">
        <div v-if="invHasSelection" class="batch-toolbar glass-card">
          <span class="batch-info">已选 {{ invSelectedCount }} 项</span>
        </div>
        <div class="glass-card table-wrap">
          <EmptyHint v-if="!invLoading && !inventory.length" title="暂无库存" description="执行入库操作后库存批次将在此显示" />
          <NDataTable
            v-else
            :columns="invColumns"
            :data="inventory"
            :loading="invLoading"
            :scroll-x="invScrollX"
            striped
            :checked-row-keys="invCheckedRowKeys"
            @update:checked-row-keys="handleInvCheck"
            :row-key="getInvRowKey"
            :row-props="getInvRowProps"
            :pagination="{
              page: invPage,
              pageSize: invPageSize,
              itemCount: invTotal,
              onUpdatePage: (p: number) => { handleInvPageChange(p); loadInventory() },
              onUpdatePageSize: (s: number) => { handleInvPageSizeChange(s); loadInventory() },
            }"
          />
        </div>
      </NTabPane>
      <NTabPane name="transactions" tab="流水">
        <div v-if="txHasSelection" class="batch-toolbar glass-card">
          <span class="batch-info">已选 {{ txSelectedCount }} 项</span>
        </div>
        <div class="glass-card table-wrap table-wrap--auto">
          <EmptyHint v-if="!txLoading && !transactions.length" title="暂无流水" description="出入库操作后将记录在此" />
          <NDataTable
            v-else
            :columns="txColumns"
            :data="transactions"
            :loading="txLoading"
            :scroll-x="txScrollX"
            striped
            :checked-row-keys="txCheckedRowKeys"
            @update:checked-row-keys="handleTxCheck"
            :row-key="getTxRowKey"
            :row-props="getTxRowProps"
            :pagination="{
              page: txPage,
              pageSize: txPageSize,
              itemCount: txTotal,
              onUpdatePage: (p: number) => { handleTxPageChange(p); loadTransactions() },
              onUpdatePageSize: (s: number) => { handleTxPageSizeChange(s); loadTransactions() },
            }"
          />
        </div>
      </NTabPane>
    </NTabs>

    <HoverInfoCard
      :visible="invCardVisible && !!hoveredInv"
      :style="invCardStyle"
      class="inventory-hover-info"
      @mouseenter="handleInvCardEnter"
      @mouseleave="handleInvCardLeave"
    >
      <template #header>
        <span class="hover-info-card__code">{{ hoveredInv?.material?.code ?? hoveredInv?.material_id }}</span>
      </template>
      <div class="hover-info-card__title">
        <span style="font-weight: 600">{{ hoveredInv?.material?.name ?? '-' }}</span>
        <span v-if="hoveredInv?.material?.spec" style="color: var(--text-color-3); margin-left: 8px; font-size: 12px; font-weight: 400">
          {{ hoveredInv.material.spec }}
        </span>
      </div>
      <div class="hover-info-card__grid" v-if="hoveredInv">
        <div>
          <dt>库存数量</dt>
          <dd>{{ hoveredInv.quantity }}</dd>
        </div>
        <div>
          <dt>单位</dt>
          <dd>{{ formatUnit(hoveredInv.material?.unit ?? '-') }}</dd>
        </div>
        <div>
          <dt>仓库</dt>
          <dd :title="hoveredInv.warehouse?.name ?? '-'">{{ hoveredInv.warehouse?.name ?? '-' }}</dd>
        </div>
        <div>
          <dt>批次</dt>
          <dd :title="hoveredInv.lot_no || '-'">{{ hoveredInv.lot_no || '-' }}</dd>
        </div>
        <div v-if="hoveredInv.reserved_qty != null">
          <dt>预留数量</dt>
          <dd>{{ hoveredInv.reserved_qty }}</dd>
        </div>
      </div>
    </HoverInfoCard>

    <HoverInfoCard
      :visible="txCardVisible && !!hoveredTx"
      :style="txCardStyle"
      class="transaction-hover-info"
      @mouseenter="handleTxCardEnter"
      @mouseleave="handleTxCardLeave"
    >
      <template #header>
        <span class="hover-info-card__code">{{ hoveredTx?.transaction_no }}</span>
        <NTag size="small" :bordered="false" :type="(hoveredTx?.quantity ?? 0) > 0 ? 'success' : 'warning'">
          {{ formatTransactionType(hoveredTx?.transaction_type ?? '') }}
        </NTag>
      </template>
      <div class="hover-info-card__title">
        <span style="font-weight: 600">{{ hoveredTx?.material?.name ?? '-' }}</span>
        <span v-if="hoveredTx?.material?.spec" style="color: var(--text-color-3); margin-left: 8px; font-size: 12px; font-weight: 400">
          {{ hoveredTx.material.spec }}
        </span>
      </div>
      <div class="hover-info-card__grid" v-if="hoveredTx">
        <div>
          <dt>数量变动</dt>
          <dd :style="{ color: hoveredTx.quantity > 0 ? '#18a058' : '#f0a020' }">
            {{ hoveredTx.quantity > 0 ? '+' : '' }}{{ hoveredTx.quantity }}
          </dd>
        </div>
        <div>
          <dt>单位</dt>
          <dd>{{ formatUnit(hoveredTx.material?.unit ?? '-') }}</dd>
        </div>
        <div>
          <dt>仓库</dt>
          <dd :title="hoveredTx.warehouse?.name ?? '-'">{{ hoveredTx.warehouse?.name ?? '-' }}</dd>
        </div>
        <div>
          <dt>批次</dt>
          <dd :title="hoveredTx.lot_no || '-'">{{ hoveredTx.lot_no || '-' }}</dd>
        </div>
        <div>
          <dt>变动前</dt>
          <dd>{{ hoveredTx.before_qty }}</dd>
        </div>
        <div>
          <dt>变动后</dt>
          <dd>{{ hoveredTx.after_qty }}</dd>
        </div>
        <div class="hover-info-card__full">
          <dt>时间</dt>
          <dd>{{ hoveredTx.created_at?.slice(0, 19) }}</dd>
        </div>
      </div>
    </HoverInfoCard>

    <NModal v-model:show="showMove" preset="card" :title="moveType === 'receipt' ? '入库' : '出库'" :style="{ width: isMobile ? '95%' : '520px' }">
      <NForm label-placement="top">
        <NFormItem label="物料">
          <NSelect v-model:value="form.material_id" :options="materials" filterable :consistent-menu-width="false" style="width: 100%" />
        </NFormItem>
        <NFormItem label="仓库">
          <NSelect v-model:value="form.warehouse_id" :options="warehouses" :consistent-menu-width="false" style="width: 100%" />
        </NFormItem>
        <NFormItem label="批次"><NInput v-model:value="form.lot_no" style="width: 100%" /></NFormItem>
        <NFormItem label="数量"><NInputNumber v-model:value="form.quantity" :min="0.001" style="width: 100%" /></NFormItem>
        <NButton type="primary" block @click="submitMove">确认</NButton>
      </NForm>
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
