<script setup lang="ts">

import { ref, onMounted, computed } from 'vue'

import { useRoute, useRouter } from 'vue-router'

import {

  NDescriptions, NDescriptionsItem, NTag, NButton, NSpace, NPopconfirm,

  NDataTable, NSpin, NModal, NInput, NSelect, NInputNumber, NDynamicInput, useMessage, type DataTableColumns,

} from 'naive-ui'

import { getOrder, orderAction, updateOrder, revisePurchaseOrder, previewPurchaseReport, generatePurchaseReport, listMaterials, deleteOrder, ORDER_STATUS, type PurchaseOrder, type PurchaseOrderItem } from '@/api/purchase'

import { useBreakpoints } from '@/composables/useBreakpoints'
import { useScrollX } from '@/composables/useScrollX'
import { useHoverInfo } from '@/composables/useHoverInfo'
import { formatLinkCode } from '@/config/displayLabels'
import { useEntityPermission } from '@/composables/useEntityPermission'
import { useEntityReport } from '@/composables/useEntityReport'
import ReportActions from '@/components/ReportActions.vue'
import ReportPreviewModal from '@/components/ReportPreviewModal.vue'
import HoverInfoCard from '@/components/HoverInfoCard.vue'

import EntityLinkagePanel from '@/components/EntityLinkagePanel.vue'
import ContractRelatedPanel from '@/components/ContractRelatedPanel.vue'

import EntityCapabilityTags from '@/components/EntityCapabilityTags.vue'
import EmptyHint from '@/components/EmptyHint.vue'

import ReviseAction from '@/components/ReviseAction.vue'

import TraceTimelinePanel from '@/components/TraceTimelinePanel.vue'

import ApprovalHistoryPanel from '@/components/ApprovalHistoryPanel.vue'



const route = useRoute()

const router = useRouter()

const message = useMessage()

const { isMobile } = useBreakpoints()
const { canWorkflowAction } = useEntityPermission()

const {
  showPreview, previewHtml, previewTitle, previewFilename,
  reportUrl, pdfReportUrl, generating,
  onPreview, onGenerate,
} = useEntityReport({
  mode: 'legacy',
  entityType: 'purchase-order',
  entityId: () => orderId.value,
  preview: () => previewPurchaseReport(orderId.value),
  generate: () => generatePurchaseReport(orderId.value),
  previewTitle: () => `采购报告 · ${order.value?.order_no ?? ''}`,
  previewFilename: () => `${order.value?.order_no ?? 'purchase'}-report.html`,
  generateSuccessMessage: (hasPdf) => (hasPdf ? '采购版式报告已生成' : '采购报告已生成'),
})



const loading = ref(true)

const acting = ref(false)

const order = ref<PurchaseOrder | null>(null)
const traceReloadToken = ref(0)
const approvalReloadToken = ref(0)

const showEdit = ref(false)

const materialOptions = ref<{ label: string; value: string }[]>([])

const editForm = ref({

  remark: '',

  items: [{ material_id: null as string | null, quantity: 1, unit_price: 0, lot_no: '' }],

})



const orderId = computed(() => route.params.id as string)

const editTotal = computed(() =>

  editForm.value.items.reduce((sum, it) => sum + (it.quantity || 0) * (it.unit_price || 0), 0),

)



const canEdit = computed(() => ['draft', 'rejected'].includes(order.value?.status ?? ''))



const canRevise = computed(() => {

  const s = order.value?.status

  return s != null && ['submitted', 'approved', 'rejected', 'shipped'].includes(s)

})



const actions = computed(() => {

  const s = order.value?.status

  const map: Record<string, { key: string; label: string; type: 'primary' | 'warning' | 'error' }[]> = {

    draft: [{ key: 'submit', label: '提交审批', type: 'primary' }],

    submitted: [

      { key: 'approve', label: '审批通过', type: 'primary' },

      { key: 'reject', label: '驳回', type: 'error' },

    ],

    approved: [{ key: 'ship', label: '确认发货', type: 'primary' }],

    shipped: [{ key: 'receive', label: '确认收货', type: 'primary' }],

    received: [{ key: 'close', label: '关闭订单', type: 'primary' }],

    rejected: [{ key: 'cancel', label: '取消', type: 'warning' }],

  }

  return (map[s ?? ''] ?? []).filter((a) => canWorkflowAction('purchase_orders', a.key))

})



const itemColumns: DataTableColumns<PurchaseOrderItem> = [

  { title: '物料编码', key: 'material_code', minWidth: 120, render: (row) => row.material?.code ?? row.material_id?.slice(0, 8) ?? '—' },

  { title: '物料名称', key: 'material_name', minWidth: 140, render: (row) => row.material?.name ?? '—' },

  { title: '数量', key: 'quantity', width: 80 },

  { title: '单价', key: 'unit_price', width: 100, render: (r) => `¥${r.unit_price}` },

  { title: '金额', key: 'amount', width: 100, render: (r) => `¥${r.amount.toFixed(2)}` },

]

