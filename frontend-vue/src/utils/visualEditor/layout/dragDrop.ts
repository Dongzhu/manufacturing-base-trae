/**
 * layout/dragDrop.ts
 *
 * 增强版拖放系统
 * 支持：
 * 1. 从面板拖拽组件到画布
 * 2. 画布内组件重排序
 * 3. 跨容器拖拽
 * 4. 组件尺寸调整
 * 5. 绝对定位自由移动
 * 6. 吸附对齐（网格/元素）
 * 7. 拖拽预览和放置指示器
 */

import type { DragState, SnapConfig } from './types'

// ============ 拖拽事件类型 ============
export type DragEventType = 'start' | 'move' | 'end' | 'cancel'

export interface DragEvent {
  type: DragEventType
  dragType: DragState['dragType']
  sourceId: string
  targetId?: string
  dropPosition?: 'before' | 'after' | 'inside'
  position: { x: number; y: number }
  delta: { x: number; y: number }
  originalEvent: MouseEvent | TouchEvent
}

// ============ 放置目标信息 ============
export interface DropTarget {
  id: string
  rect: DOMRect
  element: HTMLElement
  accepts: string[]
  canDrop: boolean
  dropPosition: 'before' | 'after' | 'inside'
}

// ============ 吸附结果 ============
export interface SnapResult {
  x: number
  y: number
  snapped: boolean
  guides: SnapGuide[]
}

export interface SnapGuide {
  type: 'horizontal' | 'vertical'
  position: number
  from: number
  to: number
  targetId?: string
}

// ============ 拖放管理器 ============
export class DragDropManager {
  private state: DragState = {
    isDragging: false,
    dragType: 'palette',
    sourceId: null,
    targetId: null,
    dropPosition: null,
    dragOffset: { x: 0, y: 0 },
    ghostPosition: null,
  }

  private snapConfig: SnapConfig = {
    enabled: true,
    gridSize: 8,
    snapToGrid: true,
    snapToElements: true,
    snapThreshold: 8,
    showGuides: true,
  }

  private dropTargets: Map<string, DropTarget> = new Map()
  private listeners: Map<string, Set<(event: DragEvent) => void>> = new Map()
  private ghostElement: HTMLElement | null = null
  private guidesElement: HTMLElement | null = null

  // ============ 事件监听 ============

  on(event: string, callback: (event: DragEvent) => void) {
    if (!this.listeners.has(event)) {
      this.listeners.set(event, new Set())
    }
    this.listeners.get(event)!.add(callback)
    return () => this.listeners.get(event)?.delete(callback)
  }

  private emit(event: string, data: DragEvent) {
    this.listeners.get(event)?.forEach((cb) => cb(data))
  }

  // ============ 拖拽开始 ============

  startDrag(
    type: DragState['dragType'],
    sourceId: string,
    options: {
      offset?: { x: number; y: number }
      ghostContent?: HTMLElement | string
      sourceElement?: HTMLElement
    } = {},
  ) {
    if (this.state.isDragging) return

    this.state = {
      isDragging: true,
      dragType: type,
      sourceId,
      targetId: null,
      dropPosition: null,
      dragOffset: options.offset || { x: 0, y: 0 },
      ghostPosition: null,
    }

    // 创建幽灵元素
    if (options.ghostContent) {
      this.createGhostElement(options.ghostContent)
    }

    // 创建吸附辅助线容器
    this.createGuidesElement()

    // 绑定全局事件
    this.bindGlobalEvents()

    this.emit('start', {
      type: 'start',
      dragType: type,
      sourceId,
      position: { x: 0, y: 0 },
      delta: { x: 0, y: 0 },
      originalEvent: new MouseEvent('mousedown'),
    })
  }

  // ============ 拖拽移动 ============

