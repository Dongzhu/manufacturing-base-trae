<script setup lang="ts">
/**
 * editors/CanvasEditor.vue
 *
 * PPT-like 画布编辑器。
 * 参考 Excalidraw / tldraw / Fabric.js / PowerPoint。
 *
 * 增强功能：
 * - 自由拖拽定位 + 对齐辅助线 + 吸附
 * - 选中/多选/移动/缩放
 * - 右键菜单（复制/粘贴/删除/对齐/层级）
 * - 拖入新元素
 * - 预览模式不可编辑
 */

import { computed, ref, onMounted, onUnmounted } from 'vue'
import { store } from '../core/store'
import type { VisualNode, ContextMenuItem } from '../core/types'
import { calculateSnapGuides, alignNodes, type SnapGuide, type AlignType } from '../core/alignment'
import { copyToClipboard, pasteFromClipboard, hasClipboard } from '../core/clipboard'
import { useContextMenu } from '../shell/useContextMenu'
import ContextMenu from '../shell/ContextMenu.vue'

const doc = computed(() => store.doc)
const root = computed(() => (doc.value ? doc.value.nodes[doc.value.rootId] : null))
const selectedIds = computed(() => store.selectedIds)
const mode = computed(() => store.state.mode)
const isPreview = computed(() => mode.value === 'preview')

const canvasRef = ref<HTMLElement | null>(null)

// 对齐辅助线
const guides = ref<SnapGuide[]>([])

// 右键菜单
const ctxMenu = useContextMenu()

// 拖拽状态
const dragState = ref<{
  id: string
  startX: number
  startY: number
  origX: number
  origY: number
} | null>(null)

// 缩放状态
const resizeState = ref<{
  id: string
  startX: number
  startY: number
  origW: number
  origH: number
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
  store.select(id, event.ctrlKey || event.metaKey)
}

function startDrag(node: VisualNode, event: MouseEvent) {
  if (isPreview.value) return
  if (event.button !== 0) return
  event.preventDefault()
  event.stopPropagation()
  if (!selectedIds.value.includes(node.id)) {
    store.select(node.id, event.ctrlKey || event.metaKey)
  }
  if (!node.position) return
  dragState.value = {
    id: node.id,
    startX: event.clientX,
    startY: event.clientY,
    origX: node.position.x,
    origY: node.position.y,
  }
}

function startResize(node: VisualNode, handle: string, event: MouseEvent) {
  if (isPreview.value) return
  event.preventDefault()
  event.stopPropagation()
  if (!node.size) return
  resizeState.value = {
    id: node.id,
    startX: event.clientX,
    startY: event.clientY,
    origW: node.size.width,
    origH: node.size.height,
    handle,
  }
}

function onMouseMove(event: MouseEvent) {
  if (dragState.value) {
    const dx = event.clientX - dragState.value.startX
    const dy = event.clientY - dragState.value.startY
    let newX = dragState.value.origX + dx
    let newY = dragState.value.origY + dy

    // 计算吸附
    const draggingNode = store.getNode(dragState.value.id)
    if (draggingNode && root.value) {
      // 临时更新位置计算吸附
      const tempNode = { ...draggingNode, position: { x: newX, y: newY } }
      const others = childrenOf(root.value.id).filter(
        (n) => n.id !== draggingNode.id && !draggingNode.children.includes(n.id),
      )
      const snap = calculateSnapGuides(tempNode, others)
      if (snap.x !== undefined) newX = snap.x
      if (snap.y !== undefined) newY = snap.y
      guides.value = snap.guides
    }

    store.updateNodePosition(dragState.value.id, newX, newY)
  }
  if (resizeState.value) {
    const dx = event.clientX - resizeState.value.startX
    const dy = event.clientY - resizeState.value.startY
    const rs = resizeState.value
    let w = rs.origW
    let h = rs.origH
    if (rs.handle.includes('e')) w = Math.max(20, rs.origW + dx)
    if (rs.handle.includes('s')) h = Math.max(20, rs.origH + dy)
    if (rs.handle.includes('w')) w = Math.max(20, rs.origW - dx)
    if (rs.handle.includes('n')) h = Math.max(20, rs.origH - dy)
    store.updateNodeSize(rs.id, w, h)
  }
  if (marqueeState.value) {
    marqueeState.value.currentX = event.clientX
    marqueeState.value.currentY = event.clientY
  }
}