const itemScrollX = useScrollX(itemColumns, { minWidth: 540 })

const {
  hoveredItem: hoveredOrderItem,
  cardStyle: hoverCardStyle,
  isVisible: hoverCardVisible,
  getRowProps,
  handleCardEnter,
  handleCardLeave,
} = useHoverInfo<PurchaseOrderItem>({ cardClass: 'purchase-order-item-hover-info' })



async function load() {

  loading.value = true

  try {

    const o = await getOrder(orderId.value)

    order.value = o
    traceReloadToken.value += 1
    approvalReloadToken.value += 1

  } catch (e) {

    message.error(e instanceof Error ? e.message : '加载失败')

  } finally {

    loading.value = false

  }

}



async function doAction(action: string) {

  acting.value = true

  try {

    const res = await orderAction(orderId.value, action)

    order.value = res

    message.success('操作成功')

    await load()

  } catch (e) {

    message.error(e instanceof Error ? e.message : '操作失败')

  } finally {

    acting.value = false

  }

}



async function openEdit() {

  const mats = await listMaterials({ page: 1, page_size: 100 })

  materialOptions.value = mats.items.map((m) => ({ label: `${m.code} - ${m.name}`, value: m.id }))

  editForm.value = {

    remark: order.value?.remark ?? '',

    items: (order.value?.items ?? []).map((it) => ({

      material_id: it.material_id,

      quantity: it.quantity,

      unit_price: it.unit_price,

      lot_no: it.lot_no ?? '',

    })),

  }

  if (!editForm.value.items.length) {

    editForm.value.items = [{ material_id: null, quantity: 1, unit_price: 0, lot_no: '' }]

  }

  showEdit.value = true

}



async function saveEdit() {

  const items = editForm.value.items.filter((it) => it.material_id && it.quantity > 0)

  if (!items.length) return message.warning('请添加至少一条明细')

  acting.value = true

  try {

    const res = await updateOrder(orderId.value, {

      remark: editForm.value.remark,

      items: items.map((it) => ({

        material_id: it.material_id!,

        quantity: it.quantity,

        unit_price: it.unit_price,

        lot_no: it.lot_no || undefined,

      })),

    })

    order.value = res

    showEdit.value = false

    message.success('已保存')

    await load()

  } catch (e) {

    message.error(e instanceof Error ? e.message : '保存失败')

  } finally {

    acting.value = false

  }

}



async function handleRevise(reason: string) {

  acting.value = true

  try {

    const res = await revisePurchaseOrder(orderId.value, reason)

    order.value = res

    message.success('已退回修正')

    await load()

  } catch (e) {

    message.error(e instanceof Error ? e.message : '修正失败')

  } finally {

    acting.value = false

  }

}



async function handleDelete() {
  acting.value = true
  try {
    await deleteOrder(orderId.value)
    message.success('已删除')
    router.push({ name: 'purchase-orders' })
  } catch (e) {
    message.error(e instanceof Error ? e.message : '删除失败')
  } finally {
    acting.value = false
  }
}

onMounted(load)

</script>



