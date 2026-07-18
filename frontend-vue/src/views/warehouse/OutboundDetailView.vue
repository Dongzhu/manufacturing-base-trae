﻿<script setup lang="ts">
import { ref, onMounted, computed } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import {
  NButton, NSpace, NTag, NDescriptions, NDescriptionsItem, NSpin,
  NModal, NForm, NFormItem, NInputNumber, NInput, NPopconfirm, useMessage,
} from 'naive-ui'
import {
  getOutboundOrder, updateOutboundOrder, deleteOutboundOrder,
  confirmOutboundOrder, reviseOutboundOrder, OUTBOUND_STATUS, type OutboundOrder,
} from '@/api/warehouse'
import { listMaterials } from '@/api/purchase'
import { listWarehouses } from '@/api/warehouse'
import EntityLinkagePanel from '@/components/EntityLinkagePanel.vue'
import TraceTimelinePanel from '@/components/TraceTimelinePanel.vue'
import EntityCapabilityTags from '@/components/EntityCapabilityTags.vue'
import ReviseAction from '@/components/ReviseAction.vue'
import { useBreakpoints } from '@/composables/useBreakpoints'
import { formatLinkCode } from '@/config/displayLabels'

const route = useRoute()
const router = useRouter()
const message = useMessage()
const { isMobile } = useBreakpoints()

const loading = ref(true)
const acting = ref(false)
const order = ref<OutboundOrder | null>(null)
const showEdit = ref(false)
const warehouses = ref<{ label: string; value: string }[]>([])
const materials = ref<{ label: string; value: string }[]>([])
const form = ref({ quantity: 1, lot_no: '', remark: '' })
const traceReloadToken = ref(0)

const orderId = computed(() => route.params.id as string)
const canEdit = computed(() => order.value?.status === 'draft')
const canConfirm = computed(() => order.value?.status === 'draft')
const canDelete = computed(() => order.value?.status === 'draft')
const canRevise = computed(() => order.value?.status === 'confirmed')

const statusType: Record<string, 'default' | 'info' | 'success'> = {
  draft: 'default',
  confirmed: 'success',
  shipped: 'info',
}

async function load() {
  loading.value = true
  try {
    const res = await getOutboundOrder(orderId.value)
    order.value = res
  } catch (e) {
    message.error(e instanceof Error ? e.message : '加载失败')
  } finally {
    loading.value = false
  }
}

async function loadOptions() {
  const [wh, mat] = await Promise.all([listWarehouses(), listMaterials({ page: 1, page_size: 100 })])
  warehouses.value = wh.map((w) => ({ label: w.name, value: w.id }))
  materials.value = mat.items.map((m) => ({ label: m.name, value: m.id }))
}

function openEdit() {
  if (!order.value) return
  form.value = { quantity: order.value.quantity, lot_no: order.value.lot_no, remark: order.value.remark ?? '' }
  showEdit.value = true
}

async function saveEdit() {
  acting.value = true
  try {
    const res = await updateOutboundOrder(orderId.value, form.value)
    order.value = res
    showEdit.value = false
    message.success('已保存')
    traceReloadToken.value += 1
  } catch (e) {
    message.error(e instanceof Error ? e.message : '保存失败')
  } finally {
    acting.value = false
  }
}

async function handleConfirm() {
  acting.value = true
  try {
    const res = await confirmOutboundOrder(orderId.value)
    order.value = res
    message.success('已确认出库，库存已扣减')
    traceReloadToken.value += 1
  } catch (e) {
    message.error(e instanceof Error ? e.message : '确认失败')
  } finally {
    acting.value = false
  }
}

async function handleDelete() {
  try {
    await deleteOutboundOrder(orderId.value)
    message.success('已删除')
    router.push({ name: 'warehouse-outbound' })
  } catch (e) {
    message.error(e instanceof Error ? e.message : '删除失败')
  }
}

async function handleRevise(reason: string) {
  acting.value = true
  try {
    const res = await reviseOutboundOrder(orderId.value, reason)
    order.value = res
    message.success('已退回草稿')
    traceReloadToken.value += 1
  } catch (e) {
    message.error(e instanceof Error ? e.message : '退回失败')
  } finally {
    acting.value = false
  }
}

onMounted(async () => {
  await loadOptions()
  await load()
})
</script>

