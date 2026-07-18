import { ref, computed } from 'vue'
import type { TreeSelectOption } from 'naive-ui'
import { getProjectTree, searchProjectScope } from '@/api/project'
import type { ProjectTreeNode, ScopeSearchHit } from '@/domain/project-batch'
import { useWorkContextStore } from '@/stores/workContext'
import { saveFlowPreferences, loadFlowPreferences, STAGE_MAP, type ProcessStageKey } from '@/config/processFlow'

function toTreeSelectOptions(nodes: ProjectTreeNode[]): TreeSelectOption[] {
  return nodes.map((n) => {
    const stage = n.current_stage as ProcessStageKey | undefined
    const stageLbl = stage ? (STAGE_MAP[stage]?.label ?? stage)  : ''
    const clean = (n.label || '').replace(/\s*【[^】]+】\s*$/, '')
    const label = stage ? `${clean} 【${stageLbl}】` : (n.label || clean)
    return {
      key: n.key,
      label,
      disabled: n.disabled || n.type === 'group',
      isLeaf: n.is_leaf,
      children: n.children?.length ? toTreeSelectOptions(n.children) : undefined,
    }
  })
}

function flattenNodes(nodes: ProjectTreeNode[]): ProjectTreeNode[] {
  const out: ProjectTreeNode[] = []
  for (const n of nodes) {
    if (n.type !== 'group') out.push(n)
    if (n.children?.length) out.push(...flattenNodes(n.children))
  }
  return out
}

/** 全应用共享项目树状态，避免顶栏/侧栏/驾驶舱多实例重复请求与 loading 竞态 */
const treeNodes = ref<ProjectTreeNode[]>([])
const searchHits = ref<ScopeSearchHit[]>([])
const loading = ref(false)
const searchQuery = ref('')
let loadSeq = 0

function normalizeTree(data: unknown): ProjectTreeNode[] {
  return Array.isArray(data) ? data : []
}

async function loadTreeShared(q?: string) {
  const query = q ?? searchQuery.value
  const seq = ++loadSeq
  loading.value = true
  try {
    const res = await getProjectTree({ q: query || undefined, limit: 200 })
    if (seq !== loadSeq) return
    treeNodes.value = normalizeTree(res)
  } catch {
    if (seq === loadSeq) treeNodes.value = []
  } finally {
    if (seq === loadSeq) loading.value = false
  }
}

async function searchShared(q: string) {
  searchQuery.value = q
  if (!q.trim()) {
    searchHits.value = []
    await loadTreeShared('')
    return
  }
  const seq = ++loadSeq
  loading.value = true
  try {
    const [treeRes, hitRes] = await Promise.all([
      getProjectTree({ q, limit: 200 }),
      searchProjectScope({ q, limit: 20 }),
    ])
    if (seq !== loadSeq) return
    treeNodes.value = normalizeTree(treeRes)
    searchHits.value = Array.isArray(hitRes) ? hitRes : []
  } catch {
    if (seq === loadSeq) {
      treeNodes.value = []
      searchHits.value = []
    }
  } finally {
    if (seq === loadSeq) loading.value = false
  }
}

export function useProjectTree() {
  const workCtx = useWorkContextStore()
  const flatNodes = computed(() => flattenNodes(treeNodes.value))
  const treeSelectOptions = computed(() => toTreeSelectOptions(treeNodes.value))

  const selectedKey = computed(() => {
    if (workCtx.mode === 'batch' && workCtx.batch_id) return `batch:${workCtx.batch_id}`
    if (workCtx.mode === 'project' && workCtx.project_id) return `project:${workCtx.project_id}`
    return null
  })

  const previewKey = computed(() => {
    const prefs = loadFlowPreferences()
    if (prefs.trackerMode === 'batch' && prefs.selectedBatchId) return `batch:${prefs.selectedBatchId}`
    if (prefs.selectedProjectId) return `project:${prefs.selectedProjectId}`
    return null
  })

  function findNode(key: string): ProjectTreeNode | undefined {
    return flatNodes.value.find((n) => n.key === key)
  }

  function syncFlowPrefs(node: ProjectTreeNode) {
    const prefs = loadFlowPreferences()
    if (node.type === 'batch' || node.batch_id) {
      prefs.trackerMode = 'batch'
      prefs.selectedBatchId = node.batch_id ?? node.id
      if (node.project_id) prefs.selectedProjectId = node.project_id
    } else {
      prefs.trackerMode = 'project'
      prefs.selectedProjectId = node.project_id ?? node.id
    }
    saveFlowPreferences(prefs)
  }

  function enterScopeFromNode(node: ProjectTreeNode) {
    if (node.type === 'batch' || node.batch_id) {
      workCtx.enterBatch({
        id: node.batch_id ?? node.id,
        lot_no: node.code ?? node.label,
        material_name: node.label,
        project_id: node.project_id ?? '',
        flow_line_id: (node.flow_line_id ?? 'standard') as import('@/config/processFlow').FlowLineId,
        current_stage: (node.current_stage ?? 'procurement') as import('@/config/processFlow').ProcessStageKey,
        correlation_id: node.correlation_id ?? '',
      })
    } else {
      workCtx.enterProject({
        id: node.project_id ?? node.id,
        code: node.code ?? '',
        name: node.label,
        flow_line_id: (node.flow_line_id ?? 'standard') as import('@/config/processFlow').FlowLineId,
        current_stage: (node.current_stage ?? 'procurement') as import('@/config/processFlow').ProcessStageKey,
        root_correlation_id: node.correlation_id ?? '',
      })
    }
    syncFlowPrefs(node)
  }

  function enterScopeFromHit(hit: ScopeSearchHit) {
    if (hit.batch_id) {
      workCtx.enterBatch({
        id: hit.batch_id,
        lot_no: hit.label,
        material_name: hit.subtitle ?? hit.label,
        project_id: hit.project_id ?? '',
        flow_line_id: 'standard',
        current_stage: 'procurement',
        correlation_id: hit.correlation_id ?? '',
      })
      const prefs = loadFlowPreferences()
      prefs.trackerMode = 'batch'
      prefs.selectedBatchId = hit.batch_id
      if (hit.project_id) prefs.selectedProjectId = hit.project_id
      saveFlowPreferences(prefs)
      return
    }
    if (hit.project_id) {
      workCtx.enterProject({
        id: hit.project_id,
        code: hit.label,
        name: hit.subtitle ?? hit.label,
        flow_line_id: 'standard',
        current_stage: 'procurement',
        root_correlation_id: hit.correlation_id ?? '',
      })
      const prefs = loadFlowPreferences()
      prefs.trackerMode = 'project'
      prefs.selectedProjectId = hit.project_id
      saveFlowPreferences(prefs)
    }
  }

  function selectKey(key: string | null, enterScope = true) {
    if (!key) {
      if (enterScope) workCtx.enterGlobal()
      return
    }
    const node = findNode(key)
    if (!node) return
    if (enterScope) enterScopeFromNode(node)
    else syncFlowPrefs(node)
  }

  return {
    treeNodes,
    searchHits,
    loading,
    searchQuery,
    flatNodes,
    treeSelectOptions,
    selectedKey,
    previewKey,
    loadTree: loadTreeShared,
    search: searchShared,
    findNode,
    selectKey,
    enterScopeFromNode,
    enterScopeFromHit,
    syncFlowPrefs,
  }
}
