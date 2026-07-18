<script setup lang="ts">
/**
 * 收付款管理（资金核算总览）
 *
 * 业务背景：使用系统的单位可能既存在收款（向客户）也存在付款（向供应商/海关）。
 * 两种结算模型并行：
 *   - 项目结算：项目验收后整体开票
 *   - 货物结算：按单批货物分别开票
 *
 * 本页作为资金管理统一入口，整合：
 *   - 收款管理（备付金 / 保证金 / 货款）
 *   - 付款管理（备付金 / 保证金 / 货款）
 */
import { ref, computed, h } from 'vue'
import { useRouter } from 'vue-router'
import {
  NCard, NSpace, NGrid, NGi, NTabs, NTabPane,
  NTag, NEmpty, NButton, NDataTable, NSpin, useMessage,
  type DataTableColumns,
} from 'naive-ui'
import { roundAmount } from '@/utils/quantityValidator'
import {
  getCashReceiptStats,
  listCashReceipts,
  type CashReceiptStats,
  type CashReceipt,
  CASH_RECEIPT_FUND_LABELS,
  CASH_RECEIPT_STATUS_LABELS,
} from '@/api/finance'
import { useWorkScope, useScopeReload } from '@/composables/useWorkScope'

const router = useRouter()
const message = useMessage()
const { scopeParams } = useWorkScope()

const loading = ref(false)
const receivableStats = ref<CashReceiptStats[]>([])
const payableStats = ref<CashReceiptStats[]>([])
const recentTransactions = ref<CashReceipt[]>([])
const pendingApprovals = ref<CashReceipt[]>([])

async function loadStats() {
  loading.value = true
  try {
    const [recv, pay, recent, pendingRecv, pendingPay] = await Promise.all([
      getCashReceiptStats('receivable'),
      getCashReceiptStats('payable'),
      listCashReceipts({ page: 1, page_size: 10, ...scopeParams.value }),
      listCashReceipts({ page: 1, page_size: 10, status: 'submitted', direction: 'receivable', ...scopeParams.value }),
      listCashReceipts({ page: 1, page_size: 10, status: 'submitted', direction: 'payable', ...scopeParams.value }),
    ])
    receivableStats.value = recv ?? []
    payableStats.value = pay ?? []
    recentTransactions.value = recent?.items ?? []
    pendingApprovals.value = [
      ...(pendingRecv?.items ?? []),
      ...(pendingPay?.items ?? []),
    ].slice(0, 5)
  } catch (e) {
    message.error(e instanceof Error ? e.message : '统计加载失败')
  } finally {
    loading.value = false
  }
}

useScopeReload(loadStats, { immediate: true })

function totalAmount(list: CashReceiptStats[] | null | undefined) {
  const arr = Array.isArray(list) ? list : []
  return roundAmount(arr.reduce((s, x) => s + (x.amount ?? 0), 0))
}

function amountByFund(list: CashReceiptStats[] | null | undefined, fund: string) {
  return (list ?? []).find(x => x.fund_type === fund)?.amount ?? 0
}

const totalReceivable = computed(() => totalAmount(receivableStats.value))
const totalPayable = computed(() => totalAmount(payableStats.value))
const netCashFlow = computed(() => totalReceivable.value - totalPayable.value)

const currentMonth = computed(() => {
  const now = new Date()
  const year = now.getFullYear()
  const month = String(now.getMonth() + 1).padStart(2, '0')
  return `${year}-${month}`
})

const monthReceivable = computed(() => {
  const month = currentMonth.value
  return roundAmount(recentTransactions.value
    .filter(t => t.direction === 'receivable' && t.receipt_date?.startsWith(month))
    .reduce((s, t) => s + (t.amount ?? 0), 0))
})

const monthPayable = computed(() => {
  const month = currentMonth.value
  return roundAmount(recentTransactions.value
    .filter(t => t.direction === 'payable' && t.receipt_date?.startsWith(month))
    .reduce((s, t) => s + (t.amount ?? 0), 0))
})

