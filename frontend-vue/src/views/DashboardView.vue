<script setup lang="ts">
import { ref, onMounted, computed, h } from 'vue'
import { useRouter, useRoute } from 'vue-router'
import {
  NCard,
  NTag,
  NSpin,
  NButton,
  NDataTable,
  NGrid,
  NGi,
  NProgress,
  NSpace,
  useMessage,
  type DataTableColumns,
} from 'naive-ui'
import { useBreakpoints } from '@/composables/useBreakpoints'
import { useDashboardRefresh } from '@/composables/useDashboardRefresh'
import { useScrollX } from '@/composables/useScrollX'
import { useAuthStore } from '@/stores/auth'
import { checkHealth } from '@/api/auth'
import { getDashboardSummary, type DashboardSummary } from '@/api/dashboard'
import { useWorkScope, useScopeReload } from '@/composables/useWorkScope'
import { useProcessFlow } from '@/composables/useProcessFlow'
import { STAGE_MAP } from '@/config/processFlow'
import ProcessFlowTracker from '@/components/ProcessFlowTracker.vue'
import ProcessFlowStrip from '@/components/ProcessFlowStrip.vue'
import EmptyHint from '@/components/EmptyHint.vue'
import HoverInfoCard from '@/components/HoverInfoCard.vue'
import { formatHealthStatus } from '@/config/displayLabels'
import { useHoverInfo } from '@/composables/useHoverInfo'

type ActivityItem = DashboardSummary['recent_activities'][0]

const router = useRouter()
const route = useRoute()
const message = useMessage()
const auth = useAuthStore()
const { isMobile } = useBreakpoints()
const { scopeParams, isScoped, label: scopeLabel } = useWorkScope()
const { trackerContext, setSelectedProject, setTrackerMode } = useProcessFlow()

const {
  hoveredItem: hoveredActivity,
  cardStyle: activityHoverCardStyle,
  isVisible: activityHoverCardVisible,
  getRowProps: getActivityRowProps,
  handleCardEnter: handleActivityCardEnter,
  handleCardLeave: handleActivityCardLeave,
} = useHoverInfo<ActivityItem>({ cardClass: 'dashboard-activity-hover-info' })

const kpiCols = computed(() => {
  if (isMobile.value) return 2
  // 计算实际可用内容宽度：viewport - 侧边栏 - 内容区内边距
  // 侧边栏 216px（桌面端固定），移动抽屉隐藏
  // 内容区 padding: 20px(左) + 28px(右) = 48px（@media >=1280 升级为 28+28=56px）
  const sidebar = isMobile.value ? 0 : 216
  const gutter = window.innerWidth >= 1280 ? 56 : 48
  const available = window.innerWidth - sidebar - gutter
  // 单卡最小宽度 200px，按 12px gap 计算
  const minCardWidth = 200
  const maxByWidth = Math.max(2, Math.floor((available + 12) / (minCardWidth + 12)))
  // 优先不溢出：实际可用列数上限
  if (available >= 5 * (minCardWidth + 12) - 12) return Math.min(5, maxByWidth)
  if (available >= 4 * (minCardWidth + 12) - 12) return Math.min(4, maxByWidth)
  if (available >= 3 * (minCardWidth + 12) - 12) return 3
  return 2
})

const loading = ref(true)
const healthStatus = ref('checking')
const healthVersion = ref('-')
const summary = ref<DashboardSummary | null>(null)

// --- Auto-refresh ---
async function load(options?: { silent?: boolean; refresh?: boolean }) {
  if (!options?.silent) loading.value = true
  try {
    // 合并 scope 参数和 refresh 参数，强制绕过缓存获取实时数据
    const params = { ...scopeParams.value }
    if (options?.refresh) {
      params.refresh = '1'
    }
    const [healthRes, summaryRes] = await Promise.all([
      checkHealth().catch(() => null),
      getDashboardSummary(params),
    ])
    if (healthRes) {
      healthStatus.value = healthRes.status
      healthVersion.value = healthRes.version
    } else {
      healthStatus.value = 'offline'
      healthVersion.value = '-'
    }
    summary.value = summaryRes
  } catch (e) {
    if (!options?.silent) message.error(e instanceof Error ? e.message : '加载驾驶舱失败')
  } finally {
    if (!options?.silent) loading.value = false
  }
}

