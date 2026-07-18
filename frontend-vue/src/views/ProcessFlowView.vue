<script setup lang="ts">
import { ref, computed, watch } from 'vue'
import { useRouter } from 'vue-router'
import { NButton, NTag, NDrawer, NDrawerContent, NSpin, NSpace, NEmpty, NProgress } from 'naive-ui'
import ProcessFlowTracker from '@/components/ProcessFlowTracker.vue'
import ProcessFlowStrip from '@/components/ProcessFlowStrip.vue'
import { useProcessFlow } from '@/composables/useProcessFlow'
import {
  STAGE_MAP,
  STAGES_CHRONOLOGICAL,
  FLOW_LINE_MAP,
  resolveStage,
  resolveEntityStage,
  getStageStatus,
  getFlowProgress,
  type ProcessStageKey,
  type FlowLineId,
} from '@/config/processFlow'
import { getTraceLinks, type EntityLink, type LinkGraph } from '@/api/traceability'
import { formatEntityType, formatStatus } from '@/config/displayLabels'
import { navigateLinkageHint } from '@/config/traceEvents'

const router = useRouter()
const { trackerContext, getTrackerStages, loading, loadTrackerData } = useProcessFlow()

const drawerOpen = ref(false)
const selectedStage = ref<ProcessStageKey | null>(null)
const linkGraph = ref<LinkGraph | null>(null)
const graphLoading = ref(false)

const stages = computed(() => getTrackerStages())

const selectedStageInfo = computed(() =>
  selectedStage.value ? STAGE_MAP[selectedStage.value] :null,)

const statusColor: Record<string, 'default' | 'info' | 'success' | 'warning'> = {
  pending: 'default',
  active: 'info',
  completed: 'success',
  skipped: 'warning',
}

const statusText: Record<string, string> = {
  completed: '已完成',
  active: '进行中',
  skipped: '跳过',
  pending: '待开始',
}

/** 使用共享的 resolveEntityStage 归一化实体链接工序 */
function linkStageKey(link: EntityLink): ProcessStageKey | undefined {
  return resolveEntityStage(link.entity_type, link.stage)
}

function linkMatchesStage(link: EntityLink, stageKey: ProcessStageKey): boolean {
  return linkStageKey(link) === stageKey
}

/** 每个工序的关联单据数量（用于泳道角标与流程图计数） */
const stageCounts = computed(() => {
  const counts = new Map<ProcessStageKey, number>()
  for (const l of linkGraph.value?.links ?? []) {
    const k = linkStageKey(l)
    if (k) counts.set(k, (counts.get(k) ?? 0) + 1)
  }
  return counts
})

/** 抽屉内的工序流程图：高亮所选工序，并标注项目当前进度 */
const drawerStages = computed(() => {
  const ctx = trackerContext.value
  const line = FLOW_LINE_MAP[ctx.flowLineId] ?? FLOW_LINE_MAP.standard
  return STAGES_CHRONOLOGICAL.filter((s) => line.stages.includes(s.key)).map((s) => ({
    ...s,
    status: getStageStatus(s.key, ctx.currentStage, ctx.flowLineId),
    selected: s.key === selectedStage.value,
    count: stageCounts.value.get(s.key) ?? 0,
  }))
})

/** 当前所选工序的关联单据（按时间倒序） */
const stageRecords = computed(() => {
  if (!selectedStage.value || !linkGraph.value?.links) return []
  // 用 entity_id 去重，优先保留 linkage 节点（无 source_type）
  const seen = new Map<string, EntityLink>()
  for (const l of linkGraph.value.links) {
    if (!linkMatchesStage(l, selectedStage.value!)) continue
    const dedupKey = l.entity_id
    if (!dedupKey) continue
    const existing = seen.get(dedupKey)
    if (!existing) {
      seen.set(dedupKey, l)
    } else if (existing.source_type && !l.source_type) {
      // 用 linkage 节点替换 trace event 节点
      seen.set(dedupKey, l)
    }
  }
  return Array.from(seen.values())
    .sort((a, b) => (b.created_at ?? '').localeCompare(a.created_at ?? ''))
})

