<script setup lang="ts">
import { computed } from 'vue'
import { useRouter } from 'vue-router'
import { NSelect, NProgress, NTag, NSpace, NButton } from 'naive-ui'
import { useProcessFlow } from '@/composables/useProcessFlow'
import { STAGE_MAP, type FlowLineId, type ProcessStageKey } from '@/config/processFlow'
import { useWorkContextStore } from '@/stores/workContext'
import ProjectScopeTreeSelect from '@/components/ProjectScopeTreeSelect.vue'
withDefaults(
  defineProps<{
    /** 驾驶舱嵌入模式：隐藏重复的可视化，仅保留上下文切换与进度 */
    embedded?: boolean
  }>(),
  { embedded: false },
)

const router = useRouter()
const workCtx = useWorkContextStore()
const {
  prefs,
  activeFlowLine,
  trackerContext,
  projects,
  batches,
  setFlowLine,
  getTrackerProgress,
  reloadPrefs,
} = useProcessFlow()
const progress = computed(() => getTrackerProgress())
const currentStageInfo = computed(() => STAGE_MAP[trackerContext.value.currentStage])

const flowLineOptions = [
  { label: '标准制造主线', value: 'standard' },
  { label: '直发交付主线', value: 'direct-ship' },
  { label: '纯服务主线', value: 'service-only' },
]

const statusLabel: Record<string, string> = {
  planning: '规划中',
  executing: '执行中',
  delivering: '交付中',
  completed: '已完工',
}

function openTrace() {
  const id = trackerContext.value.correlationId
  if (!id) return
  router.push({ name: 'trace-graph', query: { id } })
}

function goCurrentStage() {
  const route = currentStageInfo.value?.route
  if (route) router.push({ name: route })
}

function enterWorkContext() {
  const ctx = trackerContext.value
  if (ctx.mode === 'project') {
    const p = projects.value.find((x) => x.id === ctx.id)
    if (p) {
      workCtx.enterProject({
        id: p.id,
        code: p.code,
        name: p.name,
        flow_line_id: (p.flowLineId || 'standard') as FlowLineId,
        current_stage: (p.currentStage || 'procurement') as ProcessStageKey,
        root_correlation_id: p.correlationId,
      })
    }
  } else {
    const b = batches.value.find((x) => x.id === ctx.id)
    if (b) {
      workCtx.enterBatch({
        id: b.id,
        lot_no: b.lotNo,
        material_name: b.materialName,
        project_id: b.projectId,
        flow_line_id: (b.flowLineId || 'standard') as FlowLineId,
        current_stage: (b.currentStage || 'procurement') as ProcessStageKey,
        correlation_id: b.correlationId,
      })
    }
  }
}
</script>

<template>
  <div class="flow-tracker" :class="{ embedded }">
    <div class="tracker-toolbar">
      <NSpace wrap :size="12" align="center">
        <ProjectScopeTreeSelect
          variant="inline"
          :use-tree-select="true"
          :auto-scope="false"
          placeholder="选择项目 / 批次"
          :width="480"
          @select="reloadPrefs"
        />
        <NSelect
          v-if="!embedded"
          :value="prefs.activeFlowLineId"
          :options="flowLineOptions"
          style="min-width: 160px"
          @update:value="setFlowLine"
        />
      </NSpace>
    </div>
    <div class="tracker-header">
      <div>
        <h3 class="tracker-title">{{ trackerContext.label }}</h3>
        <p class="tracker-meta">
          {{ trackerContext.code }}
          <NTag v-if="trackerContext.mode === 'project'" type="info" style="margin-left: 8px">
            {{ statusLabel[trackerContext.status] ?? trackerContext.status }}
          </NTag>
        </p>
        <p v-if="currentStageInfo" class="tracker-stage-hint">
          {{ currentStageInfo.icon }} 当前工序：<strong>{{ currentStageInfo.label }}</strong>
          <span class="tracker-stage-desc"> — {{ currentStageInfo.hint }}</span>
        </p>
      </div>
      <NSpace wrap class="tracker-actions">
        <NButton type="primary" @click="enterWorkContext">进入隔离视图</NButton>
        <NButton v-if="currentStageInfo" @click="goCurrentStage">处理当前工序</NButton>
        <NButton quaternary type="primary" @click="openTrace">追溯图谱</NButton>
      </NSpace>
    </div>

    <p v-if="!embedded" class="tracker-desc">{{ activeFlowLine.description }}</p>

    <div class="tracker-progress">
      <span class="progress-label">主线进度</span>
      <NProgress type="line" :percentage="progress" indicator-placement="inside" processing />
      <span class="progress-pct">{{ progress }}%</span>
    </div>
  </div>
</template>

<style scoped>
.flow-tracker {
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.flow-tracker.embedded {
  gap: 12px;
}

.tracker-toolbar {
  padding-bottom: 4px;
}

.tracker-header {
  display: flex;
  flex-wrap: wrap;
  align-items: flex-start;
  justify-content: space-between;
  gap: 12px;
  min-width: 0;
}

.tracker-header > div:first-child {
  min-width: 0;
  flex: 1 1 240px;
}

.tracker-title {
  margin: 0;
  font-size: var(--font-size-lg);
  font-weight: 600;
}

.tracker-meta {
  margin: 4px 0 0;
  color: var(--text-secondary);
  font-size: var(--font-size-sm);
}

.tracker-stage-hint {
  margin: 8px 0 0;
  font-size: var(--font-size-base);
  line-height: 1.5;
}

.tracker-stage-desc {
  color: var(--text-secondary);
  font-size: var(--font-size-sm);
}

.tracker-desc {
  margin: 0;
  font-size: var(--font-size-sm);
  color: var(--text-secondary);
  line-height: 1.5;
}

.tracker-progress {
  display: flex;
  align-items: center;
  gap: 12px;
}

.progress-label {
  flex-shrink: 0;
  font-size: var(--font-size-sm);
  color: var(--text-secondary);
  width: 64px;
}

.progress-pct {
  flex-shrink: 0;
  font-size: var(--font-size-sm);
  font-weight: 600;
  color: var(--text-secondary);
  width: 40px;
  text-align: right;
}

.tracker-actions {
  max-width: 100%;
  flex-shrink: 1;
  min-width: 0;
}
</style>