const monthReceived = computed(() => {
  const month = currentMonth.value
  return roundAmount(recentTransactions.value
    .filter(t => t.direction === 'receivable' && ['posted', 'reconciled'].includes(t.status) && t.receipt_date?.startsWith(month))
    .reduce((s, t) => s + (t.amount ?? 0), 0))
})

const monthPaid = computed(() => {
  const month = currentMonth.value
  return roundAmount(recentTransactions.value
    .filter(t => t.direction === 'payable' && ['posted', 'reconciled'].includes(t.status) && t.receipt_date?.startsWith(month))
    .reduce((s, t) => s + (t.amount ?? 0), 0))
})

const pendingCount = computed(() => pendingApprovals.value.length)

const kpiCards = computed(() => [
  {
    title: '应收账款',
    value: totalReceivable.value,
    prefix: '¥',
    sub: `本月应收 ${formatAmount(monthReceivable.value)}`,
    colorVar: '--color-primary',
    route: '/finance/receivable',
  },
  {
    title: '应付账款',
    value: totalPayable.value,
    prefix: '¥',
    sub: `本月应付 ${formatAmount(monthPayable.value)}`,
    colorVar: '--color-warning',
    route: '/finance/payable',
  },
  {
    title: '本月已收',
    value: monthReceived.value,
    prefix: '¥',
    sub: '本月已记账收款',
    colorVar: '--color-success',
    route: '/finance/payments',
  },
  {
    title: '本月已付',
    value: monthPaid.value,
    prefix: '¥',
    sub: '本月已记账付款',
    colorVar: '--color-error',
    route: '/finance/payable',
  },
  {
    title: '净现金流',
    value: Math.abs(netCashFlow.value),
    prefix: netCashFlow.value >= 0 ? '+¥' : '-¥',
    sub: netCashFlow.value >= 0 ? '现金流正向' : '现金流负向',
    colorVar: netCashFlow.value >= 0 ? '--color-success' : '--color-error',
    route: '/finance/cash-hub',
  },
  {
    title: '待审核单据',
    value: pendingCount.value,
    sub: pendingCount.value > 0 ? `待处理：${pendingCount.value} 笔` : '暂无待审批',
    colorVar: '--color-info',
    highlight: pendingCount.value > 0,
    route: '/finance/receivable',
  },
])

const quickActions = computed(() => [
  { label: '收款管理', path: '/finance/receivable', type: 'primary' as const, icon: '📈' },
  { label: '付款管理', path: '/finance/payable', type: 'warning' as const, icon: '📉' },
  { label: '备付金收款', path: '/finance/receivable/imprest', type: 'default' as const, icon: '💰' },
  { label: '保证金收款', path: '/finance/receivable/guarantee', type: 'default' as const, icon: '🛡️' },
  { label: '货款收款', path: '/finance/receivable/goods', type: 'default' as const, icon: '📦' },
  { label: '财务结算', path: '/finance/invoices', type: 'info' as const, icon: '🧾' },
])

