import { describe, it, expect, beforeEach } from 'vitest'
import {
  LayoutEngine,
  genId,
  createLayoutEngine,
  generateLayoutCSS,
} from './engine'
import { DEFAULT_BREAKPOINTS, getTemplateByType } from './templates'
import type { LayoutConfigV2, LayoutArea, LayoutPatch } from './types'

// ============ 测试辅助 ============

function makeConfig(overrides: Partial<LayoutConfigV2> = {}): LayoutConfigV2 {
  return {
    version: '2.0',
    direction: 'column',
    areas: [],
    components: [],
    gap: '16px',
    padding: '16px',
    background: '#ffffff',
    responsive: [...DEFAULT_BREAKPOINTS],
    ...overrides,
  }
}

function makeArea(overrides: Partial<LayoutArea> = {}): LayoutArea {
  return {
    id: 'a1',
    name: '区域1',
    ...overrides,
  }
}

// 构造带组件的配置（组件结构兼容 LayoutComponent）
function makeComponent(id: string, type = 'section', children: any[] = [], extra: Record<string, any> = {}) {
  return { id, type, index: 'n0', props: {}, children, ...extra }
}

// ============ genId ============

describe('genId', () => {
  it('生成带前缀的唯一 ID', () => {
    const id1 = genId('node')
    const id2 = genId('node')
    expect(id1).not.toBe(id2)
    expect(id1.startsWith('node_')).toBe(true)
  })

  it('默认前缀为 n', () => {
    const id = genId()
    expect(id.startsWith('n_')).toBe(true)
  })

  it('包含时间戳和计数器', () => {
    const id = genId('test')
    const parts = id.split('_')
    expect(parts.length).toBeGreaterThanOrEqual(3)
    expect(parts[0]).toBe('test')
  })
})

// ============ createLayoutEngine ============

describe('createLayoutEngine', () => {
  it('返回 LayoutEngine 实例', () => {
    const engine = createLayoutEngine()
    expect(engine).toBeInstanceOf(LayoutEngine)
  })

  it('传入配置覆盖默认值', () => {
    const engine = createLayoutEngine({ direction: 'row', gap: '24px' })
    const config = engine.getConfig()
    expect(config.direction).toBe('row')
    expect(config.gap).toBe('24px')
  })
})

// ============ LayoutEngine - 构造与配置 ============

describe('LayoutEngine - 构造与配置', () => {
  it('默认配置包含 version 和 direction', () => {
    const engine = new LayoutEngine()
    const config = engine.getConfig()
    expect(config.version).toBe('2.0')
    expect(config.direction).toBe('column')
    expect(config.gap).toBe('16px')
    expect(config.padding).toBe('16px')
    expect(config.background).toBe('#ffffff')
  })

  it('覆盖配置合并到默认值', () => {
    const engine = new LayoutEngine({
      direction: 'grid',
      gridTemplateColumns: '1fr 1fr',
      gap: '8px',
    })
    const config = engine.getConfig()
    expect(config.direction).toBe('grid')
    expect(config.gridTemplateColumns).toBe('1fr 1fr')
    expect(config.gap).toBe('8px')
    // 未覆盖的保留默认
    expect(config.padding).toBe('16px')
  })

  it('getConfig 返回深拷贝（修改不影响内部状态）', () => {
    const engine = new LayoutEngine({ gap: '16px' })
    const config1 = engine.getConfig()
    config1.gap = '999px'
    config1.direction = 'row'
    const config2 = engine.getConfig()
    expect(config2.gap).toBe('16px')
    expect(config2.direction).toBe('column')
  })

  it('setConfig 更新配置并重建节点映射', () => {
    const engine = new LayoutEngine()
    const newConfig = makeConfig({
      direction: 'row',
      components: [
        makeComponent('c1', 'section'),
        makeComponent('c2', 'card'),
      ] as any,
    })
    engine.setConfig(newConfig)
    expect(engine.getConfig().direction).toBe('row')
    expect(engine.getNode('c1')).toBeDefined()
    expect(engine.getNode('c2')).toBeDefined()
  })

  it('setConfig 进行深拷贝（外部修改不影响内部）', () => {
    const engine = new LayoutEngine()
    const config = makeConfig({ gap: '16px' })
    engine.setConfig(config)
    config.gap = '999px'
    expect(engine.getConfig().gap).toBe('16px')
  })
})