  private handleMouseMove = (e: MouseEvent) => {
    if (!this.state.isDragging) return

    const position = {
      x: e.clientX - this.state.dragOffset.x,
      y: e.clientY - this.state.dragOffset.y,
    }

    // 吸附对齐
    const snapped = this.snapConfig.enabled
      ? this.calculateSnap(position, e.clientX, e.clientY)
      : { ...position, snapped: false, guides: [] }

    this.state.ghostPosition = { x: snapped.x, y: snapped.y }

    // 更新幽灵元素位置
    if (this.ghostElement) {
      this.ghostElement.style.transform = `translate(${snapped.x}px, ${snapped.y}px)`
    }

    // 更新吸附辅助线
    if (this.snapConfig.showGuides) {
      this.updateGuides(snapped.guides)
    }

    // 检测放置目标
    const target = this.detectDropTarget(e.clientX, e.clientY)
    if (target) {
      this.state.targetId = target.id
      this.state.dropPosition = target.dropPosition
    } else {
      this.state.targetId = null
      this.state.dropPosition = null
    }

    this.emit('move', {
      type: 'move',
      dragType: this.state.dragType,
      sourceId: this.state.sourceId!,
      targetId: this.state.targetId || undefined,
      dropPosition: this.state.dropPosition || undefined,
      position: { x: snapped.x, y: snapped.y },
      delta: { x: e.movementX, y: e.movementY },
      originalEvent: e,
    })
  }

  // ============ 拖拽结束 ============

  private handleMouseUp = (e: MouseEvent) => {
    if (!this.state.isDragging) return

    this.emit('end', {
      type: 'end',
      dragType: this.state.dragType,
      sourceId: this.state.sourceId!,
      targetId: this.state.targetId || undefined,
      dropPosition: this.state.dropPosition || undefined,
      position: { x: e.clientX, y: e.clientY },
      delta: { x: 0, y: 0 },
      originalEvent: e,
    })

    this.cleanup()
  }

  // ============ 取消拖拽 ============

  cancelDrag() {
    if (!this.state.isDragging) return

    this.emit('cancel', {
      type: 'cancel',
      dragType: this.state.dragType,
      sourceId: this.state.sourceId!,
      position: { x: 0, y: 0 },
      delta: { x: 0, y: 0 },
      originalEvent: new MouseEvent('mouseup'),
    })

    this.cleanup()
  }

  // ============ 清理 ============

  private cleanup() {
    this.state = {
      isDragging: false,
      dragType: 'palette',
      sourceId: null,
      targetId: null,
      dropPosition: null,
      dragOffset: { x: 0, y: 0 },
      ghostPosition: null,
    }

    if (this.ghostElement) {
      this.ghostElement.remove()
      this.ghostElement = null
    }

    if (this.guidesElement) {
      this.guidesElement.remove()
      this.guidesElement = null
    }

    this.unbindGlobalEvents()
  }

  // ============ 全局事件绑定 ============

  private bindGlobalEvents() {
    document.addEventListener('mousemove', this.handleMouseMove)
    document.addEventListener('mouseup', this.handleMouseUp)
    document.addEventListener('keydown', this.handleKeyDown)
  }

  private unbindGlobalEvents() {
    document.removeEventListener('mousemove', this.handleMouseMove)
    document.removeEventListener('mouseup', this.handleMouseUp)
    document.removeEventListener('keydown', this.handleKeyDown)
  }

  private handleKeyDown = (e: KeyboardEvent) => {
    if (e.key === 'Escape') {
      this.cancelDrag()
    }
  }

  // ============ 幽灵元素 ============

  private createGhostElement(content: HTMLElement | string) {
    const el = document.createElement('div')
    el.className = 'layout-drag-ghost'
    el.style.cssText = `
      position: fixed;
      pointer-events: none;
      z-index: 9999;
      opacity: 0.85;
      transform-origin: center center;
      transition: transform 0.05s ease-out;
    `

    if (typeof content === 'string') {
      el.innerHTML = content
    } else {
      el.appendChild(content.cloneNode(true))
    }

    document.body.appendChild(el)
    this.ghostElement = el
  }

  // ============ 吸附辅助线 ============

  private createGuidesElement() {
    const el = document.createElement('div')
    el.className = 'layout-snap-guides'
    el.style.cssText = `
      position: fixed;
      top: 0;
      left: 0;
      width: 100%;
      height: 100%;
      pointer-events: none;
      z-index: 9998;
    `
    document.body.appendChild(el)
    this.guidesElement = el
  }

