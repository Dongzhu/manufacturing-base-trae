<script setup lang="ts">
import { ref, onMounted, computed } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import {
  NDescriptions, NDescriptionsItem, NTag, NButton, NSpace, NSpin, NModal, NInputNumber,
  NCard, NGrid, NGi, useMessage,
} from 'naive-ui'
import {
  getInvoice, sendInvoice, recordPayment, updateInvoice, deleteInvoice, INVOICE_STATUS, type Invoice,
} from '@/api/finance'
import EntityLinkagePanel from '@/components/EntityLinkagePanel.vue'
import ContractRelatedPanel from '@/components/ContractRelatedPanel.vue'
import EntityCapabilityTags from '@/components/EntityCapabilityTags.vue'
import TraceTimelinePanel from '@/components/TraceTimelinePanel.vue'
import { useBreakpoints } from '@/composables/useBreakpoints'
import { formatLinkCode } from '@/config/displayLabels'

const route = useRoute()
const router = useRouter()
const message = useMessage()
const { isMobile } = useBreakpoints()

const loading = ref(true)
const acting = ref(false)
const invoice = ref<Invoice | null>(null)
const traceReloadToken = ref(0)
const showEdit = ref(false)
const editAmount = ref(0)

const invoiceId = computed(() => route.params.id as string)
const canEdit = computed(() => invoice.value?.status === 'draft')

function formatAmount(v: number | undefined | null): string {
  if (v == null || Number.isNaN(v)) return '¥0.00'
  return `¥${Number(v).toFixed(2).replace(/\B(?=(\d{3})+(?!\d))/g, ',')}`
}

function formatDate(v: string | undefined | null): string {
  if (!v) return '-'
  return v.slice(0, 10)
}

async function load() {
  loading.value = true
  try {
    const res = await getInvoice(invoiceId.value)
    invoice.value = res
    editAmount.value = res.total_amount
    traceReloadToken.value += 1
  } catch (e) {
    message.error(e instanceof Error ? e.message : '加载失败')
  } finally {
    loading.value = false
  }
}

async function handleSend() {
  acting.value = true
  try {
    const res = await sendInvoice(invoiceId.value)
    invoice.value = res
    traceReloadToken.value += 1
    message.success('发票已发送')
  } catch (e) {
    message.error(e instanceof Error ? e.message : '操作失败')
  } finally {
    acting.value = false
  }
}

async function handlePay() {
  if (!invoice.value) return
  acting.value = true
  try {
    await recordPayment(invoiceId.value, { amount: invoice.value.total_amount })
    message.success('收款登记成功')
    await load()
  } catch (e) {
    message.error(e instanceof Error ? e.message : '操作失败')
  } finally {
    acting.value = false
  }
}

async function handleDelete() {
  acting.value = true
  try {
    await deleteInvoice(invoiceId.value)
    message.success('已删除')
    router.push({ name: 'finance-invoices' })
  } catch (e) {
    message.error(e instanceof Error ? e.message : '删除失败')
  } finally {
    acting.value = false
  }
}

async function saveEdit() {
  acting.value = true
  try {
    const res = await updateInvoice(invoiceId.value, { total_amount: editAmount.value })
    invoice.value = res
    showEdit.value = false
    message.success('已保存')
  } catch (e) {
    message.error(e instanceof Error ? e.message : '保存失败')
  } finally {
    acting.value = false
  }
}

onMounted(load)
</script>