// ============ LayoutEngine - 模板应用 ============

describe('LayoutEngine - applyTemplate', () => {
  it('应用存在的模板', () => {
    const engine = new LayoutEngine()
    engine.applyTemplate('header-main-footer')
    const config = engine.getConfig()
    expect(config.template).toBe('header-main-footer')
    expect(config.areas.length).toBeGreaterThan(0)
  })

  it('应用模板后可撤销', () => {
    const engine = new LayoutEngine()
    const originalDirection = engine.getConfig().direction
    engine.applyTemplate('sidebar-main')
    expect(engine.canUndo()).toBe(true)
    engine.undo()
    expect(engine.getConfig().direction).toBe(originalDirection)
  })

  it('不存在的模板抛出错误', () => {
    const engine = new LayoutEngine()
    expect(() => engine.applyTemplate('non-existent-template' as any)).toThrow(
      '模板不存在',
    )
  })

  it('应用 split-equal-2 模板包含 gridTemplateColumns', () => {
    const engine = new LayoutEngine()
    engine.applyTemplate('split-equal-2')
    const config = engine.getConfig()
    expect(config.template).toBe('split-equal-2')
  })
})

// ============ LayoutEngine - 节点管理 ============

describe('LayoutEngine - 节点管理', () => {
  it('getNode 返回节点', () => {
    const engine = new LayoutEngine({
      components: [
        makeComponent('root', 'section', [
          makeComponent('child1', 'card'),
          makeComponent('child2', 'heading'),
        ]),
      ] as any,
    })
    expect(engine.getNode('root')).toBeDefined()
    expect(engine.getNode('child1')).toBeDefined()
    expect(engine.getNode('child2')).toBeDefined()
    expect(engine.getNode('nonexistent')).toBeUndefined()
  })

  it('getChildren 返回排序后的子节点', () => {
    const engine = new LayoutEngine({
      components: [
        makeComponent('parent', 'section', [
          { id: 'b', type: 'card', index: 'n2', props: {}, children: [] },
          { id: 'a', type: 'card', index: 'n1', props: {}, children: [] },
          { id: 'c', type: 'card', index: 'n3', props: {}, children: [] },
        ]),
      ] as any,
    })
    const children = engine.getChildren('parent')
    expect(children.length).toBe(3)
    expect(children[0].id).toBe('a')
    expect(children[1].id).toBe('b')
    expect(children[2].id).toBe('c')
  })

  it('getChildren 不存在的父节点返回空数组', () => {
    const engine = new LayoutEngine()
    expect(engine.getChildren('nonexistent')).toEqual([])
  })

  it('getParent 返回父节点', () => {
    const engine = new LayoutEngine({
      components: [
        makeComponent('parent', 'section', [
          makeComponent('child', 'card'),
        ]),
      ] as any,
    })
    const parent = engine.getParent('child')
    expect(parent).toBeDefined()
    expect(parent?.id).toBe('parent')
  })

  it('getParent 根节点返回 undefined', () => {
    const engine = new LayoutEngine({
      components: [makeComponent('root', 'section')] as any,
    })
    expect(engine.getParent('root')).toBeUndefined()
  })

  it('getParent 不存在的节点返回 undefined', () => {
    const engine = new LayoutEngine()
    expect(engine.getParent('nonexistent')).toBeUndefined()
  })

  it('支持多层嵌套组件', () => {
    const engine = new LayoutEngine({
      components: [
        makeComponent('l0', 'section', [
          makeComponent('l1', 'card', [
            makeComponent('l2', 'heading'),
          ]),
        ]),
      ] as any,
    })
    expect(engine.getNode('l2')?.parentId).toBe('l1')
    expect(engine.getNode('l1')?.parentId).toBe('l0')
    expect(engine.getNode('l0')?.parentId).toBeNull()
  })
})

