<script setup lang="ts">
/**
 * editors/ArchitectureEditor.vue
 *
 * 架构图编辑器（C4 模型风格）。
 * 参考 drawio / Structurizr / C4 model。
 *
 * 设计：
 * - 复用画布编辑器的拖拽逻辑
 * - 特殊渲染：数据库（圆柱）、队列、用户（人形）、边界（容器框）
 * - 边（依赖关系）用 SVG 绘制
 */

import { computed, ref, onMounted, onUnmounted } from 'vue'
import { store } from '../core/store'
import type { VisualNode } from '../core/types'

const doc = computed(() => store.doc)
const root = computed(() => (doc.value ? doc.value.nodes[doc.value.rootId] : null))
const selectedIds = computed(() => store.selectedIds)
const mode = computed(() => store.state.mode)
const isPreview = computed(() => mode.value === 'preview')

const dragState = ref<{ id: string; startX: number; startY: number; origX: number; origY: number } | null>(null)

function childrenOf(id: string): VisualNode[] {
  return store.getChildren(id)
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
  store.select(id)
}

function startDrag(node: VisualNode, event: MouseEvent) {
  if (isPreview.value || !node.position) return
  event.preventDefault()
  event.stopPropagation()
  store.select(node.id)
  dragState.value = {
    id: node.id,
    startX: event.clientX,
    startY: event.clientY,
    origX: node.position.x,
    origY: node.position.y,
  }
}

function onMouseMove(event: MouseEvent) {
  if (!dragState.value) return
  const dx = event.clientX - dragState.value.startX
  const dy = event.clientY - dragState.value.startY
  store.updateNodePosition(dragState.value.id, dragState.value.origX + dx, dragState.value.origY + dy)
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
  }
  dragState.value = null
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
  if (!isPreview.value) store.clearSelection()
}

// 计算边路径
function edgePath(edge: VisualNode): string {
  const source = store.getNode(edge.source!)
  const target = store.getNode(edge.target!)
  if (!source?.position || !target?.position) return ''
  const x1 = source.position.x + (source.size?.width || 100) / 2
  const y1 = source.position.y + (source.size?.height || 60) / 2
  const x2 = target.position.x + (target.size?.width || 100) / 2
  const y2 = target.position.y + (target.size?.height || 60) / 2
  return `M ${x1} ${y1} L ${x2} ${y2}`
}

onMounted(() => {
  window.addEventListener('mousemove', onMouseMove)
  window.addEventListener('mouseup', onMouseUp)
})
onUnmounted(() => {
  window.removeEventListener('mousemove', onMouseMove)
  window.removeEventListener('mouseup', onMouseUp)
})
</script>

