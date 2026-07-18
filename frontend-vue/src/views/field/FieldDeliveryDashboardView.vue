<script setup lang="ts">
/**
 * 现场交付工作台 - 现场交付模块仪表盘/工作台页面
 *
 * 功能概览：
 * 1. 核心指标统计（安装任务、验收单、交付单、资产登记）
 * 2. 阶段进度概览
 * 3. 待办任务提醒
 * 4. 最近交付记录
 * 5. 快捷操作入口
 */
import { ref, h, computed } from 'vue'
import { useRouter } from 'vue-router'
import {
  NCard, NGrid, NGi, NStatistic, NTag, NList, NListItem,
  NButton, NSpace, NProgress, NDataTable, NSpin, useMessage,
  type DataTableColumns,
} from 'naive-ui'
import { getFieldDashboardStats } from '@/api/finance'
import PageHeader from '@/components/PageHeader.vue'
import HoverInfoCard from '@/components/HoverInfoCard.vue'
import { useWorkScope, useScopeReload } from '@/composables/useWorkScope'
import { useScrollX } from '@/composables/useScrollX'
import { useHoverInfo } from '@/composables/useHoverInfo'
import { useBreakpoints } from '@/composables/useBreakpoints'

interface DeliveryRecord {
  id: string
  type: string
  title: string
  project: string
  time: string
  status: string
}

const router = useRouter()
const { scopeParams } = useWorkScope()
const { isMobile } = useBreakpoints()
const message = useMessage()

const {
  hoveredItem: hoveredDelivery,
  cardStyle: deliveryHoverCardStyle,
  isVisible: deliveryHoverCardVisible,
  getRowProps: getDeliveryRowProps,
  handleCardEnter: handleDeliveryCardEnter,
  handleCardLeave: handleDeliveryCardLeave,
} = useHoverInfo<DeliveryRecord>({ cardClass: 'field-delivery-hover-info' })

const loading = ref(false)

const installationCount = ref(0)
const acceptanceCount = ref(0)
const deliveryCount = ref(0)
const assetCount = ref(0)

const stageProgress = ref<Array<{ name: string; value: number; status: string }>>([])

const todoTasks = ref<Array<{ id: string; title: string; type: string; priority: string; deadline: string }>>([])

const recentDeliveries = ref<Array<{ id: string; type: string; title: string; project: string; time: string; status: string }>>([])

const quickActions = [
  { key: 'install', title: '新建安装任务', icon: '🔧', path: '/field/installations/create', colorVar: '--color-success' },
  { key: 'accept', title: '发起验收申请', icon: '✓', path: '/field/acceptances/create', colorVar: '--color-primary' },
  { key: 'deliver', title: '创建交付签收单', icon: '📦', path: '/logistics/receipts/create', colorVar: '--color-warning' },
  { key: 'asset', title: '资产登记', icon: '📋', path: '/assets/create', colorVar: '--color-info' },
]

const todoCount = computed(() => todoTasks.value.length)
const highPriorityCount = computed(() => todoTasks.value.filter(t => t.priority === 'high').length)

function applyEmptyData() {
  installationCount.value = 0
  acceptanceCount.value = 0
  deliveryCount.value = 0
  assetCount.value = 0
  stageProgress.value = []
  todoTasks.value = []
  recentDeliveries.value = []
}

function applyData(data: any) {
  installationCount.value = data.installation_count ?? 0
  acceptanceCount.value = data.acceptance_count ?? 0
  deliveryCount.value = data.delivery_count ?? 0
  assetCount.value = data.asset_count ?? 0
  stageProgress.value = data.stage_progress ?? []
  todoTasks.value = data.todo_tasks ?? []
  recentDeliveries.value = data.recent_deliveries ?? []
}

async function loadDashboardData() {
  loading.value = true
  try {
    const res = await getFieldDashboardStats({ ...scopeParams.value })
    const data = res
    if (data && (data.installation_count != null || data.stage_progress?.length || data.recent_deliveries?.length)) {
      applyData(data)
    } else {
      applyEmptyData()
    }
  } catch (e) {
    applyEmptyData()
  } finally {
    loading.value = false
  }
}

useScopeReload(loadDashboardData, { immediate: true })

function go(path: string) {
  router.push(path)
}

function getPriorityTag(priority: string): { type: 'error' | 'warning' | 'success' | 'info' | 'default'; label: string } {
  switch (priority) {
    case 'high': return { type: 'error', label: '高' }
    case 'medium': return { type: 'warning', label: '中' }
    case 'low': return { type: 'success', label: '低' }
    default: return { type: 'default', label: '普通' }
  }
}

