<script setup lang="ts">
import { ref, onMounted, computed } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import {
  NDescriptions, NDescriptionsItem, NTag, NButton, NSpace, NSpin, NCard, NGrid, NGi,
  useMessage,
} from 'naive-ui'
import request from '@/api/request'
import { useBreakpoints } from '@/composables/useBreakpoints'
import { CASH_RECEIPT_STATUS_LABELS, CASH_RECEIPT_FUND_LABELS } from '@/api/finance'

const route = useRoute()
const router = useRouter()
const message = useMessage()
const { isMobile } = useBreakpoints()

const loading = ref(true)
const receipt = ref<any>(null)

const receiptId = computed(() => route.params.id as string)

function formatAmount(v: number | undefined | null): string {
  if (v == null || Number.isNaN(v)) return '¥0.00'
  return `¥${Number(v).toFixed(2).replace(/\B(?=(\d{3})+(?!\d))/g, ',')}`
}

function formatDate(v: string | undefined | null): string {
  if (!v) return '-'
  return v.slice(0, 10)
}

function getDirectionLabel(d: string | undefined | null) {
  if (d === 'receivable') return { label: '收款', type: 'success' as const }
  if (d === 'payable') return { label: '付款', type: 'warning' as const }
  return { label: d ?? '-', type: 'default' as const }
}

async function load() {
  loading.value = true
  try {
    const res = await request.get<unknown, any>(`/finance/cash-receipts/${receiptId.value}`)
    receipt.value = res
  } catch (e) {
    message.error(e instanceof Error ? e.message : '加载失败')
  } finally {
    loading.value = false
  }
}

onMounted(load)
</script>

<template>
  <NSpin :show="loading">
    <div v-if="receipt" class="page detail-page">
      <header class="page-header page-header--detail">
        <div class="page-title-block">
          <NButton quaternary class="page-back" @click="router.back()">← 返回</NButton>
          <h2>收付款单详情</h2>
          <NTag
            v-if="receipt"
            size="small"
            round
            :type="(CASH_RECEIPT_STATUS_LABELS[receipt.status]?.type ?? 'default') as any"
          >
            {{ CASH_RECEIPT_STATUS_LABELS[receipt.status]?.label ?? receipt.status }}
          </NTag>
        </div>
        <NSpace :vertical="isMobile" class="page-actions">
          <NButton @click="router.push({ name: 'finance-payments' })">收付款列表</NButton>
          <NButton @click="router.push({ name: 'finance-invoices' })">发票列表</NButton>
        </NSpace>
      </header>

      <!-- 金额摘要卡片 -->
      <NGrid :cols="isMobile ? 1 : 3" :x-gap="16" :y-gap="16" class="summary-grid" responsive="screen" item-responsive>
        <NGi :span="isMobile ? 1 : 1">
          <NCard class="summary-card summary-card--primary" :bordered="false">
            <div class="summary-label">{{ getDirectionLabel(receipt.direction).label }}金额</div>
            <div class="summary-value summary-value--large">{{ formatAmount(receipt.amount) }}</div>
          </NCard>
        </NGi>
        <NGi :span="isMobile ? 1 : 1">
          <NCard class="summary-card summary-card--info" :bordered="false">
            <div class="summary-label">单据编号</div>
            <div class="summary-value summary-value--code">{{ receipt.receipt_no ?? '-' }}</div>
          </NCard>
        </NGi>
        <NGi :span="isMobile ? 1 : 1">
          <NCard class="summary-card summary-card--success" :bordered="false">
            <div class="summary-label">收付款日期</div>
            <div class="summary-value">{{ formatDate(receipt.receipt_date) }}</div>
          </NCard>
        </NGi>
      </NGrid>

      <!-- 基本信息 -->
      <NCard class="section glass-card" :bordered="false">
        <template #header>
          <div class="section-header">
            <h3>基本信息</h3>
          </div>
        </template>
        <NDescriptions :column="isMobile ? 1 : 2" label-placement="left" bordered>
          <NDescriptionsItem label="单据编号">{{ receipt.receipt_no ?? '-' }}</NDescriptionsItem>
          <NDescriptionsItem label="方向">
            <NTag
              size="small"
              round
              :type="getDirectionLabel(receipt.direction).type"
            >
              {{ getDirectionLabel(receipt.direction).label }}
            </NTag>
          </NDescriptionsItem>
          <NDescriptionsItem label="资金类型">
            {{ CASH_RECEIPT_FUND_LABELS[receipt.fund_type] ?? receipt.fund_type ?? '-' }}
          </NDescriptionsItem>
          <NDescriptionsItem label="金额">{{ formatAmount(receipt.amount) }}</NDescriptionsItem>
          <NDescriptionsItem label="往来单位">{{ receipt.counterparty_name ?? '-' }}</NDescriptionsItem>
          <NDescriptionsItem label="收付款方式">{{ receipt.payment_method ?? '-' }}</NDescriptionsItem>
          <NDescriptionsItem label="收付款日期">{{ formatDate(receipt.receipt_date) }}</NDescriptionsItem>
          <NDescriptionsItem label="状态">
            <NTag
              size="small"
              round
              :type="(CASH_RECEIPT_STATUS_LABELS[receipt.status]?.type ?? 'default') as any"
            >
              {{ CASH_RECEIPT_STATUS_LABELS[receipt.status]?.label ?? receipt.status }}
            </NTag>
          </NDescriptionsItem>
          <NDescriptionsItem v-if="receipt.remark" label="备注" :span="isMobile ? 1 : 2">
            {{ receipt.remark }}
          </NDescriptionsItem>
        </NDescriptions>
      </NCard>
    </div>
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

.summary-value--code {
  font-size: 16px;
  font-family: var(--font-mono, monospace);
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

@media (max-width: 768px) {
  .detail-page {
    padding: var(--space-sm);
  }
}
</style>
