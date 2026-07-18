import { defineStore, acceptHMRUpdate } from 'pinia'
import type { GoodsBatch, Project } from '@/domain/project-batch'
import { FLOW_LINE_MAP, STAGE_MAP } from '@/config/processFlow'
import { buildScopeQueryParams, GLOBAL_WORK_SCOPE, type WorkScopeSnapshot } from '@manufacturing/shared/work-scope'
import { reconcileWorkScope } from '@manufacturing/shared/work-scope-reconcile'

const STORAGE_KEY = 'mfg-work-context'

export type WorkScopeMode = WorkScopeSnapshot['mode']
export interface WorkScope extends WorkScopeSnapshot {}

function load(): WorkScope {
  try {
    const raw = localStorage.getItem(STORAGE_KEY)
    if (raw) {
      const parsed = JSON.parse(raw) as WorkScope
      if (parsed.mode === 'global') return { ...GLOBAL_WORK_SCOPE }
      return parsed
    }
  } catch { /* ignore */ }
  return { ...GLOBAL_WORK_SCOPE }
}

export const useWorkContextStore = defineStore('workContext', {
  state: (): WorkScope => load(),

  getters: {
    isScoped: (s) => s.mode !== 'global',
    scopeParams: (s): Record<string, string> => buildScopeQueryParams(s),
    bannerText: (s) => {
      if (s.mode === 'batch') return `当前批次：${s.label}`
      if (s.mode === 'project') return `当前项目：${s.label}`
      return '全局模式'
    },
  },

  actions: {
    persist() {
      localStorage.setItem(STORAGE_KEY, JSON.stringify(this.$state))
    },
    enterGlobal() {
      Object.assign(this, { ...GLOBAL_WORK_SCOPE })
      this.persist()
    },
    enterProject(project: Pick<Project, 'id' | 'code' | 'name' | 'flow_line_id' | 'current_stage' | 'root_correlation_id'>) {
      this.mode = 'project'
      this.project_id = project.id
      this.project_code = project.code
      this.batch_id = undefined
      this.correlation_id = project.root_correlation_id
      this.label = `${project.code} · ${project.name}`
      this.flow_line_id = project.flow_line_id
      this.current_stage = project.current_stage
      this.persist()
    },
    enterBatch(batch: Pick<GoodsBatch, 'id' | 'lot_no' | 'material_name' | 'project_id' | 'flow_line_id' | 'current_stage' | 'correlation_id'>) {
      this.mode = 'batch'
      this.project_id = batch.project_id
      this.project_code = undefined
      this.batch_id = batch.id
      this.correlation_id = batch.correlation_id
      this.label = `${batch.lot_no} · ${batch.material_name}`
      this.flow_line_id = batch.flow_line_id
      this.current_stage = batch.current_stage
      this.persist()
    },
    async reconcile() {
      const next = await reconcileWorkScope(load())
      if (next.mode !== this.mode || next.project_id !== this.project_id || next.batch_id !== this.batch_id) {
        Object.assign(this, next)
        this.persist()
      }
    },
    stageHint(): string {
      if (!this.current_stage) return ''
      const stage = STAGE_MAP[this.current_stage as keyof typeof STAGE_MAP]
      const line = this.flow_line_id ? FLOW_LINE_MAP[this.flow_line_id as keyof typeof FLOW_LINE_MAP] : null
      return `${line?.name ?? ''} · 当前工序：${stage?.label ?? this.current_stage}`
    },
  },
})

if (import.meta.hot) {
  import.meta.hot.accept(acceptHMRUpdate(useWorkContextStore, import.meta.hot))
}
