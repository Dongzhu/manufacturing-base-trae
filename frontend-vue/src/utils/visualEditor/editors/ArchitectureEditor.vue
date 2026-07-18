<script setup lang="ts">
/**
 * editors/ArchitectureEditor.vue
 *
 * 架构图编辑器（C4 模型风格）- 全面重构版
 * 修复：暗色主题、多选拖拽、节点缩放、连线箭头、文本编辑、框选
 */

import { computed, ref, onMounted, onUnmounted, nextTick } from 'vue'
import { store } from '../core/store'
import type { VisualNode } from '../core/types'

const doc = computed(() => store.doc)
const root = computed(() => (doc.value ? doc.value.nodes[doc.value.rootId] :null))
const selectedIds = computed(() => store.selectedIds)
const mode = computed(() => store.state.mode)
const isPreview = computed(() => mode.value === 'preview')

const editingId = ref<string | null>(null)
const dragState = ref<{
  ids: string[]
  startX: number
  startY: number
  origPositions: Map<string, { x: number; y: number }>
} | null>(null)
const resizeState = ref<{
  id: string
  handle: string
  startX: number
  startY: number
  origSize: { width: number; height: number }
  origPos: { x: number; y: number }
} | null>(null)
const marqueeState = ref<{ startX: number; startY: number; curX: number; curY: number } | null>(null)
const editorRef = ref<HTMLElement>()

function childrenOf(id: string): VisualNode[] {
  return store.getChildren(id).filter(n => !n.source)
}

function allNodes(): VisualNode[] {
  if (!root.value) return []
  const result: VisualNode[] = []
  const collect = (parentId: string) => {
    childrenOf(parentId).forEach((n) => {
      if (!n.source) result.push(n)
      if (n.children.length) collect(n.id)
    })
  }
  collect(root.value.id)
  return result
}

function allEdges(): VisualNode[] {
  if (!root.value) return []
  return store.getChildren(root.value.id).filter((n) => n.source && n.target)
}

function selectNode(id: string, event: MouseEvent) {
  if (isPreview.value) return
  event.stopPropagation()
  if (event.shiftKey || event.ctrlKey || event.metaKey) {
    store.select(id, true)
  } else {
    store.select(id)
  }
}

function startDrag(node: VisualNode, event: MouseEvent) {
  if (isPreview.value || !node.position) return
  const target = event.target as HTMLElement
  if (target.closest('.resize-handle') || target.closest('.node-editable')) return

  event.preventDefault()
  event.stopPropagation()

  const ids = selectedIds.value.includes(node.id) ? [...selectedIds.value] : [node.id]
  if (!selectedIds.value.includes(node.id)) store.select(node.id)

  const origPositions = new Map<string, { x: number; y: number }>()
  ids.forEach(id => {
    const n = store.getNode(id)
    if (n?.position) origPositions.set(id, { ...n.position })
  })

  dragState.value = { ids, startX: event.clientX, startY: event.clientY, origPositions }
}

function startResize(node: VisualNode, handle: string, event: MouseEvent) {
  if (isPreview.value || !node.position || !node.size) return
  event.preventDefault()
  event.stopPropagation()
  resizeState.value = {
    id: node.id,
    handle,
    startX: event.clientX,
    startY: event.clientY,
    origSize: { ...node.size },
    origPos: { ...node.position },
  }
}

function startMarquee(event: MouseEvent) {
  if (isPreview.value) return
  const target = event.target as HTMLElement
  if (!target.classList.contains('arch-editor') && !target.classList.contains('arch-links')) return
  const rect = editorRef.value!.getBoundingClientRect()
  const x = event.clientX - rect.left
  const y = event.clientY - rect.top
  marqueeState.value = { startX: x, startY: y, curX: x, curY: y }
}

