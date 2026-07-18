import { describe, it, expect } from 'vitest'
import { calculateSnapGuides, alignNodes } from './alignment'
import type { VisualNode } from './types'

/**
 * core/alignment.ts 测试：对齐辅助线与吸附
 *
 * 测试范围：
 * - calculateSnapGuides：拖动节点吸附检测
 *   - 无 position/size 时返回空结果
 *   - X/Y 方向吸附触发与阈值边界
 *   - 仅首次吸附生效（snapX/snapY 锁定）
 *   - 多节点不吸附场景
 * - alignNodes：多选对齐
 *   - 节点数 <2 返回空 Map
 *   - left/right/centerH/top/bottom/centerV 各对齐模式
 *   - distributeH/distributeV 分布
 */

function makeNode(id: string, x: number, y: number, w: number, h: number): VisualNode {
  return {
    id,
    type: 'box',
    parentId: null,
    index: 'a0',
    props: {},
    children: [],
    position: { x, y },
    size: { width: w, height: h },
  }
}

describe('calculateSnapGuides - 边界处理', () => {
  it('拖动节点无 position 时返回空结果', () => {
    const drag = { id: 'd', type: 'box', parentId: null, index: 'a', props: {}, children: [] } as VisualNode
    const result = calculateSnapGuides(drag, [])
    expect(result.guides).toEqual([])
    expect(result.x).toBeUndefined()
    expect(result.y).toBeUndefined()
  })

  it('拖动节点无 size 时返回空结果', () => {
    const drag = {
      id: 'd', type: 'box', parentId: null, index: 'a', props: {}, children: [],
      position: { x: 0, y: 0 },
    } as VisualNode
    const result = calculateSnapGuides(drag, [])
    expect(result.guides).toEqual([])
  })

  it('无其他节点时返回空结果', () => {
    const drag = makeNode('d', 10, 10, 100, 50)
    const result = calculateSnapGuides(drag, [])
    expect(result.guides).toEqual([])
    expect(result.x).toBeUndefined()
    expect(result.y).toBeUndefined()
  })

  it('其他节点无 position 时跳过', () => {
    const drag = makeNode('d', 10, 10, 100, 50)
    const other = { id: 'o', type: 'box', parentId: null, index: 'a', props: {}, children: [] } as VisualNode
    const result = calculateSnapGuides(drag, [other])
    expect(result.guides).toEqual([])
  })
})

describe('calculateSnapGuides - X 方向吸附', () => {
  it('左边缘对齐触发吸附', () => {
    // drag.left=10, other.left=12 => diff=2 <= 6 触发吸附
    const drag = makeNode('d', 10, 10, 100, 50)
    const other = makeNode('o', 12, 100, 80, 40)
    const result = calculateSnapGuides(drag, [other])
    expect(result.x).toBe(12) // drag.left + diff = 10 + 2
    expect(result.guides.some(g => g.axis === 'x' && g.position === 12)).toBe(true)
  })

  it('吸附阈值边界 - diff=6 触发吸附', () => {
    const drag = makeNode('d', 10, 10, 100, 50)
    const other = makeNode('o', 16, 100, 80, 40) // left diff = 6
    const result = calculateSnapGuides(drag, [other])
    expect(result.x).toBe(16)
  })

  it('吸附阈值边界 - 所有三对（left/centerX/right）差值都 > 6 时不触发吸附', () => {
    // drag X candidates = [10, 60, 110]，other X targets = [200, 240, 280]
    // 任意组合 diff 都 >= 90，确保无 X 吸附
    const drag = makeNode('d', 10, 10, 100, 50)
    const other = makeNode('o', 200, 100, 80, 40)
    const result = calculateSnapGuides(drag, [other])
    expect(result.x).toBeUndefined()
  })

  it('中心 X 对齐触发吸附', () => {
    // drag.centerX = 10 + 100/2 = 60, other.centerX = 50 + 20/2 = 60 => diff=0
    const drag = makeNode('d', 10, 10, 100, 50)
    const other = makeNode('o', 50, 100, 20, 40)
    const result = calculateSnapGuides(drag, [other])
    expect(result.x).toBe(10) // drag.left + 0
    expect(result.guides.some(g => g.axis === 'x' && g.position === 60)).toBe(true)
  })

  it('右边缘对齐触发吸附', () => {
    // drag.right = 10+100=110, other.right = 108 => diff = -2
    const drag = makeNode('d', 10, 10, 100, 50)
    const other = makeNode('o', 8, 100, 100, 40)
    const result = calculateSnapGuides(drag, [other])
    expect(result.x).toBe(8) // drag.left + diff = 10 + (-2)
  })

  it('仅首次吸附生效（多个候选时锁定第一个）', () => {
    // 第一个 other 触发 X 吸附后，第二个 other 的吸附应被忽略
    const drag = makeNode('d', 10, 10, 100, 50)
    const other1 = makeNode('o1', 12, 100, 80, 40) // diff=2
    const other2 = makeNode('o2', 14, 200, 80, 40) // diff=4
    const result = calculateSnapGuides(drag, [other1, other2])
    // 锁定第一次吸附的 x
    expect(result.x).toBe(12)
    // guides 中 X 方向的辅助线只有一条（来自 other1）
    const xGuides = result.guides.filter(g => g.axis === 'x')
    expect(xGuides).toHaveLength(1)
    expect(xGuides[0].position).toBe(12)
  })
})