/** 上下文摘要 */
const ctxProject = computed(() => linkGraph.value?.project)
const ctxBatch = computed(() => linkGraph.value?.batch)
const ctxFlowLine = computed(() => {
  const id = (linkGraph.value?.flow_line_id ?? trackerContext.value.flowLineId) as FlowLineId
  return FLOW_LINE_MAP[id] ?? FLOW_LINE_MAP.standard
})
const ctxCurrentStage = computed(() => {
  const s = linkGraph.value?.current_stage ?? trackerContext.value.currentStage
  return resolveStage(s as string)
})
const ctxProgress = computed(() => {
  const stage = ctxCurrentStage.value?.key ?? trackerContext.value.currentStage
  return getFlowProgress(trackerContext.value.flowLineId, stage)
})

async function loadLinkGraph() {
  const corr = trackerContext.value.correlationId
  if (!corr) {
    linkGraph.value = null
    return
  }
  graphLoading.value = true
  try {
    linkGraph.value = await getTraceLinks(corr)
  } catch {
    linkGraph.value = null
  } finally {
    graphLoading.value = false
  }
}

watch(() => trackerContext.value.correlationId, loadLinkGraph, { immediate: true })

function openStageDrawer(key: ProcessStageKey) {
  selectedStage.value = key
  drawerOpen.value = true
}

function selectStage(key: ProcessStageKey) {
  selectedStage.value = key
}

function goRecord(link: EntityLink) {
  navigateLinkageHint(router, link.route_hint, link.entity_id, link.entity_type, link.source_type)
}

function goProject() {
  const id = ctxProject.value?.id ?? (trackerContext.value.mode === 'project' ? trackerContext.value.id : '')
  if (id) router.push({ name: 'project-detail', params: { id } })
}

function goBatch() {
  const id = ctxBatch.value?.id
  if (id) router.push({ name: 'batch-detail', params: { id } })
}

function goStageModule() {
  const route = selectedStageInfo.value?.route
  if (route) router.push({ name: route })
}

function formatTime(t?: string): string {
  if (!t) return '-'
  return t.slice(0, 19).replace('T', ' ')
}
</script>

<template>
  <div class="page process-flow-page">
    <header class="page-header page-header--top">
      <div>
        <h2>全链路工序</h2>
        <p class="subtitle">十步工序泳道视图 · 点击节点查看关联单据并可跳转上下游</p>
      </div>
      <NButton quaternary @click="loadTrackerData">刷新</NButton>
    </header>

    <div class="glass-card tracker-card">
      <ProcessFlowTracker />
    </div>

    <NSpin :show="loading">
      <div class="swimlane">
        <div v-for="stage in stages" :key="stage.key"
class="lane-node" :class="[`status-${stage.status}`]"
          @click="openStageDrawer(stage.key)"
        >
          <span class="lane-icon">{{ stage.icon }}</span>
          <span class="lane-label">{{ stage.shortLabel }}</span>
          <NTag size="small" :type="statusColor[stage.status] ?? 'default'">
            {{ statusText[stage.status] ?? '待开始'}}
          </NTag>
          <span v-if="stageCounts.get(stage.key)" class="lane-count">{{ stageCounts.get(stage.key) }} 单据</span>
        </div>
      </div>
    </NSpin>

    <ProcessFlowStrip class="strip-section" />

    <NDrawer v-model:show="drawerOpen" :width="520" placement="right">
      <NDrawerContent :title="selectedStageInfo ? `${selectedStageInfo.icon} ${selectedStageInfo.label}` : '工序详情'">
        <!-- 上下文摘要：项目 / 批次 / 主线 / 当前进度 -->
        <div class="ctx-summary">
          <div class="ctx-row">
            <span class="ctx-label">所属项目</span>
            <a v-if="ctxProject" class="ctx-link" @click="goProject">{{ ctxProject.code }} · {{ ctxProject.name }}</a>
            <span v-else class="ctx-muted">{{ trackerContext.label || '暂无项目'}}</span>
          </div>
          <div v-if="ctxBatch" class="ctx-row">
            <span class="ctx-label">关联批次</span>
            <a class="ctx-link" @click="goBatch">{{ ctxBatch.code }} · {{ ctxBatch.name }}</a>
          </div>
          <div class="ctx-row">
            <span class="ctx-label">主线流程</span>
            <span class="ctx-value">{{ ctxFlowLine.name }}</span>
          </div>
          <div class="ctx-row">
            <span class="ctx-label">当前进度</span>
            <NTag v-if="ctxCurrentStage" type="info" size="small">{{ ctxCurrentStage.icon }} {{ ctxCurrentStage.label }}</NTag>
            <span class="ctx-progress">
              <NProgress type="line" :percentage="ctxProgress" :show-indicator="false" />
              <span class="ctx-progress-pct">{{ ctxProgress }}%</span>
            </span>
          </div>
        </div>

        <!-- 工序流程图：高亮所选工序，点击可切换 -->
        <div class="stage-flow">
          <div class="stage-flow-title">工序流程 · 点击切换查看（高亮为当前查看环节）</div>
          <div class="stage-flow-track">
            <template v-for="(stage, index) in drawerStages" :key="stage.key">
              <button
                type="button"