function onMouseMove(event: MouseEvent) {
  if (dragState.value) {
    const dx = event.clientX - dragState.value.startX
    const dy = event.clientY - dragState.value.startY
    dragState.value.ids.forEach(id => {
      const orig = dragState.value!.origPositions.get(id)
      if (orig) store.updateNodePosition(id, orig.x + dx, orig.y + dy)
    })
    return
  }

  if (resizeState.value) {
    const dx = event.clientX - resizeState.value.startX
    const dy = event.clientY - resizeState.value.startY
    const { handle, origSize, origPos, id } = resizeState.value
    let newW = origSize.width
    let newH = origSize.height
    let newX = origPos.x
    let newY = origPos.y

    if (handle.includes('e')) newW = Math.max(40, origSize.width + dx)
    if (handle.includes('w')) { newW = Math.max(40, origSize.width - dx); newX = origPos.x + dx }
    if (handle.includes('s')) newH = Math.max(30, origSize.height + dy)
    if (handle.includes('n')) { newH = Math.max(30, origSize.height - dy); newY = origPos.y + dy }

    store.updateNodeSize(id, newW, newH)
    if (newX !== origPos.x || newY !== origPos.y) store.updateNodePosition(id, newX, newY)
    return
  }

  if (marqueeState.value) {
    const rect = editorRef.value!.getBoundingClientRect()
    marqueeState.value.curX = event.clientX - rect.left
    marqueeState.value.curY = event.clientY - rect.top
  }
}

function onMouseUp() {
  if (dragState.value) {
    dragState.value.ids.forEach(id => {
      const node = store.getNode(id)
      const orig = dragState.value!.origPositions.get(id)
      if (node?.position && orig && (node.position.x !== orig.x || node.position.y !== orig.y)) {
        store.apply([{ op: 'replace', path: `/nodes/${id}/position`, oldValue: orig, value: { ...node.position } }], '移动节点')
      }
    })
    dragState.value = null
  }
  if (resizeState.value) {
    const node = store.getNode(resizeState.value.id)
    if (node?.size && node?.position) {
      store.apply([
        { op: 'replace', path: `/nodes/${resizeState.value.id}/size`, oldValue: resizeState.value.origSize, value: { ...node.size } },
        { op: 'replace', path: `/nodes/${resizeState.value.id}/position`, oldValue: resizeState.value.origPos, value: { ...node.position } },
      ], '缩放节点')
    }
    resizeState.value = null
  }
  if (marqueeState.value) {
    const ms = marqueeState.value
    const x1 = Math.min(ms.startX, ms.curX)
    const y1 = Math.min(ms.startY, ms.curY)
    const x2 = Math.max(ms.startX, ms.curX)
    const y2 = Math.max(ms.startY, ms.curY)
    const ids: string[] = []
    allNodes().forEach(n => {
      if (!n.position || !n.size) return
      const nx = n.position.x, ny = n.position.y
      const nw = n.size.width, nh = n.size.height
      if (nx < x2 && nx + nw > x1 && ny < y2 && ny + nh > y1) ids.push(n.id)
    })
    if (ids.length) store.setSelection({ kind: 'node', ids })
    marqueeState.value = null
  }
}

function startEdit(id: string, event: MouseEvent) {
  if (isPreview.value) return
  event.stopPropagation()
  editingId.value = id
  store.select(id)
  nextTick(() => {
    const el = editorRef.value?.querySelector(`[data-node-id="${id}"] .node-editable`) as HTMLElement
    if (el) {
      el.focus()
      const range = document.createRange()
      range.selectNodeContents(el)
      const sel = window.getSelection()
      sel?.removeAllRanges()
      sel?.addRange(range)
    }
  })
}

function commitEdit(id: string, event: FocusEvent) {
  const text = (event.target as HTMLElement).innerText.trim()
  const node = store.getNode(id)
  if (node && node.props.label !== text) {
    store.updateNodeProps(id, { label: text || getDefaultLabel(node.type) }, '编辑标签')
  }
  editingId.value = null
}

function getDefaultLabel(type: string): string {
  const map: Record<string, string> = { boundary: '系统边界', service: '服务', database: '数据库', queue: '队列', actor: '用户'}
  return map[type] || '节点'}

function onKeyDown(event: KeyboardEvent) {
  if (isPreview.value) return
  if (editingId.value) {
    if (event.key === 'Enter' && !event.shiftKey) {
      event.preventDefault()
      ;(event.target as HTMLElement)?.blur()
    }
    return
  }
  if (event.key === 'Delete' || event.key === 'Backspace') {
    if (selectedIds.value.length > 0) {
      event.preventDefault()
      selectedIds.value.forEach(id => store.deleteNode(id))
    }
  }
}