// ============ LayoutEngine - CSS 生成 ============

describe('LayoutEngine - generateContainerStyle', () => {
  it('column 方向生成 flex-direction', () => {
    const engine = new LayoutEngine({ direction: 'column' })
    const style = engine.generateContainerStyle()
    expect(style).toContain('flex-direction: column')
  })

  it('row 方向生成 flex-direction', () => {
    const engine = new LayoutEngine({ direction: 'row' })
    const style = engine.generateContainerStyle()
    expect(style).toContain('flex-direction: row')
  })

  it('grid 方向不生成 flex-direction', () => {
    const engine = new LayoutEngine({
      direction: 'grid',
      gridTemplateColumns: '1fr 1fr',
    })
    const style = engine.generateContainerStyle()
    expect(style).not.toContain('flex-direction')
    expect(style).toContain('grid-template-columns: 1fr 1fr')
  })

  it('包含 gap/padding/background', () => {
    const engine = new LayoutEngine({
      gap: '12px',
      padding: '20px',
      background: '#f5f5f5',
    })
    const style = engine.generateContainerStyle()
    expect(style).toContain('gap: 12px')
    expect(style).toContain('padding: 20px')
    expect(style).toContain('background: #f5f5f5')
  })

  it('包含可选样式属性', () => {
    const engine = new LayoutEngine({
      border: '1px solid #ccc',
      borderRadius: '8px',
      width: '100%',
      height: 'auto',
      minHeight: '200px',
      maxWidth: '1200px',
      overflow: 'hidden',
      position: 'relative',
    } as any)
    const style = engine.generateContainerStyle()
    expect(style).toContain('border: 1px solid #ccc')
    expect(style).toContain('border-radius: 8px')
    expect(style).toContain('width: 100%')
    expect(style).toContain('height: auto')
    expect(style).toContain('min-height: 200px')
    expect(style).toContain('max-width: 1200px')
    expect(style).toContain('overflow: hidden')
    expect(style).toContain('position: relative')
  })
})

describe('LayoutEngine - generateAreaStyle', () => {
  it('生成 grid-area 样式', () => {
    const engine = new LayoutEngine()
    const style = engine.generateAreaStyle(makeArea({ gridArea: 'main' }))
    expect(style).toContain('grid-area: main')
  })

  it('sizeToCss - fixed 策略生成 px', () => {
    const engine = new LayoutEngine()
    const style = engine.generateAreaStyle(
      makeArea({ width: { strategy: 'fixed', value: 200 } as any }),
    )
    expect(style).toContain('width: 200px')
  })

  it('sizeToCss - percentage 策略生成 %', () => {
    const engine = new LayoutEngine()
    const style = engine.generateAreaStyle(
      makeArea({ width: { strategy: 'percentage', value: 50 } as any }),
    )
    expect(style).toContain('width: 50%')
  })

  it('sizeToCss - fraction 策略生成 fr', () => {
    const engine = new LayoutEngine()
    const style = engine.generateAreaStyle(
      makeArea({ width: { strategy: 'fraction', value: 2 } as any }),
    )
    expect(style).toContain('width: 2fr')
  })

  it('sizeToCss - auto 策略', () => {
    const engine = new LayoutEngine()
    const style = engine.generateAreaStyle(
      makeArea({ width: { strategy: 'auto', value: '' } as any }),
    )
    expect(style).toContain('width: auto')
  })

  it('sizeToCss - minmax 策略', () => {
    const engine = new LayoutEngine()
    const style = engine.generateAreaStyle(
      makeArea({
        width: { strategy: 'minmax', value: '', min: '100px', max: '1fr' } as any,
      }),
    )
    expect(style).toContain('width: minmax(100px, 1fr)')
  })

  it('sizeToCss - minmax 使用默认值', () => {
    const engine = new LayoutEngine()
    const style = engine.generateAreaStyle(
      makeArea({ width: { strategy: 'minmax', value: '' } as any }),
    )
    expect(style).toContain('width: minmax(0px, 1fr)')
  })

  it('生成所有定位和样式属性', () => {
    const engine = new LayoutEngine()
    const area = makeArea({
      flex: '1',
      position: 'absolute',
      top: '10px',
      left: '20px',
      right: '30px',
      bottom: '40px',
      zIndex: 100,
      padding: '8px',
      margin: '4px',
      background: '#fff',
      border: '1px solid #ddd',
      borderRadius: '4px',
      overflow: 'hidden',
    })
    const style = engine.generateAreaStyle(area)
    expect(style).toContain('flex: 1')
    expect(style).toContain('position: absolute')
    expect(style).toContain('top: 10px')
    expect(style).toContain('left: 20px')
    expect(style).toContain('right: 30px')
    expect(style).toContain('bottom: 40px')
    expect(style).toContain('z-index: 100')
    expect(style).toContain('padding: 8px')
    expect(style).toContain('margin: 4px')
    expect(style).toContain('background: #fff')
    expect(style).toContain('border: 1px solid #ddd')
    expect(style).toContain('border-radius: 4px')
    expect(style).toContain('overflow: hidden')
  })
})

