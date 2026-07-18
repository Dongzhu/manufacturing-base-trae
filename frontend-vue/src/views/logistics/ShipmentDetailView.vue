<script setup lang="ts">
import { ref, onMounted, computed } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { NButton, NSpace, NTimeline, NTimelineItem, NInput, NSpin, NTag, NModal, NPopconfirm, NDescriptions, NDescriptionsItem, useMessage } from 'naive-ui'
import { getShipment, shipmentAction, confirmDelivery, updateShipment, reviseShipment, deleteShipment, previewShipmentReport, generateShipmentReport, SHIPMENT_STATUS, SHIPMENT_TRACK_DESC, SHIPMENT_STATUS_TYPE, type Shipment } from '@/api/logistics'
import { useBreakpoints } from '@/composables/useBreakpoints'
import { useEntityPermission } from '@/composables/useEntityPermission'
import { useEntityReport } from '@/composables/useEntityReport'
import { formatLinkCode } from '@/config/displayLabels'
import ReportActions from '@/components/ReportActions.vue'
import ReportPreviewModal from '@/components/ReportPreviewModal.vue'
import EntityLinkagePanel from '@/components/EntityLinkagePanel.vue'
import EntityCapabilityTags from '@/components/EntityCapabilityTags.vue'
import ReviseAction from '@/components/ReviseAction.vue'
import TraceTimelinePanel from '@/components/TraceTimelinePanel.vue'
import { SHIPMENT_ACTION_LABELS } from '@/api/logistics'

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
  entityType: 'shipment',
  entityId: () => shipment.value?.id ?? '',
  preview: () => previewShipmentReport(shipment.value!.id),
  generate: () => generateShipmentReport(shipment.value!.id),
  previewTitle: () => `发货报告 · ${shipment.value?.shipment_no ?? ''}`,
  previewFilename: () => `${shipment.value?.shipment_no ?? 'shipment'}-report.html`,
  generateSuccessMessage: (hasPdf) => (hasPdf ? '发货版式报告已生成' : '发货报告已生成'),
})

const loading = ref(false)
const acting = ref(false)
const shipment = ref<Shipment | null>(null)
const traceReloadToken = ref(0)
const signer = ref('')
const showEdit = ref(false)
const editCarrier = ref('')
const editTracking = ref('')

const canEdit = computed(() => shipment.value?.status === 'created')
const canRevise = computed(() => {
  const s = shipment.value?.status
  return s != null && ['shipped', 'in_transit', 'exception'].includes(s)
})

const actions = computed(() => {
  const s = shipment.value?.status
  const map: Record<string, string[]> = {
    created: ['shipped'],
    shipped: ['in_transit'],
    in_transit: ['exception'],
    exception: ['in_transit'],
    delivered: ['closed'],
  }
  return (map[s ?? ''] ?? []).filter((a) => canWorkflowAction('shipments', a))
})

async function load() {
  loading.value = true
  try {
    const res = await getShipment(route.params.id as string)
    shipment.value = res
  } catch (e) {
    message.error(e instanceof Error ? e.message : '加载失败')
  } finally {
    loading.value = false
  }
}

async function doAction(action: string) {
  if (acting.value) return
  acting.value = true
  try {
    const res = await shipmentAction(shipment.value!.id, action)
    shipment.value = res
    traceReloadToken.value += 1
    message.success('操作成功')
  } catch (e) {
    message.error(e instanceof Error ? e.message : '操作失败')
  } finally {
    acting.value = false
  }
}

async function submitSign() {
  if (!signer.value.trim()) {
    message.warning('请填写签收人')
    return
  }
  try {
    await confirmDelivery(shipment.value!.id, signer.value.trim())
    message.success('签收成功，已自动生成开票草稿')
    shipment.value = await getShipment(route.params.id as string)
    traceReloadToken.value += 1
  } catch (e) {
    message.error(e instanceof Error ? e.message : '签收失败')
  }
}

function openEdit() {
  editCarrier.value = shipment.value?.carrier ?? ''
  editTracking.value = shipment.value?.tracking_no ?? ''
  showEdit.value = true
}

async function saveEdit() {
  acting.value = true
  try {
    const res = await updateShipment(shipment.value!.id, { carrier: editCarrier.value, tracking_no: editTracking.value })
    shipment.value = res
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
    const res = await reviseShipment(shipment.value!.id, reason)
    shipment.value = res
    traceReloadToken.value += 1
    message.success('已退回修正')
  } catch (e) {
    message.error(e instanceof Error ? e.message : '修正失败')
  } finally {
    acting.value = false
  }
}

async function handleDelete() {
  try {
    await deleteShipment(shipment.value!.id)
    message.success('已删除')
    router.push({ name: 'shipments' })
  } catch (e) {
    message.error(e instanceof Error ? e.message : '删除失败')
  }
}

onMounted(load)
</script>