class="sf-node" :class="[stage.status, { selected: stage.selected }]"
                :style="{ '--stage-color': stage.color }"
                @click="selectStage(stage.key)"
              >
                <span class="sf-icon">{{ stage.icon }}</span>
                <span class="sf-label">{{ stage.shortLabel }}</span>
                <span v-if="stage.status === 'active'" class="sf-here">当前</span>
                <span v-if="stage.count" class="sf-count">{{ stage.count }}</span>
              </button>
              <span v-if="index < drawerStages.length - 1" class="sf-arrow" aria-hidden="true">→</span>
            </template>
          </div>
        </div>

        <p v-if="selectedStageInfo" class="stage-desc">{{ selectedStageInfo.description }}</p>
        <p v-if="selectedStageInfo" class="stage-hint">{{ selectedStageInfo.hint }}</p>

        <NSpace style="margin: 12px 0">
          <NButton type="primary" size="small" @click="goStageModule">进入该模块</NButton>
        </NSpace>

        <NSpin :show="graphLoading">
          <div v-if="stageRecords.length" class="record-list">
            <button v-for="(link, i) in stageRecords" :key="`${link.entity_type}-${link.entity_id}-${i}`"
              type="button"
              class="record-card"
              @click="goRecord(link)"
            >
              <div class="record-head">
                <NTag :bordered="false" size="small">{{ formatEntityType(link.entity_type) }}</NTag>
                <NTag :type="link.status === 'draft' ? 'default' : 'success'" size="small">{{ formatStatus(link.status) }}</NTag>
              </div>
              <div class="record-doc">{{ link.doc_no || link.entity_id }}</div>
              <div class="record-foot">
                <span v-if="link.source_type" class="record-source">来源：{{ formatEntityType(link.source_type) }}</span>
                <span v-if="link.created_at" class="record-time">{{ formatTime(link.created_at) }}</span>
              </div>
            </button>
          </div>
          <NEmpty v-else-if="!graphLoading" description="该工序暂无关联单据，可点击上方进入模块新建" size="small" />
        </NSpin>
      </NDrawerContent>
    </NDrawer>
  </div>
</template>

