<script setup lang="ts">
/**
 * 收款管理 - 收款列表总览（按资金性质分 tab）
 */
import { ref, computed } from 'vue'
import { useRouter } from 'vue-router'
import {
  NCard, NGrid, NGi, NStatistic, NTabs, NTabPane, NSpace, NButton, NSpin, NTag, useMessage,
} from 'naive-ui'
import { roundAmount } from '@/utils/quantityValidator'
import {
  getCashReceiptStats,
  listCashReceipts,
  type CashReceiptStats,
  type CashReceipt,
} from '@/api/finance'
import { useWorkScope, useScopeReload } from '@/composables/useWorkScope'
import CashReceiptList from './CashReceiptList.vue'

const goods = 'goods' as const
const guarantee = 'guarantee' as const
const imprest = 'imprest' as const

const router = useRouter()
const message = useMessage()
const { scopeParams, isScoped, label: scopeLabel } = useWorkScope()

const activeTab = ref('all')
const loading = ref(false)

const receivableStats = ref<CashReceiptStats[]>([])
const pendingApprovals = ref<CashReceipt[]>([])

async function loadStatsData() {
  loading.value = true
  try {
    const [statsRes, pendingRes] = await Promise.all([
      getCashReceiptStats('receivable'),
      listCashReceipts({
        page: 1,
        page_size: 100,
        status: 'submitted',
        direction: 'receivable',
        ...scopeParams.value,
      }),
    ])

    receivableStats.value = statsRes ?? []
    pendingApprovals.value = pendingRes?.items ?? []
  } catch (e) {
    message.error(e instanceof Error ? e.message : '数据加载失败')
  } finally {
    loading.value = false
  }
}

useScopeReload(loadStatsData, { immediate: true })

function totalAmount(list: CashReceiptStats[]) {
  return roundAmount(list.reduce((s, x) => s + (x.amount ?? 0), 0))
}

function amountByFund(list: CashReceiptStats[], fund: string) {
  return list.find(x => x.fund_type === fund)?.amount ?? 0
}

const totalReceivable = computed(() => totalAmount(receivableStats.value))
const imprestAmount = computed(() => amountByFund(receivableStats.value, 'imprest'))
const guaranteeAmount = computed(() => amountByFund(receivableStats.value, 'guarantee'))
const goodsAmount = computed(() => amountByFund(receivableStats.value, 'goods'))
const pendingCount = computed(() => pendingApprovals.value.length)

const kpiCards = computed(() => [
  {
    title: '收款总额',
    value: totalReceivable.value,
    prefix: '¥',
    sub: '所有收款合计',
    colorVar: '--color-primary',
    isAmount: true,
  },
  {
    title: '备付金收款',
    value: imprestAmount.value,
    prefix: '¥',
    sub: '周转性资金',
    colorVar: '--color-info',
    isAmount: true,
  },
  {
    title: '保证金收款',
    value: guaranteeAmount.value,
    prefix: '¥',
    sub: '履约/质量/投标保证金',
    colorVar: '--color-warning',
    isAmount: true,
  },
  {
    title: '货款收款',
    value: goodsAmount.value,
    prefix: '¥',
    sub: '主营业务收入',
    colorVar: '--color-success',
    isAmount: true,
  },
  {
    title: '待审核单据',
    value: pendingCount.value,
    sub: pendingCount.value > 0 ? `待处理：${pendingCount.value} 笔` : '暂无待审批',
    colorVar: '--color-accent',
    highlight: pendingCount.value > 0,
    isAmount: false,
  },
])

function formatAmount(amount: number): string {
  return amount.toLocaleString('zh-CN', { minimumFractionDigits: 2, maximumFractionDigits: 2 })
}

function formatCount(count: number): string {
  return count.toLocaleString('zh-CN')
}

const pageSubtitle = computed(() => {
  if (isScoped.value) return `正在查看 · ${scopeLabel.value} · 应收款项管理：备付金 / 保证金 / 货款 统一视图`
  return '应收款项管理：备付金 / 保证金 / 货款 统一视图'
})
</script>

<template>
  <div class="page dashboard receivable-view">
    <header class="page-header page-header--top dashboard-header">
      <div class="dashboard-greeting">
        <h2>收款管理</h2>
        <p class="subtitle">{{ pageSubtitle }}</p>
      </div>
      <NSpace align="center" class="dashboard-header-meta" :size="12" wrap>
        <NButton quaternary size="small" :loading="loading" @click="loadStatsData">
          刷新数据
        </NButton>
        <NButton @click="router.push('/finance/payments')">收款记录</NButton>
      </NSpace>
    </header>

    <NSpin :show="loading">
      <NGrid :cols="5" :x-gap="12" :y-gap="12" class="dashboard-kpi-grid" responsive="screen" item-responsive>
        <NGi v-for="kpi in kpiCards" :key="kpi.title" span="5 m:2 l:1">
          <NCard
            class="kpi-card glass-card"
            :class="{ 'kpi-card--alert': kpi.highlight }"
            :bordered="false"
            hoverable
          >
            <div class="kpi-title">{{ kpi.title }}</div>
            <div class="kpi-value" :style="{ color: `var(${kpi.colorVar})` }">
              <template v-if="kpi.isAmount">{{ kpi.prefix || '' }}{{ formatAmount(kpi.value) }}</template>
              <template v-else>{{ formatCount(kpi.value) }}</template>
            </div>
            <div class="kpi-trend">{{ kpi.sub }}</div>
          </NCard>
        </NGi>
      </NGrid>

      <NCard class="glass-card page-tabs" :bordered="false">
        <NTabs v-model:value="activeTab" type="line" animated>
          <NTabPane name="all" tab="全部收款">
            <CashReceiptList
              title=""
              subtitle=""
              direction="receivable"
              :show-create="true"
              :show-filter="true"
            />
          </NTabPane>
          <NTabPane name="imprest" tab="备付金管理">
            <CashReceiptList
              title=""
              subtitle=""
              direction="receivable"
              :fund-type="imprest"
              :show-create="true"
              :show-filter="true"
            />
          </NTabPane>
          <NTabPane name="guarantee" tab="保证金管理">
            <CashReceiptList
              title=""
              subtitle=""
              direction="receivable"
              :fund-type="guarantee"
              :show-create="true"
              :show-filter="true"
            />
          </NTabPane>
          <NTabPane name="goods" tab="货款管理">
            <CashReceiptList
              title=""
              subtitle=""
              direction="receivable"
              :fund-type="goods"
              :show-create="true"
              :show-filter="true"
            />
          </NTabPane>
        </NTabs>
      </NCard>
    </NSpin>
  </div>
</template>

<style scoped>
.receivable-view {
  min-width: 0;
}

.receivable-view .kpi-value {
  font-variant-numeric: tabular-nums;
}
</style>
