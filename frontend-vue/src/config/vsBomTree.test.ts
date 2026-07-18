import { describe, it, expect } from 'vitest'
import {
  buildVsBomTree,
  countBomTreeNodes,
  VS_BOM_PRODUCT_CODE,
  type BomTreeNode,
} from './vsBomTree'
import type { BOM } from '@/api/production'

function makeBOM(items: Partial<NonNullable<BOM['items']>[number]>[]): BOM {
  return {
    id: 'bom-1',
    product_id: 'p-1',
    version: '1.0',
    is_active: true,
    items: items as BOM['items'],
  }
}

function makeItem(code: string, name: string, quantity: number): Partial<NonNullable<BOM['items']>[number]> {
  return {
    material_id: `m-${code}`,
    material: { name, code, spec: '', unit: 'pcs' },
    quantity,
  }
}

describe('VS_BOM_PRODUCT_CODE', () => {
  it('导出产品编码常量', () => {
    expect(VS_BOM_PRODUCT_CODE).toBe('PRD-VS-001')
  })
})

describe('buildVsBomTree', () => {
  it('null BOM 返回仅根节点', () => {
    const tree = buildVsBomTree('测试产品', null)
    expect(tree).toHaveLength(1)
    expect(tree[0].level).toBe('L1')
    expect(tree[0].label).toBe('测试产品')
    expect(tree[0].children).toEqual([])
  })

  it('undefined BOM 返回仅根节点', () => {
    const tree = buildVsBomTree('测试产品', undefined)
    expect(tree).toHaveLength(1)
    expect(tree[0].children).toEqual([])
  })

  it('空 items 数组返回仅根节点', () => {
    const tree = buildVsBomTree('测试产品', makeBOM([]))
    expect(tree).toHaveLength(1)
    expect(tree[0].children).toEqual([])
  })

  it('空 productName 使用默认产品名', () => {
    const tree = buildVsBomTree('', null)
    expect(tree[0].label).toBe('110kV变电站视频监控系统')
  })

  it('已知物料编码 HW-A-PTZ 构建完整四级树', () => {
    const tree = buildVsBomTree('VS产品', makeBOM([makeItem('HW-A-PTZ', '球型摄像机', 2)]))
    expect(tree).toHaveLength(1)
    const root = tree[0]
    expect(root.label).toBe('VS产品')
    expect(root.level).toBe('L1')

    // L2: 前端采集子系统
    expect(root.children).toHaveLength(1)
    const l2 = root.children![0]
    expect(l2.level).toBe('L2')
    expect(l2.label).toBe('前端采集子系统')

    // L3: 高清网络球型摄像机
    expect(l2.children).toHaveLength(1)
    const l3 = l2.children![0]
    expect(l3.level).toBe('L3')
    expect(l3.label).toBe('高清网络球型摄像机')
    expect(l3.quantity).toBe(2)

    // L4: 3 个配件
    expect(l3.children).toHaveLength(3)
    const partNames = l3.children!.map((c) => c.label)
    expect(partNames).toEqual(['球机电源适配器', '球型摄像机支架', '网络水晶头'])
    // 配件数量 = qtyPerDevice × quantity
    expect(l3.children![0].quantity).toBe(2) // 1 × 2
    expect(l3.children![2].quantity).toBe(8) // 4 × 2
  })

  it('未知物料编码归入"其他子系统"并创建 self L4 节点', () => {
    const tree = buildVsBomTree('VS产品', makeBOM([makeItem('UNKNOWN-CODE', '自定义物料', 5)]))
    const root = tree[0]
    expect(root.children).toHaveLength(1)
    const l2 = root.children![0]
    expect(l2.label).toBe('其他子系统')

    const l3 = l2.children![0]
    expect(l3.label).toBe('自定义物料')
    expect(l3.quantity).toBe(5)

    // 未知编码创建 self L4
    expect(l3.children).toHaveLength(1)
    expect(l3.children![0].label).toBe('自定义物料')
    expect(l3.children![0].quantity).toBe(5)
  })

  it('同一子系统的多个物料去重合并到同一 L2 节点', () => {
    const tree = buildVsBomTree('VS产品', makeBOM([
      makeItem('HW-A-PTZ', '球型摄像机', 1),
      makeItem('HW-A-BUL', '枪型摄像机', 2),
    ]))
    const root = tree[0]
    // 两个物料都属于"前端采集子系统"
    expect(root.children).toHaveLength(1)
    const l2 = root.children![0]
    expect(l2.label).toBe('前端采集子系统')
    // L3 有两个不同设备
    expect(l2.children).toHaveLength(2)
    expect(l2.children![0].label).toBe('高清网络球型摄像机')
    expect(l2.children![1].label).toBe('高清网络枪型摄像机')
  })

  it('不同子系统的物料创建不同 L2 节点', () => {
    const tree = buildVsBomTree('VS产品', makeBOM([
      makeItem('HW-A-PTZ', '球型摄像机', 1),
      makeItem('HW-C-SW', '交换机', 1),
    ]))
    const root = tree[0]
    expect(root.children).toHaveLength(2)
    const labels = root.children!.map((c) => c.label)
    expect(labels).toContain('前端采集子系统')
    expect(labels).toContain('传输网络子系统')
  })

  it('同一设备重复出现时合并 L3 节点（upsertChild 去重）', () => {
    const tree = buildVsBomTree('VS产品', makeBOM([
      makeItem('HW-A-PTZ', '球型摄像机', 1),
      makeItem('HW-A-PTZ', '球型摄像机', 3),
    ]))
    const root = tree[0]
    const l2 = root.children![0]
    // 同一设备只创建一个 L3
    expect(l2.children).toHaveLength(1)
    const l3 = l2.children![0]
    // quantity 被第一次创建时设置，第二次 upsertChild 不更新
    expect(l3.quantity).toBe(1)
  })

  it('物料无 material 对象时使用 code 作为设备名', () => {
    const tree = buildVsBomTree('VS产品', makeBOM([{
      material_id: 'm-x',
      material: undefined as any,
      quantity: 1,
    }]))
    const l3 = tree[0].children![0].children![0]
    expect(l3.label).toBe('') // code 为空字符串
  })

  it('物料 quantity 为 0 时配件数量为 0', () => {
    const tree = buildVsBomTree('VS产品', makeBOM([makeItem('HW-A-PTZ', '球型摄像机', 0)]))
    const l3 = tree[0].children![0].children![0]
    expect(l3.quantity).toBe(0)
    // 配件数量 = qtyPerDevice × 0 = 0
    expect(l3.children![0].quantity).toBe(0)
  })

  it('HW-C-SW 交换机配件数量正确计算', () => {
    const tree = buildVsBomTree('VS产品', makeBOM([makeItem('HW-C-SW', '交换机', 2)]))
    const l3 = tree[0].children![0].children![0]
    // 光纤收发器: 3 × 2 = 6
    // 光纤跳线: 6 × 2 = 12
    expect(l3.children).toHaveLength(2)
    expect(l3.children![0].label).toBe('光纤收发器')
    expect(l3.children![0].quantity).toBe(6)
    expect(l3.children![1].label).toBe('光纤跳线')
    expect(l3.children![1].quantity).toBe(12)
  })

  it('所有 L4 节点包含 spec 字段', () => {
    const tree = buildVsBomTree('VS产品', makeBOM([makeItem('HW-A-PTZ', '球型摄像机', 1)]))
    const l3 = tree[0].children![0].children![0]
    for (const l4 of l3.children!) {
      expect(l4.spec).toBeDefined()
      expect(typeof l4.spec).toBe('string')
    }
  })

  it('所有节点 key 唯一', () => {
    const tree = buildVsBomTree('VS产品', makeBOM([
      makeItem('HW-A-PTZ', '球型摄像机', 1),
      makeItem('HW-C-SW', '交换机', 1),
      makeItem('UNKNOWN', '自定义', 1),
    ]))
    const keys = new Set<string>()
    function collect(nodes: BomTreeNode[]) {
      for (const n of nodes) {
        expect(keys.has(n.key)).toBe(false)
        keys.add(n.key)
        if (n.children) collect(n.children)
      }
    }
    collect(tree)
  })
})

