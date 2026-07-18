/**
 * Contract layout block definitions.
 * Provides helpers for building report/document layouts used in
 * contract printing, inspection reports, etc.
 */

export interface LayoutBlock {
  id: string
  label: string
  type: 'text' | 'table' | 'image' | 'signature' | 'divider' | 'section'
  required: boolean
}

/** Built-in layout blocks available for contract-related entities */
export const CONTRACT_LAYOUT_BLOCKS: LayoutBlock[] = [
  { id: 'header', label: '页眉', type: 'section', required: true },
  { id: 'title', label: '标题', type: 'text', required: true },
  { id: 'parties', label: '签约方信息', type: 'table', required: true },
  { id: 'body', label: '正文', type: 'text', required: false },
  { id: 'terms', label: '条款', type: 'text', required: false },
  { id: 'signature', label: '签章区', type: 'signature', required: true },
  { id: 'footer', label: '页脚', type: 'section', required: false },
]

/**
 * Compile a layout configuration from a block-id mapping.
 * `mapping` is { blockId: true | string } – true means default, string overrides content.
 */
export function compileContractLayout(mapping: Record<string, boolean | string>): LayoutBlock[] {
  return CONTRACT_LAYOUT_BLOCKS.filter(b => b.required || !!mapping[b.id])
}

/** Entity types that support contract-style layout rendering */
const CONTRACT_LAYOUT_ENTITIES = new Set(['contract', 'inspection', 'shipment'])

export function isContractLayoutEntity(entityType: string): boolean {
  return CONTRACT_LAYOUT_ENTITIES.has(entityType)
}

/** Returns the default layout block IDs for a given entity type */
export function defaultLayoutIdsForEntity(entityType: string): string[] {
  if (!isContractLayoutEntity(entityType)) return []
  return CONTRACT_LAYOUT_BLOCKS.filter(b => b.required).map(b => b.id)
}

/** Parse layout config from a JSON mapping string */
export function parseLayoutFromMapping(json: string): Record<string, boolean | string> {
  try {
    return JSON.parse(json)
  } catch {
    return {}
  }
}