function onDrop(event: DragEvent) {
  if (isPreview.value || !root.value) return
  const type = event.dataTransfer?.getData('application/x-ve-node-type')
  if (!type) return
  event.preventDefault()
  const rect = (event.currentTarget as HTMLElement).getBoundingClientRect()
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
  if (!isPreview.value && !dragState.value && !resizeState.value && !marqueeState.value) {
    store.clearSelection()
  }
}

function edgePath(edge: VisualNode): string {
  const source = store.getNode(edge.source!)
  const target = store.getNode(edge.target!)
  if (!source?.position || !target?.position || !source.size || !target.size) return ''
  const x1 = source.position.x + source.size.width / 2
  const y1 = source.position.y + source.size.height / 2
  const x2 = target.position.x + target.size.width / 2
  const y2 = target.position.y + target.size.height / 2
  return `M ${x1} ${y1} L ${x2} ${y2}`
}

function nodeStyle(node: VisualNode): Record<string, string> {
  if (!node.position || !node.size) return {}
  return {
    left: node.position.x + 'px',
    top: node.position.y + 'px',
    width: node.size.width + 'px',
    height: node.size.height + 'px',
  }
}

onMounted(() => {
  window.addEventListener('mousemove', onMouseMove)
  window.addEventListener('mouseup', onMouseUp)
  window.addEventListener('keydown', onKeyDown)
})
onUnmounted(() => {
  window.removeEventListener('mousemove', onMouseMove)
  window.removeEventListener('mouseup', onMouseUp)
  window.removeEventListener('keydown', onKeyDown)
})
</script>

<template>
  <div
    ref="editorRef"
class="arch-editor" :class="{ 'is-preview': isPreview }"
    @click="clearSelection"
    @mousedown="startMarquee"
    @drop="onDrop"
    @dragover="onDragOver"
  >
    <!-- 边（依赖关系） -->
    <svg class="arch-links" v-if="root">
      <defs>
        <marker id="arrowhead" viewBox="0 0 10 10" refX="9" refY="5" markerWidth="7" markerHeight="7" orient="auto">
          <path d="M 0 0 L 10 5 L 0 10 z" fill="#6e7681" />
        </marker>
        <marker id="arrowhead-sel" viewBox="0 0 10 10" refX="9" refY="5" markerWidth="7" markerHeight="7" orient="auto">
          <path d="M 0 0 L 10 5 L 0 10 z" fill="#165DFF" />
        </marker>
      </defs>
      <g v-for="edge in allEdges()" :key="edge.id">
        <path
          :d="edgePath(edge)"
          class="arch-edge"
          :class="{ 'is-selected': selectedIds.includes(edge.source!) || selectedIds.includes(edge.target!) }"
          :marker-end="selectedIds.includes(edge.source!) || selectedIds.includes(edge.target!) ? 'url(#arrowhead-sel)': 'url(#arrowhead)'"
        />
      </g>
    </svg>

    <!-- 节点 -->
    <template v-for="node in allNodes()" :key="node.id">
      <!-- 边界（容器） -->
      <div
        v-if="node.type === 'boundary' && node.position && node.size"
class="arch-node boundary" :class="{ selected: selectedIds.includes(node.id) }"
        :style="nodeStyle(node)"
        :data-node-id="node.id"
        @mousedown="startDrag(node, $event)"
        @click="selectNode(node.id, $event)"
        @dblclick="startEdit(node.id, $event)"
      >
        <div class="boundary-header">
          <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><rect x="3" y="3" width="18" height="18" rx="2"/><path d="M3 9h18"/></svg>
          <span
class="node-editable" :contenteditable="!isPreview && editingId === node.id"
            @blur="commitEdit(node.id, $event)"
          >{{ node.props.label || '系统边界'}}</span>
        </div>
        <template v-if="!isPreview && selectedIds.includes(node.id)">
          <div class="resize-handle nw" @mousedown="startResize(node, 'nw', $event)" />
          <div class="resize-handle ne" @mousedown="startResize(node, 'ne', $event)" />
          <div class="resize-handle sw" @mousedown="startResize(node, 'sw', $event)" />
          <div class="resize-handle se" @mousedown="startResize(node, 'se', $event)" />
        </template>
      </div>

      <!-- 服务 -->
      <div
        v-else-if="node.type === 'service' && node.position && node.size"
