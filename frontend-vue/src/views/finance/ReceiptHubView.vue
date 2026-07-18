<script setup lang="ts">
/**
 * 开发收款管理 - 收/付双向 + 开票/到账 集成入口
 *
 * 业务背景：使用系统的单位可能既存在付款（向供应商/海关），也存在收款（向客户）。
 * 本页作为"开发收款管理"模块的统一入口，整合：
 *   - 财务结算（开票 / 收票）
 *   - 收款记录（到账登记）
 */
import { ref, onMounted, computed } from 'vue'
import { useRouter } from 'vue-router'
import {
  NCard, NSpace, NGrid, NGi, NButton, NStatistic, NSpin, useMessage,
} from 'naive-ui'
import { roundAmount } from '@/utils/quantityValidator'
import { listInvoices, listPayments } from '@/api/finance'
import { useWorkScope } from '@/composables/useWorkScope'

const router = useRouter()
const message = useMessage()
const { scopeParams, isScoped, label: scopeLabel } = useWorkScope()

const loading = ref(false)
const invoiceCount = ref(0)
const invoiceAmount = ref(0)
const paymentAmount = ref(0)
const pendingAmount = ref(0)

async function loadStats() {
  loading.value = true
  try {
    const [invRes, payRes] = await Promise.all([
      listInvoices({ page: 1, page_size: 200, ...scopeParams.value }),
      listPayments({ page: 1, page_size: 200 }),
    ])
    const items = invRes?.items ?? []
    invoiceCount.value = invRes?.total ?? items.length
    invoiceAmount.value = roundAmount(items.reduce((s, x) => s + (x.total_amount ?? 0), 0))
    paymentAmount.value = roundAmount((payRes?.items ?? []).reduce((s, x) => s + (x.amount ?? 0), 0))
    pendingAmount.value = Math.max(invoiceAmount.value - paymentAmount.value, 0)
  } catch (e) {
    message.error(e instanceof Error ? e.message : '统计加载失败')
  } finally {
    loading.value = false
  }
}

onMounted(loadStats)

const kpiCards = computed(() => [
  {
    title: '发票总额',
    value: invoiceAmount.value,
    prefix: '¥',
    sub: `共 ${invoiceCount.value} 张发票`,
    colorVar: '--color-primary',
  },
  {
    title: '已收款',
    value: paymentAmount.value,
    prefix: '¥',
    sub: '已到账金额',
    colorVar: '--color-success',
  },
  {
    title: '待收款',
    value: pendingAmount.value,
    prefix: '¥',
    sub: pendingAmount.value > 0 ? '待回款金额' : '已全部回款',
    colorVar: pendingAmount.value > 0 ? '--color-warning' : '--color-success',
  },
])

const subModules = [
  {
    key: 'finance-invoices',
    title: '财务结算',
    desc: '发票开具、寄送、红冲与认证管理',
    icon: '🧾',
    path: '/finance/invoices',
    colorVar: '--color-info',
    bgVar: '--color-info-light',
  },
  {
    key: 'finance-payments',
    title: '收款记录',
    desc: '到账核销、收付款方式与凭证归档',
    icon: '💳',
    path: '/finance/payments',
    colorVar: '--color-success',
    bgVar: '--color-success-light',
  },
]

function go(path: string) {
  router.push(path)
}

function formatAmount(amount: number): string {
  return amount.toLocaleString('zh-CN', { minimumFractionDigits: 2, maximumFractionDigits: 2 })
}

const pageSubtitle = computed(() => {
  if (isScoped.value) return `正在查看 · ${scopeLabel.value} · 集成开票 / 收票 / 到账登记`
  return '集成开票 / 收票 / 到账登记，支持单位同时存在付款与收款的资金往来场景'
})
</script>