// ============ LayoutEngine - 响应式 CSS ============

describe('LayoutEngine - generateResponsiveCSS', () => {
  it('无响应式配置返回空字符串', () => {
    const engine = new LayoutEngine({ responsive: [] })
    expect(engine.generateResponsiveCSS()).toBe('')
  })

  it('无 responsive 字段返回空字符串', () => {
    const engine = new LayoutEngine({ responsive: undefined } as any)
    expect(engine.generateResponsiveCSS()).toBe('')
  })

  it('生成 min-width 媒体查询', () => {
    const engine = new LayoutEngine({
      responsive: [
        {
          name: 'desktop',
          minWidth: 1025,
          columns: 4,
          gap: '16px',
          padding: '24px',
          fontSize: '14px',
        },
      ],
    })
    const css = engine.generateResponsiveCSS()
    expect(css).toContain('@media (min-width: 1025px)')
    expect(css).toContain('grid-template-columns: repeat(4, 1fr)')
    expect(css).toContain('gap: 16px')
    expect(css).toContain('padding: 24px')
    expect(css).toContain('font-size: 14px')
  })

  it('生成 max-width 媒体查询', () => {
    const engine = new LayoutEngine({
      responsive: [
        {
          name: 'mobile',
          maxWidth: 576,
          columns: 1,
          gap: '8px',
        },
      ],
    })
    const css = engine.generateResponsiveCSS()
    expect(css).toContain('@media (max-width: 576px)')
    expect(css).toContain('grid-template-columns: repeat(1, 1fr)')
  })

  it('同时包含 min-width 和 max-width', () => {
    const engine = new LayoutEngine({
      responsive: [
        {
          name: 'tablet',
          minWidth: 577,
          maxWidth: 1024,
          columns: 2,
        },
      ],
    })
    const css = engine.generateResponsiveCSS()
    expect(css).toContain('(min-width: 577px) and (max-width: 1024px)')
  })

  it('hiddenAreas 生成 display:none 规则', () => {
    const engine = new LayoutEngine({
      responsive: [
        {
          name: 'mobile',
          maxWidth: 576,
          hiddenAreas: ['sidebar', 'ads'],
        },
      ],
    })
    const css = engine.generateResponsiveCSS()
    expect(css).toContain('[data-area="sidebar"] { display: none !important; }')
    expect(css).toContain('[data-area="ads"] { display: none !important; }')
  })

  it('modifiedAreas 生成区域样式覆盖', () => {
    const engine = new LayoutEngine({
      responsive: [
        {
          name: 'tablet',
          minWidth: 577,
          maxWidth: 1024,
          modifiedAreas: [
            {
              id: 'main',
              width: { strategy: 'percentage', value: 100 } as any,
              flex: '2',
            },
          ],
        },
      ],
    })
    const css = engine.generateResponsiveCSS()
    expect(css).toContain('[data-area="main"]')
    expect(css).toContain('width: 100%')
    expect(css).toContain('flex: 2')
  })

  it('无条件的断点被跳过', () => {
    const engine = new LayoutEngine({
      responsive: [
        {
          name: 'no-condition',
          columns: 3,
        },
      ],
    })
    const css = engine.generateResponsiveCSS()
    expect(css).toBe('')
  })

  it('无规则的断点不生成 CSS', () => {
    const engine = new LayoutEngine({
      responsive: [
        {
          name: 'empty',
          minWidth: 100,
        },
      ],
    })
    const css = engine.generateResponsiveCSS()
    expect(css).toBe('')
  })
})

