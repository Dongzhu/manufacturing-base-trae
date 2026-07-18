// @vitest-environment jsdom
import { describe, it, expect, beforeEach, vi } from 'vitest'
import {
  DragDropManager,
  createDragDropManager,
  createDragHandle,
  createResizeHandles,
  highlightDropZone,
} from './dragDrop'
import type { DropTarget } from './dragDrop'

/**
 * layout/dragDrop.ts 测试：增强版拖放系统
 *
 * 测试范围：
 * - DragDropManager：拖拽生命周期（start/move/end/cancel）
 * - 事件订阅/取消订阅
 * - 网格吸附 / 元素吸附
 * - 放置目标注册与检测
 * - 放置位置判定（before/after/inside）
 * - 尺寸调整 startResize
 * - 状态查询 getState/isDragging/getDragType
 * - 配置 setSnapConfig/getSnapConfig
 * - 触摸事件 handleTouchStart/Move/End/Cancel
 * - 便捷函数 createDragDropManager/createDragHandle/createResizeHandles/highlightDropZone
 * - 边界：拖拽中再次 startDrag / 未拖拽时 cancelDrag
 */

function makeRect(left: number, top: number, width: number, height: number): DOMRect {
  return {
    left,
    top,
    right: left + width,
    bottom: top + height,
    width,
    height,
    x: left,
    y: top,
    toJSON: () => ({}),
  } as DOMRect
}

function makeDropTarget(id: string, rect: DOMRect, overrides: Partial<DropTarget> = {}): DropTarget {
  return {
    id,
    rect,
    element: document.createElement('div'),
    accepts: ['palette'],
    canDrop: true,
    dropPosition: 'inside',
    ...overrides,
  }
}

describe('DragDropManager - 初始状态', () => {
  it('初始 isDragging 为 false', () => {
    const mgr = new DragDropManager()
    expect(mgr.isDragging()).toBe(false)
  })

  it('初始 getDragType 返回 null', () => {
    const mgr = new DragDropManager()
    expect(mgr.getDragType()).toBeNull()
  })

  it('初始 getState 返回默认状态', () => {
    const mgr = new DragDropManager()
    const state = mgr.getState()
    expect(state.isDragging).toBe(false)
    expect(state.dragType).toBe('palette')
    expect(state.sourceId).toBeNull()
    expect(state.targetId).toBeNull()
    expect(state.dropPosition).toBeNull()
    expect(state.dragOffset).toEqual({ x: 0, y: 0 })
    expect(state.ghostPosition).toBeNull()
  })

  it('getSnapConfig 返回默认配置', () => {
    const mgr = new DragDropManager()
    const cfg = mgr.getSnapConfig()
    expect(cfg.enabled).toBe(true)
    expect(cfg.gridSize).toBe(8)
    expect(cfg.snapToGrid).toBe(true)
    expect(cfg.snapToElements).toBe(true)
    expect(cfg.snapThreshold).toBe(8)
    expect(cfg.showGuides).toBe(true)
  })
})

describe('DragDropManager - 事件订阅', () => {
  it('on 订阅后能收到事件', () => {
    const mgr = new DragDropManager()
    const cb = vi.fn()
    mgr.on('start', cb)
    mgr.startDrag('palette', 'src1')
    expect(cb).toHaveBeenCalledOnce()
    expect(cb).toHaveBeenCalledWith(expect.objectContaining({
      type: 'start',
      dragType: 'palette',
      sourceId: 'src1',
    }))
    mgr.cancelDrag()
  })

  it('on 返回取消订阅函数', () => {
    const mgr = new DragDropManager()
    const cb = vi.fn()
    const unsubscribe = mgr.on('start', cb)
    expect(typeof unsubscribe).toBe('function')
    unsubscribe()
    mgr.startDrag('palette', 'src1')
    expect(cb).not.toHaveBeenCalled()
    // 清理
    if (mgr.isDragging()) mgr.cancelDrag()
  })

  it('多个回调都被触发', () => {
    const mgr = new DragDropManager()
    const cb1 = vi.fn()
    const cb2 = vi.fn()
    mgr.on('start', cb1)
    mgr.on('start', cb2)
    mgr.startDrag('palette', 'src1')
    expect(cb1).toHaveBeenCalledOnce()
    expect(cb2).toHaveBeenCalledOnce()
    mgr.cancelDrag()
  })
})