class="arch-node service" :class="{ selected: selectedIds.includes(node.id) }"
        :style="nodeStyle(node)"
        :data-node-id="node.id"
        @mousedown="startDrag(node, $event)"
        @click="selectNode(node.id, $event)"
        @dblclick="startEdit(node.id, $event)"
      >
        <div class="node-icon">
          <svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><circle cx="12" cy="12" r="3"/><path d="M12 1v6m0 6v6m4.22-10.22l4.24-4.24M6.34 6.34L2.1 2.1m17.9 17.9l-4.24-4.24M6.34 17.66l-4.24 4.24M23 12h-6m-6 0H1m20.24-4.24l-4.24 4.24M6.34 6.34l-4.24-4.24"/></svg>
        </div>
        <span
class="node-editable" :contenteditable="!isPreview && editingId === node.id"
          @blur="commitEdit(node.id, $event)"
        >{{ node.props.label || '服务'}}</span>
        <div class="node-tech" v-if="node.props.tech">{{ node.props.tech }}</div>
        <template v-if="!isPreview && selectedIds.includes(node.id)">
          <div class="resize-handle nw" @mousedown="startResize(node, 'nw', $event)" />
          <div class="resize-handle ne" @mousedown="startResize(node, 'ne', $event)" />
          <div class="resize-handle sw" @mousedown="startResize(node, 'sw', $event)" />
          <div class="resize-handle se" @mousedown="startResize(node, 'se', $event)" />
        </template>
      </div>

      <!-- 数据库（圆柱形） -->
      <div
        v-else-if="node.type === 'database' && node.position && node.size"
class="arch-node database" :class="{ selected: selectedIds.includes(node.id) }"
        :style="nodeStyle(node)"
        :data-node-id="node.id"
        @mousedown="startDrag(node, $event)"
        @click="selectNode(node.id, $event)"
        @dblclick="startEdit(node.id, $event)"
      >
        <div class="db-visual">
          <div class="db-top-cap"></div>
          <div class="db-body">
            <svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><ellipse cx="12" cy="5" rx="9" ry="3"/><path d="M3 5v14a9 3 0 0 0 18 0V5"/></svg>
            <span
class="node-editable" :contenteditable="!isPreview && editingId === node.id"
              @blur="commitEdit(node.id, $event)"
            >{{ node.props.label || '数据库'}}</span>
            <div class="node-tech" v-if="node.props.engine">{{ node.props.engine }}</div>
          </div>
        </div>
        <template v-if="!isPreview && selectedIds.includes(node.id)">
          <div class="resize-handle nw" @mousedown="startResize(node, 'nw', $event)" />
          <div class="resize-handle ne" @mousedown="startResize(node, 'ne', $event)" />
          <div class="resize-handle sw" @mousedown="startResize(node, 'sw', $event)" />
          <div class="resize-handle se" @mousedown="startResize(node, 'se', $event)" />
        </template>
      </div>

      <!-- 队列 -->
      <div
        v-else-if="node.type === 'queue' && node.position && node.size"
class="arch-node queue" :class="{ selected: selectedIds.includes(node.id) }"
        :style="nodeStyle(node)"
        :data-node-id="node.id"
        @mousedown="startDrag(node, $event)"
        @click="selectNode(node.id, $event)"
        @dblclick="startEdit(node.id, $event)"
      >
        <div class="node-icon">
          <svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M4 6h16M4 12h16M4 18h16"/></svg>
        </div>
        <span
