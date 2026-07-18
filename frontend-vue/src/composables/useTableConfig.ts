/**
 * useTableConfig - 表格通用配置 composable
 * 提供操作列固定、列宽拖动、数据列工厂等通用配置
 *
 * 基线规则（来自 project_memory 硬约束）：
 *  - 所有 string/number/date 列必须 ellipsis+title 兜底
 *  - 操作列必须 ellipsis+tooltip
 *  - 列必须允许宽度自适应（不要同时声明 minWidth + width）
 */
import type { DataTableColumns } from 'naive-ui'

/** 操作列默认宽度 */
export const ACTION_COL_WIDTH = 180

/** 操作列最小宽度（下拉菜单模式） */
export const ACTION_COL_MIN_WIDTH = 80

/** 默认 scroll-x 阈值（超过此值则启用横向滚动） */
export const DEFAULT_SCROLL_X = 800

/** 字符串列默认最小宽度 */
export const STRING_COL_MIN_WIDTH = 120

/** 弹窗/抽屉内 DataTable 容器的默认 min-width（避免被挤压到不可读） */
export const TABLE_CONTAINER_MIN_WIDTH = 480

type ColumnOf<T> = DataTableColumns<T>[number]

/**
 * 创建操作列配置（悬浮冻结在右侧）
 * - 默认 ellipsis: { tooltip: true }（基线规则）
 * - 不允许覆盖 key/title/fixed/width/align（基线统一）
 */
export function createActionColumn<T = Record<string, unknown>>(
  columnConfig: Partial<ColumnOf<T>> = {}
): ColumnOf<T> {
  return {
    ...(columnConfig as Record<string, unknown>),
    key: 'actions',
    title: '操作',
    fixed: 'right',
    width: ACTION_COL_WIDTH,
    align: 'center',
    ellipsis: { tooltip: true },
  } as unknown as ColumnOf<T>
}

/**
 * 创建数据列配置（string/number/date 等基础列）
 * - 默认 ellipsis: { tooltip: true }（基线规则）
 * - 默认 minWidth: STRING_COL_MIN_WIDTH（避免被挤压到不可读）
 * - 调用方可通过 columnConfig 覆盖任一字段（包括 ellipsis，向后兼容）
 */
export function createDataColumn<T = Record<string, unknown>>(
  key: keyof T & string,
  title: string,
  columnConfig: Partial<ColumnOf<T>> = {}
): ColumnOf<T> {
  const cfg = columnConfig as Record<string, unknown>
  const { width, minWidth, ellipsis, ...rest } = cfg
  const resolvedMinWidth = (minWidth as number | string | undefined) ?? STRING_COL_MIN_WIDTH
  // 优先使用调用方传入的 width，否则只保留 minWidth 让列随容器自适应
  const resolvedWidth = width as number | string | undefined
  const base: Record<string, unknown> = {
    ...rest,
    key,
    title,
    minWidth: resolvedMinWidth,
  }
  if (resolvedWidth !== undefined) base.width = resolvedWidth
  base.ellipsis = (ellipsis as Record<string, unknown> | undefined) ?? { tooltip: true }
  return base as unknown as ColumnOf<T>
}

/**
 * 计算表格横向滚动宽度
 * 根据列数和内容估算所需宽度
 */
export function calcScrollX(columnCount: number, avgColWidth = 120): number {
  return columnCount * avgColWidth
}

/**
 * 表格通用 props
 */
export function useTableConfig() {
  /** 是否启用列宽拖动调整 */
  const resizable = true

  /** 默认行高优化 */
  const rowHeight = 44

  return {
    resizable,
    rowHeight,
    DEFAULT_SCROLL_X,
    ACTION_COL_WIDTH,
    ACTION_COL_MIN_WIDTH,
    STRING_COL_MIN_WIDTH,
    TABLE_CONTAINER_MIN_WIDTH,
    createActionColumn,
    createDataColumn,
    calcScrollX,
  }
}
