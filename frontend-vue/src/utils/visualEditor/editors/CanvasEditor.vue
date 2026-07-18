<script setup lang="ts">
/**
 * editors/CanvasEditor.vue
 *
 * PPT-like 画布编辑器 - 重构版。
 *
 * 修复问题：
 * - 拖拽与框选逻辑分离，不再冲突
 * - 支持多选拖拽（Shift/Ctrl 多选后一起移动）
 * - 缩放手柄增大，更易操作
 * - 暗色主题统一
 * - 拖放创建节点正常工作
 * - 选中效果更明显
 */

import { computed, ref, onMounted, onUnmounted } from 'vue'
import { store } from '../core/store'
import type { VisualNode, ContextMenuItem } from '../core/types'
import { calculateSnapGuides, alignNodes, type SnapGuide, type AlignType } from '../core/alignment'
import { copyToClipboard, pasteFromClipboard, hasClipboard } from '../core/clipboard'
import { useContextMenu } from '../shell/useContextMenu'
import ContextMenu from '../shell/ContextMenu.vue'

const doc = computed(() => store.doc)
const root = computed(() => (doc.value ? doc.value.nodes[doc.value.rootId] :null))
const selectedIds = computed(() => store.selectedIds)
const mode = computed(() => store.state.mode)
const isPreview = computed(() => mode.value === 'preview')

const canvasRef = ref<HTMLElement | null>(null)
const canvasAreaRef = ref<HTMLElement | null>(null)

// 对齐辅助线
const guides = ref<SnapGuide[]>([])

// 右键菜单
const ctxMenu = useContextMenu()

// 拖拽状态
const dragState = ref<{
  ids: string[]
  startX: number
  startY: number
  origPositions: Map<string, { x: number; y: number }>
} | null>(null)

// 缩放状态
const resizeState = ref<{
  id: string
  startX: number
  startY: number
  origW: number
  origH: number
  origX: number
  origY: number
  handle: string
} | null>(null)

// 框选状态
const marqueeState = ref<{
  startX: number
  startY: number
  currentX: number
  currentY: number
} | null>(null)

function childrenOf(id: string): VisualNode[] {
  return store.getChildren(id).filter((n) => !n.source)
}

function selectNode(id: string, event: MouseEvent) {
  if (isPreview.value) return
  event.stopPropagation()
  const additive = event.ctrlKey || event.metaKey || event.shiftKey
  store.select(id, additive)
}

function startDrag(node: VisualNode, event: MouseEvent) {
  if (isPreview.value) return
  if (event.button !== 0) return
  event.preventDefault()
  event.stopPropagation()

  // 如果点击的节点不在选中列表中，且没有按多选键，则单独选中它
  const additive = event.ctrlKey || event.metaKey || event.shiftKey
  if (!selectedIds.value.includes(node.id) && !additive) {
    store.select(node.id)
  }

  if (!node.position) return

  // 收集所有要拖拽的节点
  const idsToDrag = selectedIds.value.includes(node.id)
    ? selectedIds.value.filter((id) => store.getNode(id)?.position)
    : [node.id]

  const origPositions = new Map<string, { x: number; y: number }>()
  idsToDrag.forEach((id) => {
    const n = store.getNode(id)
    if (n?.position) {
      origPositions.set(id, { ...n.position })
    }
  })

  dragState.value = {
    ids: idsToDrag,
    startX: event.clientX,
    startY: event.clientY,
    origPositions,
  }
}

function startResize(node: VisualNode, handle: string, event: MouseEvent) {
  if (isPreview.value) return
  event.preventDefault()
  event.stopPropagation()
  if (!node.size || !node.position) return
  resizeState.value = {
    id: node.id,
    startX: event.clientX,
    startY: event.clientY,
    origW: node.size.width,
    origH: node.size.height,
    origX: node.position.x,
    origY: node.position.y,
    handle,
  }
}