<template>
  <div class="page">
    <NSpin v-if="loading" style="margin-top: 24px" />

    <template v-else-if="order">
      <header class="page-header page-header--detail">
        <div class="page-title-block">
          <NButton quaternary class="page-back" @click="router.push({ name: 'warehouse-outbound' })">← 返回</NButton>
          <h2>{{ order.doc_no }}</h2>
          <NTag :type="statusType[order.status] ?? 'default'">{{ OUTBOUND_STATUS[order.status] ?? order.status }}</NTag>
          <EntityCapabilityTags entity-key="outbound_orders" />
        </div>
        <NSpace :vertical="isMobile" class="page-actions">
          <NButton v-if="canEdit" @click="openEdit">编辑</NButton>
          <NPopconfirm v-if="canDelete" @positive-click="handleDelete">
            <template #trigger><NButton type="error" quaternary>删除</NButton></template>
            确认删除该出库单？
          </NPopconfirm>
          <ReviseAction v-if="canRevise" :loading="acting" @revise="handleRevise" />
          <NButton v-if="canConfirm" type="primary" :loading="acting" @click="handleConfirm">确认出库</NButton>
          <NButton v-if="order.shipment_id" @click="router.push({ name: 'shipment-detail', params: { id: order.shipment_id } })">关联发货单</NButton>
          <NButton @click="router.push({ name: 'trace-graph', query: { id: order.correlation_id } })">全链路追溯</NButton>
        </NSpace>
      </header>

      <div class="glass-card section">
        <h3>出库信息</h3>
        <NDescriptions label-placement="left" :column="isMobile ? 1 : 2" bordered>
          <NDescriptionsItem label="出库单号">{{ order.doc_no }}</NDescriptionsItem>
          <NDescriptionsItem label="状态">
            <NTag :type="statusType[order.status] ?? 'default'">{{ OUTBOUND_STATUS[order.status] ?? order.status }}</NTag>
          </NDescriptionsItem>
          <NDescriptionsItem label="物料">
            <span style="font-weight: 500">{{ order.material?.name || order.material_name || order.material_id }}</span>
            <span v-if="order.material?.spec || order.material_spec" style="color: var(--text-color-3); margin-left: 8px; font-size: 13px">
              {{ order.material?.spec || order.material_spec }}
            </span>
          </NDescriptionsItem>
          <NDescriptionsItem label="仓库">{{ order.warehouse?.name || order.warehouse_id }}</NDescriptionsItem>
          <NDescriptionsItem label="批次号">{{ order.lot_no }}</NDescriptionsItem>
          <NDescriptionsItem label="数量">{{ order.quantity }}</NDescriptionsItem>
          <NDescriptionsItem label="链路短码">{{ formatLinkCode(order.correlation_id) }}</NDescriptionsItem>
          <NDescriptionsItem label="备注">{{ order.remark ?? '-' }}</NDescriptionsItem>
          <NDescriptionsItem label="创建时间">{{ order.created_at?.slice(0, 19) }}</NDescriptionsItem>
        </NDescriptions>
      </div>

      <TraceTimelinePanel
        :correlation-id="order.correlation_id"
        :highlight-entity-id="order.id"
        :reload-token="traceReloadToken"
        class="mt-section"
      />

      <EntityLinkagePanel :correlation-id="order.correlation_id" :project-id="order.project_id" :batch-id="order.batch_id" class="mt-section" />

      <NModal v-model:show="showEdit" preset="card" title="编辑出库单" style="max-width: 480px">
        <NForm label-placement="top">
          <NFormItem label="批次号"><NInput v-model:value="form.lot_no" /></NFormItem>
          <NFormItem label="数量"><NInputNumber v-model:value="form.quantity" :min="0.001" style="width: 100%" /></NFormItem>
          <NFormItem label="备注"><NInput v-model:value="form.remark" type="textarea" :rows="2" /></NFormItem>
        </NForm>
        <template #footer>
          <NButton @click="showEdit = false">取消</NButton>
          <NButton type="primary" :loading="acting" @click="saveEdit">保存</NButton>
        </template>
      </NModal>
    </template>

    <p v-else class="meta">出库单不存在或加载失败</p>
  </div>
</template>

<style scoped>
/* 布局样式见 styles/page.css */
</style>