class="node-editable" :contenteditable="!isPreview && editingId === node.id"
          @blur="commitEdit(node.id, $event)"
        >{{ node.props.label || '队列'}}</span>
        <template v-if="!isPreview && selectedIds.includes(node.id)">
          <div class="resize-handle nw" @mousedown="startResize(node, 'nw', $event)" />
          <div class="resize-handle ne" @mousedown="startResize(node, 'ne', $event)" />
          <div class="resize-handle sw" @mousedown="startResize(node, 'sw', $event)" />
          <div class="resize-handle se" @mousedown="startResize(node, 'se', $event)" />
        </template>
      </div>

      <!-- 用户 -->
      <div
        v-else-if="node.type === 'actor' && node.position && node.size"
class="arch-node actor" :class="{ selected: selectedIds.includes(node.id) }"
        :style="nodeStyle(node)"
        :data-node-id="node.id"
        @mousedown="startDrag(node, $event)"
        @click="selectNode(node.id, $event)"
        @dblclick="startEdit(node.id, $event)"
      >
        <div class="node-icon actor-svg">
          <svg width="28" height="28" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.5"><circle cx="12" cy="7" r="4"/><path d="M5 21v-2a4 4 0 0 1 4-4h6a4 4 0 0 1 4 4v2"/></svg>
        </div>
        <span
class="node-editable" :contenteditable="!isPreview && editingId === node.id"
          @blur="commitEdit(node.id, $event)"
        >{{ node.props.label || '用户'}}</span>
        <template v-if="!isPreview && selectedIds.includes(node.id)">
          <div class="resize-handle nw" @mousedown="startResize(node, 'nw', $event)" />
          <div class="resize-handle ne" @mousedown="startResize(node, 'ne', $event)" />
          <div class="resize-handle sw" @mousedown="startResize(node, 'sw', $event)" />
          <div class="resize-handle se" @mousedown="startResize(node, 'se', $event)" />
        </template>
      </div>
    </template>

    <!-- 框选框 -->
    <div
      v-if="marqueeState"
class="marquee-box" :style="{
        left: Math.min(marqueeState.startX, marqueeState.curX) + 'px',
        top: Math.min(marqueeState.startY, marqueeState.curY) + 'px',
        width: Math.abs(marqueeState.curX - marqueeState.startX) + 'px',
        height: Math.abs(marqueeState.curY - marqueeState.startY) + 'px',
      }"
    />

    <!-- 空状态 -->
    <div v-if="root && !allNodes().length" class="arch-empty">
      <div class="empty-icon">
        <svg width="48" height="48" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.5"><rect x="3" y="3" width="7" height="7" rx="1"/><rect x="14" y="3" width="7" height="7" rx="1"/><rect x="14" y="14" width="7" height="7" rx="1"/><rect x="3" y="14" width="7" height="7" rx="1"/></svg>
      </div>
      <div class="empty-title">空白架构图</div>
      <div class="empty-desc">从左侧拖入服务/数据库/队列/用户/边界</div>
    </div>
  </div>
</template>

<style scoped>
.arch-editor {
  width: 100%;
  height: 100%;
  overflow: auto;
  position: relative;
  background: #0d1117;
  cursor: default;
}

.arch-links {
  position: absolute;
  top: 0;
  left: 0;
  width: 100%;
  height: 100%;
  pointer-events: none;
  z-index: 1;
}

.arch-edge {
  stroke: #30363d;
  stroke-width: 1.5;
  fill: none;
  transition: stroke 0.2s;
}

.arch-edge.is-selected {
  stroke: #165DFF;
  stroke-width: 2;
}

.arch-node {
  position: absolute;
  cursor: move;
  user-select: none;
  z-index: 2;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  font-size: 12px;
  transition: box-shadow 0.15s, border-color 0.15s;
  border: 2px solid transparent;
}

.arch-node:hover {
  box-shadow: 0 0 0 1px #30363d, 0 4px 12px rgba(0,0,0,0.3);
}

.arch-node.selected {
  border-color: #165DFF;
  box-shadow: 0 0 0 2px rgba(22, 93, 255, 0.4), 0 4px 16px rgba(22, 93, 255, 0.15);
}

/* 边界 */
.boundary {
  border: 2px dashed #6e7681;
  border-radius: 12px;
  padding: 12px;
  align-items: flex-start;
  justify-content: flex-start;
  background: rgba(22, 27, 34, 0.5);
}

