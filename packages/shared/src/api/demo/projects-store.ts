import type { FlowLineId, ProcessStageKey } from '../../config/processFlow'
import { getFlowProgress } from '../../config/processFlow'
import {
  computeProjectStage,
  deriveProjectStatus,
  type BatchLineageEvent,
  type GoodsBatch,
  type Project,
} from '../../domain/project-batch'
import {
  DEMO_BATCHES,
  DEMO_LINEAGE_EVENTS,
  DEMO_PROJECTS,
} from './seed-data'

function clone<T>(v: T): T {
  return JSON.parse(JSON.stringify(v)) as T
}

let projectSeq = 4
let batchSeq = 5
let lineageSeq = 3

export const projectsStore = {
  projects: clone(DEMO_PROJECTS) as Project[],
  batches: clone(DEMO_BATCHES) as GoodsBatch[],
  lineageEvents: clone(DEMO_LINEAGE_EVENTS) as BatchLineageEvent[],
}

function syncProject(projectId: string) {
  const project = projectsStore.projects.find((p) => p.id === projectId)
  if (!project) return
  const batches = projectsStore.batches.filter((b) => b.project_id === projectId)
  project.current_stage = computeProjectStage(batches)
  project.status = deriveProjectStatus(project.current_stage)
}

function pageSlice<T>(items: T[], page = 1, pageSize = 20) {
  const start = (page - 1) * pageSize
  return { items: items.slice(start, start + pageSize), total: items.length, page, page_size: pageSize }
}

export function listProjects(params?: { page?: number; page_size?: number; status?: string }) {
  let list = [...projectsStore.projects]
  if (params?.status) list = list.filter((p) => p.status === params.status)
  return pageSlice(list, params?.page, params?.page_size)
}

export function getProject(id: string) {
  const project = projectsStore.projects.find((p) => p.id === id)
  if (!project) return null
  const batches = projectsStore.batches.filter((b) => b.project_id === id)
  return { ...project, batches }
}

export function createProject(body: {
  code: string
  name: string
  customer: string
  flow_line_id: FlowLineId
  remark?: string
}) {
  if (projectsStore.projects.some((p) => p.code === body.code)) {
    throw new Error('项目编号已存在')
  }
  const id = `proj-${String(projectSeq++).padStart(3, '0')}`
  const project: Project = {
    id,
    code: body.code,
    name: body.name,
    customer: body.customer,
    flow_line_id: body.flow_line_id,
    status: 'planning',
    current_stage: 'procurement',
    root_correlation_id: crypto.randomUUID(),
    remark: body.remark,
    created_at: new Date().toISOString(),
  }
  projectsStore.projects.unshift(project)
  return project
}

export function updateProject(
  id: string,
  body: Partial<Pick<Project, 'name' | 'customer' | 'flow_line_id' | 'remark' | 'current_stage'>>,
) {
  const project = projectsStore.projects.find((p) => p.id === id)
  if (!project) throw new Error('项目不存在')
  Object.assign(project, body, { updated_at: new Date().toISOString() })
  if (body.current_stage) {
    project.status = deriveProjectStatus(body.current_stage)
  }
  return project
}

export function listBatches(params?: {
  page?: number
  page_size?: number
  project_id?: string
  lifecycle?: string
}) {
  let list = [...projectsStore.batches]
  if (params?.project_id) list = list.filter((b) => b.project_id === params.project_id)
  if (params?.lifecycle) list = list.filter((b) => b.lifecycle === params.lifecycle)
  return pageSlice(list, params?.page, params?.page_size)
}

export function getBatch(id: string) {
  const batch = projectsStore.batches.find((b) => b.id === id)
  if (!batch) return null
  const project = projectsStore.projects.find((p) => p.id === batch.project_id)
  const children = projectsStore.batches.filter((b) => b.parent_batch_id === id)
  const lineage = projectsStore.lineageEvents.filter(
    (e) => e.source_batch_ids.includes(id) || e.target_batch_id === id,
  )
  return { ...batch, project, children, lineage }
}

