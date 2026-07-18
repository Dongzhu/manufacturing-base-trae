<script setup lang="ts">
/**
 * 财务管理总览 - 财务模块统一入口
 *
 * 功能概览：
 * 1. 核心财务指标看板（应收、应付、已收、已付、现金流）
 * 2. 资金性质分布（备付金/保证金/货款）
 * 3. 快捷操作入口
 * 4. 待办事项提醒
 * 5. 子模块快速导航
 * 6. 最近交易记录
 */
import { ref, computed, h } from 'vue'
import { useRouter } from 'vue-router'
import {
  NCard, NGrid, NGi, NButton, NTabs, NTabPane,
  NTag, NProgress, NSpin, NSpace, NDataTable, useMessage,
  type DataTableColumns,
} from 'naive-ui'
import { roundAmount } from '@/utils/quantityValidator'
import {
  listInvoices,
  listPayments,
  getCashReceiptStats,
  listCashReceipts,
  type CashReceiptStats,
  type Invoice,
  type CashReceipt,
} from '@/api/finance'
import EmptyHint from '@/components/EmptyHint.vue'
import { useWorkScope, useScopeReload } from '@/composables/useWorkScope'
import { useScrollX } from '@/composables/useScrollX'

const router = useRouter()
const message = useMessage()
const { scopeParams, isScoped, label: scopeLabel } = useWorkScope()

const loading = ref(false)

const invoiceCount = ref(0)
const invoiceAmount = ref(0)
const paymentAmount = ref(0)
const pendingReceivable = ref(0)

const receivableStats = ref<CashReceiptStats[]>([])
const payableStats = ref<CashReceiptStats[]>([])

const pendingApprovals = ref<CashReceipt[]>([])
const overdueInvoices = ref<Invoice[]>([])

const recentTransactions = ref<CashReceipt[]>([])

async function loadDashboardData() {
  loading.value = true
  try {
    const [invRes, payRes, recvStats, payStats, pendingRes, recentRes] = await Promise.all([
      listInvoices({ page: 1, page_size: 200, ...scopeParams.value }),
      listPayments({ page: 1, page_size: 200, ...scopeParams.value }),
      getCashReceiptStats('receivable', scopeParams.value),
      getCashReceiptStats('payable', scopeParams.value),
      listCashReceipts({ page: 1, page_size: 10, status: 'submitted', direction: 'receivable', ...scopeParams.value }),
      listCashReceipts({ page: 1, page_size: 10, direction: 'receivable', ...scopeParams.value }),
    ])

    const invItems = invRes?.items ?? []
    invoiceCount.value = invRes?.total ?? invItems.length
    invoiceAmount.value = roundAmount(invItems.reduce((s, x) => s + (x.total_amount ?? 0), 0))
    paymentAmount.value = roundAmount((payRes?.items ?? []).reduce((s, x) => s + (x.amount ?? 0), 0))
    pendingReceivable.value = Math.max(invoiceAmount.value - paymentAmount.value, 0)

    receivableStats.value = recvStats ?? []
    payableStats.value = payStats ?? []
    pendingApprovals.value = pendingRes?.items ?? []
    recentTransactions.value = recentRes?.items ?? []

    overdueInvoices.value = invItems.filter((inv: Invoice) => inv.status === 'overdue').slice(0, 5)
  } catch (e) {
    message.error(e instanceof Error ? e.message : '数据加载失败')
  } finally {
    loading.value = false
  }
}

useScopeReload(loadDashboardData, { immediate: true })

function totalAmount(list: CashReceiptStats[] | null | undefined) {
  const arr = Array.isArray(list) ? list : []
  return arr.reduce((s, x) => s + (x.amount ?? 0), 0)
}

function amountByFund(list: CashReceiptStats[] | null | undefined, fund: string) {
  return (list ?? []).find(x => x.fund_type === fund)?.amount ?? 0
}

const totalReceivable = computed(() => totalAmount(receivableStats.value))
const totalPayable = computed(() => totalAmount(payableStats.value))
const netCashFlow = computed(() => totalReceivable.value - totalPayable.value)

