import { describe, it, expect, beforeEach } from 'vitest'
import {
  computeProjectStage,
  deriveProjectStatus,
  type GoodsBatch,
  type ProcessStageKey,
} from './project-batch'
import { STAGE_MAP } from '../config/processFlow'

/**
 * project-batch.ts 测试：项目与批次领域逻辑
 *
 * 测试范围：
 * - computeProjectStage：根据批次列表计算当前项目工序
 * - deriveProjectStatus：根据工序阶段推导项目状态
 *
 * 涉及解析、边界条件判断，是业务关键流程。
 */

describe('computeProjectStage', () => {
  describe('空批次列表', () => {
    it('无批次时返回 procurement', () => {
      expect(computeProjectStage([])).toBe('procurement')
    })
  })

  describe('单批次场景', () => {
    it('单个 active 批次返回其当前工序', () => {
      const batches: GoodsBatch[] = [
        {
          id: 'b1',
          lot_no: 'LOT001',
          project_id: 'p1',
          material_name: 'Material A',
          quantity: 100,
          unit: 'pcs',
          flow_line_id: 'standard',
          lifecycle: 'active',
          current_stage: 'production',
          correlation_id: 'c1',
        },
      ]
      expect(computeProjectStage(batches)).toBe('production')
    })

    it('单批次为 closed 时返回 procurement', () => {
      const batches: GoodsBatch[] = [
        {
          id: 'b1',
          lot_no: 'LOT001',
          project_id: 'p1',
          material_name: 'Material A',
          quantity: 100,
          unit: 'pcs',
          flow_line_id: 'standard',
          lifecycle: 'closed',
          current_stage: 'acceptance',
          correlation_id: 'c1',
        },
      ]
      expect(computeProjectStage(batches)).toBe('procurement')
    })
  })

  describe('多批次场景', () => {
    it('返回 order 最大的 active 批次工序', () => {
      const batches: GoodsBatch[] = [
        {
          id: 'b1',
          lot_no: 'LOT001',
          project_id: 'p1',
          material_name: 'Material A',
          quantity: 100,
          unit: 'pcs',
          flow_line_id: 'standard',
          lifecycle: 'active',
          current_stage: 'procurement',
          correlation_id: 'c1',
        },
        {
          id: 'b2',
          lot_no: 'LOT002',
          project_id: 'p1',
          material_name: 'Material B',
          quantity: 200,
          unit: 'pcs',
          flow_line_id: 'standard',
          lifecycle: 'active',
          current_stage: 'quality',
          correlation_id: 'c1',
        },
        {
          id: 'b3',
          lot_no: 'LOT003',
          project_id: 'p1',
          material_name: 'Material C',
          quantity: 300,
          unit: 'pcs',
          flow_line_id: 'standard',
          lifecycle: 'active',
          current_stage: 'shipping',
          correlation_id: 'c1',
        },
      ]
      expect(computeProjectStage(batches)).toBe('shipping')
    })

    it('忽略 non-active 批次', () => {
      const batches: GoodsBatch[] = [
        {
          id: 'b1',
          lot_no: 'LOT001',
          project_id: 'p1',
          material_name: 'Material A',
          quantity: 100,
          unit: 'pcs',
          flow_line_id: 'standard',
          lifecycle: 'split',
          current_stage: 'assets',
          correlation_id: 'c1',
        },
        {
          id: 'b2',
          lot_no: 'LOT002',
          project_id: 'p1',
          material_name: 'Material B',
          quantity: 200,
          unit: 'pcs',
          flow_line_id: 'standard',
          lifecycle: 'active',
          current_stage: 'production',
          correlation_id: 'c1',
        },
      ]
      expect(computeProjectStage(batches)).toBe('production')
    })

    it('全部 non-active 时返回 procurement', () => {
      const batches: GoodsBatch[] = [
        {
          id: 'b1',
          lot_no: 'LOT001',
          project_id: 'p1',
          material_name: 'Material A',
          quantity: 100,
          unit: 'pcs',
          flow_line_id: 'standard',
          lifecycle: 'merged',
          current_stage: 'outbound',
          correlation_id: 'c1',
        },
        {
          id: 'b2',
          lot_no: 'LOT002',
          project_id: 'p1',
          material_name: 'Material B',
          quantity: 200,
          unit: 'pcs',
          flow_line_id: 'standard',
          lifecycle: 'closed',
          current_stage: 'installation',
          correlation_id: 'c1',
        },
      ]
      expect(computeProjectStage(batches)).toBe('procurement')
    })
  })

  describe('边界情况', () => {
    it('未知工序 key 视为 order=0', () => {
      const batches: GoodsBatch[] = [
        {
          id: 'b1',
          lot_no: 'LOT001',
          project_id: 'p1',
          material_name: 'Material A',
          quantity: 100,
          unit: 'pcs',
          flow_line_id: 'standard',
          lifecycle: 'active',
          current_stage: 'procurement' as ProcessStageKey,
          correlation_id: 'c1',
        },
        {
          id: 'b2',
          lot_no: 'LOT002',
          project_id: 'p1',
          material_name: 'Material B',
          quantity: 200,
          unit: 'pcs',
          flow_line_id: 'standard',
          lifecycle: 'active',
          current_stage: 'unknown_stage' as ProcessStageKey,
          correlation_id: 'c1',
        },
      ]
      expect(computeProjectStage(batches)).toBe('procurement')
    })
  })
})

describe('deriveProjectStatus', () => {
  describe('规划阶段 (planning)', () => {
    it('procurement 之前返回 planning', () => {
      expect(deriveProjectStatus('procurement')).toBe('planning')
    })
  })

  describe('执行阶段 (executing)', () => {
    it('procurement 之后、shipping 之前返回 executing', () => {
      const stages: ProcessStageKey[] = ['production', 'quality', 'outbound']
      for (const stage of stages) {
        expect(deriveProjectStatus(stage)).toBe('executing')
      }
    })
  })

  describe('交付阶段 (delivering)', () => {
    it('shipping 到 assets 之前返回 delivering', () => {
      expect(deriveProjectStatus('shipping')).toBe('delivering')
      expect(deriveProjectStatus('delivery-receipt')).toBe('delivering')
      expect(deriveProjectStatus('installation')).toBe('delivering')
    })
  })

  describe('完成阶段 (completed)', () => {
    it('assets 返回 completed', () => {
      expect(deriveProjectStatus('assets')).toBe('completed')
    })

    it('验收阶段返回 completed', () => {
      expect(deriveProjectStatus('acceptance')).toBe('completed')
    })
  })

  describe('边界情况', () => {
    it('未知工序返回 planning（order 1）', () => {
      const stage = 'invalid_stage' as ProcessStageKey
      const order = STAGE_MAP[stage]?.order ?? 1
      expect(order).toBe(1)
      expect(deriveProjectStatus(stage)).toBe('planning')
    })
  })
})