function onMouseMove(event: MouseEvent) {
  if (dragState.value) {
    const dx = event.clientX - dragState.value.startX
    const dy = event.clientY - dragState.value.startY

    // 计算吸附（以第一个节点为参考）
    const firstId = dragState.value.ids[0]
    const firstNode = store.getNode(firstId)
    if (firstNode && root.value && firstNode.position) {
      const tempX = dragState.value.origPositions.get(firstId)!.x + dx
      const tempY = dragState.value.origPositions.get(firstId)!.y + dy
const tempNode = { ...firstNode, position : { x: tempX, y: tempY } }
      const others = childrenOf(root.value.id).filter(
        (n) => n.id !== firstId && !dragState.value!.ids.includes(n.id) && !firstNode.children.includes(n.id),
      )
      const snap = calculateSnapGuides(tempNode, others)

      let finalDx = dx
      let finalDy = dy
      if (snap.x !== undefined) {
        finalDx = snap.x - dragState.value.origPositions.get(firstId)!.x
      }
      if (snap.y !== undefined) {
        finalDy = snap.y - dragState.value.origPositions.get(firstId)!.y
      }
      guides.value = snap.guides

      // 应用位置更新到所有拖拽的节点
      dragState.value.ids.forEach((id) => {
        const orig = dragState.value!.origPositions.get(id)
        if (orig) {
          store.updateNodePosition(id, orig.x + finalDx, orig.y + finalDy)
        }
      })
    } else {
      dragState.value.ids.forEach((id) => {
        const orig = dragState.value!.origPositions.get(id)
        if (orig) {
          store.updateNodePosition(id, orig.x + dx, orig.y + dy)
        }
      })
    }
  }

  if (resizeState.value) {
    const dx = event.clientX - resizeState.value.startX
    const dy = event.clientY - resizeState.value.startY
    const rs = resizeState.value
    let w = rs.origW
    let h = rs.origH
    let x = rs.origX
    let y = rs.origY

    if (rs.handle.includes('e')) w = Math.max(20, rs.origW + dx)
    if (rs.handle.includes('s')) h = Math.max(20, rs.origH + dy)
    if (rs.handle.includes('w')) {
      w = Math.max(20, rs.origW - dx)
      x = rs.origX + (rs.origW - w)
    }
    if (rs.handle.includes('n')) {
      h = Math.max(20, rs.origH - dy)
      y = rs.origY + (rs.origH - h)
    }

    store.updateNodeSize(rs.id, w, h)
    if (rs.handle.includes('w') || rs.handle.includes('n')) {
      store.updateNodePosition(rs.id, x, y)
    }
  }

  if (marqueeState.value) {
    marqueeState.value.currentX = event.clientX
    marqueeState.value.currentY = event.clientY
  }
}

function onMouseUp() {
  if (dragState.value) {
    const patches: any[] = []
    dragState.value.ids.forEach((id) => {
      const node = store.getNode(id)
      const orig = dragState.value!.origPositions.get(id)
      if (node?.position && orig && (node.position.x !== orig.x || node.position.y !== orig.y)) {
        patches.push({
          op: 'replace',
          path: `/nodes/${id}/position`,
          oldValue: orig,
          value: { ...node.position },
        })
      }
    })
    if (patches.length) store.apply(patches, '移动')
    guides.value = []
  }
  dragState.value = null
  resizeState.value = null

  // 框选完成
  if (marqueeState.value && canvasAreaRef.value) {
    const ms = marqueeState.value
    const rect = canvasAreaRef.value.getBoundingClientRect()
    const x1 = Math.min(ms.startX, ms.currentX) - rect.left
    const y1 = Math.min(ms.startY, ms.currentY) - rect.top
    const x2 = Math.max(ms.startX, ms.currentX) - rect.left
    const y2 = Math.max(ms.startY, ms.currentY) - rect.top
const hitIds :string[] = []
    if (root.value) {
      childrenOf(root.value.id).forEach((n) => {
        if (n.position && n.size) {
          if (
            n.position.x < x2 &&
            n.position.x + n.size.width > x1 &&
            n.position.y < y2 &&
            n.position.y + n.size.height > y1
          ) {
            hitIds.push(n.id)
          }
        }
      })
    }
    if (hitIds.length) store.select(hitIds)
    marqueeState.value = null
  }
}