const transactionColumns: DataTableColumns<CashReceipt> = [
  {
    title: '单号',
    key: 'receipt_no',
    minWidth: 140,
    ellipsis: { tooltip: true },
    render: (row) => h(
      NButton,
      {
        quaternary: true,
        type: 'primary',
        size: 'small',
        onClick: () => goToDetail(row),
      },
      { default: () => row.receipt_no }
    ),
  },
  {
    title: '往来单位',
    key: 'counterparty_name',
    minWidth: 160,
    ellipsis: { tooltip: true },
  },
  {
    title: '类型',
    key: 'direction',
    width: 80,
    render: (row) => h(
      NTag,
      {
        size: 'small',
        type: row.direction === 'receivable' ? 'success' : 'error',
        bordered: false,
        round: true,
      },
      { default: () => row.direction === 'receivable' ? '收款' : '付款' }
    ),
  },
  {
    title: '资金性质',
    key: 'fund_type',
    width: 100,
    render: (row) => CASH_RECEIPT_FUND_LABELS[row.fund_type] ?? row.fund_type,
  },
  {
    title: '金额',
    key: 'amount',
    width: 140,
    align: 'right',
    render: (row) => h(
      'span',
      {
        style: {
          fontWeight: 600,
          color: row.direction === 'receivable' ? 'var(--color-success)' : 'var(--color-error)',
          fontVariantNumeric: 'tabular-nums',
        },
      },
      `${row.direction === 'receivable' ? '+' : '-'}${formatAmount(row.amount ?? 0)}`
    ),
  },
  {
    title: '状态',
    key: 'status',
    width: 90,
    render: (row) => {
      const statusInfo = CASH_RECEIPT_STATUS_LABELS[row.status] ?? { label: row.status, type: 'default' as const }
      return h(NTag, { size: 'small', type: statusInfo.type, round: true }, { default: () => statusInfo.label })
    },
  },
  {
    title: '日期',
    key: 'receipt_date',
    width: 90,
    render: (row) => formatDate(row.receipt_date),
  },
]

function goReceivable(fund?: string) {
  if (fund) {
    router.push(`/finance/receivable/${fund}`)
  } else {
    router.push('/finance/receivable')
  }
}

function goPayable(fund?: string) {
  if (fund) {
    router.push(`/finance/payable/${fund}`)
  } else {
    router.push('/finance/payable')
  }
}

function goToDetail(item: CashReceipt) {
  const path = item.direction === 'receivable' ? '/finance/receivable' : '/finance/payable'
  router.push(path)
}

function go(path: string) {
  router.push(path)
}

function formatAmount(amount: number): string {
  return `¥${amount.toLocaleString('zh-CN', { minimumFractionDigits: 2, maximumFractionDigits: 2 })}`
}

function formatDate(dateStr: string | undefined): string {
  if (!dateStr) return '-'
  return dateStr.slice(5, 10)
}

function getStatusTag(status: string) {
  return CASH_RECEIPT_STATUS_LABELS[status] ?? { label: status, type: 'default' as const }
}
</script>