.boundary-header {
  display: flex;
  align-items: center;
  gap: 8px;
  color: #c9d1d9;
  font-size: 13px;
  font-weight: 600;
}

.boundary-header svg {
  color: #6e7681;
  flex-shrink: 0;
}

/* 服务 */
.service {
  background: #1a2332;
  border: 2px solid #f57c00;
  border-radius: 8px;
  padding: 10px;
  text-align: center;
  gap: 4px;
}

.service .node-icon {
  color: #ffa726;
}

.service .node-editable {
  color: #ffa726;
  font-weight: 600;
}

/* 数据库 */
.database {
  padding: 0;
  background: transparent;
  border: none;
}

.db-visual {
  width: 100%;
  height: 100%;
  display: flex;
  flex-direction: column;
  align-items: center;
}

.db-top-cap {
  width: 80%;
  height: 14px;
  border: 2px solid #388e3c;
  border-bottom: none;
  border-radius: 50% 50% 0 0;
  background: #1a3a22;
  margin-bottom: -1px;
}

.db-body {
  flex: 1;
  width: 100%;
  border: 2px solid #388e3c;
  border-radius: 0 0 8px 8px;
  background: #0d1f12;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 4px;
  padding: 6px;
  color: #66bb6a;
}

.db-body svg {
  color: #388e3c;
}

/* 队列 */
.queue {
  background: #1a0d1f;
  border: 2px solid #7b1fa2;
  border-radius: 6px;
  padding: 10px;
  text-align: center;
  gap: 4px;
}

.queue .node-icon {
  color: #ce93d8;
}

.queue .node-editable {
  color: #ce93d8;
  font-weight: 600;
}

/* 用户 */
.actor {
  background: #161b22;
  border: 2px solid #6e7681;
  border-radius: 50%;
  text-align: center;
  gap: 4px;
}

.actor .actor-svg {
  color: #c9d1d9;
}

.actor .node-editable {
  color: #c9d1d9;
  font-size: 11px;
}

/* 通用 */
.node-icon {
  display: flex;
  align-items: center;
  justify-content: center;
}

.node-editable {
  outline: none;
  min-width: 1px;
  word-break: break-word;
  line-height: 1.3;
}

.node-editable[contenteditable="true"] {
  cursor: text;
  background: rgba(22, 93, 255, 0.15);
  border-radius: 3px;
  padding: 2px 6px;
}

.node-tech {
  font-size: 10px;
  color: #8b949e;
  text-transform: uppercase;
  letter-spacing: 0.5px;
}

/* 缩放手柄 */
.resize-handle {
  position: absolute;
  width: 10px;
  height: 10px;
  background: #165DFF;
  border: 2px solid #0d1117;
  border-radius: 50%;
  z-index: 10;
  opacity: 0;
  transition: opacity 0.15s, transform 0.15s;
}

.arch-node.selected .resize-handle,
.arch-node:hover .resize-handle {
  opacity: 1;
}

.resize-handle:hover {
  transform: scale(1.3);
}

.resize-handle.nw { top: -5px; left: -5px; cursor: nw-resize; }
.resize-handle.ne { top: -5px; right: -5px; cursor: ne-resize; }
.resize-handle.sw { bottom: -5px; left: -5px; cursor: sw-resize; }
.resize-handle.se { bottom: -5px; right: -5px; cursor: se-resize; }

/* 框选 */
.marquee-box {
  position: absolute;
  border: 1px solid #165DFF;
  background: rgba(22, 93, 255, 0.08);
  pointer-events: none;
  z-index: 100;
  border-radius: 2px;
}

/* 空状态 */
.arch-empty {
  position: absolute;
  top: 50%;
  left: 50%;
  transform: translate(-50%, -50%);
  text-align: center;
  color: #8b949e;
  pointer-events: none;
}

.arch-empty .empty-icon {
  margin-bottom: 16px;
  color: #30363d;
}

.empty-title {
  font-size: 16px;
  font-weight: 600;
  color: #c9d1d9;
  margin-bottom: 8px;
}

.empty-desc {
  font-size: 13px;
  color: #6e7681;
}

/* 预览模式 */
.is-preview .arch-node {
  cursor: default;
}
</style>
