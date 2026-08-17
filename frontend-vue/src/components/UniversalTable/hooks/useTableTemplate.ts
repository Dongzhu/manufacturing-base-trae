/**
 * useTableTemplate — export template + generate JSON / mock data
 *
 * Generates:
 *  - CSV / XLSX template (column headers only, no data rows)
 *  - JSON mock dataset (N rows of realistic placeholder data)
 *
 * Usage:
 *   const { downloadTemplate, generateJson } = useTableTemplate({
 *     columns,
 *     filename: 'sales-order',
 *   })
 */
import type { UniversalColumn } from '@/types/universal-table'

// ---------------------------------------------------------------------------
// CSV helpers
// ---------------------------------------------------------------------------

function escapeCsvCell(value: unknown): string {
  const str = String(value ?? '')
  if (str.includes(',') || str.includes('"') || str.includes('\n')) {
    return `"${str.replace(/"/g, '""')}"`
  }
  return str
}

function toCsvRow(columns: UniversalColumn<Record<string, unknown>>[], row?: Record<string, unknown>): string {
  return columns
    .map(col => {
      const val = row ? row[col.key] : col.title
      return escapeCsvCell(val)
    })
    .join(',')
}

function toCsvHeader(columns: UniversalColumn<Record<string, unknown>>[]): string {
  return toCsvRow(columns)
}

// ---------------------------------------------------------------------------
// Random mock value generator
// ---------------------------------------------------------------------------

const MOCK_POOL = {
  name: ['张三', '李四', '王五', '赵六', '钱七', '孙八', '周九', '吴十'],
  code: ['SO-2026-0001', 'PO-2026-0002', 'IN-2026-0003', 'WH-2026-0004'],
  status: ['待审核', '已审核', '执行中', '已完成', '已取消'],
  date: () => new Date(Date.now() - Math.random() * 365 * 86400000).toISOString().slice(0, 10),
  number: () => String(Math.floor(Math.random() * 10000)),
  text: () => '示例文本内容',
  bool: () => Math.random() > 0.5,
}

function mockValue(col: UniversalColumn): unknown {
  const key = col.key as string
  const lower = key.toLowerCase()
  if (lower.includes('name') || lower.includes('名称')) return MOCK_POOL.name[Math.floor(Math.random() * MOCK_POOL.name.length)]
  if (lower.includes('no') || lower.includes('code') || lower.includes('编号')) return MOCK_POOL.code[Math.floor(Math.random() * MOCK_POOL.code.length)]
  if (lower.includes('status') || lower.includes('状态')) return MOCK_POOL.status[Math.floor(Math.random() * MOCK_POOL.status.length)]
  if (lower.includes('date') || lower.includes('time') || lower.includes('时间')) return MOCK_POOL.date()
  if (lower.includes('count') || lower.includes('qty') || lower.includes('数量')) return MOCK_POOL.number()
  if (lower.includes('price') || lower.includes('amount') || lower.includes('金额')) return (Math.random() * 10000).toFixed(2)
  if (lower.includes('bool') || lower.includes('是否')) return MOCK_POOL.bool()
  return MOCK_POOL.text()
}

// ---------------------------------------------------------------------------
// useTableTemplate
// ---------------------------------------------------------------------------

export interface UseTableTemplateOptions<T extends Record<string, unknown> = Record<string, unknown>> {
  columns: UniversalColumn<T>[] | UniversalColumn<Record<string, unknown>>[]
  filename?: string
}

export function useTableTemplate<T extends Record<string, unknown> = Record<string, unknown>>(
  options: UseTableTemplateOptions<T>,
) {
  const columns = options.columns as UniversalColumn<Record<string, unknown>>[]
  const filename = options.filename ?? 'export'

  // ---------------------------------------------------------------------------
  // Download CSV template (header row only)
  // ---------------------------------------------------------------------------

  function downloadCsvTemplate(): void {
    const header = toCsvHeader(columns)
    const blob = new Blob([header + '\n'], { type: 'text/csv;charset=utf-8;' })
    triggerDownload(blob, `${filename}-template.csv`)
  }

  // ---------------------------------------------------------------------------
  // Generate JSON mock dataset
  // ---------------------------------------------------------------------------

  function generateJson(rows: T[]): void {
    const json = JSON.stringify(rows, null, 2)
    const blob = new Blob([json], { type: 'application/json;charset=utf-8;' })
    triggerDownload(blob, `${filename}-data.json`)
  }

  function generateMockJson(count = 10): void {
    const mockRows: Record<string, unknown>[] = Array.from({ length: count }, () => {
      const row: Record<string, unknown> = {}
      columns.forEach(col => {
        row[col.key] = mockValue(col)
      })
      return row
    })
    generateJson(mockRows as T[])
  }

  // ---------------------------------------------------------------------------
  // Client-side export (uses rows from table)
  // ---------------------------------------------------------------------------

  function exportCsv(rows: T[]): void {
    const lines = [toCsvHeader(columns), ...rows.map(r => toCsvRow(columns, r as Record<string, unknown>))]
    const blob = new Blob([lines.join('\n')], { type: 'text/csv;charset=utf-8;' })
    triggerDownload(blob, `${filename}-${new Date().toISOString().slice(0, 10)}.csv`)
  }

  // ---------------------------------------------------------------------------
  // Helpers
  // ---------------------------------------------------------------------------

  function triggerDownload(blob: Blob, name: string) {
    const url = URL.createObjectURL(blob)
    const a = document.createElement('a')
    a.href = url
    a.download = name
    document.body.appendChild(a)
    a.click()
    document.body.removeChild(a)
    URL.revokeObjectURL(url)
  }

  return {
    downloadCsvTemplate,
    generateJson,
    generateMockJson,
    exportCsv,
  }
}
