<script setup lang="ts">
import { ref, onMounted, onBeforeUnmount, h, computed } from 'vue'
import { useRouter } from 'vue-router'
import {
  NSpace, NTabs, NTabPane, NDataTable, NButton, NTag, NText, NEmpty,
  NCard, NSpin, NGrid, NGi, NStatistic, useMessage,
  type DataTableColumns,
} from 'naive-ui'
import { bomGuardAPI } from '@/api/bom-guard'
import type { BOMGuardApprovalRequest, RiskLevel, BomScope } from '@/types/bom-guard'
import { useBomGuardStore } from '@/stores/bomGuardStore'
import { useHoverInfo } from '@/composables/useHoverInfo'
import { useScrollX } from '@/composables/useScrollX'
import HoverInfoCard from '@/components/HoverInfoCard.vue'
import BomApprovalStepDialog from './components/BomApprovalStepDialog.vue'

const router = useRouter()
const message = useMessage()
const store = useBomGuardStore()

const {
  hoveredItem: hoveredRow,
  cardStyle: hoverCardStyle,
  isVisible: hoverCardVisible,
  getRowProps,
  handleCardEnter,
  handleCardLeave,
} = useHoverInfo<BOMGuardApprovalRequest>({ cardClass: 'approval-hover-info' })

const activeTab = ref<'pending' | 'mine' | 'done'>('pending')
const pending = ref<BOMGuardApprovalRequest[]>([])
const mine = ref<BOMGuardApprovalRequest[]>([])
const done = ref<BOMGuardApprovalRequest[]>([])
const loading = ref(false)

const showStepDialog = ref(false)
const stepLevel = ref(1)
const activeReqId = ref<string | null>(null)

let pollTimer: number | null = null

const scopeLabel: Record<BomScope, string> = {
  project: '项目级',
  batch: '批次级',
  product: '产品级',
}
const riskColor: Record<RiskLevel, 'success' | 'warning' | 'error'> = {
  low: 'success',
  mid: 'warning',
  high: 'error',
}
const riskLabel: Record<RiskLevel, string> = {
  low: '低风险',
  mid: '中风险',
  high: '高风险',
}
const statusColor: Record<string, 'default' | 'info' | 'success' | 'warning' | 'error'> = {
  pending: 'info',
  reviewing: 'warning',
  approved: 'success',
  rejected: 'error',
  canceled: 'default',
}
const statusLabel: Record<string, string> = {
  pending: '待审核',
  reviewing: '审核中',
  approved: '已通过',
  rejected: '已驳回',
  canceled: '已取消',
}

const pendingCount = computed(() => pending.value.length)
const mineCount = computed(() => mine.value.length)
const doneCount = computed(() => done.value.length)
const highRiskCount = computed(() => pending.value.filter(r => r.risk_level === 'high').length)
const approvalRate = computed(() => {
  const total = mineCount.value + doneCount.value
  if (total === 0) return 0
  return Math.round((doneCount.value / total) * 100)
})

async function loadAll() {
  loading.value = true
  try {
    const [pRes, mRes] = await Promise.all([
      bomGuardAPI.approvalListPending().catch(() => ({ items: [] as BOMGuardApprovalRequest[], total: 0 })),
      bomGuardAPI.approvalListMine().catch(() => ({ items: [] as BOMGuardApprovalRequest[], total: 0 })),
    ])
    const pItems = Array.isArray(pRes) ? pRes : (pRes.items || [])
    const mItems = Array.isArray(mRes) ? mRes : (mRes.items || [])
    pending.value = pItems
    mine.value = mItems
    done.value = mItems.filter((r) => r.status === 'approved' || r.status === 'rejected')
  } catch (e: unknown) {
    message.error(e instanceof Error ? e.message : '加载审批列表失败')
  } finally {
    loading.value = false
  }
}

function fmtTime(s?: string) {
  if (!s) return '-'
  const d = new Date(s)
  return d.toLocaleString('zh-CN', { hour12: false })
}

