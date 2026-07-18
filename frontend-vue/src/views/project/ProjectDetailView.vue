<script setup lang="ts">
import { ref, onMounted, h, computed } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { NDescriptions, NDescriptionsItem, NButton, NSpace, NTag, NDataTable, NProgress, NPopconfirm, NSpin, useMessage, type DataTableColumns } from 'naive-ui'
import { getProject, deleteProject } from '@/api/project'
import { getDashboardSummary } from '@/api/dashboard'
import type { ProjectDetail } from '@/api/project'
import type { GoodsBatch } from '@/domain/project-batch'
import { FLOW_LINE_MAP, STAGE_MAP } from '@/config/processFlow'
import { formatLinkCode } from '@/config/displayLabels'
import { useWorkContextStore } from '@/stores/workContext'
import EntityLinkagePanel from '@/components/EntityLinkagePanel.vue'
import TraceTimelinePanel from '@/components/TraceTimelinePanel.vue'
import EntityCapabilityTags from '@/components/EntityCapabilityTags.vue'
import EmptyHint from '@/components/EmptyHint.vue'
import { useBreakpoints } from '@/composables/useBreakpoints'
import { useHoverInfo } from '@/composables/useHoverInfo'
import HoverInfoCard from '@/components/HoverInfoCard.vue'

const route = useRoute()
const router = useRouter()
const message = useMessage()
const workCtx = useWorkContextStore()
const { isMobile } = useBreakpoints()
const loading = ref(true)
const loadFailed = ref(false)
const project = ref<ProjectDetail | null>(null)
const kpi = ref<{ flow_progress?: number; purchase_orders?: number; production_orders?: number } | null>(null)

const lifecycleLabel: Record<string, string> = { active: '活跃', split: '已拆分', merged: '已合并', closed: '已关闭' }
const lifecycleType: Record<string, 'success' | 'default' | 'warning' | 'error'> = { active: 'success', split: 'default', merged: 'warning', closed: 'error' }

const {
  hoveredItem: hoveredBatch,
  cardStyle: hoverCardStyle,
  isVisible: hoverCardVisible,
  getRowProps,
  handleCardEnter,
  handleCardLeave,
} = useHoverInfo<GoodsBatch>({ cardClass: 'project-detail-hover-info' })

