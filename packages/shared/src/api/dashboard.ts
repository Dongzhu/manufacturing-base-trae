import request from './request'

export interface DashboardSummary {
  scope?: { project_id?: string; batch_id?: string; correlation_id?: string }
  context_label?: string
  flow_progress?: number
  purchase_orders: number
  production_orders: number
  pending_inspections: number
  inventory_items: number
  low_stock_items: number
  shipments_in_transit: number
  unpaid_invoices: number
  inspection_pass_rate: number
  recent_orders: Array<{
    id: string
    order_no: string
    type: string
    status: string
    amount: number
    correlation_id: string
    created_at: string
  }>
  pipeline: Array<{
    key: string
    label: string
    count: number
    status: string
  }>
}

export function getDashboardSummary(params?: Record<string, string>) {
  return request.get<{ data: DashboardSummary }>('/dashboard/summary', { params })
}
