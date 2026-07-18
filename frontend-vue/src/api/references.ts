import request from './request'

export interface RefItem {
  entity_type: string
  entity_id: string
  doc_no: string
  label?: string
  status?: string
  route_hint: string
}

export interface MaterialReferences {
  material: {
    id: string
    code: string
    name: string
    spec?: string
    unit: string
    category?: string
  }
  purchase_orders?: RefItem[]
  bom_usages?: RefItem[]
  inventory?: RefItem[]
  outbound_orders?: RefItem[]
}

export interface SupplierReferences {
  supplier: {
    id: string
    code: string
    name: string
    contact_name?: string
    contact_phone?: string
    status: string
    rating?: number
  }
  purchase_orders?: RefItem[]
}

export interface CustomerReferences {
  customer: {
    id: string
    code: string
    name: string
    contact_name?: string
    contact_phone?: string
    status: string
  }
  sales_orders?: RefItem[]
  shipments?: RefItem[]
  projects?: RefItem[]
  invoices?: RefItem[]
}

export interface ProductReferences {
  product: {
    id: string
    code: string
    name: string
    spec?: string
    unit: string
    category?: string
  }
  boms?: RefItem[]
  production_orders?: RefItem[]
  sales_orders?: RefItem[]
}

export function getMaterialReferences(id: string) {
  return request.get<unknown, MaterialReferences>(`/purchase/materials/${id}/references`)
}

export function getSupplierReferences(id: string) {
  return request.get<unknown, SupplierReferences>(`/purchase/suppliers/${id}/references`)
}

export function getCustomerReferences(id: string) {
  return request.get<unknown, CustomerReferences>(`/logistics/customers/${id}/references`)
}

export function getProductReferences(id: string) {
  return request.get<unknown, ProductReferences>(`/production/products/${id}/references`)
}