<template>
  <div class="page dashboard receipt-hub">
    <header class="page-header page-header--top dashboard-header">
      <div class="dashboard-greeting">
        <h2>开发收款管理</h2>
        <p class="subtitle">{{ pageSubtitle }}</p>
      </div>
      <NSpace align="center" class="dashboard-header-meta" :size="12" wrap>
        <NButton quaternary size="small" :loading="loading" @click="loadStats">
          刷新数据
        </NButton>
      </NSpace>
    </header>

    <NSpin :show="loading">
      <NGrid :cols="3" :x-gap="12" :y-gap="12" class="dashboard-kpi-grid" responsive="screen" item-responsive>
        <NGi v-for="kpi in kpiCards" :key="kpi.title" span="3 m:1">
          <NCard
            class="kpi-card glass-card"
            :bordered="false"
            hoverable
          >
            <div class="kpi-title">{{ kpi.title }}</div>
            <div class="kpi-value" :style="{ color: `var(${kpi.colorVar})` }">
              {{ kpi.prefix }}{{ formatAmount(kpi.value) }}
            </div>
            <div class="kpi-trend">{{ kpi.sub }}</div>
          </NCard>
        </NGi>
      </NGrid>

      <NCard class="glass-card mt-section" :bordered="false">
        <template #header>
          <div class="dashboard-card-header">
            <span>功能模块</span>
            <span class="dashboard-card-hint">点击进入对应功能</span>
          </div>
        </template>
        <NGrid :cols="2" :x-gap="12" :y-gap="12" responsive="screen" item-responsive>
          <NGi v-for="mod in subModules" :key="mod.key" span="2 m:1">
            <NCard
              hoverable
              class="module-card glass-card setting-card"
              :bordered="false"
              @click="go(mod.path)"
            >
              <div class="module-card-inner">
                <div class="module-icon" :style="{ background: `var(${mod.bgVar})`, color: `var(${mod.colorVar})` }">
                  {{ mod.icon }}
                </div>
                <div class="module-info">
                  <div class="module-title">{{ mod.title }}</div>
                  <div class="module-desc">{{ mod.desc }}</div>
                </div>
                <NButton type="primary" ghost size="small">进入</NButton>
              </div>
            </NCard>
          </NGi>
        </NGrid>
      </NCard>

      <NCard class="glass-card mt-section model-card" :bordered="false" title="业务模型">
        <ul class="model-list">
          <li>
            <strong>收 / 付双向：</strong>同一单位既可作为客户（销项、收款）也可作为供应商 / 海关（进项、付款）。
          </li>
          <li>
            <strong>项目结算 vs 货物结算：</strong>两种结算模型并行存在，分别下钻到侧边栏对应模块。
          </li>
          <li>
            <strong>本入口：</strong>聚焦"开票 + 到账"的轻量场景；如需按项目 / 货品维度做结算分析，请前往：
            <NButton text type="primary" @click="router.push('/finance/project-settlement')">项目结算管理</NButton>
            ·
            <NButton text type="primary" @click="router.push('/finance/goods-settlement')">货物结算管理</NButton>
          </li>
        </ul>
      </NCard>
    </NSpin>
  </div>
</template>

<style scoped>
.receipt-hub {
  min-width: 0;
}

.receipt-hub .kpi-value {
  font-variant-numeric: tabular-nums;
}

.module-card {
  cursor: pointer;
}

.module-card-inner {
  display: flex;
  align-items: center;
  gap: var(--space-md);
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
  color: var(--text-secondary);
  font-size: var(--font-size-sm);
  line-height: 1.4;
}

.model-list {
  margin: 0;
  padding-left: 18px;
  line-height: 1.8;
  color: var(--text-secondary);
}

.model-list strong {
  color: var(--text-primary);
  margin-right: 4px;
}

@media (max-width: 767px) {
  .module-card-inner {
    flex-wrap: wrap;
  }

  .module-info {
    flex: 1 1 100%;
    order: 3;
  }

  .module-icon {
    width: 40px;
    height: 40px;
    font-size: 20px;
  }
}
</style>