<template>
  <div class="page dashboard cash-hub">
    <header class="page-header page-header--top dashboard-header">
      <div class="dashboard-greeting">
        <h2>收付款管理</h2>
        <p class="subtitle">资金核算统一入口：支持收款 / 付款双向，备付金 / 保证金 / 货款 三种资金性质</p>
      </div>
      <NSpace align="center" class="dashboard-header-meta" :size="12" wrap>
        <NButton quaternary size="small" :loading="loading" @click="loadStats">
          刷新数据
        </NButton>
      </NSpace>
    </header>

    <NSpin :show="loading">
      <!-- KPI 统计卡片 -->
      <NGrid :cols="6" :x-gap="12" :y-gap="12" class="dashboard-kpi-grid" responsive="screen" item-responsive>
        <NGi v-for="kpi in kpiCards" :key="kpi.title" span="6 m:3 l:2 xl:1">
          <NCard
            class="kpi-card glass-card"
            :class="{ 'kpi-card--alert': kpi.highlight }"
            :bordered="false"
            hoverable
            @click="go(kpi.route)"
          >
            <div class="kpi-title">{{ kpi.title }}</div>
            <div class="kpi-value" :style="{ color: `var(${kpi.colorVar})` }">
              {{ kpi.prefix }}{{ kpi.value.toLocaleString('zh-CN', { minimumFractionDigits: 2, maximumFractionDigits: 2 }) }}
            </div>
            <div class="kpi-trend">{{ kpi.sub }}</div>
          </NCard>
        </NGi>
      </NGrid>

      <!-- 快捷操作 -->
      <NCard class="glass-card mt-section" :bordered="false">
        <template #header>
          <div class="dashboard-card-header">
            <span>快捷操作</span>
            <span class="dashboard-card-hint">快速进入常用功能</span>
          </div>
        </template>
        <div class="quick-actions">
          <NButton
            v-for="action in quickActions"
            :key="action.label"
            :type="action.type"
            @click="go(action.path)"
          >
            <span class="action-icon">{{ action.icon }}</span>
            {{ action.label }}
          </NButton>
        </div>
      </NCard>

      <!-- 资金分布 + 待办事项 -->
      <NGrid :cols="3" :x-gap="16" :y-gap="16" class="mt-section" responsive="screen" item-responsive>
        <NGi span="3 m:3 l:2">
          <NCard class="glass-card" :bordered="false">
            <template #header>
              <div class="dashboard-card-header">
                <span>资金构成</span>
                <span class="dashboard-card-hint">备付金 / 保证金 / 货款分布</span>
              </div>
            </template>
            <NTabs type="line" animated>
              <NTabPane name="receivable" tab="收款构成">
                <NGrid :cols="3" :x-gap="12" :y-gap="12" responsive="screen" item-responsive class="fund-grid-inner">
                  <NGi span="3 m:1">
                    <NCard hoverable class="fund-card" :bordered="false" @click="goReceivable('imprest')">
                      <div class="fund-card-inner">
                        <div class="fund-icon-wrap" style="background: var(--color-primary-light); color: var(--color-primary);">💰</div>
                        <div class="fund-info">
                          <div class="fund-name">备付金管理</div>
                          <div class="fund-desc">预收/预付的周转性资金</div>
                        </div>
                        <div class="fund-amount" style="color: var(--color-primary);">{{ formatAmount(amountByFund(receivableStats, 'imprest')) }}</div>
                      </div>
                    </NCard>
                  </NGi>
                  <NGi span="3 m:1">
                    <NCard hoverable class="fund-card" :bordered="false" @click="goReceivable('guarantee')">
                      <div class="fund-card-inner">
                        <div class="fund-icon-wrap" style="background: var(--color-warning-light); color: var(--color-warning);">🛡️</div>
                        <div class="fund-info">
                          <div class="fund-name">保证金管理</div>
                          <div class="fund-desc">履约/质量/投标保证金</div>
                        </div>
                        <div class="fund-amount" style="color: var(--color-warning);">{{ formatAmount(amountByFund(receivableStats, 'guarantee')) }}</div>
                      </div>
                    </NCard>
                  </NGi>
                  <NGi span="3 m:1">
                    <NCard hoverable class="fund-card" :bordered="false" @click="goReceivable('goods')">
                      <div class="fund-card-inner">
                        <div class="fund-icon-wrap" style="background: var(--color-success-light); color: var(--color-success);">📦</div>
                        <div class="fund-info">
                          <div class="fund-name">货款管理</div>
                          <div class="fund-desc">主营业务收入 - 销货款</div>
                        </div>
                        <div class="fund-amount" style="color: var(--color-success);">{{ formatAmount(amountByFund(receivableStats, 'goods')) }}</div>
                      </div>
                    </NCard>
                  </NGi>
                </NGrid>
              </NTabPane>

              <NTabPane name="payable" tab="付款构成">
                <NGrid :cols="3" :x-gap="12" :y-gap="12" responsive="screen" item-responsive class="fund-grid-inner">
                  <NGi span="3 m:1">
                    <NCard hoverable class="fund-card" :bordered="false" @click="goPayable('imprest')">
                      <div class="fund-card-inner">
                        <div class="fund-icon-wrap" style="background: var(--color-primary-light); color: var(--color-primary);">💰</div>
                        <div class="fund-info">
                          <div class="fund-name">备付金支付</div>
                          <div class="fund-desc">预付给供应商的周转金</div>
                        </div>
                        <div class="fund-amount" style="color: var(--color-primary);">{{ formatAmount(amountByFund(payableStats, 'imprest')) }}</div>
                      </div>
                    </NCard>
                  </NGi>
                  <NGi span="3 m:1">
                    <NCard hoverable class="fund-card" :bordered="false" @click="goPayable('guarantee')">
                      <div class="fund-card-inner">
                        <div class="fund-icon-wrap" style="background: var(--color-warning-light); color: var(--color-warning);">🛡️</div>
                        <div class="fund-info">
                          <div class="fund-name">保证金支付</div>
                          <div class="fund-desc">投标/履约/质量保证金</div>
                        </div>
                        <div class="fund-amount" style="color: var(--color-warning);">{{ formatAmount(amountByFund(payableStats, 'guarantee')) }}</div>
                      </div>
                    </NCard>
                  </NGi>
                  <NGi span="3 m:1">
                    <NCard hoverable class="fund-card" :bordered="false" @click="goPayable('goods')">
                      <div class="fund-card-inner">
                        <div class="fund-icon-wrap" style="background: var(--color-error-light); color: var(--color-error);">📦</div>
                        <div class="fund-info">
                          <div class="fund-name">货款支付</div>
                          <div class="fund-desc">主营业务成本 - 进货款</div>
                        </div>
                        <div class="fund-amount" style="color: var(--color-error);">{{ formatAmount(amountByFund(payableStats, 'goods')) }}</div>
                      </div>
                    </NCard>
                  </NGi>
                </NGrid>
              </NTabPane>
            </NTabs>
          </NCard>
        </NGi>

        <NGi span="3 m:3 l:1">
          <NCard class="glass-card" :bordered="false">
            <template #header>
              <div class="dashboard-card-header">
                <span>待办事项</span>
                <NTag v-if="pendingApprovals.length > 0" type="warning" size="small" round>
                  {{ pendingApprovals.length }}
                </NTag>
              </div>
            </template>
            <div v-if="pendingApprovals.length === 0" class="empty-hint empty-hint--compact">
              <NEmpty description="暂无待办事项" />
            </div>
            <div v-else class="todo-list">
              <div v-for="item in pendingApprovals" :key="item.id" class="todo-item" @click="goToDetail(item)">
                <div class="todo-info">
                  <div class="todo-title">{{ item.receipt_no }}</div>
                  <div class="todo-sub">
                    {{ item.counterparty_name }} · {{ CASH_RECEIPT_FUND_LABELS[item.fund_type] }}
                  </div>
                </div>
                <div class="todo-right">
                  <div class="todo-amount" :class="item.direction === 'receivable' ? 'amount-receivable' : 'amount-payable'">
                    {{ formatAmount(item.amount) }}
                  </div>
                  <NTag size="small" :type="getStatusTag(item.status).type" round style="margin-top: 4px;">
                    {{ getStatusTag(item.status).label }}
                  </NTag>
                </div>
              </div>
            </div>
            <div v-if="pendingApprovals.length > 0" class="more-link">
              <NButton text type="primary" size="small" @click="goReceivable()">
                查看全部 →
              </NButton>
            </div>
          </NCard>
        </NGi>
      </NGrid>

      <!-- 最近交易 -->
      <NCard class="glass-card table-wrap table-wrap--auto mt-section" :bordered="false" title="最近交易">
        <div v-if="!loading && recentTransactions.length === 0" class="empty-hint empty-hint--compact">
          <NEmpty description="暂无交易记录" />
        </div>
        <NDataTable
          v-else
          :columns="transactionColumns"
          :data="recentTransactions"
          :loading="loading"
          :bordered="false"
          :single-line="false"
          size="small"
          striped
          :pagination="false"
          class="transaction-table"
        />
      </NCard>

      <!-- 业务规范说明 -->
      <NCard class="glass-card mt-section norm-card" :bordered="false" title="财务规范说明">
        <ul class="norm-list">
          <li><strong>收 / 付双向：</strong>同一单位既可作为客户（应收）也可作为供应商（应付），资金流向清晰区分。</li>
          <li><strong>资金性质：</strong>严格区分 备付金（周转性）、保证金（担保性）、货款（经营性）三类，便于总账核算。</li>
          <li><strong>审批流程：</strong>制单 → 提交 → 审核 → 记账 → 核销，符合财务内控要求。</li>
          <li><strong>凭证对接：</strong>记账后生成凭证号，可与总账系统、应收/应付模块无缝对接。</li>
        </ul>
      </NCard>
    </NSpin>
  </div>