describe('DragDropManager - startDrag', () => {
  it('startDrag 设置 isDragging=true', () => {
    const mgr = new DragDropManager()
    mgr.startDrag('reorder', 'node1')
    expect(mgr.isDragging()).toBe(true)
    expect(mgr.getDragType()).toBe('reorder')
    mgr.cancelDrag()
  })

  it('startDrag 设置 sourceId', () => {
    const mgr = new DragDropManager()
    mgr.startDrag('palette', 'palette-item-1')
    expect(mgr.getState().sourceId).toBe('palette-item-1')
    mgr.cancelDrag()
  })

  it('拖拽中再次 startDrag 被忽略', () => {
    const mgr = new DragDropManager()
    const cb1 = vi.fn()
    const cb2 = vi.fn()
    mgr.on('start', cb1)
    mgr.startDrag('palette', 'src1')
    mgr.on('start', cb2) // 第二次订阅
    mgr.startDrag('reorder', 'src2') // 应被忽略
    expect(cb1).toHaveBeenCalledOnce() // 只触发一次
    expect(mgr.getState().sourceId).toBe('src1')
    expect(mgr.getDragType()).toBe('palette')
    mgr.cancelDrag()
  })

  it('startDrag 支持 offset 参数', () => {
    const mgr = new DragDropManager()
    mgr.startDrag('move', 'n1', { offset: { x: 10, y: 20 } })
    expect(mgr.getState().dragOffset).toEqual({ x: 10, y: 20 })
    mgr.cancelDrag()
  })

  it('未提供 offset 时默认 {x:0,y:0}', () => {
    const mgr = new DragDropManager()
    mgr.startDrag('move', 'n1')
    expect(mgr.getState().dragOffset).toEqual({ x: 0, y: 0 })
    mgr.cancelDrag()
  })

  it('startDrag 后 ghostPosition 仍为 null', () => {
    const mgr = new DragDropManager()
    mgr.startDrag('palette', 'n1')
    expect(mgr.getState().ghostPosition).toBeNull()
    mgr.cancelDrag()
  })

  it('startDrag 创建幽灵元素到 document.body', () => {
    const mgr = new DragDropManager()
    mgr.startDrag('palette', 'n1', { ghostContent: '<span>ghost</span>' })
    const ghost = document.body.querySelector('.layout-drag-ghost')
    expect(ghost).not.toBeNull()
    expect(ghost!.innerHTML).toContain('ghost')
    mgr.cancelDrag()
  })

  it('startDrag 创建吸附辅助线容器', () => {
    const mgr = new DragDropManager()
    mgr.startDrag('palette', 'n1')
    const guides = document.body.querySelector('.layout-snap-guides')
    expect(guides).not.toBeNull()
    mgr.cancelDrag()
  })

  it('startDrag 后绑定全局 mousemove/mouseup 监听', () => {
    const addSpy = vi.spyOn(document, 'addEventListener')
    const mgr = new DragDropManager()
    mgr.startDrag('palette', 'n1')
    expect(addSpy).toHaveBeenCalledWith('mousemove', expect.any(Function))
    expect(addSpy).toHaveBeenCalledWith('mouseup', expect.any(Function))
    expect(addSpy).toHaveBeenCalledWith('keydown', expect.any(Function))
    addSpy.mockRestore()
    mgr.cancelDrag()
  })
})