<template>
  <NSpin :show="loading">
    <div v-if="invoice" class="page detail-page">
      <header class="page-header page-header--detail">
        <div class="page-title-block">
          <NButton quaternary class="page-back" @click="router.back()">← 返回</NButton>
          <h2>{{ invoice.invoice_no }}</h2>
          <NTag
            size="small"
            round
            :type="(INVOICE_STATUS[invoice.status]?.type ?? 'default') as any"
          >
            {{ INVOICE_STATUS[invoice.status]?.label ?? invoice.status }}
          </NTag>
          <EntityCapabilityTags entity-key="invoices" />
        </div>
        <NSpace :vertical="isMobile" class="page-actions">
          <NButton v-if="canEdit" @click="showEdit = true">编辑</NButton>
          <NButton v-if="invoice.status === 'draft'" type="primary" :loading="acting" @click="handleSend">发送</NButton>
          <NButton v-if="invoice.status === 'sent'" type="primary" :loading="acting" @click="handlePay">登记收款</NButton>
          <NButton @click="router.push({ name: 'finance-payments' })">收款记录</NButton>
          <NButton v-if="canEdit" type="error" ghost :loading="acting" @click="handleDelete">删除</NButton>
          <NButton
            v-if="invoice.correlation_id"
            @click="router.push({ name: 'trace-graph', query: { id: invoice.correlation_id } })"
          >
            全链路追溯
          </NButton>
        </NSpace>
      </header>

      <!-- 金额摘要卡片 -->
      <NGrid :cols="isMobile ? 1 : 3" :x-gap="16" :y-gap="16" class="summary-grid" responsive="screen" item-responsive>
        <NGi :span="isMobile ? 1 : 1">
          <NCard class="summary-card summary-card--primary" :bordered="false">
            <div class="summary-label">发票金额</div>
            <div class="summary-value summary-value--large">{{ formatAmount(invoice.total_amount) }}</div>
          </NCard>
        </NGi>
        <NGi :span="isMobile ? 1 : 1">
          <NCard class="summary-card summary-card--warning" :bordered="false">
            <div class="summary-label">税额</div>
            <div class="summary-value">{{ formatAmount(invoice.tax_amount) }}</div>
          </NCard>
        </NGi>
        <NGi :span="isMobile ? 1 : 1">
          <NCard class="summary-card summary-card--info" :bordered="false">
            <div class="summary-label">客户</div>
            <div class="summary-value summary-value--text">{{ invoice.customer?.name ?? '-' }}</div>
          </NCard>
        </NGi>
      </NGrid>

      <!-- 发票信息 -->
      <NCard class="section glass-card" :bordered="false">
        <template #header>
          <div class="section-header">
            <h3>发票信息</h3>
          </div>
        </template>
        <NDescriptions :column="isMobile ? 1 : 2" bordered>
          <NDescriptionsItem label="发票号码">{{ invoice.invoice_no }}</NDescriptionsItem>
          <NDescriptionsItem label="状态">
            <NTag
              size="small"
              round
              :type="(INVOICE_STATUS[invoice.status]?.type ?? 'default') as any"
            >
              {{ INVOICE_STATUS[invoice.status]?.label ?? invoice.status }}
            </NTag>
          </NDescriptionsItem>
          <NDescriptionsItem label="客户">{{ invoice.customer?.name ?? '-' }}</NDescriptionsItem>
          <NDescriptionsItem label="金额">{{ formatAmount(invoice.total_amount) }}</NDescriptionsItem>
          <NDescriptionsItem label="税额">{{ formatAmount(invoice.tax_amount) }}</NDescriptionsItem>
          <NDescriptionsItem label="不含税金额">{{ formatAmount((invoice.total_amount ?? 0) - (invoice.tax_amount ?? 0)) }}</NDescriptionsItem>
          <NDescriptionsItem label="开票日期">{{ formatDate(invoice.issue_date) }}</NDescriptionsItem>
          <NDescriptionsItem label="到期日">{{ formatDate(invoice.due_date) }}</NDescriptionsItem>
          <NDescriptionsItem label="链路标识" :span="isMobile ? 1 : 2">{{ formatLinkCode(invoice.correlation_id) }}</NDescriptionsItem>
        </NDescriptions>
      </NCard>

      <TraceTimelinePanel
        v-if="invoice.correlation_id"
        :correlation-id="invoice.correlation_id"
        :highlight-entity-id="invoice.id"
        :reload-token="traceReloadToken"
        class="mt-section"
      />

      <ContractRelatedPanel
        reference-type="invoice"
        :reference-id="invoice.id"
        :correlation-id="invoice.correlation_id"
        stage="procurement"
        class="mt-section"
      />
      <EntityLinkagePanel v-if="invoice.correlation_id" :correlation-id="invoice.correlation_id" class="mt-section" />
    </div>

    <NModal v-model:show="showEdit" preset="card" title="编辑发票" style="max-width: 400px">
      <div class="modal-hint">修改发票总金额</div>
      <NInputNumber v-model:value="editAmount" :min="0.01" :precision="2" :step="0.01" style="width: 100%" />
      <template #footer>
        <NSpace justify="end">
          <NButton @click="showEdit = false">取消</NButton>
          <NButton type="primary" :loading="acting" @click="saveEdit">保存</NButton>
        </NSpace>
      </template>
    </NModal>
  </NSpin>
</template>

<style scoped>
.detail-page {
  padding: var(--space-md);
  display: flex;
  flex-direction: column;
  gap: var(--space-md);
}

.summary-grid {
  margin-bottom: var(--space-xs);
}

.summary-card {
  border-radius: var(--radius-md);
  transition: transform 0.2s ease, box-shadow 0.2s ease;
  overflow: hidden;
}

.summary-card:hover {
  transform: translateY(-2px);
  box-shadow: 0 4px 12px rgba(0, 0, 0, 0.08);
}

.summary-card--primary {
  border-left: 4px solid var(--color-primary, #165DFF);
  background: linear-gradient(135deg, var(--color-primary-light, rgba(22, 93, 255, 0.05)) 0%, transparent 100%);
}

.summary-card--success {
  border-left: 4px solid var(--color-success, #00B42A);
  background: linear-gradient(135deg, var(--color-success-light, rgba(0, 180, 42, 0.05)) 0%, transparent 100%);
}

.summary-card--warning {
  border-left: 4px solid var(--color-warning, #F77234);
  background: linear-gradient(135deg, var(--color-warning-light, rgba(247, 114, 52, 0.05)) 0%, transparent 100%);
}

.summary-card--info {
  border-left: 4px solid var(--color-info, #722ED1);
  background: linear-gradient(135deg, var(--color-info-light, rgba(114, 46, 209, 0.05)) 0%, transparent 100%);
}

.summary-label {
  font-size: 14px;
  color: var(--text-secondary);
  margin-bottom: 8px;
  font-weight: 500;
}

.summary-value {
  font-size: 20px;
  font-weight: 700;
  color: var(--text-primary);
  font-feature-settings: 'tnum';
  word-break: break-all;
}

.summary-value--large {
  font-size: clamp(24px, 5vw, 32px);
  color: var(--color-primary, #165DFF);
}

.summary-value--text {
  font-size: 18px;
  font-weight: 600;
}

.section {
  border-radius: var(--radius-md);
}

.section-header h3 {
  margin: 0;
  font-size: 16px;
  font-weight: 600;
  color: var(--text-primary);
}

.modal-hint {
  font-size: var(--font-size-sm);
  color: var(--text-secondary);
  margin-bottom: var(--space-sm);
}

@media (max-width: 768px) {
  .detail-page {
    padding: var(--space-sm);
  }
}
</style>