function getTypeColorVar(type: string): string {
  switch (type) {
    case '安装': return '--color-success'
    case '验收': return '--color-primary'
    case '交付': return '--color-warning'
    case '资产': return '--color-info'
    default: return '--text-tertiary'
  }
}

function getStatusTag(status: string): { type: 'success' | 'warning' | 'error' | 'info' | 'default'; label: string } {
  switch (status) {
    case 'completed': return { type: 'success', label: '已完成' }
    case 'in_progress': return { type: 'warning', label: '进行中' }
    case 'pending': return { type: 'info', label: '待处理' }
    case 'active': return { type: 'success', label: '进行中' }
    default: return { type: 'default', label: status }
  }
}

function getStageColorVar(status: string): string {
  switch (status) {
    case 'active': return '--color-success'
    case 'completed': return '--color-primary'
    case 'pending': return '--border-color-strong'
    default: return '--color-success'
  }
}

function getStageLabel(status: string): string {
  switch (status) {
    case 'active': return '进行中'
    case 'completed': return '已完成'
    case 'pending': return '待启动'
    default: return status
  }
}

const deliveryColumns: DataTableColumns<DeliveryRecord> = [
  {
    title: '类型',
    key: 'type',
    width: 80,
    render(row: { type: string }) {
      const colorVar = getTypeColorVar(row.type)
      return h(
        NTag,
        {
          size: 'small',
          bordered: false,
          style: {
            backgroundColor: `var(${colorVar})15`,
            color: `var(${colorVar})`,
          }
        },
        { default: () => row.type }
      )
    },
  },
  {
    title: '标题',
    key: 'title',
    ellipsis: { tooltip: true },
    minWidth: 160,
  },
  {
    title: '项目',
    key: 'project',
    ellipsis: { tooltip: true },
    minWidth: 160,
  },
  {
    title: '时间',
    key: 'time',
    width: 120,
  },
  {
    title: '状态',
    key: 'status',
    width: 100,
    render(row: { status: string }) {
      const s = getStatusTag(row.status)
      return h(NTag, { type: s.type, size: 'small' }, { default: () => s.label })
    },
  },
]

const deliveryScrollX = useScrollX(deliveryColumns as any, { minWidth: 720, maxWidth: 1100 })
</script>