function startMarquee(event: MouseEvent) {
  if (isPreview.value) return
  // 只有点击在画布空白区域才启动框选
  const target = event.target as HTMLElement
  if (target === canvasRef.value || target === canvasAreaRef.value || target.classList.contains('canvas-editor')) {
    marqueeState.value = {
      startX: event.clientX,
      startY: event.clientY,
      currentX: event.clientX,
      currentY: event.clientY,
    }
    store.clearSelection()
  }
}

function onDrop(event: DragEvent) {
  if (isPreview.value || !root.value || !canvasAreaRef.value) return
  const type = event.dataTransfer?.getData('application/x-ve-node-type')
  if (!type) return
  event.preventDefault()
  const rect = canvasAreaRef.value.getBoundingClientRect()
  const x = event.clientX - rect.left
  const y = event.clientY - rect.top
const node = store.createNode(type, root.value.id, { position: { x, y } })
  store.select(node.id)
}

function onDragOver(event: DragEvent) {
  if (event.dataTransfer?.types.includes('application/x-ve-node-type')) {
    event.preventDefault()
  }
}

function clearSelection() {
  if (!isPreview.value) store.clearSelection()
}

// 右键菜单
function onContextMenu(event: MouseEvent) {
  if (isPreview.value) return
const items : ContextMenuItem[] = []

  const target = event.target as HTMLElement
  const nodeEl = target.closest('[data-node-id]') as HTMLElement | null
  if (nodeEl) {
    const nodeId = nodeEl.dataset.nodeId!
    if (!selectedIds.value.includes(nodeId)) store.select(nodeId)
  }

  const hasSelection = selectedIds.value.length > 0
  const multiSelect = selectedIds.value.length > 1

  if (hasSelection) {
    items.push(
      { label: '复制', icon: '📋', shortcut: 'Ctrl+C', onClick: () => {
        const nodes = store.copySelected()
        copyToClipboard(nodes)
      }},
      { label: '粘贴', icon: '📥', shortcut: 'Ctrl+V', disabled: !hasClipboard(), onClick: () => {
        if (!hasClipboard() || !root.value) return
        const nodes = pasteFromClipboard()
        if (nodes) {
          const newIds = store.pasteNodes(nodes, root.value.id)
          if (newIds.length) store.select(newIds)
        }
      }},
      { label: '复制副本', icon: '📑', shortcut: 'Ctrl+D', onClick: () => store.getContext().exec('duplicate') },
      { divider: true, label: ''},
    )

    if (multiSelect) {
      items.push(
        { label: '左对齐', icon: '⬅', onClick: () => applyAlign('left') },
        { label: '水平居中', icon: '↔', onClick: () => applyAlign('centerH') },
        { label: '右对齐', icon: '➡', onClick: () => applyAlign('right') },
        { label: '顶部对齐', icon: '⬆', onClick: () => applyAlign('top') },
        { label: '垂直居中', icon: '↕', onClick: () => applyAlign('centerV') },
        { label: '底部对齐', icon: '⬇', onClick: () => applyAlign('bottom') },
        { divider: true, label: ''},
        { label: '水平分布', icon: '⇆', onClick: () => applyAlign('distributeH') },
        { label: '垂直分布', icon: '⇅', onClick: () => applyAlign('distributeV') },
        { divider: true, label: ''},
      )
    }

    items.push(
      { label: '置于顶层', icon: '⬆', onClick: () => bringToFront() },
      { label: '置于底层', icon: '⬇', onClick: () => sendToBack() },
      { divider: true, label: ''},
      { label: '删除', icon: '🗑', shortcut: 'Delete', onClick: () => store.getContext().exec('delete') },
    )
  } else {
    items.push(
      { label: '粘贴', icon: '📥', shortcut: 'Ctrl+V', disabled: !hasClipboard(), onClick: () => {
        if (!hasClipboard() || !root.value) return
        const nodes = pasteFromClipboard()
        if (nodes) {
          const newIds = store.pasteNodes(nodes, root.value.id)
          if (newIds.length) store.select(newIds)
        }
      }},
      { label: '全选', icon: '🔲', shortcut: 'Ctrl+A', onClick: () => store.getContext().exec('selectAll') },
    )
  }

  ctxMenu.show(items, event)
}