const receivableImprest = computed(() => amountByFund(receivableStats.value, 'imprest'))
const receivableGuarantee = computed(() => amountByFund(receivableStats.value, 'guarantee'))
const receivableGoods = computed(() => amountByFund(receivableStats.value, 'goods'))

const payableImprest = computed(() => amountByFund(payableStats.value, 'imprest'))
const payableGuarantee = computed(() => amountByFund(payableStats.value, 'guarantee'))
const payableGoods = computed(() => amountByFund(payableStats.value, 'goods'))

const kpiCards = computed(() => [
  {
    title: '应收账款总额',
    value: totalReceivable.value,
    prefix: '¥',
    sub: pendingApprovals.value.length > 0 ? `${pendingApprovals.value.length} 笔待审批` : '应收款项合计',
    colorVar: '--color-primary',
    highlight: pendingApprovals.value.length > 0,
    route: '/finance/receivable',
  },
  {
    title: '应付账款总额',
    value: totalPayable.value,
    prefix: '¥',
    sub: '应付款项合计',
    colorVar: '--color-warning',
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
    title: '待审批单据',
    value: pendingApprovals.value.length,
    sub: pendingApprovals.value.length > 0 ? `待处理：${pendingApprovals.value.length} 笔` : '暂无待审批',
    colorVar: '--color-info',
    highlight: pendingApprovals.value.length > 0,
    route: '/finance/cash-hub',
  },
])

const fundModules = [
  {
    key: 'cash-hub',
    title: '收付款管理',
    desc: '资金核算统一入口，支持收/付双向',
    icon: '💰',
    path: '/finance/cash-hub',
    colorVar: '--color-primary',
    bgVar: '--color-primary-light',
  },
  {
    key: 'receivable',
    title: '收款管理',
    desc: '备付金/保证金/货款 收款全流程',
    icon: '📈',
    path: '/finance/receivable',
    colorVar: '--color-success',
    bgVar: '--color-success-light',
  },
  {
    key: 'payable',
    title: '付款管理',
    desc: '备付金/保证金/货款 付款全流程',
    icon: '📉',
    path: '/finance/payable',
    colorVar: '--color-error',
    bgVar: '--color-error-light',
  },
  {
    key: 'invoices',
    title: '财务结算',
    desc: '发票开具、寄送、红冲与认证',
    icon: '🧾',
    path: '/finance/invoices',
    colorVar: '--color-info',
    bgVar: '--color-info-light',
  },
  {
    key: 'payments',
    title: '收款记录',
    desc: '到账核销、收付款方式与凭证',
    icon: '💳',
    path: '/finance/payments',
    colorVar: '--color-warning',
    bgVar: '--color-warning-light',
  },
  {
    key: 'project-settlement',
    title: '项目结算管理',
    desc: '以项目为单位的整体结算',
    icon: '📁',
    path: '/finance/project-settlement',
    colorVar: '--color-accent',
    bgVar: '--color-electric-light',
  },
  {
    key: 'goods-settlement',
    title: '货物结算管理',
    desc: '按单批货物的逐批结算',
    icon: '📦',
    path: '/finance/goods-settlement',
    colorVar: '--color-success',
    bgVar: '--color-success-light',
  },
]

const quickActionGroups = computed(() => [
  {
    title: '收款操作',
    actions: [
      { label: '登记收款', path: '/finance/receivable', type: 'primary' as const },
      { label: '收款记录', path: '/finance/payments', type: 'default' as const },
    ],
  },
  {
    title: '付款操作',
    actions: [
      { label: '登记付款', path: '/finance/payable', type: 'warning' as const },
    ],
  },
  {
    title: '结算操作',
    actions: [
      { label: '新建发票', path: '/finance/invoices', type: 'info' as const },
      { label: '项目结算', path: '/finance/project-settlement', type: 'success' as const },
      { label: '货物结算', path: '/finance/goods-settlement', type: 'default' as const },
    ],
  },
])