describe('DragDropManager - 鼠标移动与吸附', () => {
  it('mousemove 触发 move 事件并更新 ghostPosition', () => {
    const mgr = new DragDropManager()
    // 关闭吸附以便验证原始坐标传递
    mgr.setSnapConfig({ enabled: false })
    const moveCb = vi.fn()
    mgr.on('move', moveCb)
    mgr.startDrag('move', 'n1', { offset: { x: 0, y: 0 } })

    // 模拟 mousemove 事件
    const moveEvent = new MouseEvent('mousemove', { clientX: 100, clientY: 50, movementX: 5, movementY: 3 })
    document.dispatchEvent(moveEvent)

    expect(moveCb).toHaveBeenCalled()
    const data = moveCb.mock.calls[0][0]
    expect(data.type).toBe('move')
    expect(data.position.x).toBe(100)
    expect(data.position.y).toBe(50)
    expect(data.delta.x).toBe(5)
    expect(data.delta.y).toBe(3)
    expect(mgr.getState().ghostPosition).toEqual({ x: 100, y: 50 })
    mgr.cancelDrag()
  })

  it('网格吸附 - 接近网格点时吸附到网格', () => {
    const mgr = new DragDropManager()
    mgr.setSnapConfig({ snapToElements: false, snapToGrid: true, gridSize: 8, snapThreshold: 8 })
    mgr.startDrag('move', 'n1', { offset: { x: 0, y: 0 } })

    // clientX=14, gridSize=8 -> gridX=16, |16-14|=2 <= 8 吸附
    const moveEvent = new MouseEvent('mousemove', { clientX: 14, clientY: 14, movementX: 0, movementY: 0 })
    document.dispatchEvent(moveEvent)

    // ghostPosition 应该是 16,16（吸附后）
    const ghost = mgr.getState().ghostPosition
    expect(ghost!.x).toBe(16)
    expect(ghost!.y).toBe(16)
    mgr.cancelDrag()
  })

  it('网格吸附 - 远离网格点时不吸附', () => {
    const mgr = new DragDropManager()
    // gridSize=8, threshold=2 -> 离最近网格点超过 2 不吸附
    mgr.setSnapConfig({ snapToElements: false, snapToGrid: true, gridSize: 8, snapThreshold: 2 })
    mgr.startDrag('move', 'n1', { offset: { x: 0, y: 0 } })

    // clientX=15, gridX=16, |16-15|=1 <= 2 吸附
    // clientX=13, gridX=8 or 16, |8-13|=5 > 2 不吸附
    const moveEvent = new MouseEvent('mousemove', { clientX: 13, clientY: 13, movementX: 0, movementY: 0 })
    document.dispatchEvent(moveEvent)

    const ghost = mgr.getState().ghostPosition
    expect(ghost!.x).toBe(13) // 不吸附
    expect(ghost!.y).toBe(13)
    mgr.cancelDrag()
  })

  it('禁用吸附时位置为原始位置', () => {
    const mgr = new DragDropManager()
    mgr.setSnapConfig({ enabled: false })
    mgr.startDrag('move', 'n1', { offset: { x: 0, y: 0 } })

    const moveEvent = new MouseEvent('mousemove', { clientX: 17, clientY: 19, movementX: 0, movementY: 0 })
    document.dispatchEvent(moveEvent)

    const ghost = mgr.getState().ghostPosition
    expect(ghost!.x).toBe(17)
    expect(ghost!.y).toBe(19)
    mgr.cancelDrag()
  })

  it('offset 影响位置计算', () => {
    const mgr = new DragDropManager()
    mgr.setSnapConfig({ enabled: false })
    mgr.startDrag('move', 'n1', { offset: { x: 10, y: 5 } })

    // position.x = clientX - offset.x = 100 - 10 = 90
    const moveEvent = new MouseEvent('mousemove', { clientX: 100, clientY: 50, movementX: 0, movementY: 0 })
    document.dispatchEvent(moveEvent)

    expect(mgr.getState().ghostPosition).toEqual({ x: 90, y: 45 })
    mgr.cancelDrag()
  })
})

describe('DragDropManager - 元素吸附', () => {
  it('接近 dropTarget 左边缘时吸附到 left', () => {
    const mgr = new DragDropManager()
    mgr.setSnapConfig({ snapToGrid: false, snapToElements: true, snapThreshold: 8 })
    mgr.registerDropTarget(makeDropTarget('t1', makeRect(100, 100, 200, 100)))
    mgr.startDrag('move', 'n1', { offset: { x: 0, y: 0 } })

    // clientX=102, 距离 left=100 为 2 <= 8 吸附到 100
    const moveEvent = new MouseEvent('mousemove', { clientX: 102, clientY: 200, movementX: 0, movementY: 0 })
    document.dispatchEvent(moveEvent)

    const ghost = mgr.getState().ghostPosition
    expect(ghost!.x).toBe(100)
    mgr.cancelDrag()
  })

  it('接近 dropTarget 右边缘时吸附到 right', () => {
    const mgr = new DragDropManager()
    mgr.setSnapConfig({ snapToGrid: false, snapToElements: true, snapThreshold: 8 })
    // rect: left=100, width=200, right=300
    mgr.registerDropTarget(makeDropTarget('t1', makeRect(100, 100, 200, 100)))
    mgr.startDrag('move', 'n1', { offset: { x: 0, y: 0 } })

    // clientX=298, 距离 right=300 为 2 吸附到 300
    const moveEvent = new MouseEvent('mousemove', { clientX: 298, clientY: 200, movementX: 0, movementY: 0 })
    document.dispatchEvent(moveEvent)

    expect(mgr.getState().ghostPosition!.x).toBe(300)
    mgr.cancelDrag()
  })

  it('接近 dropTarget 中心 X 时吸附到中心', () => {
    const mgr = new DragDropManager()
    mgr.setSnapConfig({ snapToGrid: false, snapToElements: true, snapThreshold: 8 })
    // rect: left=100, width=200, centerX=200
    mgr.registerDropTarget(makeDropTarget('t1', makeRect(100, 100, 200, 100)))
    mgr.startDrag('move', 'n1', { offset: { x: 0, y: 0 } })

    // clientX=202, 距离 centerX=200 为 2 吸附到 200
    const moveEvent = new MouseEvent('mousemove', { clientX: 202, clientY: 50, movementX: 0, movementY: 0 })
    document.dispatchEvent(moveEvent)

    expect(mgr.getState().ghostPosition!.x).toBe(200)
    mgr.cancelDrag()
  })

  it('接近 dropTarget 顶部时吸附到 top', () => {
    const mgr = new DragDropManager()
    mgr.setSnapConfig({ snapToGrid: false, snapToElements: true, snapThreshold: 8 })
    mgr.registerDropTarget(makeDropTarget('t1', makeRect(100, 100, 200, 100)))
    mgr.startDrag('move', 'n1', { offset: { x: 0, y: 0 } })

    // clientY=102, 距离 top=100 为 2 吸附到 100
    const moveEvent = new MouseEvent('mousemove', { clientX: 50, clientY: 102, movementX: 0, movementY: 0 })
    document.dispatchEvent(moveEvent)

    expect(mgr.getState().ghostPosition!.y).toBe(100)
    mgr.cancelDrag()
  })
})

