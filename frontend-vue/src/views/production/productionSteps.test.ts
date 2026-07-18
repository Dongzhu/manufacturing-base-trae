import { describe, it, expect } from 'vitest'
import {
  PRODUCTION_STEPS,
  REPORTABLE_STEPS,
  statusToStepIndex,
  type ProductionStep,
} from './productionSteps'

describe('views/production/productionSteps.ts', () => {
  describe('PRODUCTION_STEPS', () => {
    it('是数组且包含 7 项（0=未开始 + 1-6=工序）', () => {
      expect(Array.isArray(PRODUCTION_STEPS)).toBe(true)
      expect(PRODUCTION_STEPS).toHaveLength(7)
    })

    it('索引 0 为未开始（seq=0）', () => {
      expect(PRODUCTION_STEPS[0].seq).toBe(0)
      expect(PRODUCTION_STEPS[0].name).toBe('未开始')
    })

    it('索引 1-6 为工序 1-6', () => {
      for (let i = 1; i <= 6; i++) {
        expect(PRODUCTION_STEPS[i].seq).toBe(i)
        expect(PRODUCTION_STEPS[i].name).toBeTruthy()
      }
    })

    it('每个步骤包含 seq 和 name', () => {
      PRODUCTION_STEPS.forEach((step) => {
        expect(step.seq).toBeDefined()
        expect(step.name).toBeTruthy()
      })
    })

    it('所有 seq 唯一', () => {
      const seqs = PRODUCTION_STEPS.map((s) => s.seq)
      const unique = new Set(seqs)
      expect(unique.size).toBe(seqs.length)
    })

    it('包含"组装核心电路板"工序', () => {
      expect(PRODUCTION_STEPS.some((s) => s.name === '组装核心电路板')).toBe(true)
    })

    it('包含"多级测试"工序', () => {
      expect(PRODUCTION_STEPS.some((s) => s.name === '多级测试')).toBe(true)
    })
  })

  describe('REPORTABLE_STEPS', () => {
    it('是数组且包含 6 项（仅工序 1-6）', () => {
      expect(Array.isArray(REPORTABLE_STEPS)).toBe(true)
      expect(REPORTABLE_STEPS).toHaveLength(6)
    })

    it('不包含 seq=0（未开始）', () => {
      expect(REPORTABLE_STEPS.every((s) => s.seq >= 1)).toBe(true)
    })

    it('是 PRODUCTION_STEPS 的子集', () => {
      REPORTABLE_STEPS.forEach((step) => {
        expect(PRODUCTION_STEPS).toContainEqual(step)
      })
    })
  })

  describe('statusToStepIndex()', () => {
    it('planned 返回 0（未开始）', () => {
      expect(statusToStepIndex('planned')).toBe(0)
    })

    it('cancelled 返回 0', () => {
      expect(statusToStepIndex('cancelled')).toBe(0)
    })

    it('released 返回 1（工序1）', () => {
      expect(statusToStepIndex('released')).toBe(1)
    })

    it('in_progress 返回 3（工序3：固件批量烧录）', () => {
      expect(statusToStepIndex('in_progress')).toBe(3)
    })

    it('paused 返回 3（保持上一个活跃工序）', () => {
      expect(statusToStepIndex('paused')).toBe(3)
    })

    it('quality_check 返回 5（工序5：多级测试）', () => {
      expect(statusToStepIndex('quality_check')).toBe(5)
    })

    it('completed 返回 6（工序6：喷码、包装、入库出库）', () => {
      expect(statusToStepIndex('completed')).toBe(6)
    })

    it('closed 返回 6（全部完成）', () => {
      expect(statusToStepIndex('closed')).toBe(6)
    })

    it('未知状态返回 0', () => {
      expect(statusToStepIndex('unknown')).toBe(0)
    })

    it('空字符串返回 0', () => {
      expect(statusToStepIndex('')).toBe(0)
    })
  })
})