const transactionColumns: DataTableColumns<CashReceipt> = [
  {
    title: '单号',
    key: 'receipt_no',
    minWidth: 140,
    ellipsis: { tooltip: true },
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
      },
      { default: () => row.direction === 'receivable' ? '收款' : '付款' }
    ),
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
        },
      },
      `${row.direction === 'receivable' ? '+' : '-'}${formatAmount(row.amount ?? 0)}`
    ),
  },
]

const transactionScrollX = useScrollX(transactionColumns as any, { minWidth: 520 })

function go(path: string) {
  router.push(path)
}

function formatAmount(amount: number): string {
  return `¥${amount.toLocaleString('zh-CN', { minimumFractionDigits: 2, maximumFractionDigits: 2 })}`
}

const pageSubtitle = computed(() => {
  if (isScoped.value) return `正在查看 · ${scopeLabel.value} · 收付款管理、发票结算、项目/货物结算全流程管控`
  return '财务模块统一入口：收付款管理、发票结算、项目/货物结算全流程管控'
})
</script>

<template>
  <div class="page dashboard finance-dashboard">
    <header class="page-header page-header--top dashboard-header">
      <div class="dashboard-greeting">
        <h2>财务管理</h2>
        <p class="subtitle">{{ pageSubtitle }}</p>
      </div>
      <NSpace align="center" class="dashboard-header-meta" :size="12" wrap>
        <NButton quaternary size="small" :loading="loading" @click="loadDashboardData">
          刷新数据
        </NButton>
      </NSpace>
    </header>

    <NSpin :show="loading">
      <!-- KPI 统计卡片 -->
      <NGrid :cols="4" :x-gap="12" :y-gap="12" class="dashboard-kpi-grid" responsive="screen" item-responsive>
        <NGi v-for="kpi in kpiCards" :key="kpi.title" span="4 m:2 l:1">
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

      <!-- 资金分布 + 待办事项 -->
      <NGrid :cols="3" :x-gap="16" :y-gap="16" class="mt-section" responsive="screen" item-responsive>
        <NGi span="3 m:3 l:2">
          <NCard class="glass-card" :bordered="false">
            <template #header>
              <div class="dashboard-card-header">
                <span>资金性质分布</span>
                <span class="dashboard-card-hint">备付金 / 保证金 / 货款构成</span>
              </div>
            </template>
            <NTabs type="line" animated>
              <NTabPane name="receivable" tab="收款构成">
                <div class="fund-distribution">
                  <div class="fund-item">
                    <div class="fund-item-header">
                      <span class="fund-icon">💰</span>
                      <span class="fund-name">备付金</span>
                      <span class="fund-amount">{{ formatAmount(receivableImprest) }}</span>
                    </div>
                    <NProgress
                      :percentage="totalReceivable ? (receivableImprest / totalReceivable) * 100 : 0"
                      color="var(--color-primary)"
                      :show-indicator="false"
                      :height="8"
                    />
                  </div>
                  <div class="fund-item">
                    <div class="fund-item-header">
                      <span class="fund-icon">🛡️</span>
                      <span class="fund-name">保证金</span>
                      <span class="fund-amount">{{ formatAmount(receivableGuarantee) }}</span>
                    </div>
                    <NProgress
                      :percentage="totalReceivable ? (receivableGuarantee / totalReceivable) * 100 : 0"
                      color="var(--color-warning)"
                      :show-indicator="false"
                      :height="8"
                    />
                  </div>
                  <div class="fund-item">
                    <div class="fund-item-header">
                      <span class="fund-icon">📦</span>
                      <span class="fund-name">货款</span>
                      <span class="fund-amount">{{ formatAmount(receivableGoods) }}</span>
                    </div>
                    <NProgress
                      :percentage="totalReceivable ? (receivableGoods / totalReceivable) * 100 : 0"
                      color="var(--color-success)"
                      :show-indicator="false"
                      :height="8"
                    />
                  </div>
                </div>
              </NTabPane>
              <NTabPane name="payable" tab="付款构成">
                <div class="fund-distribution">
                  <div class="fund-item">
                    <div class="fund-item-header">
                      <span class="fund-icon">💰</span>
                      <span class="fund-name">备付金支付</span>
                      <span class="fund-amount">{{ formatAmount(payableImprest) }}</span>
                    </div>
                    <NProgress
                      :percentage="totalPayable ? (payableImprest / totalPayable) * 100 : 0"
                      color="var(--color-primary)"
                      :show-indicator="false"
                      :height="8"
                    />
                  </div>
                  <div class="fund-item">
                    <div class="fund-item-header">
                      <span class="fund-icon">🛡️</span>
                      <span class="fund-name">保证金支付</span>
                      <span class="fund-amount">{{ formatAmount(payableGuarantee) }}</span>
                    </div>
                    <NProgress
                      :percentage="totalPayable ? (payableGuarantee / totalPayable) * 100 : 0"
                      color="var(--color-warning)"
                      :show-indicator="false"
                      :height="8"
                    />
                  </div>
                  <div class="fund-item">
                    <div class="fund-item-header">
                      <span class="fund-icon">📦</span>
                      <span class="fund-name">货款支付</span>
                      <span class="fund-amount">{{ formatAmount(payableGoods) }}</span>
                    </div>
                    <NProgress
                      :percentage="totalPayable ? (payableGoods / totalPayable) * 100 : 0"
                      color="var(--color-success)"
                      :show-indicator="false"
                      :height="8"
                    />
                  </div>
                </div>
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
            <EmptyHint
              v-if="pendingApprovals.length === 0"
              title="暂无待办事项"
              description="所有单据已处理完毕"
              compact
            />
            <div v-else class="todo-list">
              <div v-for="item in pendingApprovals.slice(0, 5)" :key="item.id" class="todo-item" @click="go('/finance/cash-hub')">
                <div class="todo-info">
                  <div class="todo-title">{{ item.receipt_no }}</div>
                  <div class="todo-sub">{{ item.counterparty_name }} · {{ formatAmount(item.amount ?? 0) }}</div>
                </div>
                <NTag size="small" type="warning" round>待审核</NTag>
              </div>
            </div>
            <div v-if="pendingApprovals.length > 0" class="more-link">
              <NButton text type="primary" size="small" @click="go('/finance/cash-hub')">
                查看全部 →
              </NButton>
            </div>
          </NCard>
        </NGi>
      </NGrid>

      <!-- 快捷操作 -->
      <NCard class="glass-card mt-section" :bordered="false">
        <template #header>
          <div class="dashboard-card-header">
            <span>快捷操作</span>
            <span class="dashboard-card-hint">快速进入常用操作</span>
          </div>
        </template>
        <div class="quick-action-groups">
          <div v-for="group in quickActionGroups" :key="group.title" class="quick-action-group">
            <div class="quick-action-group-title">{{ group.title }}</div>
            <div class="quick-actions">
              <NButton
                v-for="action in group.actions"
                :key="action.label"
                :type="action.type"
                @click="go(action.path)"
              >
                {{ action.label }}
              </NButton>
            </div>
          </div>
        </div>
      </NCard>

      <!-- 子模块导航 -->
      <NCard class="glass-card mt-section" :bordered="false">
        <template #header>
          <div class="dashboard-card-header">
            <span>子模块导航</span>
            <span class="dashboard-card-hint">点击进入对应功能模块</span>
          </div>
        </template>
        <NGrid :cols="4" :x-gap="12" :y-gap="12" responsive="screen" item-responsive>
          <NGi v-for="mod in fundModules" :key="mod.key" span="4 m:2 l:1">
            <NCard hoverable class="module-card glass-card" :bordered="false" @click="go(mod.path)">
              <div class="module-card-inner">
                <div class="module-icon" :style="{ background: `var(${mod.bgVar})`, color: `var(${mod.colorVar})` }">
                  {{ mod.icon }}
                </div>
                <div class="module-info">
                  <div class="module-title">{{ mod.title }}</div>
                  <div class="module-desc">{{ mod.desc }}</div>
                </div>
                <div class="module-arrow">→</div>
              </div>
            </NCard>
          </NGi>
        </NGrid>
      </NCard>

      <!-- 最近交易 -->
      <NCard class="glass-card table-wrap table-wrap--auto mt-section" :bordered="false" title="最近交易">
        <EmptyHint
          v-if="!loading && recentTransactions.length === 0"
          title="暂无交易记录"
          description="系统运转后，最新交易将显示在这里"
          action-label="登记收款"
          @action="go('/finance/receivable')"
        />
        <NDataTable
          v-else
          :columns="transactionColumns"
          :data="recentTransactions"
          :loading="loading"
          :scroll-x="transactionScrollX"
          :bordered="false"
          :single-line="false"
          size="small"
          striped
          :pagination="false"
          class="transaction-table"
        />
      </NCard>
    </NSpin>
  </div>