describe('countBomTreeNodes', () => {
  it('空数组返回 0', () => {
    expect(countBomTreeNodes([])).toBe(0)
  })

  it('单节点返回 1', () => {
    expect(countBomTreeNodes([{ key: 'a', label: 'a', level: 'L1' }])).toBe(1)
  })

  it('带子节点正确递归计数', () => {
    const tree: BomTreeNode[] = [{
      key: 'root',
      label: 'root',
      level: 'L1',
      children: [
        { key: 'c1', label: 'c1', level: 'L2' },
        {
          key: 'c2', label: 'c2', level: 'L2',
          children: [
            { key: 'g1', label: 'g1', level: 'L3' },
            { key: 'g2', label: 'g2', level: 'L3' },
          ],
        },
      ],
    }]
    // root + c1 + c2 + g1 + g2 = 5
    expect(countBomTreeNodes(tree)).toBe(5)
  })

  it('完整 BOM 树节点数正确', () => {
    const tree = buildVsBomTree('VS产品', makeBOM([
      makeItem('HW-A-PTZ', '球型摄像机', 1),
    ]))
    // L1(root) + L2(子系统) + L3(设备) + 3×L4(配件) = 6
    expect(countBomTreeNodes(tree)).toBe(6)
  })

  it('多物料树节点数正确', () => {
    const tree = buildVsBomTree('VS产品', makeBOM([
      makeItem('HW-A-PTZ', '球型摄像机', 1),  // 1+1+1+3=6
      makeItem('HW-C-SW', '交换机', 1),        // +1(L2) +1(L3) +2(L4)=4
    ]))
    // root + 2×L2 + 2×L3 + 5×L4 = 1+2+2+5=10
    expect(countBomTreeNodes(tree)).toBe(10)
  })
})