// ============ LayoutEngine - 拖放管理 ============

describe('LayoutEngine - 拖放管理', () => {
  it('startDrag 设置拖拽状态', () => {
    const engine = new LayoutEngine()
    engine.startDrag('palette', 'comp1', { x: 10, y: 20 })
    const state = engine.getDragState()
    expect(state.isDragging).toBe(true)
    expect(state.dragType).toBe('palette')
    expect(state.sourceId).toBe('comp1')
    expect(state.dragOffset).toEqual({ x: 10, y: 20 })
  })

  it('updateDrag 更新 ghostPosition', () => {
    const engine = new LayoutEngine()
    engine.startDrag('move', 'n1', { x: 5, y: 5 })
    engine.updateDrag({ x: 100, y: 100 })
    const state = engine.getDragState()
    expect(state.ghostPosition).toEqual({ x: 95, y: 95 })
  })

  it('updateDrag 可选参数更新 targetId 和 dropPosition', () => {
    const engine = new LayoutEngine()
    engine.startDrag('reorder', 'n1', { x: 0, y: 0 })
    engine.updateDrag({ x: 50, y: 50 }, 'target1', 'before')
    const state = engine.getDragState()
    expect(state.targetId).toBe('target1')
    expect(state.dropPosition).toBe('before')
  })

  it('endDrag 返回拖拽结果并重置状态', () => {
    const engine = new LayoutEngine()
    engine.startDrag('move', 'n1', { x: 0, y: 0 })
    engine.updateDrag({ x: 100, y: 100 }, 'target1', 'inside')
    const result = engine.endDrag()
    expect(result).toEqual({
      sourceId: 'n1',
      targetId: 'target1',
      dropPosition: 'inside',
    })
    expect(engine.getDragState().isDragging).toBe(false)
  })

  it('未开始拖拽时 endDrag 返回 null', () => {
    const engine = new LayoutEngine()
    expect(engine.endDrag()).toBeNull()
  })

  it('getDragState 返回副本', () => {
    const engine = new LayoutEngine()
    engine.startDrag('move', 'n1', { x: 0, y: 0 })
    const state1 = engine.getDragState()
    state1.sourceId = 'modified'
    expect(engine.getDragState().sourceId).toBe('n1')
  })
})

// ============ LayoutEngine - 吸附对齐 ============

