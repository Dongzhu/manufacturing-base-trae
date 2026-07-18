import { FIELD_MODULES, getFieldModule } from '../../config/fieldModules'
import type { ProcessStageKey } from '../../config/processFlow'
import {
  onAcceptancePassed,
  onDeliveryReceiptConfirmed,
  onInstallationComplete,
  onOutboundConfirmed,
  syncBatchByCorrelation,
} from './chain-sync'
import type { DemoStore } from './store-types'

type FieldDoc = {
  id: string
  doc_no: string
  project_id?: string
  batch_id?: string
  correlation_id: string
  status: string
  remark?: string
  created_at: string
  updated_at?: string
  [key: string]: unknown
}

let seq = 1000

function getCollection(store: DemoStore, storeKey: string): FieldDoc[] {
  return (store as unknown as Record<string, FieldDoc[]>)[storeKey]
}

export function listField(store: DemoStore, apiPath: string, params?: { page?: number; page_size?: number; status?: string; project_id?: string; batch_id?: string }) {
  const mod = Object.values(FIELD_MODULES).find((m) => m.apiPath === apiPath)
  if (!mod) throw new Error('未知模块')
  let list = [...getCollection(store, mod.storeKey)]
  if (params?.status) list = list.filter((i) => i.status === params.status)
  if (params?.project_id) list = list.filter((i) => i.project_id === params.project_id)
  if (params?.batch_id) list = list.filter((i) => i.batch_id === params.batch_id)
  const page = params?.page ?? 1
  const pageSize = params?.page_size ?? 20
  const start = (page - 1) * pageSize
  return { items: list.slice(start, start + pageSize), total: list.length, page, page_size: pageSize }
}

export function getField(store: DemoStore, apiPath: string, id: string) {
  const mod = Object.values(FIELD_MODULES).find((m) => m.apiPath === apiPath)
  if (!mod) return null
  return getCollection(store, mod.storeKey).find((i) => i.id === id) ?? null
}

export function createField(store: DemoStore, apiPath: string, body: Record<string, unknown>) {
  const mod = getFieldModule(Object.values(FIELD_MODULES).find((m) => m.apiPath === apiPath)!.key)
  const correlation_id = (body.correlation_id as string) || crypto.randomUUID()
  const doc: FieldDoc = {
    id: `${mod.storeKey}-${seq++}`,
    doc_no: `${mod.noPrefix}${Date.now()}`,
    project_id: body.project_id as string | undefined,
    batch_id: body.batch_id as string | undefined,
    correlation_id,
    status: (body.status as string) ?? 'draft',
    remark: body.remark as string | undefined,
    created_at: new Date().toISOString(),
    ...body,
  }
  getCollection(store, mod.storeKey).unshift(doc)
  syncBatchByCorrelation(correlation_id, mod.stage)
  return doc
}

export function updateField(store: DemoStore, apiPath: string, id: string, body: Record<string, unknown>) {
  const mod = Object.values(FIELD_MODULES).find((m) => m.apiPath === apiPath)
  if (!mod) throw new Error('未知模块')
  const doc = getCollection(store, mod.storeKey).find((i) => i.id === id)
  if (!doc) throw new Error('记录不存在')
  Object.assign(doc, body, { updated_at: new Date().toISOString() })
  return doc
}

export function deleteField(store: DemoStore, apiPath: string, id: string) {
  const mod = Object.values(FIELD_MODULES).find((m) => m.apiPath === apiPath)
  if (!mod) throw new Error('未知模块')
  const list = getCollection(store, mod.storeKey)
  const idx = list.findIndex((i) => i.id === id)
  if (idx < 0) throw new Error('记录不存在')
  if (!['draft', 'planned', 'pending', 'cancelled'].includes(list[idx].status)) {
    throw new Error('仅草稿/待处理状态可删除')
  }
  list.splice(idx, 1)
  return { ok: true }
}