<template>
  <div class="page dashboard field-delivery-dashboard">
    <PageHeader
      title="现场交付工作台"
      subtitle="安装调试、验收交付与资产确认"
    >
      <template #actions>
        <NButton :loading="loading" @click="loadDashboardData">
          <template #icon>
            <span>↻</span>
          </template>
          刷新数据
        </NButton>
      </template>
    </PageHeader>

    <NSpin :show="loading">
      <NGrid :cols="4" :x-gap="12" :y-gap="12" class="dashboard-kpi-grid" responsive="screen" item-responsive>
        <NGi span="4 m:2 l:1">
          <NCard class="stat-card stat-card--install glass-card kpi-card" :bordered="false" hoverable @click="go('/field/installations')">
            <div class="stat-icon">🔧</div>
            <div class="stat-label">安装任务数</div>
            <NStatistic :value="installationCount" class="stat-value" />
            <div class="stat-trend">现场安装调试任务</div>
          </NCard>
        </NGi>
        <NGi span="4 m:2 l:1">
          <NCard class="stat-card stat-card--accept glass-card kpi-card" :bordered="false" hoverable @click="go('/field/acceptances')">
            <div class="stat-icon">✓</div>
            <div class="stat-label">验收单数</div>
            <NStatistic :value="acceptanceCount" class="stat-value" />
            <div class="stat-trend">待验收/已验收</div>
          </NCard>
        </NGi>
        <NGi span="4 m:2 l:1">
          <NCard class="stat-card stat-card--deliver glass-card kpi-card" :bordered="false" hoverable @click="go('/logistics/receipts')">
            <div class="stat-icon">📦</div>
            <div class="stat-label">交付单数</div>
            <NStatistic :value="deliveryCount" class="stat-value" />
            <div class="stat-trend">签收确认单据</div>
          </NCard>
        </NGi>
        <NGi span="4 m:2 l:1">
          <NCard class="stat-card stat-card--asset glass-card kpi-card" :bordered="false" hoverable @click="go('/assets')">
            <div class="stat-icon">📋</div>
            <div class="stat-label">资产登记数</div>
            <NStatistic :value="assetCount" class="stat-value" />
            <div class="stat-trend">固定资产台账</div>
          </NCard>
        </NGi>
      </NGrid>

      <NGrid :cols="3" :x-gap="16" :y-gap="16" class="mt-section" responsive="screen" item-responsive>
        <NGi span="3 m:3 l:2">
          <NCard title="阶段进度" class="section-card glass-card" :bordered="false">
            <template #header>
              <div class="section-header">
                <span class="section-title">阶段进度</span>
                <span class="section-hint">安装到交付全流程</span>
              </div>
            </template>
            <div v-if="stageProgress.length === 0" class="empty-hint">暂无进度数据</div>
            <div v-else class="progress-list">
              <div v-for="stage in stageProgress" :key="stage.name" class="progress-item">
                <div class="progress-header">
                  <span class="progress-name">{{ stage.name }}</span>
                  <NSpace align="center" :size="8">
                    <span class="progress-percent">{{ stage.value }}%</span>
                    <NTag :type="getStatusTag(stage.status).type" size="small" round>
                      {{ getStageLabel(stage.status) }}
                    </NTag>
                  </NSpace>
                </div>
                <NProgress
                  :percentage="stage.value"
                  :color="`var(${getStageColorVar(stage.status)})`"
                  :show-indicator="false"
                  :height="8"
                  :rail-style="{ borderRadius: '4px', backgroundColor: 'var(--color-bg-hover)' }"
                />
              </div>
            </div>
          </NCard>
        </NGi>

        <NGi span="3 m:3 l:1">
          <NCard class="section-card glass-card" :bordered="false">
            <template #header>
              <div class="section-header">
                <span class="section-title">待办任务</span>
                <NTag v-if="highPriorityCount > 0" type="error" size="small" :bordered="false">
                  {{ highPriorityCount }} 紧急
                </NTag>
              </div>
            </template>
            <div v-if="todoTasks.length === 0" class="empty-hint">暂无待办任务</div>
            <NList v-else hoverable>
              <NListItem v-for="task in todoTasks" :key="task.id" class="todo-list-item">
                <div class="todo-item">
                  <div class="todo-main">
                    <div class="todo-title-row">
                      <NTag
                        size="small"
                        :bordered="false"
                        :style="{
                          background: `var(${getTypeColorVar(task.type)})15`,
                          color: `var(${getTypeColorVar(task.type)})`
                        }"
                      >
                        {{ task.type }}
                      </NTag>
                      <span class="todo-title">{{ task.title }}</span>
                    </div>
                    <div class="todo-meta">
                      <span>截止：{{ task.deadline }}</span>
                    </div>
                  </div>
                  <NTag :type="getPriorityTag(task.priority).type" size="small" round>
                    {{ getPriorityTag(task.priority).label }}
                  </NTag>
                </div>
              </NListItem>
            </NList>
          </NCard>
        </NGi>
      </NGrid>

      <NCard title="最近交付记录" class="section-card table-wrap table-wrap--auto glass-card mt-section" :bordered="false">
        <template #header>
          <div class="section-header">
            <span class="section-title">最近交付记录</span>
            <NButton text type="primary" size="small" @click="go('/field/deliveries')">查看全部 →</NButton>
          </div>
        </template>
        <NDataTable
          :columns="deliveryColumns"
          :data="recentDeliveries"
          :loading="loading"
          :bordered="false"
          :single-line="false"
          size="small"
          :scroll-x="deliveryScrollX"
          :row-props="getDeliveryRowProps"
          :pagination="false"
          class="delivery-table"
        />
      </NCard>

      <NCard title="快捷操作" class="section-card glass-card mt-section" :bordered="false">
        <template #header>
          <div class="section-header">
            <span class="section-title">快捷操作</span>
            <span class="section-hint">常用功能快速入口</span>
          </div>
        </template>
        <NGrid :cols="4" :x-gap="16" :y-gap="16" responsive="screen" item-responsive>
          <NGi v-for="action in quickActions" :key="action.key" span="4 m:2 l:1">
            <NCard hoverable class="action-card" :bordered="false" @click="go(action.path)">
              <div class="action-card-inner">
                <div class="action-icon" :style="{ backgroundColor: `var(${action.colorVar})15`, color: `var(${action.colorVar})` }">
                  {{ action.icon }}
                </div>
                <div class="action-title">{{ action.title }}</div>
              </div>
            </NCard>
          </NGi>
        </NGrid>
      </NCard>
    </NSpin>
  </div>

  <HoverInfoCard
    :visible="deliveryHoverCardVisible && !!hoveredDelivery"
    :style="deliveryHoverCardStyle"
    class="field-delivery-hover-info"
    @mouseenter="handleDeliveryCardEnter"
    @mouseleave="handleDeliveryCardLeave"
  >
    <template #header>
      <span class="hover-info-card__code">{{ hoveredDelivery?.id }}</span>
      <NTag
        v-if="hoveredDelivery"
        :type="getStatusTag(hoveredDelivery.status).type"
        size="small"
        style="margin-left: 8px"
      >
        {{ getStatusTag(hoveredDelivery.status).label }}
      </NTag>
    </template>
    <div class="hover-info-card__title">{{ hoveredDelivery?.title }}</div>
    <div class="hover-info-card__grid" v-if="hoveredDelivery">
      <div>
        <dt>类型</dt>
        <dd>{{ hoveredDelivery.type }}</dd>
      </div>
      <div>
        <dt>时间</dt>
        <dd>{{ hoveredDelivery.time }}</dd>
      </div>
      <div class="hover-info-card__full">
        <dt>所属项目</dt>
        <dd>{{ hoveredDelivery.project }}</dd>
      </div>
    </div>
  </HoverInfoCard>