</template>

<style scoped>
.cash-hub {
  min-width: 0;
}

/* ========== KPI 卡片样式 ========== */
.cash-hub .kpi-value {
  font-variant-numeric: tabular-nums;
}

/* ========== 快捷操作 ========== */
.quick-actions {
  display: flex;
  flex-wrap: wrap;
  gap: var(--space-sm);
}

.action-icon {
  margin-right: 4px;
}

/* ========== 资金性质卡片 ========== */
.fund-grid-inner {
  margin-top: var(--space-xs);
}

.fund-card {
  cursor: pointer;
  transition: transform 0.2s ease, box-shadow 0.2s ease;
}

.fund-card:hover {
  transform: translateY(-2px);
}

.fund-card-inner {
  display: flex;
  align-items: center;
  gap: var(--space-sm);
}

.fund-icon-wrap {
  width: 44px;
  height: 44px;
  border-radius: var(--radius-md);
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 22px;
  flex-shrink: 0;
}

.fund-info {
  flex: 1;
  min-width: 0;
}

.fund-name {
  font-size: var(--font-size-base);
  font-weight: 600;
  color: var(--text-primary);
  margin-bottom: 2px;
}

.fund-desc {
  font-size: var(--font-size-sm);
  color: var(--text-secondary);
  line-height: 1.4;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.fund-amount {
  font-size: var(--font-size-base);
  font-weight: 700;
  font-variant-numeric: tabular-nums;
  flex-shrink: 0;
}

/* ========== 待办事项 ========== */
.todo-list {
  display: flex;
  flex-direction: column;
  gap: var(--space-xs);
}

.todo-item {
  display: flex;
  align-items: center;
  justify-content: space-between;
  width: 100%;
  padding: var(--space-sm) var(--space-xs);
  border-radius: var(--radius-sm);
  cursor: pointer;
  transition: background-color 0.15s ease;
  gap: var(--space-sm);
}

.todo-item:hover {
  background: var(--color-bg-hover);
}

.todo-info {
  display: flex;
  flex-direction: column;
  gap: 2px;
  flex: 1;
  min-width: 0;
}

.todo-title {
  font-size: var(--font-size-base);
  font-weight: 500;
  color: var(--text-primary);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.todo-sub {
  font-size: var(--font-size-sm);
  color: var(--text-secondary);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.todo-right {
  display: flex;
  flex-direction: column;
  align-items: flex-end;
  flex-shrink: 0;
}

.todo-amount {
  font-size: var(--font-size-base);
  font-weight: 600;
  font-variant-numeric: tabular-nums;
}

.amount-receivable {
  color: var(--color-success);
}

.amount-payable {
  color: var(--color-error);
}

.more-link {
  margin-top: var(--space-sm);
  text-align: right;
  padding-top: var(--space-sm);
  border-top: 1px solid var(--border-color);
}

/* ========== 交易表格 ========== */
.transaction-table :deep(.n-data-table-th) {
  font-weight: 600;
}

/* ========== 规范说明 ========== */
.norm-list {
  margin: 0;
  padding-left: 18px;
  line-height: 1.9;
  color: var(--text-secondary);
}

.norm-list strong {
  color: var(--text-primary);
  margin-right: 4px;
}

/* ========== 响应式适配 ========== */
@media (max-width: 767px) {
  .fund-card-inner {
    flex-direction: column;
    text-align: center;
  }

  .fund-info {
    text-align: center;
  }

  .fund-amount {
    text-align: center;
  }

  .quick-actions {
    gap: var(--space-xs);
  }

  .quick-actions :deep(.n-button) {
    flex: 1 1 calc(50% - 4px);
    min-width: 0;
  }
}

@media (max-width: 480px) {
  .quick-actions :deep(.n-button) {
    flex: 1 1 100%;
  }
}
</style>
