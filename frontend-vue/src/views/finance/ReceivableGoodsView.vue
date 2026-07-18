<script setup lang="ts">
/**
 * 货款管理（收款）
 */
import { ref, computed, onMounted } from 'vue'
import { NGrid, NGi, NCard, NStatistic, useMessage } from 'naive-ui'
import { listCashReceipts, type CashReceipt } from '@/api/finance'
import CashReceiptList from './CashReceiptList.vue'
import { useWorkScope, useScopeReload } from '@/composables/useWorkScope'
import { useBreakpoints } from '@/composables/useBreakpoints'

const goods = 'goods' as const

const message = useMessage()
const { scopeParams } = useWorkScope()
const { isMobile } = useBreakpoints()

const loading = ref(false)
const allReceipts = ref<CashReceipt[]>([])

function formatAmount(v: number | undefined | null): string {
  if (v == null || Number.isNaN(v)) return '0.00'
  return Number(v).toFixed(2).replace(/\B(?=(\d{3})+(?!\d))/g, ',')
}

async function loadStats() {
  loading.value = true
  try {
    const res = await listCashReceipts({
      page: 1,
      page_size: 1000,
      direction: 'receivable',
      fund_type: 'goods',
      ...scopeParams.value,
    })
    allReceipts.value = res?.items ?? []
  } catch (e) {
    message.error(e instanceof Error ? e.message : '数据加载失败')
  } finally {
    loading.value = false
  }
}

onMounted(loadStats)
useScopeReload(loadStats)

const totalAmount = computed(() =>
  allReceipts.value.reduce((sum, item) => sum + (item.amount ?? 0), 0)
)

const receivedAmount = computed(() =>
  allReceipts.value
    .filter(item => item.status === 'approved' || item.status === 'posted' || item.status === 'reconciled')
    .reduce((sum, item) => sum + (item.amount ?? 0), 0)
)

const pendingAmount = computed(() =>
  allReceipts.value
    .filter(item => item.status === 'submitted')
    .reduce((sum, item) => sum + (item.amount ?? 0), 0)
)

const draftAmount = computed(() =>
  allReceipts.value
    .filter(item => item.status === 'draft')
    .reduce((sum, item) => sum + (item.amount ?? 0), 0)
)

const totalCount = computed(() => allReceipts.value.length)
</script>

<template>
  <div class="page finance-page">
    <NGrid :cols="isMobile ? 1 : 4" :x-gap="16" :y-gap="16" responsive="screen" item-responsive class="stat-grid">
      <NGi :span="isMobile ? 1 : (isMobile ? 2 : 1)">
        <NCard class="stat-card stat-card--primary" :loading="loading" :bordered="false">
          <div class="stat-label">货款收款总额</div>
          <NStatistic :value="formatAmount(totalAmount)">
            <template #prefix>¥</template>
          </NStatistic>
          <div class="stat-desc">
            累计收款单据总额
          </div>
        </NCard>
      </NGi>
      <NGi :span="isMobile ? 1 : (isMobile ? 2 : 1)">
        <NCard class="stat-card stat-card--success" :loading="loading" :bordered="false">
          <div class="stat-label">已到账金额</div>
          <NStatistic :value="formatAmount(receivedAmount)">
            <template #prefix>¥</template>
          </NStatistic>
          <div class="stat-desc">
            已审核 / 已记账
          </div>
        </NCard>
      </NGi>
      <NGi :span="isMobile ? 1 : (isMobile ? 2 : 1)">
        <NCard class="stat-card stat-card--warning" :loading="loading" :bordered="false">
          <div class="stat-label">待审核金额</div>
          <NStatistic :value="formatAmount(pendingAmount)">
            <template #prefix>¥</template>
          </NStatistic>
          <div class="stat-desc">
            等待审核处理
          </div>
        </NCard>
      </NGi>
      <NGi :span="isMobile ? 1 : (isMobile ? 2 : 1)">
        <NCard class="stat-card stat-card--info" :loading="loading" :bordered="false">
          <div class="stat-label">单据总数</div>
          <NStatistic :value="totalCount" />
          <div class="stat-desc">
            货款收款单据
          </div>
        </NCard>
      </NGi>
    </NGrid>

    <CashReceiptList
      title="货款管理"
      subtitle="主营业务收入 - 销售货款回收"
      direction="receivable" :fund-type="goods" :show-create="true"
      :show-filter="true"
    />
  </div>
</template>

<style scoped>
.finance-page {
  padding: var(--space-md);
  display: flex;
  flex-direction: column;
  gap: var(--space-md);
}

.stat-grid {
  margin-bottom: var(--space-xs);
}

.stat-card {
  border-radius: var(--radius-md);
  transition: transform 0.2s ease, box-shadow 0.2s ease;
  overflow: hidden;
}

.stat-card:hover {
  transform: translateY(-2px);
  box-shadow: 0 4px 12px rgba(0, 0, 0, 0.08);
}

.stat-card--primary {
  border-left: 4px solid var(--color-primary, #165DFF);
  background: linear-gradient(135deg, var(--color-primary-light, rgba(22, 93, 255, 0.05)) 0%, transparent 100%);
}

.stat-card--success {
  border-left: 4px solid var(--color-success, #00B42A);
  background: linear-gradient(135deg, var(--color-success-light, rgba(0, 180, 42, 0.05)) 0%, transparent 100%);
}

.stat-card--warning {
  border-left: 4px solid var(--color-warning, #F77234);
  background: linear-gradient(135deg, var(--color-warning-light, rgba(247, 114, 52, 0.05)) 0%, transparent 100%);
}

.stat-card--info {
  border-left: 4px solid var(--color-info, #722ED1);
  background: linear-gradient(135deg, var(--color-info-light, rgba(114, 46, 209, 0.05)) 0%, transparent 100%);
}

.stat-label {
  font-size: 14px;
  color: var(--text-secondary);
  margin-bottom: 8px;
  font-weight: 500;
}

.stat-desc {
  font-size: 12px;
  color: var(--text-tertiary);
  margin-top: 8px;
}

@media (max-width: 768px) {
  .finance-page {
    padding: var(--space-sm);
  }
}
</style>