describe('calculateSnapGuides - Y 方向吸附', () => {
  it('顶部对齐触发吸附', () => {
    // drag.top=10, other.top=12 => diff=2
    const drag = makeNode('d', 10, 10, 100, 50)
    const other = makeNode('o', 200, 12, 80, 40)
    const result = calculateSnapGuides(drag, [other])
    expect(result.y).toBe(12)
    expect(result.guides.some(g => g.axis === 'y' && g.position === 12)).toBe(true)
  })

  it('中心 Y 对齐触发吸附', () => {
    // drag.centerY = 10 + 50/2 = 35
    // other: top=25, height=20 => centerY = 25 + 10 = 35
    // 顶部/底部之间差值均 > 6，仅 centerY 匹配
    const drag = makeNode('d', 10, 10, 100, 50)
    const other = makeNode('o', 200, 25, 80, 20)
    const result = calculateSnapGuides(drag, [other])
    expect(result.y).toBe(10)
    expect(result.guides.some(g => g.axis === 'y' && g.position === 35)).toBe(true)
  })

  it('底部对齐触发吸附', () => {
    // drag.bottom = 10+50=60, other.bottom=62 => diff=2
    const drag = makeNode('d', 10, 10, 100, 50)
    const other = makeNode('o', 200, 22, 80, 40)
    const result = calculateSnapGuides(drag, [other])
    expect(result.y).toBe(12) // drag.top + diff = 10 + 2
  })

  it('Y 吸附辅助线 start/end 取 drag/other 的 left/right 极值', () => {
    const drag = makeNode('d', 10, 10, 100, 50)
    const other = makeNode('o', 200, 12, 80, 40)
    const result = calculateSnapGuides(drag, [other])
    const yGuide = result.guides.find(g => g.axis === 'y')!
    expect(yGuide.start).toBe(Math.min(10, 200)) // 10
    expect(yGuide.end).toBe(Math.max(110, 280)) // 280
  })
})

describe('calculateSnapGuides - X/Y 同时吸附', () => {
  it('同时存在 X 和 Y 吸附', () => {
    // drag 在 (10,10) 100x50，other 在 (12,12) 80x40
    // X: left diff = 2; Y: top diff = 2
    const drag = makeNode('d', 10, 10, 100, 50)
    const other = makeNode('o', 12, 12, 80, 40)
    const result = calculateSnapGuides(drag, [other])
    expect(result.x).toBe(12)
    expect(result.y).toBe(12)
    expect(result.guides.length).toBeGreaterThanOrEqual(2)
    expect(result.guides.some(g => g.axis === 'x')).toBe(true)
    expect(result.guides.some(g => g.axis === 'y')).toBe(true)
  })
})

describe('alignNodes - 边界处理', () => {
  it('节点数 < 2 返回空 Map', () => {
    const nodes = [makeNode('a', 0, 0, 10, 10)]
    expect(alignNodes(nodes, 'left').size).toBe(0)
    expect(alignNodes([], 'left').size).toBe(0)
  })
})

describe('alignNodes - 水平对齐', () => {
  const nodes = [
    makeNode('a', 10, 10, 100, 50),  // left=10, right=110, centerX=60
    makeNode('b', 50, 20, 80, 40),   // left=50, right=130, centerX=90
    makeNode('c', 30, 30, 60, 30),   // left=30, right=90,  centerX=60
  ]

  it('left 对齐 - 所有节点左边缘对齐到最小 left', () => {
    const result = alignNodes(nodes, 'left')
    expect(result.size).toBe(3)
    const minLeft = 10
    expect(result.get('a')!.x).toBe(minLeft)
    expect(result.get('b')!.x).toBe(minLeft)
    expect(result.get('c')!.x).toBe(minLeft)
  })

  it('right 对齐 - 所有节点右边缘对齐到最大 right', () => {
    const result = alignNodes(nodes, 'right')
    const maxRight = 130
    // a: x = maxRight - width = 130 - 100 = 30
    expect(result.get('a')!.x).toBe(30)
    // b: x = 130 - 80 = 50
    expect(result.get('b')!.x).toBe(50)
    // c: x = 130 - 60 = 70
    expect(result.get('c')!.x).toBe(70)
  })

  it('centerH 对齐 - 所有节点中心 X 对齐', () => {
    const result = alignNodes(nodes, 'centerH')
    // minLeft=10, maxRight=130, center = 70
    // a: x = 70 - 100/2 = 20
    expect(result.get('a')!.x).toBe(20)
    // b: x = 70 - 80/2 = 30
    expect(result.get('b')!.x).toBe(30)
    // c: x = 70 - 60/2 = 40
    expect(result.get('c')!.x).toBe(40)
  })

  it('right 对齐不设置 y', () => {
    const result = alignNodes(nodes, 'right')
    expect(result.get('a')!.y).toBeUndefined()
  })
})