describe('DragDropManager - 放置目标检测', () => {
  it('鼠标在 target 内时设置 targetId', () => {
    const mgr = new DragDropManager()
    mgr.setSnapConfig({ enabled: false })
    mgr.registerDropTarget(makeDropTarget('t1', makeRect(100, 100, 200, 100)))
    mgr.startDrag('move', 'n1', { offset: { x: 0, y: 0 } })

    // 中心点
    const moveEvent = new MouseEvent('mousemove', { clientX: 200, clientY: 150, movementX: 0, movementY: 0 })
    document.dispatchEvent(moveEvent)

    expect(mgr.getState().targetId).toBe('t1')
    expect(mgr.getState().dropPosition).toBe('inside')
    mgr.cancelDrag()
  })

  it('鼠标在 target 左侧 20% 区域时 dropPosition=before', () => {
    const mgr = new DragDropManager()
    mgr.setSnapConfig({ enabled: false })
    // rect: left=100, width=200, 20% boundary = 100 + 40 = 140
    mgr.registerDropTarget(makeDropTarget('t1', makeRect(100, 100, 200, 100)))
    mgr.startDrag('move', 'n1', { offset: { x: 0, y: 0 } })

    // clientX=110 -> relativeX = (110-100)/200 = 0.05 < 0.2 -> before
    const moveEvent = new MouseEvent('mousemove', { clientX: 110, clientY: 150, movementX: 0, movementY: 0 })
    document.dispatchEvent(moveEvent)

    expect(mgr.getState().targetId).toBe('t1')
    expect(mgr.getState().dropPosition).toBe('before')
    mgr.cancelDrag()
  })

  it('鼠标在 target 右侧 80% 后时 dropPosition=after', () => {
    const mgr = new DragDropManager()
    mgr.setSnapConfig({ enabled: false })
    mgr.registerDropTarget(makeDropTarget('t1', makeRect(100, 100, 200, 100)))
    mgr.startDrag('move', 'n1', { offset: { x: 0, y: 0 } })

    // clientX=290 -> relativeX = (290-100)/200 = 0.95 > 0.8 -> after
    const moveEvent = new MouseEvent('mousemove', { clientX: 290, clientY: 150, movementX: 0, movementY: 0 })
    document.dispatchEvent(moveEvent)

    expect(mgr.getState().dropPosition).toBe('after')
    mgr.cancelDrag()
  })

  it('鼠标在 target 顶部 20% 区域时 dropPosition=before', () => {
    const mgr = new DragDropManager()
    mgr.setSnapConfig({ enabled: false })
    // rect: left=100, top=100, width=200, height=100
    // 中心 X=200, relativeY=(110-100)/100=0.1 < 0.2 -> before
    mgr.registerDropTarget(makeDropTarget('t1', makeRect(100, 100, 200, 100)))
    mgr.startDrag('move', 'n1', { offset: { x: 0, y: 0 } })

    const moveEvent = new MouseEvent('mousemove', { clientX: 200, clientY: 110, movementX: 0, movementY: 0 })
    document.dispatchEvent(moveEvent)

    expect(mgr.getState().dropPosition).toBe('before')
    mgr.cancelDrag()
  })

  it('鼠标在 target 外时 targetId=null', () => {
    const mgr = new DragDropManager()
    mgr.setSnapConfig({ enabled: false })
    mgr.registerDropTarget(makeDropTarget('t1', makeRect(100, 100, 200, 100)))
    mgr.startDrag('move', 'n1', { offset: { x: 0, y: 0 } })

    const moveEvent = new MouseEvent('mousemove', { clientX: 500, clientY: 500, movementX: 0, movementY: 0 })
    document.dispatchEvent(moveEvent)

    expect(mgr.getState().targetId).toBeNull()
    expect(mgr.getState().dropPosition).toBeNull()
    mgr.cancelDrag()
  })

  it('canDrop=false 的 target 被忽略', () => {
    const mgr = new DragDropManager()
    mgr.setSnapConfig({ enabled: false })
    mgr.registerDropTarget(makeDropTarget('t1', makeRect(100, 100, 200, 100), { canDrop: false }))
    mgr.startDrag('move', 'n1', { offset: { x: 0, y: 0 } })

    const moveEvent = new MouseEvent('mousemove', { clientX: 200, clientY: 150, movementX: 0, movementY: 0 })
    document.dispatchEvent(moveEvent)

    expect(mgr.getState().targetId).toBeNull()
    mgr.cancelDrag()
  })

  it('多个 target 重叠时选最近的（中心距离最小）', () => {
    const mgr = new DragDropManager()
    mgr.setSnapConfig({ enabled: false })
    // t1 中心 (200, 150)，t2 中心 (210, 150)
    mgr.registerDropTarget(makeDropTarget('t1', makeRect(100, 100, 200, 100)))
    mgr.registerDropTarget(makeDropTarget('t2', makeRect(110, 100, 200, 100)))
    mgr.startDrag('move', 'n1', { offset: { x: 0, y: 0 } })

    // 鼠标在 (215, 150)，距 t2 中心 (210,150) = 5；距 t1 中心 (200,150) = 15
    const moveEvent = new MouseEvent('mousemove', { clientX: 215, clientY: 150, movementX: 0, movementY: 0 })
    document.dispatchEvent(moveEvent)

    expect(mgr.getState().targetId).toBe('t2')
    mgr.cancelDrag()
  })
})