function formatTime(v?: string) {
  if (!v) return '—'
  const d = new Date(v)
  if (Number.isNaN(d.getTime())) return v
  const pad = (n: number) => String(n).padStart(2, '0')
  return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())} ${pad(d.getHours())}:${pad(d.getMinutes())}`
}

const batchColumns: DataTableColumns<GoodsBatch> = [
  { title: '批次号', key: 'lot_no', width: 160 },
  { title: '物料', key: 'material_name', minWidth: 140 },
  { title: '数量', key: 'quantity', width: 80 },
  { title: '主线', key: 'flow_line_id', width: 120, render: (r) => FLOW_LINE_MAP[r.flow_line_id]?.name ?? r.flow_line_id },
  { title: '当前工序', key: 'current_stage', width: 100, render: (r) => STAGE_MAP[r.current_stage]?.label ?? r.current_stage },
  { title: '生命周期', key: 'lifecycle', width: 80, render: (r) => h(NTag, { type: r.lifecycle === 'active' ? 'success' : 'default' }, () => lifecycleLabel[r.lifecycle] ?? r.lifecycle) },
  {
    title: '操作',
    key: 'actions',
    width: 200,
    render: (r) =>
      h(NSpace, { size: 4 }, () => [
        h(NButton, { quaternary: true, type: 'primary', onClick: () => router.push({ name: 'batch-detail', params: { id: r.id } }) }, () => '详情'),
        r.lifecycle === 'active' ? h(NButton, { quaternary: true, onClick: () => enterBatch(r) }, () => '进入全链路') : null,
      ]),
  },
]

const activeBatches = computed(() => project.value?.batches.filter((b) => b.lifecycle === 'active') ?? [])

async function load() {
  loading.value = true
  loadFailed.value = false
  try {
    const id = String(route.params.id)
    const [projRes, dashRes] = await Promise.all([getProject(id), getDashboardSummary({ project_id: id })])
    if (!projRes) {
      loadFailed.value = true
      project.value = null
      return
    }
    project.value = projRes
    kpi.value = dashRes
  } catch (e) {
    loadFailed.value = true
    project.value = null
    message.error(e instanceof Error ? e.message : '加载失败')
  } finally {
    loading.value = false
  }
}

function enterProject() {
  if (!project.value) return
  workCtx.enterProject(project.value)
  router.push({ name: 'dashboard' })
}

function enterBatch(b: GoodsBatch) {
  workCtx.enterBatch(b)
  router.push({ name: 'dashboard' })
}

async function handleDelete() {
  if (!project.value) return
  try {
    await deleteProject(project.value.id)
    message.success('项目已删除')
    router.push({ name: 'projects' })
  } catch (e) {
    message.error(e instanceof Error ? e.message : '删除失败')
  }
}

onMounted(load)
</script>

<template>
  <NSpin :show="loading">
    <div v-if="project" class="page">
    <header class="page-header page-header--detail">
      <div class="page-title-block">
        <NButton quaternary class="page-back" @click="router.back()">← 返回</NButton>
        <h2>{{ project.name }}</h2>
        <p class="subtitle">{{ project.code }} · {{ project.customer }}</p>
        <EntityCapabilityTags entity-key="projects" />
      </div>
      <NSpace wrap class="page-actions">
        <NButton type="primary" @click="enterProject">进入全链路工作台</NButton>
        <NButton @click="router.push({ name: 'trace-graph', query: { id: project.root_correlation_id } })">全链路追溯</NButton>
        <NButton @click="router.push({ name: 'project-edit', params: { id: project.id } })">编辑</NButton>
        <NButton @click="router.push({ name: 'batch-create', query: { project_id: project.id } })">新建批次</NButton>
        <NPopconfirm @positive-click="handleDelete">
          <template #trigger><NButton type="error" quaternary>删除项目</NButton></template>
          确认删除该项目？（需无活跃批次）
        </NPopconfirm>
      </NSpace>
    </header>
    <div class="glass-card section">
      <h3>项目概览</h3>
      <NDescriptions :column="2" label-placement="left" bordered>
        <NDescriptionsItem label="默认主线">{{ FLOW_LINE_MAP[project.flow_line_id]?.name }}</NDescriptionsItem>
        <NDescriptionsItem label="汇总工序">{{ STAGE_MAP[project.current_stage]?.label }}</NDescriptionsItem>
        <NDescriptionsItem label="活跃批次数">{{ activeBatches.length }}</NDescriptionsItem>
        <NDescriptionsItem label="流程进度"><NProgress type="line" :percentage="kpi?.flow_progress ?? 0" style="max-width: 200px" /></NDescriptionsItem>
        <NDescriptionsItem label="关联采购单">{{ kpi?.purchase_orders ?? 0 }}</NDescriptionsItem>
        <NDescriptionsItem label="关联生产工单">{{ kpi?.production_orders ?? 0 }}</NDescriptionsItem>
        <NDescriptionsItem label="链路短码" :span="2">{{ formatLinkCode(project.root_correlation_id) }}</NDescriptionsItem>
      </NDescriptions>
    </div>
    <div class="glass-card section mt-section">
      <header class="section-header">
        <h3>货物批次</h3>
        <p class="hint">每批次独立链路标识，承载采购/生产/质检/出库/发货等全链路单据</p>
      </header>
      <div class="table-scroll-area">
        <div v-if="project.batches.length" class="table-scroll">
          <NDataTable :columns="batchColumns" :data="project.batches" :row-props="getRowProps" striped :scroll-x="isMobile ? 880 : 800" />
        </div>
        <EmptyHint
          v-else
          compact
          title="暂无批次"
          description="创建批次后可管理全链路单据与进度指标"
          action-label="新建批次"
          @action="router.push({ name: 'batch-create', query: { project_id: project.id } })"
        />
      </div>
    </div>
    <TraceTimelinePanel
      :correlation-id="project.root_correlation_id"
      title="项目追溯时间轴"
      class="mt-section"
    />
    <EntityLinkagePanel :correlation-id="project.root_correlation_id" class="mt-section" />
    <div class="glass-card section mt-section">
      <h3>治理说明</h3>
      <ul class="gov-list">
        <li>项目级根链路标识用于汇总视图与跨批次进度统计</li>
        <li>批次级链路标识关联采购/生产/质检/出库/发货/现场/发票等单据</li>
        <li>拆分后原批次生命周期变为「已拆分」，子批次继承独立链路标识继续流转</li>
        <li>合并后源批次生命周期变为「已合并」，目标批次承接合并后的链路标识</li>
      </ul>
    </div>
    </div>
    <EmptyHint
      v-else-if="loadFailed"
      title="项目不存在或加载失败"
      description="请检查链接是否正确，或返回列表重试"
      action-label="返回项目列表"
      @action="router.push({ name: 'projects' })"
    />

    <HoverInfoCard
      :visible="hoverCardVisible && !!hoveredBatch"
      :style="hoverCardStyle"
      class="project-detail-hover-info"
      @mouseenter="handleCardEnter"
      @mouseleave="handleCardLeave"
    >
      <template #header>
        <NTag v-if="hoveredBatch" :type="lifecycleType[hoveredBatch.lifecycle] || 'default'" size="small" :bordered="false">
          {{ lifecycleLabel[hoveredBatch.lifecycle] || hoveredBatch.lifecycle }}
        </NTag>
        <span class="hover-info-card__code">{{ hoveredBatch?.lot_no }}</span>
      </template>
      <template v-if="hoveredBatch">
        <div class="hover-info-card__title" :title="hoveredBatch.material_name">{{ hoveredBatch.material_name }}</div>
        <dl class="hover-info-card__grid">
          <div>
            <dt>数量</dt>
            <dd>{{ hoveredBatch.quantity }} {{ hoveredBatch.unit || '' }}</dd>
          </div>
          <div>
            <dt>主线</dt>
            <dd>{{ FLOW_LINE_MAP[hoveredBatch.flow_line_id]?.name || hoveredBatch.flow_line_id || '—' }}</dd>
          </div>
          <div>
            <dt>当前工序</dt>
            <dd>{{ STAGE_MAP[hoveredBatch.current_stage]?.label || hoveredBatch.current_stage || '—' }}</dd>
          </div>
          <div>
            <dt>链路短码</dt>
            <dd>{{ formatLinkCode(hoveredBatch.correlation_id) }}</dd>
          </div>
          <div>
            <dt>更新时间</dt>
            <dd>{{ formatTime(hoveredBatch.updated_at || hoveredBatch.created_at) }}</dd>
          </div>
        </dl>
        <div v-if="hoveredBatch.remark" class="hover-info-card__remark">{{ hoveredBatch.remark }}</div>
      </template>
      <template #footer>
        <NButton v-if="hoveredBatch" size="small" tertiary @click="enterBatch(hoveredBatch)">进入全链路</NButton>
        <NButton v-if="hoveredBatch" size="small" tertiary @click="router.push({ name: 'batch-detail', params: { id: hoveredBatch.id } })">查看详情</NButton>
      </template>
    </HoverInfoCard>
  </NSpin>
</template>

<style scoped>
/* 样式见全局 styles/page.css */
</style>