<template>
  <div
    class="arch-editor"
    @click="clearSelection"
    @drop="onDrop"
    @dragover="onDragOver"
  >
    <!-- 边（依赖关系） -->
    <svg class="arch-links" v-if="root">
      <g v-for="edge in allEdges()" :key="edge.id">
        <path
          :d="edgePath(edge)"
          stroke="#909399"
          stroke-width="1.5"
          fill="none"
          marker-end="url(#arrow)"
        />
      </g>
      <defs>
        <marker id="arrow" viewBox="0 0 10 10" refX="8" refY="5" markerWidth="6" markerHeight="6" orient="auto">
          <path d="M 0 0 L 10 5 L 0 10 z" fill="#909399" />
        </marker>
      </defs>
    </svg>

    <!-- 节点 -->
    <template v-for="node in allNodes()" :key="node.id">
      <!-- 边界（容器） -->
      <div
        v-if="node.type === 'boundary' && node.position"
        class="arch-node boundary"
        :class="{ selected: selectedIds.includes(node.id) }"
        :style="{
          left: node.position.x + 'px',
          top: node.position.y + 'px',
          width: (node.size?.width || 300) + 'px',
          height: (node.size?.height || 200) + 'px',
          background: node.props.fill || 'transparent',
          borderColor: node.props.stroke || '#9e9e9e',
        }"
        @mousedown="startDrag(node, $event)"
        @click="selectNode(node.id, $event)"
      >
        <div class="boundary-label">{{ node.props.label || '系统' }}</div>
      </div>

      <!-- 服务 -->
      <div
        v-else-if="node.type === 'service' && node.position"
        class="arch-node service"
        :class="{ selected: selectedIds.includes(node.id) }"
        :style="{
          left: node.position.x + 'px',
          top: node.position.y + 'px',
          width: (node.size?.width || 140) + 'px',
          height: (node.size?.height || 70) + 'px',
          background: node.props.fill || '#fff3e0',
          borderColor: node.props.stroke || '#f57c00',
        }"
        @mousedown="startDrag(node, $event)"
        @click="selectNode(node.id, $event)"
      >
        <div class="service-icon">⚙</div>
        <div class="service-label">{{ node.props.label || '服务' }}</div>
        <div class="service-tech" v-if="node.props.tech">{{ node.props.tech }}</div>
      </div>

      <!-- 数据库（圆柱形） -->
      <div
        v-else-if="node.type === 'database' && node.position"
        class="arch-node database"
        :class="{ selected: selectedIds.includes(node.id) }"
        :style="{
          left: node.position.x + 'px',
          top: node.position.y + 'px',
          width: (node.size?.width || 120) + 'px',
          height: (node.size?.height || 100) + 'px',
        }"
        @mousedown="startDrag(node, $event)"
        @click="selectNode(node.id, $event)"
      >
        <div class="db-cylinder" :style="{ background: node.props.fill || '#e8f5e9', borderColor: node.props.stroke || '#388e3c' }">
          <div class="db-top"></div>
          <div class="db-body">
            <div class="db-label">{{ node.props.label || '数据库' }}</div>
            <div class="db-engine">{{ node.props.engine || '' }}</div>
          </div>
        </div>
      </div>

      <!-- 队列 -->
      <div
        v-else-if="node.type === 'queue' && node.position"
        class="arch-node queue"
        :class="{ selected: selectedIds.includes(node.id) }"
        :style="{
          left: node.position.x + 'px',
          top: node.position.y + 'px',
          width: (node.size?.width || 120) + 'px',
          height: (node.size?.height || 60) + 'px',
          background: node.props.fill || '#f3e5f5',
          borderColor: node.props.stroke || '#7b1fa2',
        }"
        @mousedown="startDrag(node, $event)"
        @click="selectNode(node.id, $event)"
      >
        <div class="queue-icon">📭</div>
        <div class="queue-label">{{ node.props.label || '队列' }}</div>
      </div>

      <!-- 用户 -->
      <div
        v-else-if="node.type === 'actor' && node.position"
        class="arch-node actor"
        :class="{ selected: selectedIds.includes(node.id) }"
        :style="{
          left: node.position.x + 'px',
          top: node.position.y + 'px',
          width: (node.size?.width || 80) + 'px',
          height: (node.size?.height || 80) + 'px',
        }"
        @mousedown="startDrag(node, $event)"
        @click="selectNode(node.id, $event)"
      >
        <div class="actor-icon">👤</div>
        <div class="actor-label">{{ node.props.label || '用户' }}</div>
      </div>
    </template>

    <div v-if="root && !allNodes().length" class="ve-empty arch-empty">
      空白架构图<br />
      <small>从左侧拖入服务/数据库/队列/用户/边界</small>
    </div>
  </div>
</template>

<style scoped>
.arch-editor {
  height: 100%;
  overflow: auto;
  position: relative;
  background: #fafbfc;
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
}

.arch-node.selected {
  outline: 2px solid #409eff;
  outline-offset: 2px;
}

.boundary {
  border: 2px dashed;
  border-radius: 8px;
  padding: 24px 12px 12px;
  align-items: flex-start;
  justify-content: flex-start;
}

.boundary-label {
  font-size: 13px;
  font-weight: 600;
  color: #606266;
  padding: 2px 8px;
  background: rgba(255, 255, 255, 0.8);
  border-radius: 3px;
}

.service {
  border: 2px solid;
  border-radius: 6px;
  padding: 8px;
  text-align: center;
}

.service-icon {
  font-size: 20px;
}

.service-label {
  font-weight: 600;
  color: #1f2329;
  margin-top: 2px;
}

.service-tech {
  font-size: 10px;
  color: #909399;
}

.database {
  padding: 0;
}

.db-cylinder {
  width: 100%;
  height: 100%;
  border: 2px solid;
  border-radius: 50% / 12px;
  display: flex;
  flex-direction: column;
  position: relative;
}

.db-top {
  height: 16px;
  border-bottom: 2px solid;
  border-color: inherit;
  border-radius: 50% / 100% 100% 0 0;
  background: inherit;
  opacity: 0.7;
}

.db-body {
  flex: 1;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
}

.db-label {
  font-weight: 600;
  color: #1f2329;
}

.db-engine {
  font-size: 10px;
  color: #909399;
  text-transform: uppercase;
}

.queue {
  border: 2px solid;
  border-radius: 4px;
  padding: 8px;
  text-align: center;
}

.queue-icon {
  font-size: 18px;
}

.queue-label {
  font-weight: 600;
  color: #1f2329;
}

.actor {
  text-align: center;
}

.actor-icon {
  font-size: 32px;
}

.actor-label {
  font-size: 11px;
  color: #606266;
  margin-top: 2px;
}

.arch-empty {
  position: absolute;
  top: 50%;
  left: 50%;
  transform: translate(-50%, -50%);
}
</style>