describe('DragDropManager - 拖拽结束与取消', () => {
  it('mouseup 触发 end 事件并清理', () => {
    const mgr = new DragDropManager()
    const endCb = vi.fn()
    mgr.on('end', endCb)
    mgr.startDrag('move', 'n1')

    const upEvent = new MouseEvent('mouseup', { clientX: 100, clientY: 100 })
    document.dispatchEvent(upEvent)

    expect(endCb).toHaveBeenCalledOnce()
    expect(endCb.mock.calls[0][0]).toEqual(expect.objectContaining({
      type: 'end',
      sourceId: 'n1',
      position: { x: 100, y: 100 },
    }))
    expect(mgr.isDragging()).toBe(false)
  })

  it('cancelDrag 触发 cancel 事件', () => {
    const mgr = new DragDropManager()
    const cancelCb = vi.fn()
    mgr.on('cancel', cancelCb)
    mgr.startDrag('move', 'n1')
    mgr.cancelDrag()

    expect(cancelCb).toHaveBeenCalledOnce()
    expect(cancelCb.mock.calls[0][0]).toEqual(expect.objectContaining({
      type: 'cancel',
      sourceId: 'n1',
    }))
    expect(mgr.isDragging()).toBe(false)
  })

  it('未拖拽时 cancelDrag 不抛错也不触发事件', () => {
    const mgr = new DragDropManager()
    const cancelCb = vi.fn()
    mgr.on('cancel', cancelCb)
    expect(() => mgr.cancelDrag()).not.toThrow()
    expect(cancelCb).not.toHaveBeenCalled()
  })

  it('cleanup 移除幽灵元素', () => {
    const mgr = new DragDropManager()
    mgr.startDrag('palette', 'n1', { ghostContent: 'ghost' })
    expect(document.body.querySelector('.layout-drag-ghost')).not.toBeNull()
    mgr.cancelDrag()
    expect(document.body.querySelector('.layout-drag-ghost')).toBeNull()
  })

  it('cleanup 移除吸附辅助线容器', () => {
    const mgr = new DragDropManager()
    mgr.startDrag('palette', 'n1')
    expect(document.body.querySelector('.layout-snap-guides')).not.toBeNull()
    mgr.cancelDrag()
    expect(document.body.querySelector('.layout-snap-guides')).toBeNull()
  })

  it('cleanup 后解绑全局事件监听', () => {
    const removeSpy = vi.spyOn(document, 'removeEventListener')
    const mgr = new DragDropManager()
    mgr.startDrag('palette', 'n1')
    mgr.cancelDrag()
    expect(removeSpy).toHaveBeenCalledWith('mousemove', expect.any(Function))
    expect(removeSpy).toHaveBeenCalledWith('mouseup', expect.any(Function))
    expect(removeSpy).toHaveBeenCalledWith('keydown', expect.any(Function))
    removeSpy.mockRestore()
  })

  it('Escape 键取消拖拽', () => {
    const mgr = new DragDropManager()
    const cancelCb = vi.fn()
    mgr.on('cancel', cancelCb)
    mgr.startDrag('palette', 'n1')

    const escEvent = new KeyboardEvent('keydown', { key: 'Escape' })
    document.dispatchEvent(escEvent)

    expect(cancelCb).toHaveBeenCalledOnce()
    expect(mgr.isDragging()).toBe(false)
  })
})