export function createBatch(body: {
  project_id: string
  lot_no: string
  material_name: string
  material_id?: string
  quantity: number
  unit?: string
  flow_line_id?: FlowLineId
  current_stage?: ProcessStageKey
  remark?: string
}) {
  const project = projectsStore.projects.find((p) => p.id === body.project_id)
  if (!project) throw new Error('项目不存在')
  if (projectsStore.batches.some((b) => b.project_id === body.project_id && b.lot_no === body.lot_no)) {
    throw new Error('同项目下批次号已存在')
  }
  const batch: GoodsBatch = {
    id: `batch-${String(batchSeq++).padStart(3, '0')}`,
    lot_no: body.lot_no,
    project_id: body.project_id,
    project_name: project.name,
    material_id: body.material_id,
    material_name: body.material_name,
    quantity: body.quantity,
    unit: body.unit ?? 'pcs',
    flow_line_id: body.flow_line_id ?? project.flow_line_id,
    lifecycle: 'active',
    current_stage: body.current_stage ?? 'procurement',
    correlation_id: crypto.randomUUID(),
    parent_batch_id: null,
    remark: body.remark,
    created_at: new Date().toISOString(),
  }
  projectsStore.batches.unshift(batch)
  syncProject(body.project_id)
  return batch
}

export function updateBatch(
  id: string,
  body: Partial<
    Pick<GoodsBatch, 'lot_no' | 'material_name' | 'quantity' | 'flow_line_id' | 'current_stage' | 'remark'>
  >,
) {
  const batch = projectsStore.batches.find((b) => b.id === id)
  if (!batch) throw new Error('批次不存在')
  if (batch.lifecycle !== 'active') throw new Error('仅活跃批次可编辑')
  Object.assign(batch, body, { updated_at: new Date().toISOString() })
  syncProject(batch.project_id)
  return batch
}

export function advanceBatchStage(id: string, stage: ProcessStageKey) {
  const batch = projectsStore.batches.find((b) => b.id === id)
  if (!batch) throw new Error('批次不存在')
  if (batch.lifecycle !== 'active') throw new Error('仅活跃批次可推进工序')
  batch.current_stage = stage
  syncProject(batch.project_id)
  return batch
}

export function deleteProject(id: string) {
  const active = projectsStore.batches.filter((b) => b.project_id === id && b.lifecycle === 'active')
  if (active.length > 0) throw new Error('项目下仍有活跃批次，请先处理批次后再删除')
  const idx = projectsStore.projects.findIndex((p) => p.id === id)
  if (idx < 0) throw new Error('项目不存在')
  projectsStore.projects.splice(idx, 1)
  return { ok: true }
}

export function deleteBatch(id: string) {
  const batch = projectsStore.batches.find((b) => b.id === id)
  if (!batch) throw new Error('批次不存在')
  if (batch.lifecycle === 'active') throw new Error('活跃批次不可删除，请先拆分/合并或关闭')
  const idx = projectsStore.batches.findIndex((b) => b.id === id)
  projectsStore.batches.splice(idx, 1)
  syncProject(batch.project_id)
  return { ok: true }
}

export function splitBatch(
  batchId: string,
  splits: Array<{ quantity: number; lot_no?: string; flow_line_id?: FlowLineId; current_stage?: ProcessStageKey }>,
) {
  const parent = projectsStore.batches.find((b) => b.id === batchId)
  if (!parent) throw new Error('批次不存在')
  if (parent.lifecycle !== 'active') throw new Error('仅活跃批次可拆分')
  const total = splits.reduce((s, x) => s + x.quantity, 0)
  if (Math.abs(total - parent.quantity) > 0.001) {
    throw new Error(`拆分数量之和 ${total} 必须等于原批次 ${parent.quantity}`)
  }
  parent.lifecycle = 'split'
  const children: GoodsBatch[] = []
  for (let i = 0; i < splits.length; i++) {
    const sp = splits[i]
    const lotNo = sp.lot_no ?? `${parent.lot_no}-${i + 1}`
    const child: GoodsBatch = {
      id: `batch-${String(batchSeq++).padStart(3, '0')}`,
      lot_no: lotNo,
      project_id: parent.project_id,
      project_name: parent.project_name,
      material_id: parent.material_id,
      material_name: parent.material_name,
      quantity: sp.quantity,
      unit: parent.unit,
      flow_line_id: sp.flow_line_id ?? parent.flow_line_id,
      lifecycle: 'active',
      current_stage: sp.current_stage ?? parent.current_stage,
      correlation_id: crypto.randomUUID(),
      parent_batch_id: parent.id,
      created_at: new Date().toISOString(),
    }
    projectsStore.batches.unshift(child)
    children.push(child)
  }
  projectsStore.lineageEvents.unshift({
    id: `lin-${String(lineageSeq++).padStart(3, '0')}`,
    event_type: 'split',
    source_batch_ids: [parent.id],
    target_batch_id: children[0]?.id,
    project_id: parent.project_id,
    quantity: parent.quantity,
    remark: `拆分为 ${children.length} 个子批次`,
    created_at: new Date().toISOString(),
  })
  syncProject(parent.project_id)
  return { parent, children }
}