</template>

<style scoped>
.finance-dashboard {
  min-width: 0;
}

/* ========== KPI 卡片补充样式 ========== */
.finance-dashboard .kpi-value {
  font-variant-numeric: tabular-nums;
}

/* ========== 资金分布 ========== */
.fund-distribution {
  display: flex;
  flex-direction: column;
  gap: var(--space-md);
  padding: var(--space-xs) 0;
}

.fund-item {
  display: flex;
  flex-direction: column;
  gap: var(--space-xs);
}

.fund-item-header {
  display: flex;
  align-items: center;
  gap: var(--space-sm);
}

.fund-icon {
  font-size: 18px;
}

.fund-name {
  font-size: var(--font-size-base);
  font-weight: 500;
  flex: 1;
  color: var(--text-primary);
}

.fund-amount {
  font-size: var(--font-size-base);
  font-weight: 600;
  color: var(--text-primary);
  font-variant-numeric: tabular-nums;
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

.more-link {
  margin-top: var(--space-sm);
  text-align: right;
  padding-top: var(--space-sm);
  border-top: 1px solid var(--border-color);
}

/* ========== 快捷操作分组 ========== */
.quick-action-groups {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(240px, 1fr));
  gap: var(--space-md);
}

.quick-action-group {
  display: flex;
  flex-direction: column;
  gap: var(--space-sm);
}

