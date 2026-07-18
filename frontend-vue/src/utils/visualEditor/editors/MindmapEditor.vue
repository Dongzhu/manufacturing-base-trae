<script setup lang="ts">
/**
 * editors/MindmapEditor.vue
 *
 * 思维导图编辑器 - 全面重构版
 * 修复：暗色主题、多选拖拽、节点缩放、自动布局、折叠展开、键盘操作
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
const collapsedIds = ref<Set<string>>(new Set())
const editorRef = ref<HTMLElement>()

function childrenOf(id: string): VisualNode[] {
  return store.getChildren(id).filter(n => !n.source && !collapsedIds.value.has(n.id))
}

function hasChildren(id: string): boolean {
  return store.getChildren(id).some(n => !n.source)
}

function toggleCollapse(id: string, event: MouseEvent) {
  event.stopPropagation()
  if (collapsedIds.value.has(id)) {
    collapsedIds.value.delete(id)
  } else {
    collapsedIds.value.add(id)
  }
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
  // Don't drag if clicking resize handle or collapse button
  const target = event.target as HTMLElement
  if (target.closest('.resize-handle') || target.closest('.collapse-btn')) return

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
  if (!target.classList.contains('mindmap-editor') && !target.classList.contains('mindmap-links')) return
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

    if (handle.includes('e')) newW = Math.max(60, origSize.width + dx)
    if (handle.includes('w')) { newW = Math.max(60, origSize.width - dx); newX = origPos.x + dx }
    if (handle.includes('s')) newH = Math.max(30, origSize.height + dy)
    if (handle.includes('n')) { newH = Math.max(30, origSize.height - dy); newY = origPos.y + dy }

    store.updateNodeSize(id, newW, newH)
    if (newX !== origPos.x || newY !== origPos.y) {
      store.updateNodePosition(id, newX, newY)
    }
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

function allNodes(): VisualNode[] {
  if (!root.value) return []
  const result: VisualNode[] = []
  const collect = (id: string) => {
    childrenOf(id).forEach(n => {
      if (!n.source) { result.push(n); collect(n.id) }
    })
  }
  result.push(root.value)
  collect(root.value.id)
  return result
}

function startEdit(id: string, event: MouseEvent) {
  if (isPreview.value) return
  event.stopPropagation()
  editingId.value = id
  store.select(id)
  nextTick(() => {
    const el = editorRef.value?.querySelector(`[data-node-id="${id}"] .node-text`) as HTMLElement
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
  if (node && node.props.text !== text) {
    store.updateNodeProps(id, { text: text || (id === root.value?.id ? '中心主题': '分支') }, '编辑文本')
  }
  editingId.value = null
}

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
      selectedIds.value.forEach(id => {
        if (id !== root.value?.id) store.deleteNode(id)
      })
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

function linkPath(from: VisualNode, to: VisualNode): string {
  if (!from.position || !to.position || !from.size || !to.size) return ''
  const x1 = from.position.x + from.size.width
  const y1 = from.position.y + from.size.height / 2
  const x2 = to.position.x
  const y2 = to.position.y + to.size.height / 2
  const mx = (x1 + x2) / 2
  return `M ${x1} ${y1} C ${mx} ${y1}, ${mx} ${y2}, ${x2} ${y2}`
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

function nodeClasses(node: VisualNode): Record<string, boolean> {
  const isRoot = node.id === root.value?.id
  const depth = getDepth(node.id)
  return {
    'mindmap-node': true,
    'root': isRoot,
    'branch': depth === 1,
    'sub': depth >= 2,
    'selected': selectedIds.value.includes(node.id),
    'collapsed': collapsedIds.value.has(node.id),
    'has-children': hasChildren(node.id),
  }
}

function getDepth(id: string): number {
  let depth = 0
  let current = store.getNode(id)
  while (current && current.parentId && current.parentId !== root.value?.id) {
    depth++
    current = store.getNode(current.parentId)
  }
  if (current?.parentId === root.value?.id) depth++
  return depth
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
class="mindmap-editor" :class="{ 'is-preview': isPreview }"
    @click="clearSelection"
    @mousedown="startMarquee"
    @drop="onDrop"
    @dragover="onDragOver"
  >
    <!-- SVG 连接线 -->
    <svg class="mindmap-links" v-if="root">
      <template v-for="node in allNodes()" :key="'link-' + node.id">
        <template v-if="node.id !== root?.id && node.position">
          <path
            :d="linkPath(store.getNode(node.parentId!)!, node)"
            class="mindmap-link"
            :class="{ 'is-selected': selectedIds.includes(node.id) || selectedIds.includes(node.parentId!) }"
          />
        </template>
      </template>
    </svg>

    <!-- 节点渲染 -->
    <template v-for="node in allNodes()" :key="node.id">
      <div v-if="node.position && node.size" :class="nodeClasses(node)"
        :style="nodeStyle(node)"
        :data-node-id="node.id"
        @mousedown="startDrag(node, $event)"
        @click="selectNode(node.id, $event)"
        @dblclick="startEdit(node.id, $event)"
      >
        <!-- 折叠按钮 -->
        <div
          v-if="!isPreview && hasChildren(node.id)"
          class="collapse-btn"
          :class="{ 'is-collapsed': collapsedIds.has(node.id) }"
          @mousedown.stop
          @click="toggleCollapse(node.id, $event)"
        >
          <svg v-if="collapsedIds.has(node.id)" width="10" height="10" viewBox="0 0 10 10"><path d="M3 2 L7 5 L3 8" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="round"/></svg>
          <svg v-else width="10" height="10" viewBox="0 0 10 10"><path d="M2 3 L5 7 L8 3" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="round"/></svg>
        </div>

        <!-- 文本内容 -->
        <div
class="node-text" :contenteditable="!isPreview && editingId === node.id"
          @blur="commitEdit(node.id, $event)"
          @keydown.enter.prevent="($event.target as HTMLElement).blur()"
        >{{ node.props.text || (node.id === root?.id ? '中心主题': '分支') }}</div>

        <!-- 缩放手柄 -->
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
    <div v-if="root && !childrenOf(root.id).length" class="mindmap-empty">
      <div class="empty-icon">🧠</div>
      <div class="empty-title">空白思维导图</div>
      <div class="empty-desc">从左侧拖入分支节点开始创作</div>
    </div>
  </div>
</template>

<style scoped>
.mindmap-editor {
  width: 100%;
  height: 100%;
  overflow: auto;
  position: relative;
  background: #0d1117;
  cursor: default;
}

.mindmap-links {
  position: absolute;
  top: 0;
  left: 0;
  width: 100%;
  height: 100%;
  pointer-events: none;
  z-index: 1;
}

.mindmap-link {
  stroke: #30363d;
  stroke-width: 2;
  fill: none;
  transition: stroke 0.2s;
}

.mindmap-link.is-selected {
  stroke: #165DFF;
  stroke-width: 2.5;
}

.mindmap-node {
  position: absolute;
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 8px 16px;
  border-radius: 8px;
  font-size: 13px;
  cursor: move;
  user-select: none;
  z-index: 2;
  border: 2px solid transparent;
  background: #161b22;
  color: #c9d1d9;
  transition: box-shadow 0.15s, border-color 0.15s, transform 0.1s;
  min-width: 80px;
  min-height: 36px;
}

.mindmap-node:hover {
  box-shadow: 0 0 0 1px #30363d, 0 4px 12px rgba(0,0,0,0.3);
}

.mindmap-node.root {
  background: linear-gradient(135deg, #165DFF 0%, #0d3dd9 100%);
  color: white;
  font-size: 16px;
  font-weight: 700;
  border-radius: 50px;
  border-color: #36A3FF;
  box-shadow: 0 0 20px rgba(22, 93, 255, 0.3);
}

.mindmap-node.root:hover {
  box-shadow: 0 0 0 1px #36A3FF, 0 0 30px rgba(22, 93, 255, 0.4);
}

.mindmap-node.branch {
  border-color: #165DFF;
  font-weight: 600;
  font-size: 14px;
}

.mindmap-node.sub {
  font-size: 12px;
  border: 1px solid #30363d;
  background: #0d1117;
}

.mindmap-node.selected {
  border-color: #165DFF;
  box-shadow: 0 0 0 2px rgba(22, 93, 255, 0.4), 0 4px 16px rgba(22, 93, 255, 0.15);
}

.mindmap-node.root.selected {
  box-shadow: 0 0 0 2px rgba(54, 163, 255, 0.5), 0 0 30px rgba(22, 93, 255, 0.5);
}

.node-text {
  outline: none;
  min-width: 1px;
  text-align: center;
  word-break: break-word;
  line-height: 1.4;
}

.node-text[contenteditable="true"] {
  cursor: text;
  background: rgba(22, 93, 255, 0.1);
  border-radius: 4px;
  padding: 2px 6px;
}

/* 折叠按钮 */
.collapse-btn {
  position: absolute;
  right: -10px;
  top: 50%;
  transform: translateY(-50%);
  width: 18px;
  height: 18px;
  border-radius: 50%;
  background: #21262d;
  border: 1.5px solid #30363d;
  display: flex;
  align-items: center;
  justify-content: center;
  cursor: pointer;
  color: #8b949e;
  font-size: 10px;
  z-index: 10;
  transition: all 0.15s;
}

.collapse-btn:hover {
  background: #165DFF;
  border-color: #165DFF;
  color: white;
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

.mindmap-node.selected .resize-handle,
.mindmap-node:hover .resize-handle {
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
.mindmap-empty {
  position: absolute;
  top: 50%;
  left: 50%;
  transform: translate(-50%, -50%);
  text-align: center;
  color: #8b949e;
  pointer-events: none;
}

.empty-icon {
  font-size: 48px;
  margin-bottom: 16px;
  opacity: 0.5;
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
.is-preview .mindmap-node {
  cursor: default;
}
</style>