  private updateGuides(guides: SnapGuide[]) {
    if (!this.guidesElement) return

    this.guidesElement.innerHTML = ''
    for (const guide of guides) {
      const line = document.createElement('div')
      line.className = `snap-guide snap-guide-${guide.type}`

      if (guide.type === 'horizontal') {
        line.style.cssText = `
          position: absolute;
          left: 0;
          right: 0;
          top: ${guide.position}px;
          height: 1px;
          background: #165DFF;
          opacity: 0.6;
        `
      } else {
        line.style.cssText = `
          position: absolute;
          top: 0;
          bottom: 0;
          left: ${guide.position}px;
          width: 1px;
          background: #165DFF;
          opacity: 0.6;
        `
      }

      this.guidesElement!.appendChild(line)
    }
  }

  // ============ 吸附计算 ============

  private calculateSnap(
    position: { x: number; y: number },
    clientX: number,
    clientY: number,
  ): SnapResult {
    let { x, y } = position
    let snapped = false
    const guides: SnapGuide[] = []

    // 网格吸附
    if (this.snapConfig.snapToGrid) {
      const gridSize = this.snapConfig.gridSize
      const gridX = Math.round(x / gridSize) * gridSize
      const gridY = Math.round(y / gridSize) * gridSize

      if (Math.abs(gridX - x) <= this.snapConfig.snapThreshold) {
        x = gridX
        snapped = true
      }
      if (Math.abs(gridY - y) <= this.snapConfig.snapThreshold) {
        y = gridY
        snapped = true
      }
    }

    // 元素吸附
    if (this.snapConfig.snapToElements) {
      const elementSnap = this.calculateElementSnap(clientX, clientY)
      if (elementSnap.snapped) {
        x = elementSnap.x
        y = elementSnap.y
        snapped = true
        guides.push(...elementSnap.guides)
      }
    }

    return { x, y, snapped, guides }
  }

  private calculateElementSnap(
    clientX: number,
    clientY: number,
  ): SnapResult {
    let snapped = false
    let x = clientX
    let y = clientY
    const guides: SnapGuide[] = []

    for (const target of this.dropTargets.values()) {
      const rect = target.rect
      const threshold = this.snapConfig.snapThreshold

      // 水平吸附
      const snapLeft = Math.abs(clientX - rect.left)
      const snapRight = Math.abs(clientX - rect.right)
      const snapCenterX = Math.abs(clientX - (rect.left + rect.width / 2))

      if (snapLeft <= threshold) {
        x = rect.left
        snapped = true
        guides.push({
          type: 'vertical',
          position: rect.left,
          from: rect.top,
          to: rect.bottom,
          targetId: target.id,
        })
      } else if (snapRight <= threshold) {
        x = rect.right
        snapped = true
        guides.push({
          type: 'vertical',
          position: rect.right,
          from: rect.top,
          to: rect.bottom,
          targetId: target.id,
        })
      } else if (snapCenterX <= threshold) {
        x = rect.left + rect.width / 2
        snapped = true
        guides.push({
          type: 'vertical',
          position: rect.left + rect.width / 2,
          from: rect.top,
          to: rect.bottom,
          targetId: target.id,
        })
      }

      // 垂直吸附
      const snapTop = Math.abs(clientY - rect.top)
      const snapBottom = Math.abs(clientY - rect.bottom)
      const snapCenterY = Math.abs(clientY - (rect.top + rect.height / 2))

      if (snapTop <= threshold) {
        y = rect.top
        snapped = true
        guides.push({
          type: 'horizontal',
          position: rect.top,
          from: rect.left,
          to: rect.right,
          targetId: target.id,
        })
      } else if (snapBottom <= threshold) {
        y = rect.bottom
        snapped = true
        guides.push({
          type: 'horizontal',
          position: rect.bottom,
          from: rect.left,
          to: rect.right,
          targetId: target.id,
        })
      } else if (snapCenterY <= threshold) {
        y = rect.top + rect.height / 2
        snapped = true
        guides.push({
          type: 'horizontal',
          position: rect.top + rect.height / 2,
          from: rect.left,
          to: rect.right,
          targetId: target.id,
        })
      }
    }

    return { x, y, snapped, guides }
  }

