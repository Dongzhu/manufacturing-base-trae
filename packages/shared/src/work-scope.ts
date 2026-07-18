/** Work-scope types & helpers – extracted from shared package */

export interface WorkScopeSnapshot {
  mode: 'global' | 'project' | 'batch'
  project_id?: string
  project_code?: string
  batch_id?: string
  correlation_id?: string
  label: string
  flow_line_id?: string
  current_stage?: string
}

export const GLOBAL_WORK_SCOPE: WorkScopeSnapshot = {
  mode: 'global',
  label: '',
}

export function buildScopeQueryParams(scope: WorkScopeSnapshot): Record<string, string> {
  const params: Record<string, string> = {}
  if (scope.mode === 'batch' && scope.batch_id) {
    params.batch_id = scope.batch_id
  }
  if (scope.mode === 'project' && scope.project_id) {
    params.project_id = scope.project_id
  }
  if (scope.correlation_id) {
    params.correlation_id = scope.correlation_id
  }
  return params
}