<template>
  <div class="page">
    <NSpin v-if="loading" class="page-loading" />

    <template v-else-if="shipment">
      <header class="page-header page-header--detail">
        <div class="page-title-block">
          <NButton quaternary class="page-back" @click="router.back()">← 返回</NButton>
          <h2>{{ shipment.shipment_no }}</h2>
          <NTag :type="SHIPMENT_STATUS_TYPE[shipment.status] ?? 'default'">{{ SHIPMENT_STATUS[shipment.status] ?? shipment.status }}</NTag>
          <EntityCapabilityTags entity-key="shipments" />
        </div>
        <NSpace :vertical="isMobile" class="page-actions">
          <NButton v-if="canEdit" @click="openEdit">编辑</NButton>
          <NPopconfirm v-if="canEdit" @positive-click="handleDelete">
            <template #trigger><NButton type="error" quaternary>删除</NButton></template>
            确认删除该发货单？
          </NPopconfirm>
          <ReviseAction v-if="canRevise" :loading="acting" @revise="handleRevise" />
          <NButton v-for="a in actions" :key="a" type="primary" :loading="acting" @click="doAction(a)">{{ SHIPMENT_ACTION_LABELS[a] ?? SHIPMENT_STATUS[a] ?? a }}</NButton>
          <ReportActions
            :generating="generating"
            :report-url="reportUrl"
            :pdf-report-url="pdfReportUrl"
            generate-label="生成发货报告"
            @preview="onPreview"
            @generate="onGenerate"
          />
          <NButton @click="router.push({ name: 'trace-graph', query: { id: shipment.correlation_id } })">全链路追溯</NButton>
        </NSpace>
      </header>

      <div class="glass-card section">
        <h3>基本信息</h3>
        <NDescriptions :column="isMobile ? 1 : 2" label-placement="left" bordered>
          <NDescriptionsItem label="发货单号">{{ shipment.shipment_no }}</NDescriptionsItem>
          <NDescriptionsItem label="状态">
            <NTag :type="SHIPMENT_STATUS_TYPE[shipment.status] ?? 'default'">{{ SHIPMENT_STATUS[shipment.status] ?? shipment.status }}</NTag>
          </NDescriptionsItem>
          <NDescriptionsItem label="链路标识">{{ formatLinkCode(shipment.correlation_id) }}</NDescriptionsItem>
          <NDescriptionsItem label="关联销售订单">
            <span v-if="shipment.sales_order">{{ shipment.sales_order.order_no }}</span>
            <span v-else>-</span>
          </NDescriptionsItem>
          <NDescriptionsItem label="客户">
            {{ shipment.sales_order?.customer?.name ?? '-' }}
          </NDescriptionsItem>
          <NDescriptionsItem label="承运商">{{ shipment.carrier || '-' }}</NDescriptionsItem>
          <NDescriptionsItem label="运单号">{{ shipment.tracking_no || '-' }}</NDescriptionsItem>
          <NDescriptionsItem label="发货日期">
            {{ shipment.shipping_date?.slice(0, 10) ?? '-' }}
          </NDescriptionsItem>
          <NDescriptionsItem label="预计到达">
            {{ shipment.estimated_arrival?.slice(0, 10) ?? '-' }}
          </NDescriptionsItem>
          <NDescriptionsItem label="实际到达">
            {{ shipment.actual_arrival?.slice(0, 19) ?? '-' }}
          </NDescriptionsItem>
          <NDescriptionsItem label="创建时间">{{ shipment.created_at?.slice(0, 19) }}</NDescriptionsItem>
          <NDescriptionsItem v-if="shipment.delivery_proof_url" label="交付凭证" :span="2">
            <a :href="shipment.delivery_proof_url" target="_blank" rel="noreferrer">查看凭证</a>
          </NDescriptionsItem>
        </NDescriptions>
      </div>

      <div class="glass-card section mt-section">
        <h3>物流轨迹</h3>
        <NTimeline v-if="shipment.tracks?.length">
          <NTimelineItem
            v-for="(t, i) in shipment.tracks"
            :key="i"
            :title="SHIPMENT_STATUS[t.status] ?? t.status"
            :time="t.tracked_at?.slice(0, 19)"
          >
            <p class="meta">{{ t.description || SHIPMENT_TRACK_DESC[t.status] || '状态已更新' }}</p>
            <p v-if="t.location" class="meta" style="color: #86909c; font-size: 13px;">📍 {{ t.location }}</p>
          </NTimelineItem>
        </NTimeline>
        <p v-else class="meta">暂无轨迹记录</p>
      </div>

      <TraceTimelinePanel
        :correlation-id="shipment.correlation_id"
        :highlight-entity-id="shipment.id"
        :reload-token="traceReloadToken"
        title="全链路追溯时间轴"
        class="mt-section"
      />

      <div v-if="shipment.status === 'in_transit'" class="glass-card section mt-section">
        <h3>客户签收</h3>
        <NInput v-model:value="signer" placeholder="签收人" style="max-width: 280px; margin-bottom: 12px" />
        <NButton type="primary" :disabled="!signer.trim()" @click="submitSign">确认签收</NButton>
      </div>

      <EntityLinkagePanel :correlation-id="shipment.correlation_id" class="mt-section" />

      <NModal v-model:show="showEdit" preset="card" title="编辑发货单" style="max-width: 400px">
        <NInput v-model:value="editCarrier" placeholder="承运商" style="margin-bottom: 12px" />
        <NInput v-model:value="editTracking" placeholder="运单号" />
        <template #footer>
          <NButton @click="showEdit = false">取消</NButton>
          <NButton type="primary" :loading="acting" @click="saveEdit">保存</NButton>
        </template>
      </NModal>
    </template>

    <p v-else class="meta">发货单不存在或加载失败</p>

    <ReportPreviewModal
      v-model:show="showPreview"
      :html="previewHtml"
      :title="previewTitle"
      :filename="previewFilename"
    />
  </div>
</template>

<style scoped>
/* 布局样式见 styles/page.css */
</style>