  // ============ 放置目标检测 ============

  private detectDropTarget(clientX: number, clientY: number): DropTarget | null {
    let bestTarget: DropTarget | null = null
    let bestDistance = Infinity

    for (const target of this.dropTargets.values()) {
      if (!target.canDrop) continue

      const rect = target.rect
      const isInside =
        clientX >= rect.left &&
        clientX <= rect.right &&
        clientY >= rect.top &&
        clientY <= rect.bottom

      if (isInside) {
        const centerX = rect.left + rect.width / 2
        const centerY = rect.top + rect.height / 2
        const distance = Math.sqrt(
          Math.pow(clientX - centerX, 2) + Math.pow(clientY - centerY, 2),
        )

        if (distance < bestDistance) {
          bestDistance = distance

          // 计算放置位置
          const relativeX = (clientX - rect.left) / rect.width
          const relativeY = (clientY - rect.top) / rect.height
          let dropPosition: DropTarget['dropPosition'] = 'inside'

          if (relativeX < 0.2) dropPosition = 'before'
          else if (relativeX > 0.8) dropPosition = 'after'
          else if (relativeY < 0.2) dropPosition = 'before'
          else if (relativeY > 0.8) dropPosition = 'after'

          bestTarget = { ...target, dropPosition }
        }
      }
    }

    return bestTarget
  }

  // ============ 注册放置目标 ============

  registerDropTarget(target: DropTarget) {
    this.dropTargets.set(target.id, target)
  }

  unregisterDropTarget(id: string) {
    this.dropTargets.delete(id)
  }

  updateDropTargetRect(id: string, rect: DOMRect) {
    const target = this.dropTargets.get(id)
    if (target) {
      target.rect = rect
    }
  }

  getDropTarget(id: string): DropTarget | undefined {
    return this.dropTargets.get(id)
  }

  // ============ 放置指示器 ============

  createDropIndicator(_targetId: string, position: 'before' | 'after' | 'inside'): HTMLElement {
    const indicator = document.createElement('div')
    indicator.className = `drop-indicator drop-indicator-${position}`

    if (position === 'inside') {
      indicator.style.cssText = `
        position: absolute;
        inset: 0;
        border: 2px dashed #165DFF;
        border-radius: 4px;
        background: rgba(22, 93, 255, 0.05);
        pointer-events: none;
        z-index: 100;
      `
    } else {
      indicator.style.cssText = `
        position: absolute;
        ${position === 'before' ? 'top: -2px' : 'bottom: -2px'};
        left: 0;
        right: 0;
        height: 4px;
        background: #165DFF;
        border-radius: 2px;
        pointer-events: none;
        z-index: 100;
      `
    }

    return indicator
  }

  // ============ 尺寸调整 ============

  startResize(
    nodeId: string,
    _direction: 'n' | 's' | 'e' | 'w' | 'ne' | 'nw' | 'se' | 'sw',
    _startRect: DOMRect,
    startPosition: { x: number; y: number },
  ) {
    this.state = {
      isDragging: true,
      dragType: 'resize',
      sourceId: nodeId,
      targetId: null,
      dropPosition: null,
      dragOffset: startPosition,
      ghostPosition: null,
    }

    this.bindGlobalEvents()
  }

  // ============ 状态查询 ============

  getState(): DragState {
    return { ...this.state }
  }

  isDragging(): boolean {
    return this.state.isDragging
  }

  getDragType(): DragState['dragType'] | null {
    return this.state.isDragging ? this.state.dragType : null
  }

  // ============ 配置 ============

  setSnapConfig(config: Partial<SnapConfig>) {
    this.snapConfig = { ...this.snapConfig, ...config }
  }

  getSnapConfig(): SnapConfig {
    return { ...this.snapConfig }
  }

  // ============ 触摸事件支持 ============