function onMouseUp() {
  if (dragState.value) {
    const node = store.getNode(dragState.value.id)
    if (node?.position) {
      store.apply(
        [
          {
            op: 'replace',
            path: `/nodes/${node.id}/position`,
            oldValue: { x: dragState.value.origX, y: dragState.value.origY },
            value: { ...node.position },
          },
        ],
        '移动',
      )
    }
    guides.value = []
  }
  dragState.value = null
  resizeState.value = null

  // 框选完成
  if (marqueeState.value) {
    const ms = marqueeState.value
    const rect = canvasRef.value?.getBoundingClientRect()
    if (rect) {
      const x1 = Math.min(ms.startX, ms.currentX) - rect.left
      const y1 = Math.min(ms.startY, ms.currentY) - rect.top
      const x2 = Math.max(ms.startX, ms.currentX) - rect.left
      const y2 = Math.max(ms.startY, ms.currentY) - rect.top
      const hitIds: string[] = []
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
    }
    marqueeState.value = null
  }
}

function startMarquee(event: MouseEvent) {
  if (isPreview.value || !canvasRef.value) return
  if (event.target !== canvasRef.value && (event.target as HTMLElement).classList.contains('canvas-area')) {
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
  if (isPreview.value || !root.value || !canvasRef.value) return
  const type = event.dataTransfer?.getData('application/x-ve-node-type')
  if (!type) return
  event.preventDefault()
  const rect = canvasRef.value.getBoundingClientRect()
  const x = event.clientX - rect.left + canvasRef.value.scrollLeft
  const y = event.clientY - rect.top + canvasRef.value.scrollTop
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
  const items: ContextMenuItem[] = []

  // 如果点中节点，确保选中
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
      { divider: true, label: '' },
    )

    if (multiSelect) {
      items.push(
        { label: '左对齐', icon: '⬅', onClick: () => applyAlign('left') },
        { label: '水平居中', icon: '↔', onClick: () => applyAlign('centerH') },
        { label: '右对齐', icon: '➡', onClick: () => applyAlign('right') },
        { label: '顶部对齐', icon: '⬆', onClick: () => applyAlign('top') },
        { label: '垂直居中', icon: '↕', onClick: () => applyAlign('centerV') },
        { label: '底部对齐', icon: '⬇', onClick: () => applyAlign('bottom') },
        { divider: true, label: '' },
        { label: '水平分布', icon: '⇆', onClick: () => applyAlign('distributeH') },
        { label: '垂直分布', icon: '⇅', onClick: () => applyAlign('distributeV') },
        { divider: true, label: '' },
      )
    }

    items.push(
      { label: '置于顶层', icon: '⬆', onClick: () => bringToFront() },
      { label: '置于底层', icon: '⬇', onClick: () => sendToBack() },
      { divider: true, label: '' },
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
  const patches = []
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
      const idx = siblings.findIndex((n) => n.id === id)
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
  const style: Record<string, string> = {}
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
  const style: Record<string, string> = {}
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
    class="canvas-editor"
    :style="{ background: doc?.meta.background || '#f5f6f7' }"
    @click="clearSelection"
    @mousedown="startMarquee"
    @drop="onDrop"
    @dragover="onDragOver"
    @contextmenu="onContextMenu"
  >
    <div
      v-if="root"
      class="canvas-area"
      :style="{
        width: (doc?.meta.canvasWidth || 960) + 'px',
        height: (doc?.meta.canvasHeight || 540) + 'px',
      }"
    >
      <template v-for="node in childrenOf(root.id)" :key="node.id">
        <div
          v-if="node.position"
          class="canvas-node"
          :class="{
            selected: selectedIds.includes(node.id),
            preview: isPreview,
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
            class="node-text"
            :style="getTextStyle(node)"
          >{{ node.props.text }}</div>

          <img
            v-else-if="node.type === 'image' && node.props.src"
            :src="node.props.src"
            :alt="node.props.alt"
            style="width: 100%; height: 100%; object-fit: contain;"
          />

          <template v-if="!isPreview && selectedIds.includes(node.id)">
            <div class="resize-handle nw" @mousedown="startResize(node, 'nw', $event)"></div>
            <div class="resize-handle ne" @mousedown="startResize(node, 'ne', $event)"></div>
            <div class="resize-handle sw" @mousedown="startResize(node, 'sw', $event)"></div>
            <div class="resize-handle se" @mousedown="startResize(node, 'se', $event)"></div>
          </template>
        </div>
      </template>

      <!-- 对齐辅助线 -->
      <template v-for="(g, i) in guides" :key="'guide-' + i">
        <div
          v-if="g.axis === 'x'"
          class="snap-guide vertical"
          :style="{ left: g.position + 'px', top: g.start + 'px', height: (g.end - g.start) + 'px' }"
        ></div>
        <div
          v-else
          class="snap-guide horizontal"
          :style="{ top: g.position + 'px', left: g.start + 'px', width: (g.end - g.start) + 'px' }"
        ></div>
      </template>

      <!-- 框选矩形 -->
      <div
        v-if="marqueeState && canvasRef"
        class="marquee"
        :style="{
          left: Math.min(marqueeState.startX, marqueeState.currentX) - canvasRef.getBoundingClientRect().left + 'px',
          top: Math.min(marqueeState.startY, marqueeState.currentY) - canvasRef.getBoundingClientRect().top + 'px',
          width: Math.abs(marqueeState.currentX - marqueeState.startX) + 'px',
          height: Math.abs(marqueeState.currentY - marqueeState.startY) + 'px',
        }"
      ></div>

      <div v-if="!childrenOf(root.id).length" class="ve-empty canvas-empty">
        空白画布<br />
        <small>从左侧拖入或点击组件</small>
      </div>
    </div>

    <ContextMenu
      v-if="ctxMenu.visible.value"
      :x="ctxMenu.x.value"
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
}