<template>

  <NSpin :show="loading">

    <div v-if="order" class="page">

      <header class="page-header page-header--detail">

        <div class="page-title-block">

          <NButton quaternary class="page-back" @click="router.back()">← 返回</NButton>

          <h2>{{ order.order_no }}</h2>

          <NTag :type="(ORDER_STATUS[order.status]?.type ?? 'default') as any">

            {{ ORDER_STATUS[order.status]?.label ?? order.status }}

          </NTag>

          <EntityCapabilityTags entity-key="purchase_orders" />

        </div>

        <NSpace :vertical="isMobile" class="page-actions">

          <NButton v-if="canEdit" @click="openEdit">编辑</NButton>

          <ReviseAction v-if="canRevise" :loading="acting" @revise="handleRevise" />

          <ReportActions
            :generating="generating"
            :report-url="reportUrl"
            :pdf-report-url="pdfReportUrl"
            generate-label="生成采购报告"
            @preview="onPreview"
            @generate="onGenerate"
          />

          <NButton

            v-for="act in actions"

            :key="act.key"

            :type="act.type"

            :loading="acting"

            @click="doAction(act.key)"

          >

            {{ act.label }}

          </NButton>

          <NButton @click="router.push({ name: 'trace-graph', query: { id: order.correlation_id } })">

            全链路图谱

          </NButton>

          <NPopconfirm v-if="order.status === 'draft'" @positive-click="handleDelete">
            <template #trigger>
              <NButton quaternary type="error" :loading="acting">删除</NButton>
            </template>
            确认删除该采购单？
          </NPopconfirm>

        </NSpace>

      </header>



      <div class="detail-grid">

        <div class="glass-card section">

          <h3>基本信息</h3>

          <NDescriptions :column="isMobile ? 1 : 2" label-placement="left" bordered>

            <NDescriptionsItem label="供应商">{{ order.supplier?.name }}</NDescriptionsItem>

            <NDescriptionsItem label="金额">¥{{ order.total_amount.toFixed(2) }}</NDescriptionsItem>

            <NDescriptionsItem label="链路标识">{{ formatLinkCode(order.correlation_id) }}</NDescriptionsItem>

            <NDescriptionsItem label="创建时间">{{ order.created_at?.slice(0, 19) }}</NDescriptionsItem>

            <NDescriptionsItem v-if="order.remark" label="备注">{{ order.remark }}</NDescriptionsItem>

          </NDescriptions>

        </div>



        <TraceTimelinePanel
          :correlation-id="order.correlation_id"
          :highlight-entity-id="order.id"
          :reload-token="traceReloadToken"
          class="section"
        />

      </div>



      <div class="glass-card section mt-section">
        <h3>订单明细</h3>
        <div class="table-scroll-area table-scroll--auto">
          <NDataTable
            v-if="order.items?.length"
            :columns="itemColumns"
            :data="order.items"
            :scroll-x="itemScrollX"
            :row-props="getRowProps"
            striped
          />
          <EmptyHint v-else compact title="暂无明细" description="该采购单尚未添加物料行" />
        </div>
      </div>



      <ContractRelatedPanel
        reference-type="purchase_order"
        :reference-id="order.id"
        :correlation-id="order.correlation_id"
        :project-id="order.project_id"
        :batch-id="order.batch_id"
        stage="procurement"
        class="mt-section"
      />

      <ApprovalHistoryPanel
        :key="approvalReloadToken"
        entity-type="purchase_order"
        :entity-id="order.id"
        class="mt-section"
      />

      <EntityLinkagePanel

        :correlation-id="order.correlation_id"

        class="mt-section"

      />

      <HoverInfoCard
        :visible="hoverCardVisible && !!hoveredOrderItem"
        :style="hoverCardStyle"
        class="purchase-order-item-hover-info"
        @mouseenter="handleCardEnter"
        @mouseleave="handleCardLeave"
      >
        <template #header>
          <span class="hover-info-card__code">{{ hoveredOrderItem?.material?.code ?? hoveredOrderItem?.material_id }}</span>
        </template>
        <div class="hover-info-card__title">{{ hoveredOrderItem?.material?.name ?? '—' }}</div>
        <div class="hover-info-card__grid" v-if="hoveredOrderItem">
          <div>
            <dt>数量</dt>
            <dd>{{ hoveredOrderItem.quantity }}</dd>
          </div>
          <div>
            <dt>单价</dt>
            <dd>¥{{ hoveredOrderItem.unit_price }}</dd>
          </div>
          <div>
            <dt>金额</dt>
            <dd>¥{{ hoveredOrderItem.amount.toFixed(2) }}</dd>
          </div>
          <div v-if="hoveredOrderItem.material?.unit">
            <dt>单位</dt>
            <dd>{{ hoveredOrderItem.material.unit }}</dd>
          </div>
          <div v-if="hoveredOrderItem.material?.spec">
            <dt>规格</dt>
            <dd :title="hoveredOrderItem.material.spec">{{ hoveredOrderItem.material.spec }}</dd>
          </div>
          <div v-if="hoveredOrderItem.lot_no">
            <dt>批次号</dt>
            <dd>{{ hoveredOrderItem.lot_no }}</dd>
          </div>
        </div>
      </HoverInfoCard>

    </div>



    <NModal v-model:show="showEdit" preset="card" title="编辑采购单" style="max-width: 640px">

      <NInput v-model:value="editForm.remark" type="textarea" placeholder="备注" :rows="2" style="margin-bottom: 12px" />

      <NDynamicInput v-model:value="editForm.items" #="{ value }">

        <NSpace :vertical="isMobile" style="width: 100%">

          <NSelect v-model:value="value.material_id" :options="materialOptions" placeholder="物料" filterable style="min-width: 180px; flex: 1" />

          <NInputNumber v-model:value="value.quantity" :min="0.001" placeholder="数量" />

          <NInputNumber v-model:value="value.unit_price" :min="0" placeholder="单价" />

        </NSpace>

      </NDynamicInput>

      <p class="text-total" style="margin-top: 12px">合计：¥{{ editTotal.toFixed(2) }}</p>

      <template #footer>

        <NButton @click="showEdit = false">取消</NButton>

        <NButton type="primary" :loading="acting" @click="saveEdit">保存</NButton>

      </template>

    </NModal>

  </NSpin>

  <ReportPreviewModal
    v-model:show="showPreview"
    :html="previewHtml"
    :title="previewTitle"
    :filename="previewFilename"
  />

</template>



<style scoped>

/* 布局样式见 styles/page.css */

</style>