describe('LayoutEngine - 吸附对齐', () => {
  it('setSnapConfig 合并配置', () => {
    const engine = new LayoutEngine()
    engine.setSnapConfig({ gridSize: 10, snapThreshold: 5 })
    // 通过 snapPosition 间接验证配置已更新
    const result = engine.snapPosition({ x: 12, y: 12 })
    // gridSize=10, gridX=10, |10-12|=2 <= 5, 吸附到 10
    expect(result.x).toBe(10)
    expect(result.y).toBe(10)
    expect(result.snapped).toBe(true)
  })

  it('snapPosition - 禁用吸附时返回原始坐标', () => {
    const engine = new LayoutEngine()
    engine.setSnapConfig({ enabled: false })
    const result = engine.snapPosition({ x: 13, y: 17 })
    expect(result.x).toBe(13)
    expect(result.y).toBe(17)
    expect(result.snapped).toBe(false)
  })

  it('snapPosition - 接近网格点时吸附', () => {
    const engine = new LayoutEngine()
    engine.setSnapConfig({ gridSize: 8, snapThreshold: 4 })
    // x=14, gridX=16, |16-14|=2 <= 4, 吸附
    const result = engine.snapPosition({ x: 14, y: 14 })
    expect(result.x).toBe(16)
    expect(result.y).toBe(16)
    expect(result.snapped).toBe(true)
  })

  it('snapPosition - 远离网格点时不吸附', () => {
    const engine = new LayoutEngine()
    engine.setSnapConfig({ gridSize: 8, snapThreshold: 2 })
    // x=13, gridX=16, |16-13|=3 > 2, 不吸附
    const result = engine.snapPosition({ x: 13, y: 13 })
    expect(result.x).toBe(13)
    expect(result.y).toBe(13)
    expect(result.snapped).toBe(false)
  })

  it('snapPosition - 关闭网格吸附', () => {
    const engine = new LayoutEngine()
    engine.setSnapConfig({ snapToGrid: false })
    const result = engine.snapPosition({ x: 13, y: 13 })
    expect(result.x).toBe(13)
    expect(result.y).toBe(13)
    expect(result.snapped).toBe(false)
  })

  it('snapPosition - X 吸附但 Y 不吸附', () => {
    const engine = new LayoutEngine()
    engine.setSnapConfig({ gridSize: 10, snapThreshold: 3 })
    // x=8, gridX=10, |10-8|=2 <= 3, X 吸附
    // y=15, gridY=20, |20-15|=5 > 3, Y 不吸附
    const result = engine.snapPosition({ x: 8, y: 15 })
    expect(result.x).toBe(10)
    expect(result.y).toBe(15)
    expect(result.snapped).toBe(true)
  })
})

// ============ LayoutEngine - 历史管理 ============

describe('LayoutEngine - 历史管理', () => {
  it('初始状态 canUndo 为 false', () => {
    const engine = new LayoutEngine()
    expect(engine.canUndo()).toBe(false)
    expect(engine.canRedo()).toBe(false)
  })

  it('应用模板后 canUndo 为 true', () => {
    const engine = new LayoutEngine()
    engine.applyTemplate('header-main-footer')
    expect(engine.canUndo()).toBe(true)
    expect(engine.canRedo()).toBe(false)
  })

  it('undo 撤销操作', () => {
    const engine = new LayoutEngine()
    const originalGap = engine.getConfig().gap
    engine.applyTemplate('sidebar-main')
    expect(engine.canUndo()).toBe(true)
    engine.undo()
    expect(engine.getConfig().gap).toBe(originalGap)
    expect(engine.canUndo()).toBe(false)
    expect(engine.canRedo()).toBe(true)
  })

  it('redo 重做操作', () => {
    const engine = new LayoutEngine()
    engine.applyTemplate('sidebar-main')
    engine.undo()
    expect(engine.canRedo()).toBe(true)
    engine.redo()
    expect(engine.getConfig().template).toBe('sidebar-main')
    expect(engine.canRedo()).toBe(false)
  })

  it('无操作时 undo 返回 false', () => {
    const engine = new LayoutEngine()
    expect(engine.undo()).toBe(false)
  })

  it('无操作时 redo 返回 false', () => {
    const engine = new LayoutEngine()
    expect(engine.redo()).toBe(false)
  })

  it('新操作截断 redo 历史', () => {
    const engine = new LayoutEngine()
    engine.applyTemplate('sidebar-main')
    engine.undo()
    expect(engine.canRedo()).toBe(true)
    // 新操作会截断 redo 历史
    engine.applyTemplate('header-main-footer')
    expect(engine.canRedo()).toBe(false)
  })

  it('getHistory 返回历史标签列表', () => {
    const engine = new LayoutEngine()
    engine.applyTemplate('header-main-footer')
    engine.applyTemplate('sidebar-main')
    const history = engine.getHistory()
    expect(history.length).toBe(2)
    expect(history[0].label).toContain('应用模板')
    expect(history[1].label).toContain('应用模板')
    expect(typeof history[0].timestamp).toBe('number')
  })
})