const {
  lastUpdatedText,
  autoRefreshing,
  refresh,
  intervalText,
  autoRefreshEnabled,
} = useDashboardRefresh(load)

const PIPELINE_ROUTES: Record<string, string> = {
  purchase: 'purchase-orders',
  production: 'production-orders',
  quality: 'quality-inspections',
  warehouse: 'warehouse-inventory',
  logistics: 'shipments',
  finance: 'finance-invoices',
}

const PIPELINE_HINTS: Record<string, (n: number) => string> = {
  purchase: (n) => (n ? `${n} 单采购待发货` : '采购环节空闲'),
  production: (n) => (n ? `${n} 单正在生产` : '暂无在制工单'),
  quality: (n) => (n ? `${n} 单等待质检` : '质检已全部完成'),
  warehouse: (n) => (n ? `${n} 个库存批次` : '暂无库存记录'),
  logistics: (n) => (n ? `${n} 批在途运输` : '暂无在途发货'),
  finance: (n) => (n ? `${n} 张待结发票` : '财务已结清'),
}

const greeting = computed(() => {
  const hour = new Date().getHours()
  const period = hour < 12 ? '早上好' : hour < 18 ? '下午好' : '晚上好'
  const name = auth.user?.display_name ?? '管理员'
  return `${period}，${name}`
})

const contextSubtitle = computed(() => {
  if (isScoped.value) return `正在查看 · ${scopeLabel.value}`
  return '今日全链路运营一览，优先处理待办事项'
})

const kpis = computed(() => {
  const s = summary.value
  if (!s) return []
  return [
    { title: '采购订单', value: s.purchase_orders, sub: '进行中', color: '#165DFF', route: 'purchase-orders' },
    { title: '生产工单', value: s.production_orders, sub: '在制', color: '#00B42A', route: 'production-orders' },
    {
      title: '质检合格率',
      value: s.inspection_pass_rate > 0 ? `${s.inspection_pass_rate.toFixed(1)}%` : '—',
      sub: `${s.pending_inspections} 待检`,
      color: '#FF7D00',
      route: 'quality-inspections',
      highlight: s.pending_inspections > 0,
    },
    {
      title: '库存预警',
      value: s.low_stock_items,
      sub: `共 ${s.inventory_items} 批次`,
      color: '#F53F3F',
      route: 'warehouse-inventory',
      highlight: s.low_stock_items > 0,
    },
    {
      title: '在途发货',
      value: s.shipments_in_transit,
      sub: '物流配送',
      color: '#722ED1',
      route: 'shipments',
    },
    {
      title: '待处理发票',
      value: s.unpaid_invoices,
      sub: '财务',
      color: '#14C9C9',
      route: 'finance-invoices',
      highlight: s.unpaid_invoices > 0,
    },
    { title: '项目总数', value: s.projects ?? 0, sub: '全部项目', color: '#3491FA', route: 'projects' },
    { title: '合同', value: s.contracts ?? 0, sub: `${s.contracts_pending ?? 0} 待签约`, color: '#F77234', route: 'contracts', highlight: (s.contracts_pending ?? 0) > 0 },
    { title: '发货总量', value: s.shipments_total ?? 0, sub: `${s.shipments_delivered ?? 0} 已交付`, color: '#9FDB1D', route: 'shipments' },
    { title: '安装', value: s.installations ?? 0, sub: `${s.installations_pending ?? 0} 待安装`, color: '#F5317D', route: 'installations', highlight: (s.installations_pending ?? 0) > 0 },
  ]
})

type SmartTip = {
  level: 'warning' | 'info' | 'success'
  icon: string
  title: string
  description: string
  actionLabel: string
  route: string
}

