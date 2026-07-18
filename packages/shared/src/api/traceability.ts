import request from './request'

export interface TraceNode {
  id: string
  label: string
  type: string
  timestamp?: string
  event_type?: string
  aggregate_type?: string
  aggregate_id?: string
  data?: unknown
}

export interface TraceEdge {
  source: string
  target: string
  label: string
}

export interface TraceGraph {
  correlation_id: string
  nodes: TraceNode[]
  edges: TraceEdge[]
}

export interface EntityLink {
  entity_type: string
  entity_id: string
  doc_no: string
  stage: string
  status: string
  project_id?: string
  batch_id?: string
  correlation_id: string
  source_type?: string
  source_id?: string
  created_at: string
  route_hint: string
}

export interface LinkGraph {
  correlation_id: string
  project?: { id: string; code: string; name: string }
  batch?: { id: string; code: string; name: string }
  flow_line_id?: string
  current_stage?: string
  context?: LinkContext
  attachments?: LinkAttachment[]
  links: EntityLink[]
}

export interface LinkAttachment {
  id: string
  entity_type: string
  entity_id: string
  entity_doc_no?: string
  original_name: string
  file_category: string
  mime_type: string
  route_hint: string
  created_at: string
}

export interface LinkContext {
  goods?: {
    batch_id?: string
    lot_no: string
    material_name: string
    material_spec?: string
    quantity: number
    unit: string
  }
  product?: {
    id: string
    code: string
    name: string
    spec: string
    unit?: string
  }
  components?: {
    material_id: string
    material_code: string
    material_name: string
    spec: string
    quantity: number
    unit: string
  }[]
  delivery?: {
    stage: string
    status: string
    doc_no?: string
    entity_type?: string
    entity_id?: string
    route_hint?: string
  }
}

export interface TraceTimelineEvent {
  id: string
  event_type: string
  aggregate_type: string
  aggregate_id: string
  correlation_id?: string
  event_data: unknown
  occurred_at: string
}

export function getTraceGraph(correlationId: string) {
  return request.get<unknown, { data: TraceGraph }>('/traceability/graph', {
    params: { correlation_id: correlationId },
  })
}

export function getTraceLinks(correlationId: string) {
  return request.get<unknown, { data: LinkGraph }>('/traceability/links', {
    params: { correlation_id: correlationId },
  })
}

export function getTraceTimeline(correlationId: string) {
  return request.get<unknown, { data: TraceTimelineEvent[] }>('/traceability/timeline', {
    params: { correlation_id: correlationId },
  })
}