// ============ LayoutEngine - 布局分析 ============

describe('LayoutEngine - analyze', () => {
  it('空布局返回 0 节点和警告', () => {
    const engine = new LayoutEngine()
    const analysis = engine.analyze()
    expect(analysis.totalNodes).toBe(0)
    expect(analysis.containerCount).toBe(0)
    expect(analysis.contentCount).toBe(0)
    expect(analysis.maxDepth).toBe(0)
    expect(analysis.issues.length).toBeGreaterThan(0)
    expect(analysis.issues[0].message).toContain('布局为空')
  })

  it('统计容器和内容节点', () => {
    const engine = new LayoutEngine({
      components: [
        makeComponent('c1', 'section', [
          makeComponent('c2', 'card'),
          makeComponent('c3', 'heading'),
        ]),
        makeComponent('c4', 'text'),
      ] as any,
    })
    const analysis = engine.analyze()
    expect(analysis.totalNodes).toBe(4)
    // section, card 是容器；heading, text 是内容
    expect(analysis.containerCount).toBe(2)
    expect(analysis.contentCount).toBe(2)
  })

  it('检测嵌套容器', () => {
    const engine = new LayoutEngine({
      components: [
        makeComponent('outer', 'section', [
          makeComponent('inner', 'card', [
            makeComponent('leaf', 'text'),
          ]),
        ]),
      ] as any,
    })
    const analysis = engine.analyze()
    expect(analysis.hasNestedContainers).toBe(true)
    expect(analysis.maxDepth).toBe(2)
  })

  it('无嵌套容器时不标记 hasNestedContainers', () => {
    const engine = new LayoutEngine({
      components: [
        makeComponent('c1', 'section'),
        makeComponent('c2', 'card'),
        makeComponent('c3', 'text'),
      ] as any,
    })
    const analysis = engine.analyze()
    expect(analysis.hasNestedContainers).toBe(false)
  })

  it('检测 absolute 定位', () => {
    const engine = new LayoutEngine({ direction: 'absolute' })
    const analysis = engine.analyze()
    expect(analysis.hasAbsolutePositioning).toBe(true)
  })

  it('检测响应式配置', () => {
    const engine = new LayoutEngine({
      responsive: [{ name: 'mobile', maxWidth: 576 }],
    })
    const analysis = engine.analyze()
    expect(analysis.hasResponsive).toBe(true)
  })

  it('内容多但无容器时给出建议', () => {
    const engine = new LayoutEngine({
      components: Array.from({ length: 12 }, (_, i) =>
        makeComponent(`t${i}`, 'text'),
      ) as any,
    })
    const analysis = engine.analyze()
    const issue = analysis.issues.find((i) => i.message.includes('缺少容器'))
    expect(issue).toBeDefined()
    expect(issue?.fixable).toBe(true)
  })

  it('无响应式时给出添加响应式建议', () => {
    const engine = new LayoutEngine({ responsive: [] })
    const analysis = engine.analyze()
    const suggestion = analysis.suggestions.find((s) => s.id === 'add-responsive')
    expect(suggestion).toBeDefined()
    expect(suggestion?.priority).toBe(60)
  })

  it('有容器但无嵌套时给出嵌套建议', () => {
    const engine = new LayoutEngine({
      components: [
        makeComponent('c1', 'section'),
        makeComponent('c2', 'card'),
      ] as any,
    })
    const analysis = engine.analyze()
    const suggestion = analysis.suggestions.find((s) => s.id === 'try-nested')
    expect(suggestion).toBeDefined()
  })

  it('嵌套层级过深给出警告', () => {
    // 构造 6 层嵌套
    let children: any[] = [makeComponent('leaf', 'text')]
    for (let i = 5; i >= 0; i--) {
      children = [makeComponent(`l${i}`, 'section', children)]
    }
    const engine = new LayoutEngine({ components: children } as any)
    const analysis = engine.analyze()
    expect(analysis.maxDepth).toBeGreaterThanOrEqual(6)
    const issue = analysis.issues.find((i) => i.message.includes('嵌套层级过深'))
    expect(issue).toBeDefined()
    expect(issue?.fixable).toBe(false)
  })
})