.quick-action-group-title {
  font-size: var(--font-size-sm);
  font-weight: 500;
  color: var(--text-secondary);
  padding-left: var(--space-xs);
}

.quick-actions {
  display: flex;
  flex-wrap: wrap;
  gap: var(--space-sm);
}

/* ========== 模块导航卡片 ========== */
.module-card {
  cursor: pointer;
  transition: transform 0.2s ease, box-shadow 0.2s ease;
}

.module-card:hover {
  transform: translateY(-2px);
}

.module-card-inner {
  display: flex;
  align-items: center;
  gap: var(--space-sm);
}

.module-icon {
  width: 48px;
  height: 48px;
  border-radius: var(--radius-md);
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 24px;
  flex-shrink: 0;
}

.module-info {
  flex: 1;
  min-width: 0;
}

.module-title {
  font-size: var(--font-size-base);
  font-weight: 600;
  margin-bottom: 4px;
  color: var(--text-primary);
}

.module-desc {
  font-size: var(--font-size-sm);
  color: var(--text-secondary);
  line-height: 1.4;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.module-arrow {
  font-size: 18px;
  color: var(--text-secondary);
  flex-shrink: 0;
  transition: transform 0.2s ease;
}

.module-card:hover .module-arrow {
  transform: translateX(4px);
  color: var(--color-primary);
}

/* ========== 交易表格 ========== */
.transaction-table :deep(.n-data-table-th) {
  font-weight: 600;
}

/* ========== 响应式适配 ========== */
@media (max-width: 767px) {
  .quick-action-groups {
    grid-template-columns: 1fr;
  }

  .module-icon {
    width: 40px;
    height: 40px;
    font-size: 20px;
  }
}
</style>
