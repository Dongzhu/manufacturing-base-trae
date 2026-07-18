import type { BOMItemTreeNode } from '@/stores/bomStudio'

export interface ExportColumn {
  key: string
  label: string
  width?: number
  format?: (val: any, row: BOMItemTreeNode) => string | number
}

export interface ExportOptions {
  filename?: string
  sheetName?: string
  columns: ExportColumn[]
  bomNo?: string
  bomVersion?: string
  projectName?: string
}

const DEFAULT_COLUMNS: ExportColumn[] = [
  { key: 'level', label: '层级', width: 12, format: (_, row) => row.node_type === 'root' ? 'BOM' : (row.node_type || 'item') },
  { key: 'code', label: '物料编码', width: 20, format: (_, row) => row.code || '' },
  { key: 'name', label: '物料名称', width: 28, format: (_, row) => row.name || '' },
  { key: 'spec', label: '规格', width: 18, format: (_, row) => row.spec || '' },
  { key: 'material_type', label: '物料类型', width: 14, format: (_, row) => row.material_type || '' },
  { key: 'quantity', label: '数量', width: 10, format: (_, row) => row.quantity ?? 0 },
  { key: 'unit', label: '单位', width: 8, format: (_, row) => row.unit || '件' },
  { key: 'make_or_buy', label: '制作方式', width: 10, format: (_, row) => row.make_or_buy || '' },
  { key: 'position_no', label: '位号', width: 10, format: (_, row) => row.position_no || '' },
  { key: 'process_stage', label: '工艺阶段', width: 14, format: (_, row) => row.process_stage || '' },
  { key: 'is_key_part', label: '是否关键件', width: 10, format: (_, row) => row.is_key_part ? '是' : '否' },
  { key: 'is_critical', label: '是否关键', width: 10, format: (_, row) => row.is_critical ? '是' : '否' },
  { key: 'remark', label: '备注', width: 18, format: (_, row) => row.remark || '' },
]

export function flattenBOMTree(root: BOMItemTreeNode | null | undefined): BOMItemTreeNode[] {
  const result: BOMItemTreeNode[] = []
  if (!root) return result
  function walk(node: BOMItemTreeNode, depth: number) {
    (node as any).__depth = depth
    result.push(node)
    if (node.children?.length) {
      for (const child of node.children) {
        walk(child, depth + 1)
      }
    }
  }
  walk(root, 0)
  return result
}

function escapeCSV(value: string | number | null | undefined): string {
  if (value === null || value === undefined) return ''
  const str = String(value)
  if (/[",\n]/.test(str)) {
    return `"${str.replace(/"/g, '""')}"`
  }
  return str
}

export function exportToCSV(options: ExportOptions, root: BOMItemTreeNode | null | undefined): string {
  const rows = flattenBOMTree(root)
  const cols = options.columns
  const header = cols.map(c => escapeCSV(c.label)).join(',')
  const lines: string[] = []
  lines.push(header)

  if (options.bomNo) {
    const meta = `BOM 编号: ${options.bomNo}` + (options.bomVersion ? `  版本: v${options.bomVersion}` : '') + (options.projectName ? `  项目: ${options.projectName}` : '')
    lines.push(escapeCSV(meta))
    lines.push('')
  }

  for (const row of rows) {
    const line = cols.map(c => {
      const raw = (row as any)[c.key]
      const val = c.format ? c.format(raw, row) : raw
      return escapeCSV(val)
    }).join(',')
    lines.push(line)
  }

  return lines.join('\n')
}

export function downloadFile(filename: string, content: string, mime: string = 'text/csv;charset=utf-8') {
  if (typeof document === 'undefined') return
  const BOM = '\uFEFF'
  const blob = new Blob([BOM + content], { type: mime })
  const url = URL.createObjectURL(blob)
  const a = document.createElement('a')
  a.href = url
  a.download = filename
  document.body.appendChild(a)
  a.click()
  setTimeout(() => {
    document.body.removeChild(a)
    URL.revokeObjectURL(url)
  }, 100)
}

export function exportBOMAsCSV(root: BOMItemTreeNode | null | undefined, options: Partial<ExportOptions> = {}): string {
  const opts: ExportOptions = {
    columns: options.columns || DEFAULT_COLUMNS,
    filename: options.filename || `BOM_${options.bomNo || 'export'}_${new Date().toISOString().slice(0, 10)}.csv`,
    bomNo: options.bomNo,
    bomVersion: options.bomVersion,
    projectName: options.projectName,
  }
  const csv = exportToCSV(opts, root)
  downloadFile(opts.filename!, csv)
  return opts.filename!
}

export function exportBOMAsJSON(root: BOMItemTreeNode | null | undefined, meta: { bomNo?: string; bomVersion?: string; projectName?: string } = {}): string {
  const data = {
    exported_at: new Date().toISOString(),
    bom_no: meta.bomNo,
    version: meta.bomVersion,
    project: meta.projectName,
    tree: root,
  }
  const json = JSON.stringify(data, null, 2)
  const filename = `BOM_${meta.bomNo || 'export'}_${new Date().toISOString().slice(0, 10)}.json`
  downloadFile(filename, json, 'application/json;charset=utf-8')
  return filename
}

export { DEFAULT_COLUMNS }