function applyAlign(type: AlignType) {
  const nodes = selectedIds.value.map((id) => store.getNode(id)!).filter(Boolean)
  if (nodes.length < 2) return
  const result = alignNodes(nodes, type)
  const patches: any[] = []
  for (const [id, pos] of result) {
    const node = store.getNode(id)
    if (node?.position) {
      if (pos.x !== undefined) {
        patches.push({
          op: 'replace' as const,
          path: `/nodes/${id}/position`,
          oldValue: { ...node.position },
          value: { ...node.position, x: pos.x },
        })
        store.updateNodePosition(id, pos.x, node.position.y)
      }
      if (pos.y !== undefined) {
        patches.push({
          op: 'replace' as const,
          path: `/nodes/${id}/position`,
          oldValue: { ...node.position },
          value: { ...node.position, y: pos.y },
        })
        store.updateNodePosition(id, node.position.x, pos.y)
      }
    }
  }
  store.apply(patches, '对齐')
}

function bringToFront() {
  selectedIds.value.forEach((id) => {
    const node = store.getNode(id)
    if (node?.parentId) {
      const siblings = store.getChildren(node.parentId)
      store.moveNode(id, node.parentId, siblings.length)
    }
  })
}

function sendToBack() {
  selectedIds.value.forEach((id) => {
    const node = store.getNode(id)
    if (node?.parentId) {
      store.moveNode(id, node.parentId, 0)
    }
  })
}

onMounted(() => {
  window.addEventListener('mousemove', onMouseMove)
  window.addEventListener('mouseup', onMouseUp)
})
onUnmounted(() => {
  window.removeEventListener('mousemove', onMouseMove)
  window.removeEventListener('mouseup', onMouseUp)
})

function getShapeStyle(node: VisualNode): Record<string, string> {
  const p = node.props
const style : Record<string, string> = {}
  if (p.fill) style.background = p.fill
  if (p.stroke) {
    style.border = `${p.strokeWidth || 1}px solid ${p.stroke}`
  }
  if (p.radius) style.borderRadius = p.radius + 'px'
  if (p.opacity != null) style.opacity = String(p.opacity)
  if (node.type === 'ellipse') style.borderRadius = '50%'
  return style
}

function getTextStyle(node: VisualNode): Record<string, string> {
  const p = node.props
const style : Record<string, string> = {}
  if (p.fontSize) style.fontSize = p.fontSize + 'px'
  if (p.color) style.color = p.color
  if (p.bold) style.fontWeight = 'bold'
  if (p.italic) style.fontStyle = 'italic'
  if (p.align) style.textAlign = p.align
  style.display = 'flex'
  style.alignItems = 'center'
  style.justifyContent = p.align === 'center' ? 'center' : p.align === 'right' ? 'flex-end' : 'flex-start'
  return style
}
</script>

<template>
  <div
    ref="canvasRef"
class="canvas-editor" :style="{ background: doc?.meta.background || '#0d1117' }"
    @mousedown="startMarquee"
    @click="clearSelection"
    @drop="onDrop"
    @dragover="onDragOver"
    @contextmenu="onContextMenu"
  >
    <div
      v-if="root"
      ref="canvasAreaRef"
