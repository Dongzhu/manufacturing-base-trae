/**
 * core/alignment.ts
 *
 * 对齐辅助线与吸附。
 * 参考 Figma / Sketch / PowerPoint 的智能对齐。
 *
 * 拖动节点时，与其他节点的边缘/中心对齐，显示辅助线并吸附。
 */

import type { VisualNode } from './types'

export interface SnapGuide {
  /** 辅助线方向 */
  axis: 'x' | 'y'
  /** 辅助线坐标 */
  position: number
  /** 起点 */
  start: number
  /** 终点 */
  end: number
}

export interface SnapResult {
  /** 吸附后的 x（仅当 x 方向有吸附时） */
  x?: number
  /** 吸附后的 y（仅当 y 方向有吸附时） */
  y?: number
  /** 辅助线 */
  guides: SnapGuide[]
}

const SNAP_THRESHOLD = 6 // 吸附阈值（px）

/**
 * 计算拖动节点时的吸附与辅助线
 * @param dragging 拖动中的节点（已更新位置）
 * @param others 其他节点（不含拖动节点及其子孙）
 */
export function calculateSnapGuides(
  dragging: VisualNode,
  others: VisualNode[],
): SnapResult {
  const result: SnapResult = { guides: [] }
  if (!dragging.position || !dragging.size) return result

  const drag = getNodeBounds(dragging)
  let snapX: number | undefined
  let snapY: number | undefined

  // 候选对齐线：drag 的 left/centerX/right 与 other 的 left/centerX/right
  const xCandidates = [drag.left, drag.centerX, drag.right]
  const yCandidates = [drag.top, drag.centerY, drag.bottom]

  for (const other of others) {
    if (!other.position || !other.size) continue
    const ob = getNodeBounds(other)

    // X 方向
    const xTargets = [ob.left, ob.centerX, ob.right]
    for (let i = 0; i < xCandidates.length; i++) {
      for (let j = 0; j < xTargets.length; j++) {
        const diff = xTargets[j] - xCandidates[i]
        if (Math.abs(diff) <= SNAP_THRESHOLD) {
          if (snapX === undefined) {
            snapX = drag.left + diff
            result.x = snapX
            result.guides.push({
              axis: 'x',
              position: xTargets[j],
              start: Math.min(drag.top, ob.top),
              end: Math.max(drag.bottom, ob.bottom),
            })
          }
        }
      }
    }

    // Y 方向
    const yTargets = [ob.top, ob.centerY, ob.bottom]
    for (let i = 0; i < yCandidates.length; i++) {
      for (let j = 0; j < yTargets.length; j++) {
        const diff = yTargets[j] - yCandidates[i]
        if (Math.abs(diff) <= SNAP_THRESHOLD) {
          if (snapY === undefined) {
            snapY = drag.top + diff
            result.y = snapY
            result.guides.push({
              axis: 'y',
              position: yTargets[j],
              start: Math.min(drag.left, ob.left),
              end: Math.max(drag.right, ob.right),
            })
          }
        }
      }
    }
  }

  return result
}

interface NodeBounds {
  left: number
  right: number
  top: number
  bottom: number
  centerX: number
  centerY: number
}

function getNodeBounds(node: VisualNode): NodeBounds {
  const x = node.position!.x
  const y = node.position!.y
  const w = node.size!.width
  const h = node.size!.height
  return {
    left: x,
    right: x + w,
    top: y,
    bottom: y + h,
    centerX: x + w / 2,
    centerY: y + h / 2,
  }
}

/**
 * 多选对齐：将多个节点按指定方式对齐
 */
export type AlignType =
  | 'left'
  | 'right'
  | 'centerH'
  | 'top'
  | 'bottom'
  | 'centerV'
  | 'distributeH'
  | 'distributeV'

export function alignNodes(nodes: VisualNode[], type: AlignType): Map<string, { x?: number; y?: number }> {
  const result = new Map<string, { x?: number; y?: number }>()
  if (nodes.length < 2) return result

  const bounds = nodes.map((n) => ({ id: n.id, ...getNodeBounds(n) }))

  switch (type) {
    case 'left': {
      const minLeft = Math.min(...bounds.map((b) => b.left))
      bounds.forEach((b) => result.set(b.id, { x: minLeft }))
      break
    }
    case 'right': {
      const maxRight = Math.max(...bounds.map((b) => b.right))
      bounds.forEach((b) => result.set(b.id, { x: maxRight - (b.right - b.left) }))
      break
    }
    case 'centerH': {
      const minLeft = Math.min(...bounds.map((b) => b.left))
      const maxRight = Math.max(...bounds.map((b) => b.right))
      const center = (minLeft + maxRight) / 2
      bounds.forEach((b) => result.set(b.id, { x: center - (b.right - b.left) / 2 }))
      break
    }
    case 'top': {
      const minTop = Math.min(...bounds.map((b) => b.top))
      bounds.forEach((b) => result.set(b.id, { y: minTop }))
      break
    }
    case 'bottom': {
      const maxBottom = Math.max(...bounds.map((b) => b.bottom))
      bounds.forEach((b) => result.set(b.id, { y: maxBottom - (b.bottom - b.top) }))
      break
    }
    case 'centerV': {
      const minTop = Math.min(...bounds.map((b) => b.top))
      const maxBottom = Math.max(...bounds.map((b) => b.bottom))
      const center = (minTop + maxBottom) / 2
      bounds.forEach((b) => result.set(b.id, { y: center - (b.bottom - b.top) / 2 }))
      break
    }
    case 'distributeH': {
      const sorted = [...bounds].sort((a, b) => a.left - b.left)
      const first = sorted[0]
      const last = sorted[sorted.length - 1]
      const totalSpan = last.right - first.left
      const totalWidth = sorted.reduce((sum, b) => sum + (b.right - b.left), 0)
      const gap = (totalSpan - totalWidth) / (sorted.length - 1)
      let currentX = first.left
      sorted.forEach((b, i) => {
        result.set(b.id, { x: currentX })
        currentX += (b.right - b.left) + gap
      })
      break
    }
    case 'distributeV': {
      const sorted = [...bounds].sort((a, b) => a.top - b.top)
      const first = sorted[0]
      const last = sorted[sorted.length - 1]
      const totalSpan = last.bottom - first.top
      const totalHeight = sorted.reduce((sum, b) => sum + (b.bottom - b.top), 0)
      const gap = (totalSpan - totalHeight) / (sorted.length - 1)
      let currentY = first.top
      sorted.forEach((b, i) => {
        result.set(b.id, { y: currentY })
        currentY += (b.bottom - b.top) + gap
      })
      break
    }
  }

  return result
}
