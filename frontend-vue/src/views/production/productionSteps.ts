/**
 * 生产环节工序步骤定义（共享常量）
 *
 * 6 个工序 + 1 个"未开始"占位 = 共 7 项
 * 索引 0 = 未开始（planned）
 * 索引 1-6 = 工序 1-6
 */

export interface ProductionStep {
  /** 从 1 开始的工序序号 */
  seq: number
  name: string
}

/** 索引 0 = 未开始，索引 1-6 = 工序 1-6 */
export const PRODUCTION_STEPS: ProductionStep[] = [
  { seq: 0, name: '未开始'},
  { seq: 1, name: '组装核心电路板'},
  { seq: 2, name: '外壳/结构件加工'},
  { seq: 3, name: '固件批量烧录'},
  { seq: 4, name: '整机总装'},
  { seq: 5, name: '多级测试'},
  { seq: 6, name: '喷码、包装、入库出库'},
]

/**
 * 将工单 status 映射到 PRODUCTION_STEPS 索引。
 * - planned     → 0（未开始）
 * - released    → 1（工序1：组装核心电路板）
 * - in_progress → 2-4（根据实际进度取中间值 3：固件批量烧录）
 * - paused      → 保持上一个活跃工序
 * - quality_check → 5（工序5：多级测试）
 * - completed   → 6（工序6：喷码、包装、入库出库）
 * - closed      → 6（全部完成）
 */
export function statusToStepIndex(status: string): number {
  switch (status) {
    case 'planned':
    case 'cancelled':
      return 0
    case 'released':
      return 1
    case 'in_progress':
      return 3 // 工序3：固件批量烧录（生产中的典型中间位置）
    case 'paused':
      return 3
    case 'quality_check':
      return 5
    case 'completed':
    case 'closed':
      return 6
    default:
      return 0
  }
}

/** 可供报工选择的工序（仅 1-6） */
export const REPORTABLE_STEPS = PRODUCTION_STEPS.filter((s) => s.seq >= 1)
