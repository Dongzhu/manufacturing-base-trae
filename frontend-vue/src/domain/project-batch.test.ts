import { describe, it, expect } from 'vitest'
import { computeProjectStage, deriveProjectStatus } from './project-batch'
import type { GoodsBatch } from './project-batch'

describe('computeProjectStage', () => {
  it('无活跃批次时返回 procurement', () => {
    expect(computeProjectStage([])).toBe('procurement')
  })

  it('取活跃批次中工序最靠后的阶段', () => {
    const batches: GoodsBatch[] = [
      {
        id: 'b1',
        lot_no: 'L1',
        project_id: 'p1',
        material_name: 'M',
        quantity: 1,
        unit: 'pcs',
        flow_line_id: 'standard',
        lifecycle: 'active',
        current_stage: 'quality',
        correlation_id: 'c1',
      },
      {
        id: 'b2',
        lot_no: 'L2',
        project_id: 'p1',
        material_name: 'M',
        quantity: 1,
        unit: 'pcs',
        flow_line_id: 'standard',
        lifecycle: 'active',
        current_stage: 'shipping',
        correlation_id: 'c2',
      },
    ]
    expect(computeProjectStage(batches)).toBe('shipping')
  })

  it('忽略 split/closed 等非 active 批次', () => {
    const batches: GoodsBatch[] = [
      {
        id: 'b1',
        lot_no: 'L1',
        project_id: 'p1',
        material_name: 'M',
        quantity: 1,
        unit: 'pcs',
        flow_line_id: 'standard',
        lifecycle: 'split',
        current_stage: 'assets',
        correlation_id: 'c1',
      },
    ]
    expect(computeProjectStage(batches)).toBe('procurement')
  })
})

describe('deriveProjectStatus', () => {
  it('各阶段映射项目状态', () => {
    expect(deriveProjectStatus('procurement')).toBe('planning')
    expect(deriveProjectStatus('production')).toBe('executing')
    expect(deriveProjectStatus('shipping')).toBe('delivering')
    expect(deriveProjectStatus('assets')).toBe('completed')
  })
})