  /**
   * 触摸拖拽处理器
   * 为移动端提供完整的拖拽体验，包括：
   * - 长按启动拖拽（300ms延迟）
   * - 触摸幽灵元素
   * - 触摸放置目标检测
   * - 触摸结束放置
   */
  private touchState: {
    isDragging: boolean
    sourceId: string | null
    startTime: number
    hasMoved: boolean
    startX: number
    startY: number
    ghost: HTMLElement | null
  } = {
    isDragging: false,
    sourceId: null,
    startTime: 0,
    hasMoved: false,
    startX: 0,
    startY: 0,
    ghost: null,
  }

  handleTouchStart(
    e: TouchEvent,
    sourceId: string,
    options: {
      ghostContent?: HTMLElement | string
      longPressDelay?: number
    } = {},
  ) {
    const touch = e.touches[0]
    void options.longPressDelay

    this.touchState = {
      isDragging: true,
      sourceId,
      startTime: Date.now(),
      hasMoved: false,
      startX: touch.clientX,
      startY: touch.clientY,
      ghost: null,
    }

    // 创建触摸幽灵
    if (options.ghostContent) {
      const el = document.createElement('div')
      el.className = 'touch-drag-ghost'
      el.style.cssText = `
        position: fixed;
        pointer-events: none;
        z-index: 9999;
        opacity: 0.85;
        transform: scale(0.95);
        transition: transform 0.1s ease;
      `
      if (typeof options.ghostContent === 'string') {
        el.innerHTML = options.ghostContent
      } else {
        el.appendChild(options.ghostContent.cloneNode(true))
      }
      this.touchState.ghost = el
    }

    // 当延迟满足或移动发生时，开始拖拽
    this.state = {
      isDragging: false, // 轻触不立即激活，等待长按
      dragType: 'palette',
      sourceId,
      targetId: null,
      dropPosition: null,
      dragOffset: { x: touch.clientX, y: touch.clientY },
      ghostPosition: null,
    }
  }

  handleTouchMove(e: TouchEvent) {
    if (!this.touchState.isDragging) return
    e.preventDefault()

    const touch = e.touches[0]
    const dx = Math.abs(touch.clientX - this.touchState.startX)
    const dy = Math.abs(touch.clientY - this.touchState.startY)
    const elapsed = Date.now() - this.touchState.startTime

    // 移动超过10px或长按超过300ms才激活拖拽
    if (!this.state.isDragging && (dx > 10 || dy > 10 || elapsed > 300)) {
      this.state.isDragging = true
      this.state.dragOffset = { x: touch.clientX - this.touchState.startX, y: touch.clientY - this.touchState.startY }

      // 显示幽灵
      if (this.touchState.ghost) {
        this.touchState.ghost.style.left = `${touch.clientX}px`
        this.touchState.ghost.style.top = `${touch.clientY}px`
        document.body.appendChild(this.touchState.ghost)
      }

      this.emit('start', {
        type: 'start',
        dragType: 'palette',
        sourceId: this.touchState.sourceId!,
        position: { x: touch.clientX, y: touch.clientY },
        delta: { x: 0, y: 0 },
        originalEvent: e as unknown as MouseEvent,
      })
    }

    if (this.state.isDragging && this.touchState.ghost) {
      this.touchState.ghost.style.left = `${touch.clientX}px`
      this.touchState.ghost.style.top = `${touch.clientY}px`

      // 吸附计算
      const snapped = this.snapConfig.enabled
        ? this.calculateSnap({ x: touch.clientX, y: touch.clientY }, touch.clientX, touch.clientY)
        : { x: touch.clientX, y: touch.clientY, snapped: false, guides: [] }

      this.state.ghostPosition = { x: snapped.x, y: snapped.y }

      // 检测放置目标
      const dropTarget = this.detectDropTarget(touch.clientX, touch.clientY)
      if (dropTarget) {
        this.state.targetId = dropTarget.id
        this.state.dropPosition = dropTarget.dropPosition
      }
    }

    this.touchState.hasMoved = true
  }