describe('DragDropManager - 放置目标管理', () => {
  it('registerDropTarget 注册目标', () => {
    const mgr = new DragDropManager()
    const target = makeDropTarget('t1', makeRect(0, 0, 100, 100))
    mgr.registerDropTarget(target)
    expect(mgr.getDropTarget('t1')).toBe(target)
  })

  it('unregisterDropTarget 删除目标', () => {
    const mgr = new DragDropManager()
    mgr.registerDropTarget(makeDropTarget('t1', makeRect(0, 0, 100, 100)))
    mgr.unregisterDropTarget('t1')
    expect(mgr.getDropTarget('t1')).toBeUndefined()
  })

  it('updateDropTargetRect 更新目标的 rect', () => {
    const mgr = new DragDropManager()
    const origRect = makeRect(0, 0, 100, 100)
    mgr.registerDropTarget(makeDropTarget('t1', origRect))
    const newRect = makeRect(50, 50, 200, 200)
    mgr.updateDropTargetRect('t1', newRect)
    expect(mgr.getDropTarget('t1')!.rect).toBe(newRect)
  })

  it('updateDropTargetRect 不存在的目标不抛错', () => {
    const mgr = new DragDropManager()
    expect(() => mgr.updateDropTargetRect('nonexistent', makeRect(0, 0, 10, 10))).not.toThrow()
  })

  it('getDropTarget 不存在返回 undefined', () => {
    const mgr = new DragDropManager()
    expect(mgr.getDropTarget('nonexistent')).toBeUndefined()
  })
})

describe('DragDropManager - startResize', () => {
  it('startResize 设置 dragType=resize', () => {
    const mgr = new DragDropManager()
    mgr.startResize('n1', 'se', makeRect(0, 0, 100, 100), { x: 100, y: 100 })
    expect(mgr.isDragging()).toBe(true)
    expect(mgr.getDragType()).toBe('resize')
    expect(mgr.getState().sourceId).toBe('n1')
    expect(mgr.getState().dragOffset).toEqual({ x: 100, y: 100 })
    mgr.cancelDrag()
  })

  it('startResize 绑定全局事件', () => {
    const addSpy = vi.spyOn(document, 'addEventListener')
    const mgr = new DragDropManager()
    mgr.startResize('n1', 'se', makeRect(0, 0, 100, 100), { x: 0, y: 0 })
    expect(addSpy).toHaveBeenCalledWith('mousemove', expect.any(Function))
    addSpy.mockRestore()
    mgr.cancelDrag()
  })
})

describe('DragDropManager - 配置', () => {
  it('setSnapConfig 部分更新配置', () => {
    const mgr = new DragDropManager()
    mgr.setSnapConfig({ gridSize: 16, snapThreshold: 4 })
    const cfg = mgr.getSnapConfig()
    expect(cfg.gridSize).toBe(16)
    expect(cfg.snapThreshold).toBe(4)
    // 未传入的字段保持原值
    expect(cfg.enabled).toBe(true)
    expect(cfg.snapToGrid).toBe(true)
  })

  it('getSnapConfig 返回副本（修改不影响内部状态）', () => {
    const mgr = new DragDropManager()
    const cfg = mgr.getSnapConfig()
    cfg.gridSize = 999
    expect(mgr.getSnapConfig().gridSize).toBe(8)
  })

  it('getState 返回副本', () => {
    const mgr = new DragDropManager()
    const state = mgr.getState()
    state.sourceId = 'modified'
    expect(mgr.getState().sourceId).toBeNull()
  })
})

