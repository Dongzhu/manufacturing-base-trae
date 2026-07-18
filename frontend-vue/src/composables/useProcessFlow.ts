import { ref, computed, watch } from 'vue'
import {
  type FlowLineId,
  type ProcessStageKey,
  FLOW_LINE_MAP,
  getStageStatus,
  getFlowProgress,
  STAGE_MAP,
} from '@/config/processFlow'
import { listProjects, listBatches } from '@/api/project'
import type { Project, GoodsBatch } from '@/domain/project-batch'
import { useWorkContextStore } from '@/stores/workContext'

interface FlowProject {
  id: string
  code: string
  name: string
  customer: string
  flowLineId: string
  status: string
  currentStage: string
  correlationId: string
}

interface FlowBatch {
  id: string
  lotNo: string
  materialName: string
  projectId: string
  projectName: string
  flowLineId: string
  currentStage: string
  correlationId: string
}

function toTrackerProject(p: Project): FlowProject {
  return {
    id: p.id,
    code: p.code,
    name: p.name,
    customer: p.customer,
    flowLineId: p.flow_line_id,
    status: p.status,
    currentStage: p.current_stage,
    correlationId: p.root_correlation_id,
  }
}

function toTrackerBatch(b: GoodsBatch): FlowBatch {
  return {
    id: b.id,
    lotNo: b.lot_no,
    materialName: b.material_name,
    projectId: b.project_id,
    projectName: b.project_name ?? '',
    flowLineId: b.flow_line_id,
    currentStage: b.current_stage,
    correlationId: b.correlation_id,
  }
}

const projects = ref<FlowProject[]>([])
const batches = ref<FlowBatch[]>([])
const loading = ref(false)
let loadSeq = 0
let trackerBootstrapped = false

async function loadTrackerDataShared() {
  const seq = ++loadSeq
  loading.value = true
  try {
    const [pr, ba] = await Promise.all([
      listProjects({ page: 1, page_size: 100 }),
      listBatches({ page: 1, page_size: 200 }),
    ])
    if (seq !== loadSeq) return
    const projectItems = pr.items ?? []
    const batchItems = ba.items ?? []
    projects.value = projectItems.map(toTrackerProject)
    batches.value = batchItems.map(toTrackerBatch)
  } catch (e) {
    console.error('加载工序追踪数据失败', e)
    if (seq === loadSeq) {
      projects.value = []
      batches.value = []
    }
  } finally {
    if (seq === loadSeq) loading.value = false
  }
}

function ensureTrackerBootstrap() {
  if (trackerBootstrapped) return
  trackerBootstrapped = true
  void loadTrackerDataShared()
}

export function useProcessFlow() {
  ensureTrackerBootstrap()
  const workContext = useWorkContextStore()

  watch(() => workContext.project_id, () => {
    if (projects.value.length === 0) {
      void loadTrackerDataShared()
    }
  })

  const activeFlowLine = computed(() => {
    const lineId = workContext.flow_line_id || 'standard'
    return FLOW_LINE_MAP[lineId as FlowLineId] ?? FLOW_LINE_MAP.standard
  })

  const selectedProject = computed(() => {
    const pid = workContext.project_id
    if (pid) {
      const found = projects.value.find((p) => p.id === pid)
      if (found) return found
    }
    return projects.value[0] ?? null
  })

  const selectedBatch = computed(() => {
    const bid = workContext.batch_id
    if (bid) {
      const found = batches.value.find((b) => b.id === bid)
      if (found) return found
    }
    if (workContext.project_id) {
      return batches.value.find((b) => b.projectId === workContext.project_id) ?? null
    }
    return batches.value[0] ?? null
  })

  const trackerContext = computed(() => {
    const mode = workContext.mode
    const defaultLineId = (workContext.flow_line_id || 'standard') as FlowLineId
    const defaultStage = (workContext.current_stage || 'procurement') as ProcessStageKey

    if (mode === 'project' || mode === 'global') {
      const p = selectedProject.value
      if (!p) {
        return {
          mode: 'project' as const,
          id: '',
          label: workContext.label || '暂无项目',
          code: workContext.project_code || '-',
          flowLineId: defaultLineId,
          currentStage: 'procurement' as ProcessStageKey,
          correlationId: workContext.correlation_id || '',
          status: 'planning' as const,
        }
      }
      return {
        mode: 'project' as const,
        id: p.id,
        label: p.name,
        code: p.code,
        flowLineId: (p.flowLineId || defaultLineId) as FlowLineId,
        currentStage: (p.currentStage || defaultStage) as ProcessStageKey,
        correlationId: p.correlationId || workContext.correlation_id || '',
        status: p.status || 'planning',
      }
    }
    const b = selectedBatch.value
    if (!b) {
      return {
        mode: 'batch' as const,
        id: workContext.batch_id || '',
        label: workContext.label || '暂无批次',
        code: '-',
        flowLineId: defaultLineId,
        currentStage: 'procurement' as ProcessStageKey,
        correlationId: workContext.correlation_id || '',
        status: 'executing' as const,
      }
    }
    return {
      mode: 'batch' as const,
      id: b.id,
      label: b.materialName,
      code: b.lotNo,
      flowLineId: (b.flowLineId || defaultLineId) as FlowLineId,
      currentStage: (b.currentStage || defaultStage) as ProcessStageKey,
      correlationId: b.correlationId || workContext.correlation_id || '',
      status: 'executing' as const,
    }
  })

  function setFlowLine(_id: FlowLineId) {}

  function setTrackerMode(_mode: 'project' | 'batch') {}

  function setSelectedProject(_id: string) {}

  function setSelectedBatch(_id: string) {}

  function reloadPrefs() {}

  function getTrackerStages() {
    const ctx = trackerContext.value
    const line = FLOW_LINE_MAP[ctx.flowLineId] ?? FLOW_LINE_MAP.standard
    return line.stages.map((key) => ({
      ...STAGE_MAP[key],
      status: getStageStatus(key, ctx.currentStage, ctx.flowLineId),
    }))
  }

  function getTrackerProgress() {
    const ctx = trackerContext.value
    return getFlowProgress(ctx.flowLineId, ctx.currentStage)
  }

  return {
    prefs: computed(() => ({
      trackerMode: workContext.mode === 'batch' ? 'batch' : 'project',
      activeFlowLineId: (workContext.flow_line_id || 'standard') as FlowLineId,
      selectedProjectId: workContext.project_id,
      selectedBatchId: workContext.batch_id,
    })),
    flowLines: Object.values(FLOW_LINE_MAP),
    activeFlowLine,
    selectedProject,
    selectedBatch,
    trackerContext,
    projects,
    batches,
    loading,
    loadTrackerData: loadTrackerDataShared,
    setFlowLine,
    setTrackerMode,
    setSelectedProject,
    setSelectedBatch,
    reloadPrefs,
    getTrackerStages,
    getTrackerProgress,
  }
}