.canvas-area {
  position: relative;
  margin: 40px auto;
  background: white;
  box-shadow: 0 2px 12px rgba(0, 0, 0, 0.1);
}

.canvas-node {
  position: absolute;
  cursor: move;
  user-select: none;
  box-sizing: border-box;
}

.canvas-node.preview {
  cursor: default;
}

.canvas-node.selected {
  outline: 2px solid #409eff;
  outline-offset: 2px;
}

.node-text {
  width: 100%;
  height: 100%;
  padding: 4px 8px;
  overflow: hidden;
  word-break: break-word;
}

.resize-handle {
  position: absolute;
  width: 10px;
  height: 10px;
  background: #409eff;
  border: 1px solid #fff;
  border-radius: 50%;
  z-index: 10;
}

.resize-handle.nw { top: -5px; left: -5px; cursor: nwse-resize; }
.resize-handle.ne { top: -5px; right: -5px; cursor: nesw-resize; }
.resize-handle.sw { bottom: -5px; left: -5px; cursor: nesw-resize; }
.resize-handle.se { bottom: -5px; right: -5px; cursor: nwse-resize; }

.snap-guide {
  position: absolute;
  background: #f56c6c;
  pointer-events: none;
  z-index: 9999;
}

.snap-guide.vertical { width: 1px; }
.snap-guide.horizontal { height: 1px; }

.marquee {
  position: absolute;
  border: 1px dashed #409eff;
  background: rgba(64, 158, 255, 0.1);
  pointer-events: none;
  z-index: 9998;
}

.canvas-empty {
  position: absolute;
  top: 50%;
  left: 50%;
  transform: translate(-50%, -50%);
}
</style>
