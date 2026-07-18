/** API 响应字段归一化：兼容新旧列名，统一为前端契约 order_no / doc_no */

const DOC_FIELD_ALIASES: [string, string][] = [
  ['purchase_order_no', 'order_no'],
  ['production_order_no', 'order_no'],
  ['sales_order_no', 'order_no'],
  ['field_doc_no', 'doc_no'],
  ['outbound_order_no', 'doc_no'],
]

export function normalizeDocFields<T>(data: T): T {
  if (data == null) return data
  if (Array.isArray(data)) {
    return data.map((item) => normalizeDocFields(item)) as T
  }
  if (typeof data !== 'object') return data

  const obj = data as Record<string, unknown>
  const out: Record<string, unknown> = { ...obj }

  for (const [legacy, canonical] of DOC_FIELD_ALIASES) {
    if (out[legacy] != null && out[canonical] == null) {
      out[canonical] = out[legacy]
    }
  }

  if (Array.isArray(out.items)) {
    out.items = normalizeDocFields(out.items)
  }

  return out as T
}