function fmtShortTime(s?: string) {
  if (!s) return '-'
  const d = new Date(s)
  return d.toLocaleDateString('zh-CN') + ' ' + d.toLocaleTimeString('zh-CN', { hour: '2-digit', minute: '2-digit' })
}

function openStepDialog(req: BOMGuardApprovalRequest) {
  activeReqId.value = req.id
  stepLevel.value = req.current_level || 1
  store.approvalRequest = req
  showStepDialog.value = true
}

async function handleStepDone(allApproved: boolean) {
  showStepDialog.value = false
  await loadAll()
  if (allApproved) message.success('所有级别已通过，可推送到主库')
}

const baseColumns: DataTableColumns<BOMGuardApprovalRequest> = [
  {
    title: '申请ID',
    key: 'id',
    width: 100,
    ellipsis: { tooltip: true },
    render: (row) => h(NText, { depth: 3, mono: true }, { default: () => row.id?.slice(0, 8) || '-' }),
  },
  {
    title: 'BOM范围',
    key: 'bom_scope',
    width: 90,
    render: (row) => h(NTag, { size: 'small', type: 'info' as const, bordered: false, round: true }, { default: () => scopeLabel[row.bom_scope as BomScope] }),
  },
  { title: 'BOM标识', key: 'bom_id', width: 130, ellipsis: { tooltip: true } },
  {
    title: '操作类型',
    key: 'action',
    width: 100,
    render: (row) => h(NText, { depth: 2 }, { default: () => row.action || '-' }),
  },
  {
    title: '风险等级',
    key: 'risk_level',
    width: 100,
    render: (row) => h(NTag, {
      size: 'small',
      type: riskColor[row.risk_level as RiskLevel],
      bordered: false,
      round: true,
    }, { default: () => riskLabel[row.risk_level as RiskLevel] || row.risk_level }),
  },
  {
    title: '审批进度',
    key: 'progress',
    width: 110,
    render: (row) => h(NSpace, { size: 4, align: 'center' }, {
      default: () => [
        h('div', { style: { flex: 1, height: '4px', background: 'var(--color-bg-hover)', borderRadius: '2px', overflow: 'hidden' } }, [
          h('div', {
            style: {
              height: '100%',
              width: `${((row.current_level || 0) / (row.required_levels || 1)) * 100}%`,
              background: 'var(--color-primary)',
              borderRadius: '2px',
              transition: 'width 0.3s ease',
            },
          }),
        ]),
        h(NText, { depth: 2, style: { fontSize: '12px', minWidth: '36px' } }, { default: () => `${row.current_level}/${row.required_levels}` }),
      ],
    }),
  },
  {
    title: '状态',
    key: 'status',
    width: 100,
    render: (row) => h(NTag, {
      size: 'small',
      type: statusColor[row.status],
      bordered: false,
      round: true,
    }, { default: () => statusLabel[row.status] || row.status }),
  },
  { title: '申请人', key: 'requester_id', width: 100, ellipsis: { tooltip: true } },
  { title: '申请原因', key: 'request_reason', minWidth: 200, ellipsis: { tooltip: true } },
  { title: '提交时间', key: 'created_at', width: 150, render: (row) => h(NText, { depth: 3, size: 'small' }, { default: () => fmtShortTime(row.created_at) }) },
]

const pendingColumns: DataTableColumns<BOMGuardApprovalRequest> = [
  ...baseColumns,
  {
    title: '操作',
    key: 'actions',
    width: 160,
    fixed: 'right' as const,
    render: (row) => h(NSpace, { size: 8 }, {
      default: () => [
        h(NButton, {
          size: 'small',
          type: 'primary',
          onClick: () => openStepDialog(row),
        }, { default: () => `审批 (${row.current_level}/${row.required_levels})` }),
      ],
    }),
  },
]

const mineColumns: DataTableColumns<BOMGuardApprovalRequest> = [
  ...baseColumns,
  {
    title: '完成时间',
    key: 'completed_at',
    width: 150,
    render: (row) => h(NText, { depth: 3, size: 'small' }, { default: () => fmtShortTime(row.completed_at) }),
  },
]