const smartTips = computed((): SmartTip[] => {
  const s = summary.value
  if (!s) return []
  const tips: SmartTip[] = []

  if (s.low_stock_items > 0) {
    tips.push({
      level: 'warning',
      icon: '⚠️',
      title: '库存需要补货',
      description: `有 ${s.low_stock_items} 个批次低于安全线，建议优先安排采购或调拨。`,
      actionLabel: '查看库存',
      route: 'warehouse-inventory',
    })
  }

  if (s.pending_inspections > 0) {
    tips.push({
      level: 'info',
      icon: '🔬',
      title: '质检待处理',
      description: `${s.pending_inspections} 单检验尚未完成，完成后方可推进出库。`,
      actionLabel: '去质检',
      route: 'quality-inspections',
    })
  }

  if (s.unpaid_invoices > 0) {
    tips.push({
      level: 'info',
      icon: '💰',
      title: '财务待跟进',
      description: `${s.unpaid_invoices} 张发票待发送或收款。`,
      actionLabel: '发票中心',
      route: 'finance-invoices',
    })
  }

  const bottleneck = [...(s.pipeline ?? [])]
    .filter((p) => p.count > 0 && p.status === 'warning')
    .sort((a, b) => b.count - a.count)[0]
  if (bottleneck) {
    tips.push({
      level: 'warning',
      icon: '📊',
      title: `${bottleneck.label}环节积压`,
      description: `当前有 ${bottleneck.count} 单停留在此阶段，建议优先推进。`,
      actionLabel: `打开${bottleneck.label}`,
      route: PIPELINE_ROUTES[bottleneck.key] ?? 'dashboard',
    })
  }

  if (!isScoped.value) {
    const stage = STAGE_MAP[trackerContext.value.currentStage]
    if (stage) {
      tips.push({
        level: 'success',
        icon: stage.icon,
        title: `示范${trackerContext.value.mode === 'project' ? '项目' : '批次'}进度`,
        description: `「${trackerContext.value.label}」处于 ${stage.label} 阶段。`,
        actionLabel: `进入${stage.shortLabel}`,
        route: stage.route,
      })
    }
  }

  if (isScoped.value && summary.value?.flow_progress != null) {
    tips.unshift({
      level: 'info',
      icon: '🎯',
      title: '隔离视图已启用',
      description: `${summary.value.context_label ?? scopeLabel.value} · 主线进度 ${summary.value.flow_progress}%`,
      actionLabel: '查看项目',
      route: 'projects',
    })
  }

  return tips.slice(0, 3)
})

const quickLinks = computed(() => {
  const links = [
    { label: '新建采购', route: 'purchase-orders-create', type: 'primary' as const },
    { label: '生产工单', route: 'production-orders', type: 'default' as const },
    { label: '出库备运', route: 'warehouse-outbound', type: 'default' as const },
  ]
  if (summary.value?.pending_inspections) {
    links.unshift({ label: '待检处理', route: 'quality-inspections', type: 'primary' as const })
  }
  if (summary.value?.unpaid_invoices) {
    links.push({ label: '财务发票', route: 'finance-invoices', type: 'default' as const })
  }
  return links.slice(0, 5)
})

function pipelineHint(stage: DashboardSummary['pipeline'][0]) {
  const fn = PIPELINE_HINTS[stage.key]
  return fn ? fn(stage.count) : stage.label
}

const activityColumns: DataTableColumns<ActivityItem> = [
  { title: '单号', key: 'doc_no', minWidth: 120, width: 160 },
  {
    title: '类型',
    key: 'entity_type',
    width: 80,
    render: (r) => {
      const map: Record<string, string> = { shipment: '发货', customer: '客户', production_order: '生产', purchase_order: '采购', contract: '合同', installation: '安装', quality: '质检' }
      return map[r.entity_type] ?? r.entity_type
    },
  },
  { title: '操作', key: 'action', minWidth: 120, width: 200, className: 'activity-action' },
  {
    title: '时间',
    key: 'occurred_at',
    width: 130,
    className: 'activity-time',
    render: (r) => r.occurred_at ? new Date(r.occurred_at).toLocaleString('zh-CN', { month: '2-digit', day: '2-digit', hour: '2-digit', minute: '2-digit' }) : '',
  },
  {
    title: '追溯',
    key: 'actions',
    width: 80,
    fixed: 'right',
    render: (r) =>
      r.correlation_id
        ? h(NButton, {
            quaternary: true,
            type: 'primary',
            size: 'small',
            onClick: () => router.push({ name: 'trace-graph', query: { id: r.correlation_id } }),
          }, () => '追溯')
        : null,
  },
]

