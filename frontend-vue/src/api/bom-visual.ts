import { request } from '@/api/request'

// ─── 关系图 ──────────────────────────────────────────
export interface GraphNode {
  id: string
  code: string
  name: string
  level: string
  bom_id: string
  item_count: number
  x: number
  y: number
  w: number
  h: number
  color: string
  meta?: Record<string, unknown>
}

export interface GraphEdge {
  from: string
  to: string
  kind: string
}

export interface GraphResult {
  mode: 'project' | 'bom'
  nodes: GraphNode[]
  edges: GraphEdge[]
  width: number
  height: number
}

// ─── 拆解图 ──────────────────────────────────────────
export interface ExplodedPart {
  bom_item_id: string
  item_no: string
  name: string
  material_code: string
  item_type: string
  position: [number, number, number]
  direction: [number, number, number]
  geometry: {
    shape: 'box' | 'cylinder' | 'sphere'
    size: [number, number, number]
    color: string
    mesh_ref?: string
  } | null
  is_key: boolean
  quantity: number
  unit: string
}

export interface ExplodedResult {
  bom_id: string
  bom_no: string
  parts: ExplodedPart[]
  center: [number, number, number]
  bounds: [[number, number, number], [number, number, number]]
  mode: 'auto' | 'by_model3d'
}

// ─── 一键导入 ────────────────────────────────────────
export interface SeedResult {
  projects: number
  batches: number
  products: number
  boms: number
  items: number
}

// ─── API 客户端 ──────────────────────────────────────
export const bomVisualAPI = {
  getProjectRelationshipGraph: (projectId: string) =>
    request.get<GraphResult>(`/bom-scope/projects/${projectId}/relationship-graph`),
  getCanvasGraph: (bomId: string) =>
    request.get<GraphResult>(`/bom-scope/canvas-graph/${bomId}`),
  getExplodedParts: (bomId: string) =>
    request.get<ExplodedResult>(`/bom-scope/exploded-parts/${bomId}`),
  seedDemoData: () =>
    request.post<SeedResult>('/bom-scope/seed-demo-data', {}),
}
