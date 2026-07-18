import request from './request'

export interface BatchRequest {
  ids: string[]
  params?: Record<string, unknown>
}

export interface BatchResult {
  total: number
  success: number
  failed_details: Array<{
    id: string
    reason: string
  }>
}

export async function batchAction(
  entity: string,
  action: string,
  ids: string[],
  params?: Record<string, unknown>,
): Promise<BatchResult> {
  return request.post<unknown, BatchResult>(`/batch/${entity}/${action}`, {
    ids,
    params,
  })
}