export function mergeBatches(body: {
  source_batch_ids: string[]
  target_project_id: string
  lot_no: string
  material_name?: string
  flow_line_id?: FlowLineId
  current_stage?: ProcessStageKey
  remark?: string
}) {
  const sources = body.source_batch_ids.map((id) => {
    const b = projectsStore.batches.find((x) => x.id === id)
    if (!b) throw new Error(`批次不存在: ${id}`)
    if (b.lifecycle !== 'active') throw new Error(`批次 ${b.lot_no} 不可合并（${b.lifecycle}）`)
    return b
  })
  const targetProject = projectsStore.projects.find((p) => p.id === body.target_project_id)
  if (!targetProject) throw new Error('目标项目不存在')
  const totalQty = sources.reduce((s, b) => s + b.quantity, 0)
  const materialName = body.material_name ?? sources[0].material_name
  const merged: GoodsBatch = {
    id: `batch-${String(batchSeq++).padStart(3, '0')}`,
    lot_no: body.lot_no,
    project_id: body.target_project_id,
    project_name: targetProject.name,
    material_id: sources[0].material_id,
    material_name: materialName,
    quantity: totalQty,
    unit: sources[0].unit,
    flow_line_id: body.flow_line_id ?? targetProject.flow_line_id,
    lifecycle: 'active',
    current_stage: body.current_stage ?? sources[0].current_stage,
    correlation_id: crypto.randomUUID(),
    parent_batch_id: null,
    merged_from: sources.map((s) => s.id),
    remark: body.remark,
    created_at: new Date().toISOString(),
  }
  for (const src of sources) {
    src.lifecycle = 'merged'
  }
  projectsStore.batches.unshift(merged)
  projectsStore.lineageEvents.unshift({
    id: `lin-${String(lineageSeq++).padStart(3, '0')}`,
    event_type: 'merge',
    source_batch_ids: body.source_batch_ids,
    target_batch_id: merged.id,
    project_id: body.target_project_id,
    quantity: totalQty,
    remark: body.remark ?? `合并 ${sources.length} 个批次`,
    created_at: new Date().toISOString(),
  })
  for (const pid of new Set(sources.map((s) => s.project_id).concat(body.target_project_id))) {
    syncProject(pid)
  }
  return { merged, sources }
}

export function filterByScope<T extends { project_id?: string; batch_id?: string; correlation_id?: string }>(
  items: T[],
  scope?: { project_id?: string; batch_id?: string; correlation_id?: string },
): T[] {
  if (!scope?.project_id && !scope?.batch_id && !scope?.correlation_id) return items
  return items.filter((item) => {
    if (scope.batch_id && item.batch_id === scope.batch_id) return true
    if (scope.correlation_id && item.correlation_id === scope.correlation_id) return true
    if (scope.project_id && item.project_id === scope.project_id) return true
    return false
  })
}

