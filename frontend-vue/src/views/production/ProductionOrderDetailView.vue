<script setup lang="ts">
import { ref, onMounted, computed } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import {
  NDescriptions, NDescriptionsItem, NTag, NButton, NSpace, NInputNumber, NInput, NModal, NSpin, NPopconfirm, useMessage,
} from 'naive-ui'
import {
  getProductionOrder, productionAction, reportWork, updateProductionOrder, reviseProductionOrder, deleteProductionOrder,
  PRODUCTION_STATUS, type ProductionOrder,
} from '@/api/production'
import { useBreakpoints } from '@/composables/useBreakpoints'
import { useEntityPermission } from '@/composables/useEntityPermission'
import { formatLinkCode } from '@/config/displayLabels'
import EntityLinkagePanel from '@/components/EntityLinkagePanel.vue'
import EntityCapabilityTags from '@/components/EntityCapabilityTags.vue'
import ReviseAction from '@/components/ReviseAction.vue'
import TraceTimelinePanel from '@/components/TraceTimelinePanel.vue'

const route = useRoute()
const router = useRouter()
const message = useMessage()
const { isMobile } = useBreakpoints()
const { canWorkflowAction } = useEntityPermission()

const loading = ref(true)
const acting = ref(false)
const order = ref<ProductionOrder | null>(null)
const traceReloadToken = ref(0)
const showReport = ref(false)
const showEdit = ref(false)
const reportQty = ref(1)
const editRemark = ref('')
const editPlannedQty = ref(1)

const canEdit = computed(() => order.value?.status === 'planned')
const canRevise = computed(() => {
  const s = order.value?.status
  return s != null && ['released', 'in_progress', 'paused', 'quality_check'].includes(s)
})

const orderId = computed(() => route.params.id as string)

const actions = computed(() => {
  const s = order.value?.status
  const map: Record<string, { key: string; label: string }[]> = {
    planned: [{ key: 'release', label: '下达' }],
    released: [{ key: 'start', label: '开工' }],
    in_progress: [
      { key: 'report', label: '报工' },
      { key: 'inspect', label: '送检' },
      { key: 'pause', label: '暂停' },
    ],
    paused: [{ key: 'resume', label: '恢复' }],
    quality_check: [{ key: 'complete', label: '完工' }],
    completed: [{ key: 'close', label: '关闭' }],
  }
  return (map[s ?? ''] ?? []).filter((a) => canWorkflowAction('production_orders', a.key))
})

async function load() {
  loading.value = true
  try {
    const res = await getProductionOrder(orderId.value)
    order.value = res
    traceReloadToken.value += 1
  } catch (e) {
    message.error(e instanceof Error ? e.message : '加载失败')
  } finally {
    loading.value = false
  }
}

async function doAction(key: string) {
  if (key === 'report') {
    showReport.value = true
    return
  }
  acting.value = true
  try {
    const res = await productionAction(orderId.value, key)
    order.value = res
    traceReloadToken.value += 1
    message.success('操作成功')
  } catch (e) {
    message.error(e instanceof Error ? e.message : '操作失败')
  } finally {
    acting.value = false
  }
}

async function submitReport() {
  acting.value = true
  try {
    await reportWork(orderId.value, { qty: reportQty.value })
    message.success('报工成功')
    showReport.value = false
    await load()
  } catch (e) {
    message.error(e instanceof Error ? e.message : '报工失败')
  } finally {
    acting.value = false
  }
}

function openEdit() {
  editRemark.value = order.value?.remark ?? ''
  editPlannedQty.value = order.value?.planned_qty ?? 1
  showEdit.value = true
}

async function saveEdit() {
  acting.value = true
  try {
    const res = await updateProductionOrder(orderId.value, { remark: editRemark.value, planned_qty: editPlannedQty.value })
    order.value = res
    traceReloadToken.value += 1
    showEdit.value = false
    message.success('已保存')
  } catch (e) {
    message.error(e instanceof Error ? e.message : '保存失败')
  } finally {
    acting.value = false
  }
}

async function handleRevise(reason: string) {
  acting.value = true
  try {
    const res = await reviseProductionOrder(orderId.value, reason)
    order.value = res
    traceReloadToken.value += 1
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
    await deleteProductionOrder(orderId.value)
    message.success('已删除')
    router.push({ name: 'production-orders' })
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
        <NTag>{{ PRODUCTION_STATUS[order.status]?.label ?? order.status }}</NTag>
        <EntityCapabilityTags entity-key="production_orders" />
      </div>
      <NSpace :vertical="isMobile" class="page-actions">
        <NButton v-if="canEdit" @click="openEdit">编辑</NButton>
        <ReviseAction v-if="canRevise" :loading="acting" @revise="handleRevise" />
        <NButton v-for="act in actions" :key="act.key" type="primary" :loading="acting" @click="doAction(act.key)">
          {{ act.label }}
        </NButton>
        <NButton @click="router.push({ name: 'trace-graph', query: { id: order.correlation_id } })">全链路图谱</NButton>
        <NPopconfirm v-if="order.status === 'planned'" @positive-click="handleDelete">
          <template #trigger>
            <NButton quaternary type="error" :loading="acting">删除</NButton>
          </template>
          确认删除该生产工单？
        </NPopconfirm>
      </NSpace>
    </header>

    <div class="glass-card section">
      <h3>工单信息</h3>
      <NDescriptions :column="isMobile ? 1 : 2" bordered>
        <NDescriptionsItem label="产品">{{ order.product?.name }}</NDescriptionsItem>
        <NDescriptionsItem label="计划/实际">{{ order.planned_qty }} / {{ order.actual_qty }}</NDescriptionsItem>
        <NDescriptionsItem label="链路标识">{{ formatLinkCode(order.correlation_id) }}</NDescriptionsItem>
      </NDescriptions>
    </div>

    <TraceTimelinePanel
      :correlation-id="order.correlation_id"
      :highlight-entity-id="order.id"
      :reload-token="traceReloadToken"
      class="mt-section"
    />

    <EntityLinkagePanel :correlation-id="order.correlation_id" class="mt-section" />

    <NModal v-model:show="showReport" preset="dialog" title="工序报工">
      <NInputNumber v-model:value="reportQty" :min="1" style="width: 100%; margin: 16px 0" />
      <template #action>
        <NButton type="primary" :loading="acting" @click="submitReport">确认报工</NButton>
      </template>
    </NModal>

    <NModal v-model:show="showEdit" preset="card" title="编辑工单" style="max-width: 400px">
      <NInputNumber v-model:value="editPlannedQty" :min="1" style="width: 100%; margin-bottom: 12px" />
      <NInput v-model:value="editRemark" type="textarea" placeholder="备注" :rows="3" />
      <template #footer>
        <NButton @click="showEdit = false">取消</NButton>
        <NButton type="primary" :loading="acting" @click="saveEdit">保存</NButton>
      </template>
    </NModal>
    </div>
  </NSpin>
</template>

<style scoped>
/* 布局样式见 styles/page.css */
</style>