describe('DragDropManager - 放置指示器', () => {
  it('createDropIndicator - inside 样式含 dashed border', () => {
    const mgr = new DragDropManager()
    const indicator = mgr.createDropIndicator('t1', 'inside')
    expect(indicator.className).toContain('drop-indicator-inside')
    expect(indicator.style.border).toContain('dashed')
  })

  it('createDropIndicator - before 样式 top:-2px', () => {
    const mgr = new DragDropManager()
    const indicator = mgr.createDropIndicator('t1', 'before')
    expect(indicator.className).toContain('drop-indicator-before')
    expect(indicator.style.top).toBe('-2px')
  })

  it('createDropIndicator - after 样式 bottom:-2px', () => {
    const mgr = new DragDropManager()
    const indicator = mgr.createDropIndicator('t1', 'after')
    expect(indicator.className).toContain('drop-indicator-after')
    expect(indicator.style.bottom).toBe('-2px')
  })
})

describe('DragDropManager - 触摸事件', () => {
  function makeTouchEvent(type: string, x: number, y: number): TouchEvent {
    const touch = { clientX: x, clientY: y } as Touch
    return {
      type,
      touches: type === 'touchend' || type === 'touchcancel' ? [] : [touch],
      changedTouches: [touch],
      preventDefault: vi.fn(),
    } as unknown as TouchEvent
  }

  it('handleTouchStart 设置 touchState', () => {
    const mgr = new DragDropManager()
    mgr.handleTouchStart(makeTouchEvent('touchstart', 100, 100), 'n1')
    // isTouchDragging 需要 hasMoved=true
    expect(mgr.isTouchDragging()).toBe(false)
  })

  it('handleTouchMove 移动超过 10px 后激活拖拽', () => {
    const mgr = new DragDropManager()
    const startCb = vi.fn()
    mgr.on('start', startCb)
    mgr.handleTouchStart(makeTouchEvent('touchstart', 100, 100), 'n1')
    mgr.handleTouchMove(makeTouchEvent('touchmove', 120, 100)) // dx=20 > 10

    expect(mgr.isDragging()).toBe(true)
    expect(startCb).toHaveBeenCalled()
    mgr.cancelDrag()
  })

  it('handleTouchMove 长按超过 300ms 后激活拖拽', () => {
    const mgr = new DragDropManager()
    mgr.handleTouchStart(makeTouchEvent('touchstart', 100, 100), 'n1')
    // 等待超过 300ms
    return new Promise<void>((resolve) => {
      setTimeout(() => {
        mgr.handleTouchMove(makeTouchEvent('touchmove', 100, 100)) // 没移动但已超时
        expect(mgr.isDragging()).toBe(true)
        mgr.cancelDrag()
        resolve()
      }, 320)
    })
  })

  it('handleTouchMove 未达到激活条件不触发拖拽', () => {
    const mgr = new DragDropManager()
    mgr.handleTouchStart(makeTouchEvent('touchstart', 100, 100), 'n1')
    mgr.handleTouchMove(makeTouchEvent('touchmove', 105, 100)) // dx=5 < 10
    expect(mgr.isDragging()).toBe(false)
  })

  it('handleTouchEnd 触发 end 事件', () => {
    const mgr = new DragDropManager()
    const endCb = vi.fn()
    mgr.on('end', endCb)
    mgr.handleTouchStart(makeTouchEvent('touchstart', 100, 100), 'n1')
    mgr.handleTouchMove(makeTouchEvent('touchmove', 120, 100))
    mgr.handleTouchEnd(makeTouchEvent('touchend', 130, 100))

    expect(endCb).toHaveBeenCalled()
    expect(mgr.isDragging()).toBe(false)
  })

  it('handleTouchEnd 未激活拖拽时不触发 end 事件', () => {
    const mgr = new DragDropManager()
    const endCb = vi.fn()
    mgr.on('end', endCb)
    mgr.handleTouchStart(makeTouchEvent('touchstart', 100, 100), 'n1')
    mgr.handleTouchEnd(makeTouchEvent('touchend', 100, 100))
    expect(endCb).not.toHaveBeenCalled()
  })

  it('handleTouchCancel 清理状态', () => {
    const mgr = new DragDropManager()
    mgr.handleTouchStart(makeTouchEvent('touchstart', 100, 100), 'n1')
    mgr.handleTouchMove(makeTouchEvent('touchmove', 120, 100))
    mgr.handleTouchCancel()

    expect(mgr.isDragging()).toBe(false)
    expect(mgr.isTouchDragging()).toBe(false)
  })

  it('handleTouchEnd 无触摸状态时不抛错', () => {
    const mgr = new DragDropManager()
    expect(() => mgr.handleTouchEnd(makeTouchEvent('touchend', 100, 100))).not.toThrow()
  })

  it('handleTouchCancel 无触摸状态时不抛错', () => {
    const mgr = new DragDropManager()
    expect(() => mgr.handleTouchCancel()).not.toThrow()
  })

  it('isTouchDragging 需 hasMoved=true', () => {
    const mgr = new DragDropManager()
    mgr.handleTouchStart(makeTouchEvent('touchstart', 100, 100), 'n1')
    expect(mgr.isTouchDragging()).toBe(false)
    mgr.handleTouchMove(makeTouchEvent('touchmove', 120, 100))
    expect(mgr.isTouchDragging()).toBe(true)
    mgr.handleTouchEnd(makeTouchEvent('touchend', 130, 100))
    expect(mgr.isTouchDragging()).toBe(false)
  })

  it('触摸幽灵元素被附加到 body', () => {
    const mgr = new DragDropManager()
    mgr.handleTouchStart(
      makeTouchEvent('touchstart', 100, 100),
      'n1',
      { ghostContent: '<span>touch-ghost</span>' },
    )
    mgr.handleTouchMove(makeTouchEvent('touchmove', 120, 100))
    const ghost = document.body.querySelector('.touch-drag-ghost')
    expect(ghost).not.toBeNull()
    mgr.handleTouchEnd(makeTouchEvent('touchend', 130, 100))
    // 结束后幽灵被移除
    expect(document.body.querySelector('.touch-drag-ghost')).toBeNull()
  })
})

