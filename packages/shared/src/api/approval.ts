import request from './request'

export interface ApprovalRecord {
  id: string
  entity_type: string
  entity_id: string
  action: string
  from_status: string
  to_status: string
  actor_id: string
  actor?: { display_name?: string; username?: string }
  comment?: string
  created_at: string
}

export function listApprovalRecords(entityType: string, entityId: string) {
  return request.get<unknown, { data: ApprovalRecord[] }>('/approvals', {
    params: { entity_type: entityType, entity_id: entityId },
  })
}