const activityScrollX = useScrollX(activityColumns as any, { fixedRightPadding: 48 })

onMounted(() => {
  const projectId = route.query.project as string | undefined
  if (projectId) {
    setTrackerMode('project')
    setSelectedProject(projectId)
  }
  load()
})
useScopeReload(() => refresh(false))
</script>

<template>
  <div class="page dashboard">
    <header class="page-header page-header--top dashboard-header">
      <div class="dashboard-greeting">
        <h2>{{ greeting }}</h2>
        <p class="subtitle">{{ contextSubtitle }}</p>
      </div>
      <NSpace align="center" class="dashboard-header-meta" :size="12" wrap>
        <NButton quaternary size="small" :loading="autoRefreshing" @click="refresh(false)">
          刷新
        </NButton>
        <NTag v-if="!loading" :type="healthStatus === 'ok' ? 'success' : 'warning'" :bordered="false">
          {{ formatHealthStatus(healthStatus) }} · v{{ healthVersion }}
        </NTag>
        <NSpin v-else />
      </NSpace>
    </header>

    <!-- 工序导航：纯本地配置 + 追踪上下文，不等待驾驶舱 summary -->
    <NCard class="glass-card dashboard-nav-card mt-section" :bordered="false">
      <template #header>
        <div class="dashboard-card-header">
          <span>工序导航</span>
          <span class="dashboard-card-hint">全程九步 · 点击直达对应模块</span>
        </div>
      </template>
      <ProcessFlowStrip
        variant="nav"
        :flow-line-id="trackerContext.flowLineId"
        :current-stage="trackerContext.currentStage"
      />
      <div v-if="isScoped && summary?.flow_progress != null" class="scope-progress-inline">
        <span>{{ summary.context_label ?? scopeLabel }} 进度</span>
        <NProgress type="line" :percentage="summary.flow_progress" :show-indicator="false" />
        <strong>{{ summary.flow_progress }}%</strong>
      </div>
    </NCard>

  <!-- 项目/批次跟踪：独立加载项目/工序数据，不随驾驶舱 KPI 转圈 -->
    <NCard v-if="!isScoped" class="glass-card mt-section dashboard-context-card" :bordered="false">
      <template #header>
        <div class="dashboard-card-header">
          <span>项目与批次跟踪</span>
          <span class="dashboard-card-hint">切换对象查看进度，可进入隔离视图</span>
        </div>
      </template>
      <ProcessFlowTracker embedded />
    </NCard>

    <NSpin :show="loading">
      <!-- Refresh bar -->
      <div class="dashboard-refresh-bar">
        <div class="refresh-status">
          <span v-if="autoRefreshing">&#8987;</span>
          <span>{{ autoRefreshEnabled ? intervalText : '自动刷新已关闭' }}</span>
        </div>
        <span v-if="lastUpdatedText !== '尚未刷新'">最后更新: {{ lastUpdatedText }}</span>
      </div>

      <!-- KPI grid -->
      <NGrid :cols="kpiCols" :x-gap="12" :y-gap="12" class="dashboard-kpi-grid">
        <NGi v-for="kpi in kpis" :key="kpi.title">
          <NCard
            class="kpi-card glass-card"
            :class="{ 'kpi-card--alert': kpi.highlight }"
            :bordered="false"
            hoverable
            @click="router.push({ name: kpi.route })"
          >
            <div class="kpi-title">{{ kpi.title }}</div>
            <div class="kpi-value" :style="{ color: kpi.color }">{{ kpi.value }}</div>
            <div class="kpi-trend">{{ kpi.sub }}</div>
          </NCard>
        </NGi>
      </NGrid>

      <!-- Smart tips + Quick actions in ONE card -->
      <NCard class="glass-card dashboard-tips-card mt-section" :bordered="false">
        <template #header>
          <div class="dashboard-card-header">
            <span>智能建议</span>
            <span class="dashboard-card-hint">根据待办自动生成</span>
          </div>
        </template>
        <div v-if="smartTips.length" class="smart-tips">
          <div
            v-for="(tip, i) in smartTips"
            :key="i"
            class="smart-tip"
            :class="tip.level"
          >
            <span class="smart-tip-icon">{{ tip.icon }}</span>
            <div class="smart-tip-body">
              <div class="smart-tip-title">{{ tip.title }}</div>
              <p class="smart-tip-desc">{{ tip.description }}</p>
              <NButton text type="primary" @click="router.push({ name: tip.route })">
                {{ tip.actionLabel }} →
              </NButton>
            </div>
          </div>
        </div>
        <p v-else class="meta dashboard-all-clear">&#10003; 当前没有紧急待办，各工序运行平稳。</p>
        <div class="quick-actions quick-actions--inline">
          <NButton
            v-for="link in quickLinks"
            :key="link.route"
            :type="link.type"
            @click="router.push({ name: link.route })"
          >
            {{ link.label }}
          </NButton>
        </div>
      </NCard>

      <!-- Pipeline -->
      <NCard class="glass-card mt-section" :bordered="false">
        <template #header>
          <div class="dashboard-card-header">
            <span>各环节在办量</span>
            <span class="dashboard-card-hint">点击行跳转对应模块</span>
          </div>
        </template>
        <div class="pipeline-human">
          <button
            v-for="stage in summary?.pipeline ?? []"
            :key="stage.key"
            type="button"
            class="pipeline-item"
            :class="stage.status"
            @click="router.push({ name: PIPELINE_ROUTES[stage.key] ?? 'dashboard' })"
          >
            <span class="pipeline-dot" />
            <span class="pipeline-text">{{ pipelineHint(stage) }}</span>
            <span class="pipeline-count">{{ stage.count }}</span>
          </button>
        </div>
      </NCard>

      <!-- Recent activities -->
      <NCard class="glass-card table-wrap table-wrap--auto mt-section" :bordered="false" title="最近动态">
        <EmptyHint
          v-if="!summary?.recent_activities?.length"
          title="暂无最近动态"
          description="系统运转后，最新动态将显示在这里"
          action-label="新建采购单"
          @action="router.push({ name: 'purchase-orders-create' })"
        />
        <template v-else>
          <NDataTable
            :columns="activityColumns"
            :data="summary.recent_activities"
            :scroll-x="activityScrollX"
            :row-props="getActivityRowProps"
            :flex-height="true"
            striped
          />
        </template>
      </NCard>
    </NSpin>
  </div>

  <HoverInfoCard
    :visible="activityHoverCardVisible && !!hoveredActivity"
    :style="activityHoverCardStyle"
    class="dashboard-activity-hover-info"
    @mouseenter="handleActivityCardEnter"
    @mouseleave="handleActivityCardLeave"
  >
    <template #header>
      <span class="hover-info-card__code">{{ hoveredActivity?.doc_no }}</span>
    </template>
    <div class="hover-info-card__title">{{ hoveredActivity?.action }}</div>
    <div class="hover-info-card__grid" v-if="hoveredActivity">
      <div>
        <dt>类型</dt>
        <dd>
          {{ ({ shipment: '发货', customer: '客户', production_order: '生产', purchase_order: '采购', contract: '合同', installation: '安装', quality: '质检' } as Record<string, string>)[hoveredActivity.entity_type] ?? hoveredActivity.entity_type }}
        </dd>
      </div>
      <div>
        <dt>时间</dt>
        <dd>{{ hoveredActivity.occurred_at ? new Date(hoveredActivity.occurred_at).toLocaleString('zh-CN') : '—' }}</dd>
      </div>
      <div v-if="hoveredActivity.status" class="hover-info-card__full">
        <dt>状态</dt>
        <dd>{{ hoveredActivity.status }}</dd>
      </div>
      <div v-if="hoveredActivity.stage" class="hover-info-card__full">
        <dt>阶段</dt>
        <dd>{{ hoveredActivity.stage }}</dd>
      </div>
      <div v-if="hoveredActivity.correlation_id" class="hover-info-card__full">
        <dt>关联ID</dt>
        <dd><code style="font-size:12px">{{ hoveredActivity.correlation_id }}</code></dd>
      </div>
    </div>
  </HoverInfoCard>
</template>

<style scoped>
/* 驾驶舱专属样式见 styles/page.css .dashboard */
</style>
