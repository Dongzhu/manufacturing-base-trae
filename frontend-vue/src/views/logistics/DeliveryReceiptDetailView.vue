<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { NButton, NDescriptions, NDescriptionsItem, NInput, NModal, NPopconfirm, NSpin, NSpace, NTag, useMessage } from 'naive-ui'
import { CARGO_CONDITION, DELIVERY_RECEIPT_STATUS, DELIVERY_SIGN_METHOD, getDeliveryReceipt, voidDeliveryReceipt, type DeliveryReceipt } from '@/api/logistics'
import ScopeLink from '@/components/ScopeLink.vue'
import TraceTimelinePanel from '@/components/TraceTimelinePanel.vue'
import { formatLinkCode } from '@/config/displayLabels'

const route = useRoute()
const router = useRouter()
const message = useMessage()
const loading = ref(false)
const acting = ref(false)
const receipt = ref<DeliveryReceipt | null>(null)
const showVoid = ref(false)
const voidReason = ref('')
const traceReloadToken = ref(0)

const statusType = computed(() => {
  if (receipt.value?.status === 'signed') return 'success'
  if (receipt.value?.status === 'exception') return 'warning'
  if (receipt.value?.status === 'voided') return 'error'
  return 'info'
})

async function load() {
  loading.value = true
  try {
    receipt.value = await getDeliveryReceipt(route.params.id as string)
    traceReloadToken.value += 1
  } catch (e) {
    message.error(e instanceof Error ? e.message : '加载失败')
  } finally {
    loading.value = false
  }
}

async function submitVoid() {
  if (!voidReason.value.trim()) {
    message.warning('请填写作废原因')
    return
  }
  acting.value = true
  try {
    receipt.value = await voidDeliveryReceipt(receipt.value!.id, voidReason.value.trim())
    showVoid.value = false
    message.success('回单已作废')
    await load()
  } catch (e) {
    message.error(e instanceof Error ? e.message : '作废失败')
  } finally {
    acting.value = false
  }
}

onMounted(load)
</script>

<template>
  <div class="page">
    <NSpin v-if="loading" class="page-loading" />

    <template v-else-if="receipt">
      <header class="page-header page-header--detail">
        <div class="page-title-block">
          <NButton quaternary class="page-back" @click="router.back()">← 返回</NButton>
          <h2>{{ receipt.receipt_no }}</h2>
          <NTag :type="statusType">{{ DELIVERY_RECEIPT_STATUS[receipt.status] ?? receipt.status }}</NTag>
        </div>
        <NSpace :wrap="true" :size="12">
          <NButton v-if="receipt.shipment_id" @click="router.push({ name: 'shipment-detail', params: { id: receipt.shipment_id } })">查看发货单</NButton>
          <NPopconfirm v-if="receipt.status !== 'voided'" @positive-click="showVoid = true">
            <template #trigger><NButton type="error" quaternary>作废回单</NButton></template>
            作废后该回单不再作为有效签收凭证，确认继续？
          </NPopconfirm>
          <NButton @click="router.push({ name: 'trace-graph', query: { id: receipt.correlation_id } })">全链路追溯</NButton>
        </NSpace>
      </header>

      <div class="glass-card section">
        <h3>签收信息</h3>
        <NDescriptions :column="2" label-placement="left" bordered>
          <NDescriptionsItem label="关联范围">
            <ScopeLink :project-id="receipt.project_id" :batch-id="receipt.batch_id" />
          </NDescriptionsItem>
          <NDescriptionsItem label="链路标识">{{ formatLinkCode(receipt.correlation_id) }}</NDescriptionsItem>
          <NDescriptionsItem label="发货单号">{{ receipt.shipment?.shipment_no ?? '-'}}</NDescriptionsItem>
          <NDescriptionsItem label="客户">{{ receipt.customer?.name ?? receipt.shipment?.sales_order?.customer?.name ?? '-'}}</NDescriptionsItem>
          <NDescriptionsItem label="签收人">{{ receipt.signer_name }}</NDescriptionsItem>
          <NDescriptionsItem label="联系电话">{{ receipt.signer_phone || '-'}}</NDescriptionsItem>
          <NDescriptionsItem label="签收身份">{{ receipt.signer_role || '-'}}</NDescriptionsItem>
          <NDescriptionsItem label="签收方式">{{ DELIVERY_SIGN_METHOD[receipt.sign_method ?? ''] ?? receipt.sign_method }}</NDescriptionsItem>
          <NDescriptionsItem label="签收时间">{{ receipt.signed_at?.slice(0, 19) }}</NDescriptionsItem>
          <NDescriptionsItem label="实收数量">{{ receipt.received_quantity ?? 0 }}</NDescriptionsItem>
          <NDescriptionsItem label="异常数量">{{ receipt.exception_quantity ?? 0 }}</NDescriptionsItem>
          <NDescriptionsItem label="包装件数">{{ receipt.package_count ?? 0 }}</NDescriptionsItem>
          <NDescriptionsItem label="货物状态">{{ CARGO_CONDITION[receipt.cargo_condition ?? 'intact'] ?? receipt.cargo_condition }}</NDescriptionsItem>
          <NDescriptionsItem label="签收地点">{{ receipt.sign_location || '-'}}</NDescriptionsItem>
          <NDescriptionsItem label="凭证链接">
            <a v-if="receipt.proof_url" :href="receipt.proof_url" target="_blank" rel="noreferrer">{{ receipt.proof_url }}</a>
            <span v-else>-</span>
          </NDescriptionsItem>
          <NDescriptionsItem label="附件链接">
            <a v-if="receipt.attachment_url" :href="receipt.attachment_url" target="_blank" rel="noreferrer">{{ receipt.attachment_url }}</a>
            <span v-else>-</span>
          </NDescriptionsItem>
          <NDescriptionsItem label="异常说明">{{ receipt.exception_reason || '无'}}</NDescriptionsItem>
          <NDescriptionsItem label="备注">{{ receipt.remark || '-'}}</NDescriptionsItem>
        </NDescriptions>
      </div>

      <TraceTimelinePanel
        :correlation-id="receipt.correlation_id"
        :highlight-entity-id="receipt.id"
        :reload-token="traceReloadToken"
        title="交付签收追溯时间轴"
        class="mt-section"
      />

      <NModal v-model:show="showVoid" preset="card" title="作废签收回单" style="max-width: 420px">
        <NInput v-model:value="voidReason" type="textarea" placeholder="请填写作废原因" />
        <template #footer>
          <NButton @click="showVoid = false">取消</NButton>
          <NButton type="error" :loading="acting" @click="submitVoid">确认作废</NButton>
        </template>
      </NModal>
    </template>

    <p v-else class="meta">签收回单不存在或加载失败</p>
  </div>
</template>