export function buildScopedDashboard(
  demo: {
    purchaseOrders: Array<{ project_id?: string; batch_id?: string; status: string; total_amount: number; order_no: string; id: string; correlation_id: string; created_at?: string }>
    productionOrders: Array<{ project_id?: string; batch_id?: string; status: string }>
    inspections: Array<{ project_id?: string; batch_id?: string; result: string }>
    inventory: Array<{ quantity: number }>
    shipments: Array<{ project_id?: string; batch_id?: string; status: string }>
    invoices: Array<{ project_id?: string; batch_id?: string; status: string }>
  },
  scope?: { project_id?: string; batch_id?: string; correlation_id?: string },
) {
  const pos = filterByScope(demo.purchaseOrders, scope)
  const mos = filterByScope(demo.productionOrders, scope)
  const insps = filterByScope(demo.inspections, scope)
  const invs = demo.inventory
  const ships = filterByScope(demo.shipments, scope)
  const invcs = filterByScope(demo.invoices, scope)
  const pending = insps.filter((i) => i.result === 'pending').length
  const passed = insps.filter((i) => i.result === 'pass').length
  const finished = insps.filter((i) => i.result === 'pass' || i.result === 'fail').length
  let contextLabel = '全局'
  let progress = 0
  if (scope?.batch_id) {
    const batch = projectsStore.batches.find((b) => b.id === scope.batch_id)
    if (batch) {
      contextLabel = `批次 ${batch.lot_no}`
      progress = getFlowProgress(batch.flow_line_id, batch.current_stage)
    }
  } else if (scope?.project_id) {
    const project = projectsStore.projects.find((p) => p.id === scope.project_id)
    if (project) {
      contextLabel = `项目 ${project.code}`
      const batches = projectsStore.batches.filter((b) => b.project_id === project.id && b.lifecycle === 'active')
      progress = batches.length
        ? Math.round(
            batches.reduce((s, b) => s + getFlowProgress(b.flow_line_id, b.current_stage), 0) / batches.length,
          )
        : 0
    }
  }
  return {
    scope: scope ?? {},
    context_label: contextLabel,
    flow_progress: progress,
    purchase_orders: pos.length,
    production_orders: mos.length,
    pending_inspections: pending,
    inventory_items: invs.length,
    low_stock_items: invs.filter((i) => i.quantity < 10).length,
    shipments_in_transit: ships.filter((s) => ['shipped', 'in_transit'].includes(s.status)).length,
    unpaid_invoices: invcs.filter((i) => i.status === 'draft' || i.status === 'sent').length,
    inspection_pass_rate: finished > 0 ? (passed / finished) * 100 : 0,
    recent_orders: pos.slice(0, 5).map((o) => ({
      id: o.id,
      order_no: o.order_no,
      type: 'purchase',
      status: o.status,
      amount: o.total_amount,
      correlation_id: o.correlation_id,
      created_at: o.created_at,
    })),
    pipeline: [
      { key: 'purchase', label: '采购', count: pos.filter((o) => o.status === 'approved').length, status: 'active' },
      { key: 'production', label: '生产', count: mos.filter((o) => o.status === 'in_progress').length, status: 'active' },
      { key: 'quality', label: '质检', count: pending, status: pending > 0 ? 'warning' : 'active' },
      { key: 'warehouse', label: '仓储', count: invs.length, status: 'active' },
      { key: 'logistics', label: '物流', count: ships.filter((s) => ['shipped', 'in_transit'].includes(s.status)).length, status: 'active' },
      { key: 'finance', label: '财务', count: invcs.filter((i) => i.status === 'draft' || i.status === 'sent').length, status: 'warning' },
    ],
  }
}

export function resolveScopeCorrelation(scope: {
  project_id?: string
  batch_id?: string
  correlation_id?: string
}): string | undefined {
  if (scope.correlation_id) return scope.correlation_id
  if (scope.batch_id) {
    return projectsStore.batches.find((b) => b.id === scope.batch_id)?.correlation_id
  }
  if (scope.project_id) {
    const project = projectsStore.projects.find((p) => p.id === scope.project_id)
    return project?.root_correlation_id
  }
  return undefined
}

export function getProjectBatchOptions() {
  return {
    projects: projectsStore.projects.map((p) => ({ label: `${p.code} · ${p.name}`, value: p.id, ...p })),
    batches: projectsStore.batches
      .filter((b) => b.lifecycle === 'active')
      .map((b) => ({ label: `${b.lot_no} · ${b.material_name}`, value: b.id, ...b })),
  }
}

// init sync
for (const p of projectsStore.projects) {
  syncProject(p.id)
}