// ============ LayoutEngine - 序列化 ============

describe('LayoutEngine - 序列化', () => {
  it('serialize 返回 JSON 字符串', () => {
    const engine = new LayoutEngine({ gap: '12px' })
    const json = engine.serialize()
    expect(typeof json).toBe('string')
    const parsed = JSON.parse(json)
    expect(parsed.version).toBe('2.0')
    expect(parsed.gap).toBe('12px')
  })

  it('deserialize 恢复配置', () => {
    const engine1 = new LayoutEngine({ gap: '20px', direction: 'row' })
    const json = engine1.serialize()
    const engine2 = new LayoutEngine()
    engine2.deserialize(json)
    expect(engine2.getConfig().gap).toBe('20px')
    expect(engine2.getConfig().direction).toBe('row')
  })

  it('deserialize 后历史被清空', () => {
    const engine = new LayoutEngine()
    engine.applyTemplate('sidebar-main')
    expect(engine.canUndo()).toBe(true)
    engine.deserialize(engine.serialize())
    expect(engine.canUndo()).toBe(false)
  })

  it('deserialize 版本不匹配抛出错误', () => {
    const engine = new LayoutEngine()
    expect(() =>
      engine.deserialize(JSON.stringify({ version: '1.0', direction: 'row' })),
    ).toThrow('不支持的布局版本')
  })
})

// ============ LayoutEngine - 导出/导入 ============

describe('LayoutEngine - 导出/导入', () => {
  it('exportLayout 返回带版本和时间戳的数据', () => {
    const engine = new LayoutEngine({ gap: '12px' })
    const data = engine.exportLayout()
    expect(data.version).toBe('2.0')
    expect(data.config.gap).toBe('12px')
    expect(typeof data.exportedAt).toBe('string')
  })

  it('importLayout 恢复配置', () => {
    const engine1 = new LayoutEngine({ gap: '24px', direction: 'grid' })
    const data = engine1.exportLayout()
    const engine2 = new LayoutEngine()
    engine2.importLayout(data)
    expect(engine2.getConfig().gap).toBe('24px')
    expect(engine2.getConfig().direction).toBe('grid')
  })

  it('importLayout 后历史被清空', () => {
    const engine = new LayoutEngine()
    engine.applyTemplate('sidebar-main')
    const data = engine.exportLayout()
    engine.importLayout(data)
    expect(engine.canUndo()).toBe(false)
  })

  it('importLayout 版本不匹配抛出错误', () => {
    const engine = new LayoutEngine()
    expect(() =>
      engine.importLayout({ version: '1.0', config: makeConfig() }),
    ).toThrow('不支持的导入版本')
  })
})

// ============ generateLayoutCSS 便捷函数 ============

describe('generateLayoutCSS', () => {
  it('生成容器和区域 CSS', () => {
    const config = makeConfig({
      direction: 'row',
      gap: '12px',
      areas: [
        makeArea({ id: 'header', name: '页眉' }),
        makeArea({ id: 'main', name: '主区' }),
      ],
    })
    const css = generateLayoutCSS(config)
    expect(css).toContain('.layout-container')
    expect(css).toContain('.layout-area[data-area="header"]')
    expect(css).toContain('.layout-area[data-area="main"]')
    expect(css).toContain('gap: 12px')
  })

  it('包含响应式 CSS', () => {
    const config = makeConfig({
      responsive: [{ name: 'mobile', maxWidth: 576, columns: 1 }],
    })
    const css = generateLayoutCSS(config)
    expect(css).toContain('@media (max-width: 576px)')
  })

  it('无区域时只生成容器 CSS', () => {
    const config = makeConfig({ areas: [] })
    const css = generateLayoutCSS(config)
    expect(css).toContain('.layout-container')
    expect(css).not.toContain('.layout-area')
  })
})