export function confirmField(store: DemoStore, apiPath: string, id: string) {
  const mod = Object.values(FIELD_MODULES).find((m) => m.apiPath === apiPath)
  if (!mod) throw new Error('未知模块')
  const doc = getCollection(store, mod.storeKey).find((i) => i.id === id)
  if (!doc) throw new Error('记录不存在')

  switch (mod.key) {
    case 'delivery-receipts':
      onDeliveryReceiptConfirmed(store, doc as never)
      break
    case 'installations':
      onInstallationComplete(store, doc as never)
      break
    case 'acceptances':
      onAcceptancePassed(store, doc as never)
      break
    case 'assets':
      doc.status = 'active'
      syncBatchByCorrelation(doc.correlation_id, 'assets' as ProcessStageKey)
      break
    default:
      doc.status = 'completed'
  }
  return doc
}

export function reviseField(store: DemoStore, apiPath: string, id: string, body?: { reason?: string }) {
  const mod = Object.values(FIELD_MODULES).find((m) => m.apiPath === apiPath)
  if (!mod) throw new Error('未知模块')
  const doc = getCollection(store, mod.storeKey).find((i) => i.id === id)
  if (!doc) throw new Error('记录不存在')
  doc.status = 'draft'
  if (body?.reason) {
    doc.remark = [doc.remark, `退回: ${body.reason}`].filter(Boolean).join(' · ')
  }
  doc.updated_at = new Date().toISOString()
  return doc
}

export function listOutbound(store: DemoStore, params?: { page?: number; page_size?: number; project_id?: string; batch_id?: string }) {
  let list = [...store.outboundOrders]
  if (params?.project_id) list = list.filter((o) => o.project_id === params.project_id)
  if (params?.batch_id) list = list.filter((o) => o.batch_id === params.batch_id)
  const page = params?.page ?? 1
  const pageSize = params?.page_size ?? 20
  const start = (page - 1) * pageSize
  return { items: list.slice(start, start + pageSize), total: list.length, page, page_size: pageSize }
}

export function getOutbound(store: DemoStore, id: string) {
  return store.outboundOrders.find((o) => o.id === id) ?? null
}

export function createOutbound(store: DemoStore, body: Record<string, unknown>) {
  const doc = {
    id: `ob-${seq++}`,
    doc_no: `OB${Date.now()}`,
    correlation_id: (body.correlation_id as string) || crypto.randomUUID(),
    project_id: body.project_id as string | undefined,
    batch_id: body.batch_id as string | undefined,
    material_id: body.material_id as string,
    material_name: body.material_name as string | undefined,
    warehouse_id: body.warehouse_id as string,
    quantity: Number(body.quantity ?? 1),
    lot_no: (body.lot_no as string) || 'LOT-DEMO',
    status: 'draft',
    remark: body.remark as string | undefined,
    created_at: new Date().toISOString(),
  }
  store.outboundOrders.unshift(doc)
  syncBatchByCorrelation(doc.correlation_id, 'outbound')
  return doc
}

export function updateOutbound(store: DemoStore, id: string, body: Record<string, unknown>) {
  const ob = store.outboundOrders.find((o) => o.id === id)
  if (!ob) throw new Error('出库单不存在')
  Object.assign(ob, body, { updated_at: new Date().toISOString() })
  return ob
}

export function deleteOutbound(store: DemoStore, id: string) {
  const idx = store.outboundOrders.findIndex((o) => o.id === id)
  if (idx < 0) throw new Error('出库单不存在')
  if (store.outboundOrders[idx].status !== 'draft') throw new Error('仅草稿可删除')
  store.outboundOrders.splice(idx, 1)
  return { ok: true }
}

export function confirmOutbound(store: DemoStore, id: string) {
  const ob = store.outboundOrders.find((o) => o.id === id)
  if (!ob) throw new Error('出库单不存在')
  onOutboundConfirmed(store, ob)
  return ob
}