describe('alignNodes - 垂直对齐', () => {
  const nodes = [
    makeNode('a', 10, 10, 100, 50),  // top=10, bottom=60, centerY=35
    makeNode('b', 50, 20, 80, 40),   // top=20, bottom=60, centerY=40
    makeNode('c', 30, 30, 60, 30),   // top=30, bottom=60, centerY=45
  ]

  it('top 对齐 - 所有节点顶部对齐到最小 top', () => {
    const result = alignNodes(nodes, 'top')
    expect(result.get('a')!.y).toBe(10)
    expect(result.get('b')!.y).toBe(10)
    expect(result.get('c')!.y).toBe(10)
  })

  it('bottom 对齐 - 所有节点底部对齐到最大 bottom', () => {
    const result = alignNodes(nodes, 'bottom')
    const maxBottom = 60
    // a: y = 60 - 50 = 10
    expect(result.get('a')!.y).toBe(10)
    // b: y = 60 - 40 = 20
    expect(result.get('b')!.y).toBe(20)
    // c: y = 60 - 30 = 30
    expect(result.get('c')!.y).toBe(30)
  })

  it('centerV 对齐 - 所有节点中心 Y 对齐', () => {
    const result = alignNodes(nodes, 'centerV')
    // minTop=10, maxBottom=60, center=35
    // a: y = 35 - 50/2 = 10
    expect(result.get('a')!.y).toBe(10)
    // b: y = 35 - 40/2 = 15
    expect(result.get('b')!.y).toBe(15)
    // c: y = 35 - 30/2 = 20
    expect(result.get('c')!.y).toBe(20)
  })

  it('top 对齐不设置 x', () => {
    const result = alignNodes(nodes, 'top')
    expect(result.get('a')!.x).toBeUndefined()
  })
})

describe('alignNodes - 分布对齐', () => {
  it('distributeH - 水平均匀分布', () => {
    // 3 个节点：a 在 left=0 width=100，c 在 left=300 width=100，b 在中间
    const nodes = [
      makeNode('a', 0, 0, 100, 50),
      makeNode('b', 150, 0, 100, 50),
      makeNode('c', 300, 0, 100, 50),
    ]
    const result = alignNodes(nodes, 'distributeH')
    // totalSpan = c.right - a.left = 400 - 0 = 400
    // totalWidth = 300, gap = (400 - 300) / 2 = 50
    // a: x=0, b: x=0+100+50=150, c: x=150+100+50=300
    expect(result.get('a')!.x).toBe(0)
    expect(result.get('b')!.x).toBe(150)
    expect(result.get('c')!.x).toBe(300)
  })

  it('distributeV - 垂直均匀分布', () => {
    const nodes = [
      makeNode('a', 0, 0, 100, 50),
      makeNode('b', 0, 150, 100, 50),
      makeNode('c', 0, 300, 100, 50),
    ]
    const result = alignNodes(nodes, 'distributeV')
    // totalSpan = c.bottom - a.top = 350 - 0 = 350
    // totalHeight = 150, gap = (350 - 150) / 2 = 100
    // a: y=0, b: y=0+50+100=150, c: y=150+50+100=300
    expect(result.get('a')!.y).toBe(0)
    expect(result.get('b')!.y).toBe(150)
    expect(result.get('c')!.y).toBe(300)
  })

  it('distributeH 按位置排序后再分布', () => {
    // 顺序混乱，应按 left 排序后分布
    const nodes = [
      makeNode('c', 300, 0, 100, 50),
      makeNode('a', 0, 0, 100, 50),
      makeNode('b', 150, 0, 100, 50),
    ]
    const result = alignNodes(nodes, 'distributeH')
    expect(result.get('a')!.x).toBe(0)
    expect(result.get('b')!.x).toBe(150)
    expect(result.get('c')!.x).toBe(300)
  })
})