<style scoped>
.process-flow-page {
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.tracker-card {
  padding: 16px;
}

.swimlane {
  display: flex;
  flex-wrap: wrap;
  gap: 10px;
  padding: 8px 0;
}

.lane-node {
  flex: 1 1 100px;
  min-width: 100px;
  max-width: 140px;
  padding: 12px 8px;
  border-radius: 8px;
  border: 1px solid var(--border-color, rgba(255, 255, 255, 0.12));
  text-align: center;
  cursor: pointer;
  transition: background 0.15s, border-color 0.15s;
}

.lane-node:hover {
  border-color: var(--color-primary);
  background: rgba(22, 93, 255, 0.06);
}

.lane-node.status-active {
  border-color: var(--color-primary);
  background: rgba(22, 93, 255, 0.1);
}

.lane-node.status-completed {
  border-color: #00b42a;
  background: rgba(0, 180, 42, 0.08);
}

.lane-icon {
  display: block;
  font-size: 1.4rem;
  margin-bottom: 4px;
}

.lane-label {
  display: block;
  font-size: var(--font-size-sm);
  font-weight: 600;
  margin-bottom: 6px;
}

.lane-count {
  display: block;
  margin-top: 4px;
  font-size: 11px;
  color: var(--text-secondary);
}

.strip-section {
  margin-top: 4px;
}

/* 抽屉：上下文摘要 */
.ctx-summary {
  display: flex;
  flex-direction: column;
  gap: 8px;
  padding: 12px;
  border-radius: 8px;
  background: rgba(255, 255, 255, 0.03);
  border: 1px solid var(--glass-border);
  margin-bottom: 16px;
}

.ctx-row {
  display: flex;
  align-items: center;
  gap: 8px;
  font-size: var(--font-size-sm);
  flex-wrap: wrap;
}

.ctx-label {
  color: var(--text-secondary);
  min-width: 64px;
}

.ctx-link {
  color: var(--color-primary);
  cursor: pointer;
  font-weight: 500;
}

.ctx-link:hover {
  text-decoration: underline;
}

.ctx-value {
  font-weight: 500;
}

.ctx-muted {
  color: var(--text-secondary);
}

.ctx-progress {
  display: flex;
  align-items: center;
  gap: 8px;
  flex: 1;
  min-width: 120px;
}

.ctx-progress-pct {
  font-weight: 600;
  font-size: var(--font-size-sm);
}

/* 抽屉：工序流程图 */
.stage-flow {
  margin-bottom: 16px;
}

.stage-flow-title {
  font-size: var(--font-size-sm);
  color: var(--text-secondary);
  margin-bottom: 8px;
}

.stage-flow-track {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 4px;
}

.sf-node {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 2px;
  padding: 8px 10px;
  border-radius: 8px;
  border: 1px solid var(--glass-border);
  background: rgba(255, 255, 255, 0.03);
  color: inherit;
  cursor: pointer;
  position: relative;
  transition: border-color 0.15s, background 0.15s, transform 0.15s;
  min-width: 56px;
}

.sf-node:hover {
  border-color: var(--stage-color);
  transform: translateY(-1px);
}

.sf-node.completed {
  border-color: #00b42a44;
}

.sf-node.active {
  border-color: var(--stage-color);
  background: color-mix(in srgb, var(--stage-color) 14%, transparent);
}

.sf-node.selected {
  border-color: var(--stage-color);
  box-shadow: 0 0 0 2px color-mix(in srgb, var(--stage-color) 45%, transparent);
  background: color-mix(in srgb, var(--stage-color) 18%, transparent);
}

.sf-node.skipped {
  opacity: 0.4;
}

.sf-icon {
  font-size: 18px;
}

.sf-label {
  font-size: 12px;
  font-weight: 600;
  white-space: nowrap;
}

.sf-here {
  position: absolute;
  top: -8px;
  right: -6px;
  font-size: 10px;
  padding: 1px 5px;
  border-radius: 999px;
  background: var(--stage-color);
  color: #fff;
  font-weight: 600;
}

.sf-count {
  font-size: 10px;
  padding: 0 5px;
  border-radius: 999px;
  background: rgba(255, 255, 255, 0.12);
  color: var(--text-secondary);
}

.sf-arrow {
  color: rgba(148, 163, 184, 0.5);
  font-size: var(--font-size-sm);
}

.stage-desc {
  margin: 0 0 8px;
  color: var(--text-secondary);
  font-size: var(--font-size-sm);
}

.stage-hint {
  margin: 0 0 12px;
  font-size: var(--font-size-sm);
}

/* 抽屉：关联单据卡片 */
.record-list {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.record-card {
  display: flex;
  flex-direction: column;
  gap: 6px;
  padding: 10px 12px;
  border: 1px solid var(--glass-border);
  border-radius: 8px;
  background: rgba(255, 255, 255, 0.03);
  text-align: left;
  cursor: pointer;
  color: inherit;
  transition: border-color 0.15s, background 0.15s;
}

.record-card:hover {
  border-color: var(--color-primary);
  background: rgba(22, 93, 255, 0.06);
}

.record-head {
  display: flex;
  align-items: center;
  gap: 6px;
}

.record-doc {
  font-size: var(--font-size-base);
  font-weight: 600;
  color: var(--color-primary);
}

.record-foot {
  display: flex;
  justify-content: space-between;
  gap: 8px;
  font-size: var(--font-size-sm);
  color: var(--text-secondary);
}
</style>