  handleTouchEnd(e: TouchEvent) {
    if (!this.touchState.isDragging) return

    const touch = e.changedTouches[0]

    // 清理幽灵
    if (this.touchState.ghost) {
      this.touchState.ghost.remove()
      this.touchState.ghost = null
    }

    if (this.state.isDragging) {
      this.emit('end', {
        type: 'end',
        dragType: 'palette',
        sourceId: this.touchState.sourceId!,
        targetId: this.state.targetId || undefined,
        dropPosition: this.state.dropPosition || undefined,
        position: { x: touch.clientX, y: touch.clientY },
        delta: { x: 0, y: 0 },
        originalEvent: e as unknown as MouseEvent,
      })
    }

    // 重置触摸状态
    this.touchState = {
      isDragging: false,
      sourceId: null,
      startTime: 0,
      hasMoved: false,
      startX: 0,
      startY: 0,
      ghost: null,
    }

    // 清理拖拽状态
    this.state.isDragging = false
    this.state.targetId = null
    this.state.dropPosition = null
    this.state.ghostPosition = null
  }

  handleTouchCancel() {
    if (!this.touchState.isDragging) return

    if (this.touchState.ghost) {
      this.touchState.ghost.remove()
    }

    this.touchState = {
      isDragging: false,
      sourceId: null,
      startTime: 0,
      hasMoved: false,
      startX: 0,
      startY: 0,
      ghost: null,
    }

    this.state.isDragging = false
    this.state.targetId = null
    this.state.dropPosition = null
    this.state.ghostPosition = null
  }

  /**
   * 是否为触摸拖拽
   */
  isTouchDragging(): boolean {
    return this.touchState.isDragging && this.touchState.hasMoved
  }
}

// ============ 便捷函数 ============

export function createDragDropManager(): DragDropManager {
  return new DragDropManager()
}

// ============ 拖拽手柄创建 ============

export function createDragHandle(): HTMLElement {
  const handle = document.createElement('div')
  handle.className = 'layout-drag-handle'
  handle.style.cssText = `
    position: absolute;
    top: 0;
    left: 50%;
    transform: translateX(-50%);
    width: 24px;
    height: 4px;
    background: #c0c4cc;
    border-radius: 2px;
    cursor: grab;
    opacity: 0;
    transition: opacity 0.2s;
  `
  return handle
}

// ============ 调整大小手柄创建 ============

export function createResizeHandles(): HTMLElement[] {
  const directions: Array<'n' | 's' | 'e' | 'w' | 'ne' | 'nw' | 'se' | 'sw'> = [
    'n', 's', 'e', 'w', 'ne', 'nw', 'se', 'sw',
  ]

  return directions.map((dir) => {
    const handle = document.createElement('div')
    handle.className = `resize-handle resize-handle-${dir}`
    handle.dataset.direction = dir

    const size = 8
    const offset = -size / 2

    let css = `
      position: absolute;
      width: ${size}px;
      height: ${size}px;
      background: #165DFF;
      border: 1px solid #fff;
      border-radius: 50%;
      cursor: ${dir}-resize;
      opacity: 0;
      transition: opacity 0.2s;
      z-index: 10;
    `

    switch (dir) {
      case 'n':
        css += `top: ${offset}px; left: 50%; transform: translateX(-50%);`
        break
    case 's': css += `bottom: ${offset}px; left: 50%; transform: translateX(-50%);`
        break
    case 'e': css += `right: ${offset}px; top: 50%; transform: translateY(-50%);`
        break
    case 'w': css += `left: ${offset}px; top: 50%; transform: translateY(-50%);`
        break
    case 'ne': css += `top: ${offset}px; right: ${offset}px;`
        break
    case 'nw': css += `top: ${offset}px; left: ${offset}px;`
        break
    case 'se': css += `bottom: ${offset}px; right: ${offset}px;`
        break
    case 'sw': css += `bottom: ${offset}px; left: ${offset}px;`
        break
    }

    handle.style.cssText = css
    return handle
  })
}

// ============ 放置区域高亮 ============

export function highlightDropZone(element: HTMLElement, active: boolean) {
  if (active) {
    element.style.outline = '2px dashed #165DFF'
    element.style.outlineOffset = '-2px'
    element.style.backgroundColor = 'rgba(22, 93, 255, 0.02)'
  } else {
    element.style.outline = ''
    element.style.outlineOffset = ''
    element.style.backgroundColor = ''
  }
}