const doneColumns: DataTableColumns<BOMGuardApprovalRequest> = [
  ...baseColumns,
  {
    title: '完成时间',
    key: 'completed_at',
    width: 150,
    render: (row) => h(NText, { depth: 3, size: 'small' }, { default: () => fmtShortTime(row.completed_at) }),
  },
]

const pendingScrollX = useScrollX(pendingColumns, { minWidth: 1500 })
const mineScrollX = useScrollX(mineColumns, { minWidth: 1500 })
const doneScrollX = useScrollX(doneColumns, { minWidth: 1500 })

onMounted(async () => {
  await loadAll()
  pollTimer = window.setInterval(() => { void loadAll() }, 30_000)
})
onBeforeUnmount(() => {
  if (pollTimer) window.clearInterval(pollTimer)
})
</script>

<template>
  <div class="page page--centered">
    <header class="page-header page-header--top">
      <div>
        <NButton quaternary class="page-back" @click="router.push({ name: 'settings' })">← 返回系统设置</NButton>
        <h2>🔒 BOM审批中心</h2>
        <p class="subtitle">管理BOM安全编辑的多级审批请求 · 30秒自动刷新</p>
      </div>
      <NSpace class="page-actions">
        <NButton @click="loadAll" :loading="loading">🔄 刷新列表</NButton>
      </NSpace>
    </header>

    <NGrid :cols="4" :x-gap="12" :y-gap="12" responsive="screen" style="margin-bottom: 16px">
      <NGi>
        <NCard class="glass-card kpi-stat" :bordered="false" size="small">
          <NStatistic label="待我审核" :value="pendingCount">
            <template #suffix>
              <NTag v-if="highRiskCount > 0" type="error" size="small" :bordered="false" round style="margin-left: 8px">
                {{ highRiskCount }}高风险
              </NTag>
            </template>
          </NStatistic>
        </NCard>
      </NGi>
      <NGi>
        <NCard class="glass-card kpi-stat" :bordered="false" size="small">
          <NStatistic label="我提交的" :value="mineCount" />
        </NCard>
      </NGi>
      <NGi>
        <NCard class="glass-card kpi-stat" :bordered="false" size="small">
          <NStatistic label="已完成" :value="doneCount" />
        </NCard>
      </NGi>
      <NGi>
        <NCard class="glass-card kpi-stat" :bordered="false" size="small">
          <NStatistic label="通过率" :value="approvalRate" suffix="%">
            <template #suffix>%</template>
          </NStatistic>
        </NCard>
      </NGi>
    </NGrid>

    <NCard class="glass-card" :bordered="false">
      <NTabs v-model:value="activeTab" type="line" animated>
        <NTabPane name="pending" :tab="`🧑‍⚖️ 待我审核 (${pendingCount})`">
          <NSpin :show="loading">
            <div v-if="pending.length > 0" class="table-wrap table-wrap--auto">
              <NDataTable
                :columns="pendingColumns"
                :data="pending"
                :bordered="false"
                :row-key="(r) => r.id"
                :row-props="getRowProps"
                size="small"
                :scroll-x="pendingScrollX"
                :max-height="600"
                striped
              />
            </div>
            <NEmpty v-else description="当前没有需要您审批的请求" style="padding: 48px 0">
              <template #extra>
                <NText depth="3" size="small">所有审批请求都已处理完毕</NText>
              </template>
            </NEmpty>
          </NSpin>
        </NTabPane>

        <NTabPane name="mine" :tab="`📤 我提交的 (${mineCount})`">
          <NSpin :show="loading">
            <div v-if="mine.length > 0" class="table-wrap table-wrap--auto">
              <NDataTable
                :columns="mineColumns"
                :data="mine"
                :bordered="false"
                :row-key="(r) => r.id"
                :row-props="getRowProps"
                size="small"
                :scroll-x="mineScrollX"
                :max-height="600"
                striped
              />
            </div>
            <NEmpty v-else description="您还未提交过审批" style="padding: 48px 0">
              <template #extra>
                <NText depth="3" size="small">在BOM Studio中进行敏感操作时将自动创建审批请求</NText>
              </template>
            </NEmpty>
          </NSpin>
        </NTabPane>

        <NTabPane name="done" :tab="`✅ 已完成 (${doneCount})`">
          <NSpin :show="loading">
            <div v-if="done.length > 0" class="table-wrap table-wrap--auto">
              <NDataTable
                :columns="doneColumns"
                :data="done"
                :bordered="false"
                :row-key="(r) => r.id"
                :row-props="getRowProps"
                size="small"
                :scroll-x="doneScrollX"
                :max-height="600"
                striped
              />
            </div>
            <NEmpty v-else description="暂无历史审批记录" style="padding: 48px 0" />
          </NSpin>
        </NTabPane>
      </NTabs>
    </NCard>

    <BomApprovalStepDialog
      v-model:show="showStepDialog"
      :level="stepLevel"
      @submitted="handleStepDone"
    />

    <HoverInfoCard
      :visible="hoverCardVisible && !!hoveredRow"
      :style="hoverCardStyle"
      class="approval-hover-info"
      @mouseenter="handleCardEnter"
      @mouseleave="handleCardLeave"
    >
      <template #header>
        <span class="hover-info-card__code">{{ hoveredRow?.id?.slice(0, 12) }}</span>
        <NTag size="small" :bordered="false" :type="statusColor[hoveredRow?.status || ''] as any" round>
          {{ statusLabel[hoveredRow?.status || ''] || hoveredRow?.status }}
        </NTag>
      </template>
      <div class="hover-info-card__title">{{ scopeLabel[hoveredRow?.bom_scope as BomScope] || '-' }} BOM审批</div>
      <div class="hover-info-card__grid" v-if="hoveredRow">
        <div>
          <dt>BOM范围</dt>
          <dd>{{ scopeLabel[hoveredRow.bom_scope as BomScope] }}</dd>
        </div>
        <div>
          <dt>BOM标识</dt>
          <dd class="mono">{{ hoveredRow.bom_id }}</dd>
        </div>
        <div>
          <dt>风险等级</dt>
          <dd>
            <NTag size="small" :type="riskColor[hoveredRow.risk_level as RiskLevel] as any" :bordered="false" round>
              {{ riskLabel[hoveredRow.risk_level as RiskLevel] }}
            </NTag>
          </dd>
        </div>
        <div>
          <dt>审批进度</dt>
          <dd>{{ hoveredRow.current_level }} / {{ hoveredRow.required_levels }} 级</dd>
        </div>
        <div>
          <dt>操作类型</dt>
          <dd>{{ hoveredRow.action || '-' }}</dd>
        </div>
        <div>
          <dt>申请人</dt>
          <dd>{{ hoveredRow.requester_id }}</dd>
        </div>
        <div>
          <dt>提交时间</dt>
          <dd>{{ fmtTime(hoveredRow.created_at) }}</dd>
        </div>
        <div v-if="hoveredRow.completed_at">
          <dt>完成时间</dt>
          <dd>{{ fmtTime(hoveredRow.completed_at) }}</dd>
        </div>
        <div v-if="hoveredRow.request_reason" class="hover-info-card__full">
          <dt>申请原因</dt>
          <dd>{{ hoveredRow.request_reason }}</dd>
        </div>
      </div>
    </HoverInfoCard>
  </div>
</template>

<style scoped>
.page {
  padding: 12px;
}

.kpi-stat :deep(.n-statistic-label) {
  font-size: 13px;
  color: var(--text-secondary);
}

.kpi-stat :deep(.n-statistic-value) {
  font-size: 24px;
  font-weight: 700;
  color: var(--text-primary);
}

.kpi-stat :deep(.n-statistic-value__suffix) {
  font-size: 14px;
  font-weight: 500;
}

.mono {
  font-family: 'Consolas', 'Monaco', monospace;
  font-size: 12px;
}

@media (max-width: 1024px) {
  .page {
    padding: 8px;
  }
}

@media (max-width: 768px) {
  .kpi-stat :deep(.n-statistic-value) {
    font-size: 20px;
  }
}
</style>