</template>

<style scoped>
.field-delivery-dashboard {
  display: flex;
  flex-direction: column;
  gap: 0;
}

.stat-card {
  position: relative;
  border-radius: var(--radius-md);
  transition: transform 0.2s ease, box-shadow 0.2s ease;
  overflow: hidden;
  cursor: pointer;
}

.stat-card:hover {
  transform: translateY(-2px);
  box-shadow: var(--shadow-md);
}

.stat-card--install { border-top: 3px solid var(--color-success); }
.stat-card--accept  { border-top: 3px solid var(--color-primary); }
.stat-card--deliver { border-top: 3px solid var(--color-warning); }
.stat-card--asset   { border-top: 3px solid var(--color-info); }

.stat-icon {
  position: absolute;
  top: 16px;
  right: 16px;
  font-size: 28px;
  opacity: 0.7;
}

.stat-label {
  font-size: var(--font-size-sm);
  color: var(--text-secondary);
  margin-bottom: 8px;
}

.stat-value {
  font-size: clamp(24px, 5vw, 28px);
  font-weight: 700;
}

.stat-value :deep(.n-statistic-value) {
  font-size: clamp(24px, 5vw, 28px) !important;
  font-weight: 700;
  color: var(--text-primary);
}

.stat-trend {
  font-size: var(--font-size-sm);
  color: var(--text-tertiary);
  margin-top: 4px;
}

.section-card {
  border-radius: var(--radius-md);
}

.section-header {
  display: flex;
  flex-wrap: wrap;
  align-items: baseline;
  gap: var(--space-sm);
}

.section-title {
  font-weight: 600;
  font-size: var(--font-size-base);
  color: var(--text-primary);
}

.section-hint {
  font-size: var(--font-size-sm);
  color: var(--text-secondary);
}

.progress-list {
  display: flex;
  flex-direction: column;
  gap: var(--space-md);
  padding: var(--space-sm) 0;
}

.progress-item {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.progress-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  flex-wrap: wrap;
  gap: var(--space-sm);
}

.progress-name {
  font-size: var(--font-size-base);
  font-weight: 500;
  color: var(--text-primary);
}

.progress-percent {
  font-size: var(--font-size-base);
  font-weight: 600;
  color: var(--text-primary);
}

.empty-hint {
  text-align: center;
  color: var(--text-tertiary);
  padding: var(--space-xl) 0;
  font-size: var(--font-size-sm);
}

.todo-list-item {
  padding: 6px 0;
}

.todo-item {
  display: flex;
  align-items: center;
  justify-content: space-between;
  width: 100%;
  gap: var(--space-md);
}

.todo-main {
  flex: 1;
  min-width: 0;
  display: flex;
  flex-direction: column;
  gap: 4px;
}

.todo-title-row {
  display: flex;
  align-items: center;
  gap: var(--space-sm);
  flex-wrap: wrap;
}

.todo-title {
  font-size: var(--font-size-sm);
  font-weight: 500;
  color: var(--text-primary);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.todo-meta {
  font-size: 12px;
  color: var(--text-tertiary);
  padding-left: 2px;
}

.delivery-table :deep(.n-data-table-th) {
  font-weight: 600;
}

.action-card {
  cursor: pointer;
  border-radius: var(--radius-md);
  transition: transform 0.2s ease, box-shadow 0.2s ease;
}

.action-card:hover {
  transform: translateY(-3px);
  box-shadow: var(--shadow-md);
}

.action-card-inner {
  display: flex;
  align-items: center;
  gap: var(--space-md);
  padding: var(--space-sm) 0;
}

.action-icon {
  width: 52px;
  height: 52px;
  border-radius: var(--radius-md);
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 26px;
  flex-shrink: 0;
}

.action-title {
  font-size: var(--font-size-base);
  font-weight: 600;
  color: var(--text-primary);
}

@media (max-width: 767px) {
  .todo-item {
    flex-direction: column;
    align-items: flex-start;
  }

  .action-card-inner {
    flex-direction: column;
    text-align: center;
    gap: var(--space-sm);
  }

  .action-icon {
    width: 48px;
    height: 48px;
    font-size: 24px;
  }
}
</style>
