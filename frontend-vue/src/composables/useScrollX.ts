import { computed, type ComputedRef } from 'vue'
import type { DataTableColumns, DataTableColumn } from 'naive-ui'

export interface ScrollXOptions {
  minWidth?: number
  maxWidth?: number
  fixedRightPadding?: number
  defaultColWidth?: number
  tablePadding?: number
}

const DEFAULT_TYPE_WIDTHS: Record<string, number> = {
  selection: 48,
  expand: 40,
  index: 60,
}

function getColWidth(col: DataTableColumn, defaultColWidth: number): number {
  const colAny = col as DataTableColumn & { type?: string; width?: number | string; minWidth?: number | string }
  if (colAny.type && DEFAULT_TYPE_WIDTHS[colAny.type] != null) {
    const declared = typeof colAny.width === 'number' ? colAny.width : Number(colAny.width)
    if (Number.isFinite(declared) && declared > 0) return declared
    return DEFAULT_TYPE_WIDTHS[colAny.type]
  }
  if (typeof colAny.width === 'number' && colAny.width > 0) return colAny.width
  const widthStr = typeof colAny.width === 'string' ? Number(colAny.width) : NaN
  if (Number.isFinite(widthStr) && widthStr > 0) return widthStr
  if (typeof colAny.minWidth === 'number' && colAny.minWidth > 0) return colAny.minWidth
  const minWidthStr = typeof colAny.minWidth === 'string' ? Number(colAny.minWidth) : NaN
  if (Number.isFinite(minWidthStr) && minWidthStr > 0) return minWidthStr
  return defaultColWidth
}

function sumColumns(columns: DataTableColumns<unknown>, defaultColWidth: number): { total: number; hasFixedRight: boolean } {
  let total = 0
  let hasFixedRight = false
  for (const col of columns) {
    total += getColWidth(col as DataTableColumn, defaultColWidth)
    if ((col as DataTableColumn).fixed === 'right') hasFixedRight = true
  }
  return { total, hasFixedRight }
}

export function calcScrollXFromColumns(columns: DataTableColumns<unknown>, options: ScrollXOptions = {}): number {
  const {
    minWidth = 720,
    maxWidth = 1600,
    fixedRightPadding = 32,
    defaultColWidth = 120,
    tablePadding = 16,
  } = options

  if (!Array.isArray(columns) || columns.length === 0) return minWidth

  const { total, hasFixedRight } = sumColumns(columns, defaultColWidth)
  let scrollX = total
  if (hasFixedRight) scrollX += fixedRightPadding
  scrollX += tablePadding

  return Math.min(maxWidth, Math.max(minWidth, scrollX))
}

export function useScrollX<T = unknown>(
  columns: DataTableColumns<T> | ComputedRef<DataTableColumns<T>>,
  options: ScrollXOptions = {},
): ComputedRef<number> {
  const {
    minWidth = 720,
    maxWidth = 1600,
    fixedRightPadding = 32,
    defaultColWidth = 120,
    tablePadding = 16,
  } = options

  const source = computed(() =>
    (Array.isArray(columns) ? columns : (columns as ComputedRef<DataTableColumns<T>>).value) as DataTableColumns<unknown>,
  )

  return computed(() =>
    calcScrollXFromColumns(source.value, {
      minWidth,
      maxWidth,
      fixedRightPadding,
      defaultColWidth,
      tablePadding,
    }),
  )
}