describe('createDragDropManager', () => {
  it('返回 DragDropManager 实例', () => {
    const mgr = createDragDropManager()
    expect(mgr).toBeInstanceOf(DragDropManager)
  })

  it('每次返回新实例', () => {
    const m1 = createDragDropManager()
    const m2 = createDragDropManager()
    expect(m1).not.toBe(m2)
  })
})

describe('createDragHandle', () => {
  it('返回带 layout-drag-handle class 的 div', () => {
    const handle = createDragHandle()
    expect(handle.tagName).toBe('DIV')
    expect(handle.className).toBe('layout-drag-handle')
  })

  it('包含 cursor: grab 样式', () => {
    const handle = createDragHandle()
    expect(handle.style.cursor).toBe('grab')
  })

  it('默认 opacity 为 0', () => {
    const handle = createDragHandle()
    expect(handle.style.opacity).toBe('0')
  })
})

describe('createResizeHandles', () => {
  it('返回 8 个手柄', () => {
    const handles = createResizeHandles()
    expect(handles).toHaveLength(8)
  })

  it('每个手柄都有 direction 数据属性', () => {
    const handles = createResizeHandles()
    const directions = handles.map(h => h.dataset.direction)
    expect(directions).toEqual(['n', 's', 'e', 'w', 'ne', 'nw', 'se', 'sw'])
  })

  it('每个手柄有正确的 className', () => {
    const handles = createResizeHandles()
    for (const h of handles) {
      expect(h.className).toMatch(/^resize-handle resize-handle-(n|s|e|w|ne|nw|se|sw)$/)
    }
  })

  it('每个手柄有 cursor 样式', () => {
    const handles = createResizeHandles()
    for (const h of handles) {
      expect(h.style.cursor).toMatch(/-resize$/)
    }
  })
})

describe('highlightDropZone', () => {
  it('active=true 设置高亮样式', () => {
    const el = document.createElement('div')
    highlightDropZone(el, true)
    expect(el.style.outline).toContain('dashed')
    expect(el.style.outlineOffset).toBe('-2px')
    expect(el.style.backgroundColor).not.toBe('')
  })

  it('active=false 清除高亮样式', () => {
    const el = document.createElement('div')
    highlightDropZone(el, true)
    highlightDropZone(el, false)
    expect(el.style.outline).toBe('')
    expect(el.style.outlineOffset).toBe('')
    expect(el.style.backgroundColor).toBe('')
  })
})
