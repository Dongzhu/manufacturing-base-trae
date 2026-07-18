import { create } from 'zustand'
import type { GoodsBatch, Project } from '@shared/domain/project-batch'
import { FLOW_LINE_MAP, STAGE_MAP } from '@shared/config/processFlow'

const STORAGE_KEY = 'mfg-work-context'
const STORAGE_VERSION = 1
interface StoredScopeV1 { v: 1; scope: WorkScope }
type StoredScope = StoredScopeV1

export type WorkScopeMode = 'global' | 'project' | 'batch'

export interface WorkScope {
  mode: WorkScopeMode
  project_id?: string
  batch_id?: string
  correlation_id?: string
  label: string
  flow_line_id?: string
  current_stage?: string
}

function load(): WorkScope {
  try {
    const raw = localStorage.getItem(STORAGE_KEY)
    if (!raw) return { mode: 'global', label: '全局视图' }
    const parsed = JSON.parse(raw) as StoredScope | WorkScope
    // 旧格式（无 v 字段）视为过期数据直接丢弃
    if (!parsed || typeof parsed !== 'object' || (parsed as StoredScope).v !== STORAGE_VERSION) {
      return { mode: 'global', label: '全局视图' }
    }
    return (parsed as StoredScopeV1).scope
  } catch {
    return { mode: 'global', label: '全局视图' }
  }
}

function persist(state: WorkScope) {
  const payload: StoredScopeV1 = { v: STORAGE_VERSION, scope: state }
  try {
    localStorage.setItem(STORAGE_KEY, JSON.stringify(payload))
  } catch {
    /* quota exceeded / disabled — silent */
  }
}

interface WorkContextState extends WorkScope {
  isScoped: boolean
  scopeParams: Record<string, string>
  bannerText: string
  enterGlobal: () => void
  enterProject: (project: Pick<Project, 'id' | 'code' | 'name' | 'flow_line_id' | 'current_stage' | 'root_correlation_id'>) => void
  enterBatch: (batch: Pick<GoodsBatch, 'id' | 'lot_no' | 'material_name' | 'project_id' | 'flow_line_id' | 'current_stage' | 'correlation_id'>) => void
  stageHint: () => string
}

export const useWorkContextStore = create<WorkContextState>((set, get) => {
  const initial = load()
  const derive = (s: WorkScope) => {
    const scopeParams: Record<string, string> = {}
    if (s.project_id) scopeParams.project_id = s.project_id
    if (s.batch_id) scopeParams.batch_id = s.batch_id
    if (s.correlation_id) scopeParams.correlation_id = s.correlation_id
    let bannerText = ''
    if (s.mode === 'batch') bannerText = `当前批次：${s.label}`
    else if (s.mode === 'project') bannerText = `当前项目：${s.label}`
    return { scopeParams, bannerText, isScoped: s.mode !== 'global' }
  }
  const base = { ...initial, ...derive(initial) }

  return {
    ...base,
    enterGlobal() {
      const next: WorkScope = { mode: 'global', label: '全局视图' }
      persist(next)
      set({ ...next, ...derive(next) })
    },
    enterProject(project) {
      const next: WorkScope = {
        mode: 'project',
        project_id: project.id,
        correlation_id: project.root_correlation_id,
        label: `${project.code} · ${project.name}`,
        flow_line_id: project.flow_line_id,
        current_stage: project.current_stage,
      }
      persist(next)
      set({ ...next, ...derive(next) })
    },
    enterBatch(batch) {
      const next: WorkScope = {
        mode: 'batch',
        project_id: batch.project_id,
        batch_id: batch.id,
        correlation_id: batch.correlation_id,
        label: `${batch.lot_no} · ${batch.material_name}`,
        flow_line_id: batch.flow_line_id,
        current_stage: batch.current_stage,
      }
      persist(next)
      set({ ...next, ...derive(next) })
    },
    stageHint() {
      const s = get()
      if (!s.current_stage) return ''
      const stage = STAGE_MAP[s.current_stage as keyof typeof STAGE_MAP]
      const line = s.flow_line_id ? FLOW_LINE_MAP[s.flow_line_id as keyof typeof FLOW_LINE_MAP] : null
      return `${line?.name ?? ''} · 当前工序：${stage?.label ?? s.current_stage}`
    },
  }
})