class="canvas-area" :style="{
        width: (doc?.meta.canvasWidth || 960) + 'px',
        height: (doc?.meta.canvasHeight || 540) + 'px',
      }"
    >
      <template v-for="node in childrenOf(root.id)" :key="node.id">
        <div
          v-if="node.position"
class="canvas-node" :class="{
            selected: selectedIds.includes(node.id),
            preview: isPreview,
            'is-dragging': dragState?.ids.includes(node.id),
          }"
          :data-node-id="node.id"
          :style="{
            left: node.position.x + 'px',
            top: node.position.y + 'px',
            width: node.size?.width + 'px',
            height: node.size?.height + 'px',
            ...getShapeStyle(node),
          }"
          @mousedown="startDrag(node, $event)"
          @click="selectNode(node.id, $event)"
          @contextmenu="onContextMenu"
        >
          <div
            v-if="node.type === 'text'"
class="node-text" :style="getTextStyle(node)"
          >{{ node.props.text }}</div>

          <img v-else-if="node.type === 'image' && node.props.src" :src="node.props.src"
            :alt="node.props.alt" style="width:100%; height: 100%; object-fit: contain;"
            draggable="false"
          />

          <div
            v-else-if="node.type === 'stickyNote'"
class="node-sticky" :style="{ color: node.props.color || '#5d4037' }"
          >
            {{ node.props.text || '便签内容'}}
          </div>

          <div
            v-else-if="node.type === 'line' || node.type === 'arrow'"
class="node-line" :style="{
              background: node.props.stroke || '#333',
              height: (node.props.strokeWidth || 2) + 'px',
            }"
          >
            <span v-if="node.type === 'arrow'" class="line-arrowhead" :style="{ borderLeftColor: node.props.stroke || '#333' }"></span>
          </div>

          <!-- 选中时的缩放手柄 -->
          <template v-if="!isPreview && selectedIds.includes(node.id)">
            <div class="resize-handle nw" @mousedown="startResize(node, 'nw', $event)"></div>
            <div class="resize-handle ne" @mousedown="startResize(node, 'ne', $event)"></div>
            <div class="resize-handle sw" @mousedown="startResize(node, 'sw', $event)"></div>
            <div class="resize-handle se" @mousedown="startResize(node, 'se', $event)"></div>
            <div class="resize-handle n" @mousedown="startResize(node, 'n', $event)"></div>
            <div class="resize-handle s" @mousedown="startResize(node, 's', $event)"></div>
            <div class="resize-handle w" @mousedown="startResize(node, 'w', $event)"></div>
            <div class="resize-handle e" @mousedown="startResize(node, 'e', $event)"></div>
          </template>
        </div>
      </template>

      <!-- 对齐辅助线 -->
      <template v-for="(g, i) in guides" :key="'guide-' + i">
        <div
          v-if="g.axis === 'x'"
class="snap-guide vertical" :style="{ left: g.position + 'px', top: g.start + 'px', height: (g.end - g.start) + 'px' }"
        ></div>
        <div
          v-else
class="snap-guide horizontal" :style="{ top: g.position + 'px', left: g.start + 'px', width: (g.end - g.start) + 'px' }"
        ></div>
      </template>

      <!-- 框选矩形 -->
      <div
        v-if="marqueeState"
class="marquee" :style="{
          left: Math.min(marqueeState.startX, marqueeState.currentX) + 'px',
          top: Math.min(marqueeState.startY, marqueeState.currentY) + 'px',
          width: Math.abs(marqueeState.currentX - marqueeState.startX) + 'px',
          height: Math.abs(marqueeState.currentY - marqueeState.startY) + 'px',
        }"
      ></div>

      <div v-if="!childrenOf(root.id).length" class="ve-empty canvas-empty">
        <div class="empty-icon">🎨</div>
        <div class="empty-title">空白画布</div>
        <div class="empty-hint">从左侧组件库拖入元素，或点击添加</div>
      </div>
    </div>

    <ContextMenu v-if="ctxMenu.visible.value" :x="ctxMenu.x.value"
      :y="ctxMenu.y.value"
      :items="ctxMenu.items.value"
      @close="ctxMenu.close()"
    />
  </div>
