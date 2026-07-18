/**
 * useBomRecommendations.ts 测试套件
 *
 * 覆盖：重复物料检测、高成本占比、关键件提示、子系统均衡性、空子系统检测
 */
import { describe, it, expect } from 'vitest'
import { ref } from 'vue'
import { useBomRecommendations } from './useBomRecommendations'
import type { BOMItemTreeNode } from '@/stores/bomStudio'

function makeNode(overrides: Partial<BOMItemTreeNode> = {}): BOMItemTreeNode {
  return {
    id: 'n',
    code: 'CODE',
    name: 'Name',
    node_type: 'part',
    quantity: 1,
    unit: '件',
    unit_price: 0,
    total_price: 0,
    children: [],
    ...overrides,
  } as any
}

describe('useBomRecommendations', () => {
  it('空树返回空建议', () => {
    const tree = ref<BOMItemTreeNode | null>(null)
    const { recommendations, materialSummary } = useBomRecommendations(() => tree.value)
    expect(recommendations.value).toEqual([])
    expect(materialSummary.value.totalMaterials).toBe(0)
  })

  it('检测重复物料', () => {
    const tree = ref<BOMItemTreeNode>(makeNode({
      id: 'root',
      node_type: 'root',
      children: [
        makeNode({ id: '1', code: 'MAT-A', name: '物料A', total_price: 100 }),
        makeNode({ id: '2', code: 'MAT-A', name: '物料A', total_price: 100 }),
        makeNode({ id: '3', code: 'MAT-A', name: '物料A', total_price: 100 }),
      ],
    }))
    const { recommendations } = useBomRecommendations(() => tree.value)
    const dup = recommendations.value.find(r => r.type === 'duplicate')
    expect(dup).toBeDefined()
    expect(dup!.data?.count).toBe(3)
  })

  it('检测高成本占比', () => {
    const tree = ref<BOMItemTreeNode>(makeNode({
      id: 'root',
      node_type: 'root',
      children: [
        makeNode({ id: '1', code: 'EXPENSIVE', name: '高价件', total_price: 800, unit_price: 800 }),
        makeNode({ id: '2', code: 'CHEAP', name: '便宜件', total_price: 200, unit_price: 200 }),
      ],
    }))
    const { recommendations } = useBomRecommendations(() => tree.value)
    const high = recommendations.value.find(r => r.type === 'high_cost')
    expect(high).toBeDefined()
    expect(high!.data?.ratio).toBeGreaterThan(40)
  })

  it('检测空子系统', () => {
    const tree = ref<BOMItemTreeNode>(makeNode({
      id: 'root',
      node_type: 'root',
      children: [
        makeNode({ id: 'sub', code: 'SUB-1', name: '空子系统', node_type: 'subsystem', children: [] }),
      ],
    }))
    const { recommendations } = useBomRecommendations(() => tree.value)
    const empty = recommendations.value.find(r => r.type === 'empty_subsystem')
    expect(empty).toBeDefined()
    expect(empty!.severity).toBe('warning')
  })

  it('检测子系统规模不均衡', () => {
    const tree = ref<BOMItemTreeNode>(makeNode({
      id: 'root',
      node_type: 'root',
      children: [
        makeNode({
          id: 'big', code: 'BIG', name: '大子系统', node_type: 'subsystem',
          children: [
            makeNode({ id: 'b1', code: 'B1' }),
            makeNode({ id: 'b2', code: 'B2' }),
            makeNode({ id: 'b3', code: 'B3' }),
            makeNode({ id: 'b4', code: 'B4' }),
            makeNode({ id: 'b5', code: 'B5' }),
            makeNode({ id: 'b6', code: 'B6' }),
          ],
        }),
        makeNode({
          id: 'small', code: 'SMALL', name: '小子系统', node_type: 'subsystem',
          children: [makeNode({ id: 's1', code: 'S1' })],
        }),
      ],
    }))
    const { recommendations } = useBomRecommendations(() => tree.value)
    const imbalance = recommendations.value.find(r => r.type === 'subsystem_imbalance')
    expect(imbalance).toBeDefined()
  })

  it('materialSummary 统计正确', () => {
    const tree = ref<BOMItemTreeNode>(makeNode({
      id: 'root',
      node_type: 'root',
      children: [
        makeNode({ id: '1', code: 'A', name: 'A', total_price: 100, is_key_part: true }),
        makeNode({ id: '2', code: 'B', name: 'B', total_price: 50 }),
        makeNode({ id: '3', code: 'C', name: 'C', total_price: 30 }),
      ],
    }))
    const { materialSummary } = useBomRecommendations(() => tree.value)
    expect(materialSummary.value.totalMaterials).toBe(3)
    expect(materialSummary.value.keyMaterials).toBe(1)
    expect(materialSummary.value.totalCost).toBe(180)
  })
})