</template>

<style scoped>
.canvas-editor {
  height: 100%;
  overflow: auto;
  position: relative;
  cursor: default;
}

.canvas-area {
  position: relative;
  margin: 40px auto;
  background: #161b22;
  box-shadow: 0 4px 24px rgba(0, 0, 0, 0.4);
  border: 1px solid #30363d;
  border-radius: 4px;
}

.canvas-node {
  position: absolute;
  cursor: move;
  user-select: none;
  box-sizing: border-box;
  transition: box-shadow 0.15s;
}

.canvas-node:hover {
  box-shadow: 0 0 0 1px rgba(22, 93, 255, 0.5);
}

.canvas-node.preview {
  cursor: default;
}

.canvas-node.preview:hover {
  box-shadow: none;
}

.canvas-node.selected {
  outline: 2px solid #165DFF;
  outline-offset: 2px;
  box-shadow: 0 0 0 4px rgba(22, 93, 255, 0.15);
  z-index: 10;
}

.canvas-node.is-dragging {
  opacity: 0.9;
  z-index: 100;
}

.node-text {
  width: 100%;
  height: 100%;
  padding: 4px 8px;
  overflow: hidden;
  word-break: break-word;
}

.node-sticky {
  width: 100%;
  height: 100%;
  padding: 8px;
  font-size: 13px;
  overflow: hidden;
  word-break: break-word;
}

.node-line {
  width: 100%;
  position: relative;
}

.line-arrowhead {
  position: absolute;
  right: -6px;
  top: -4px;
  width: 0;
  height: 0;
  border-top: 5px solid transparent;
  border-bottom: 5px solid transparent;
  border-left: 8px solid;
}

/* 缩放手柄 - 增大尺寸 */
.resize-handle {
  position: absolute;
  width: 12px;
  height: 12px;
  background: #165DFF;
  border: 2px solid #fff;
  border-radius: 50%;
  z-index: 20;
  transition: transform 0.1s;
}

.resize-handle:hover {
  transform: scale(1.3);
}

.resize-handle.nw { top: -6px; left: -6px; cursor: nwse-resize; }
.resize-handle.ne { top: -6px; right: -6px; cursor: nesw-resize; }
.resize-handle.sw { bottom: -6px; left: -6px; cursor: nesw-resize; }
.resize-handle.se { bottom: -6px; right: -6px; cursor: nwse-resize; }
.resize-handle.n { top: -6px; left: 50%; transform: translateX(-50%); cursor: ns-resize; }
.resize-handle.s { bottom: -6px; left: 50%; transform: translateX(-50%); cursor: ns-resize; }
.resize-handle.w { left: -6px; top: 50%; transform: translateY(-50%); cursor: ew-resize; }
.resize-handle.e { right: -6px; top: 50%; transform: translateY(-50%); cursor: ew-resize; }

.snap-guide {
  position: absolute;
  background: #F53F3F;
  pointer-events: none;
  z-index: 9999;
}

.snap-guide.vertical { width: 1px; }
.snap-guide.horizontal { height: 1px; }

.marquee {
  position: fixed;
  border: 1px dashed #165DFF;
  background: rgba(22, 93, 255, 0.08);
  pointer-events: none;
  z-index: 9998;
}

.canvas-empty {
  position: absolute;
  top: 50%;
  left: 50%;
  transform: translate(-50%, -50%);
  text-align: center;
}

.empty-icon {
  font-size: 48px;
  margin-bottom: 12px;
  opacity: 0.5;
}

.empty-title {
  font-size: 16px;
  font-weight: 600;
  color: #a8b3c5;
  margin-bottom: 4px;
}

.empty-hint {
  font-size: 12px;
  color: #6b7785;
}
</style>
