<script setup lang="ts">
/**
 * shell/LayerPanel.vue
 *
 * 图层管理面板（参考 Figma Layers / Photoshop 图层 / tldraw Page Panel）。
 *
 * 仅在画布类编辑器（canvas / flow / mindmap / architecture）显示。
 * 功能：
 * 1. 按 z-order 倒序列出根节点下的所有子节点（顶层在上方）
 * 2. 点击选中、Shift 多选
 * 3. 拖拽排序（调用 moveNode）
 * 4. 右侧快捷按钮：置顶/上移/下移/置底/删除
 * 5. 显示节点类型图标与名称
 */

import { computed, ref } from 'vue'
import { store } from '../core/store'
import { registry } from '../core/registry'
import type { VisualNode } from '../core/types'

const doc = computed(() => store.doc)
const editorType = computed(() => doc.value?.type)
const isCanvasLike = computed(() =>
  ['canvas', 'flow', 'mindmap', 'architecture'].includes(editorType.value || ''),
)

/** 顶层节点列表（按 z-order 倒序：最上层在最前） */
const layers = computed<VisualNode[]>(() => {
  if (!doc.value) return []
  const root = doc.value.nodes[doc.value.rootId]
  if (!root) return []
  // 按 index 倒序，使最上层（index 最大）排在最前
  return store
    .getChildren(root.id)
    .slice()
    .reverse()
})

const selectedIds = computed(() => store.selectedIds)

function isSelected(id: string): boolean {
  return selectedIds.value.includes(id)
}

function selectLayer(id: string, event: MouseEvent) {
  store.select(id, event.shiftKey)
}

function getNodeLabel(node: VisualNode): string {
  const schema = registry.getSchema(node.type)
  if (node.props.label) return node.props.label
  if (node.props.text) return node.props.text
  return schema?.title || node.type
}

function getNodeIcon(node: VisualNode): string {
  return registry.getSchema(node.type)?.icon || '◻'
}

// ============ 排序操作 ============
function bringToFront() {
  selectedIds.value.forEach((id) => {
    const node = store.getNode(id)
    if (node?.parentId) {
      const siblings = store.getChildren(node.parentId)
      const idx = siblings.findIndex((n) => n.id === id)
      store.moveNode(id, node.parentId, siblings.length)
      void idx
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

function moveForward() {
  selectedIds.value.forEach((id) => {
    const node = store.getNode(id)
    if (node?.parentId) {
      const siblings = store.getChildren(node.parentId)
      const idx = siblings.findIndex((n) => n.id === id)
      // 向上移动一层（index 增大方向）
      if (idx < siblings.length - 1) {
        store.moveNode(id, node.parentId, idx + 2)
      }
    }
  })
}

function moveBackward() {
  selectedIds.value.forEach((id) => {
    const node = store.getNode(id)
    if (node?.parentId) {
      const siblings = store.getChildren(node.parentId)
      const idx = siblings.findIndex((n) => n.id === id)
      if (idx > 0) {
        store.moveNode(id, node.parentId, idx - 1)
      }
    }
  })
}

function deleteSelected() {
  selectedIds.value.slice().forEach((id) => store.deleteNode(id))
}

// ============ 拖拽排序 ============
const dragId = ref<string | null>(null)
const dropTargetId = ref<string | null>(null)
const dropPosition = ref<'before' | 'after'>('before')

function onDragStart(event: DragEvent, id: string) {
  dragId.value = id
  if (event.dataTransfer) {
    event.dataTransfer.effectAllowed = 'move'
    event.dataTransfer.setData('text/plain', id)
  }
}

function onDragOver(event: DragEvent, id: string) {
  if (!dragId.value || dragId.value === id) return
  event.preventDefault()
  dropTargetId.value = id
  // 根据鼠标位置判断插入到目标的前面还是后面
  const target = event.currentTarget as HTMLElement
  const rect = target.getBoundingClientRect()
  const midpoint = rect.top + rect.height / 2
  dropPosition.value = event.clientY < midpoint ? 'before' : 'after'
  if (event.dataTransfer) event.dataTransfer.dropEffect = 'move'
}

function onDrop(event: DragEvent, targetId: string) {
  event.preventDefault()
  if (!dragId.value || dragId.value === targetId) {
    resetDrag()
    return
  }
  const node = store.getNode(dragId.value)
  if (!node?.parentId) {
    resetDrag()
    return
  }
  const siblings = store.getChildren(node.parentId)
  // layers 是倒序的，需要还原到正向 index
  let targetIndex = siblings.findIndex((n) => n.id === targetId)
  if (targetIndex < 0) {
    resetDrag()
    return
  }
  // dropPosition 是相对于倒序视图的；before=在目标上方=正向 index 增大方向
  if (dropPosition.value === 'before') {
    // 在目标"上方"（倒序视图），相当于正向 index 比目标大
    targetIndex = targetIndex + 1
  }
  store.moveNode(dragId.value, node.parentId, targetIndex)
  resetDrag()
}

function resetDrag() {
  dragId.value = null
  dropTargetId.value = null
  dropPosition.value = 'before'
}

function onDragEnd() {
  resetDrag()
}
</script>

<template>
  <div v-if="isCanvasLike" class="layer-panel">
    <div class="panel-header">
      <span class="header-title">图层</span>
      <span class="header-count">{{ layers.length }}</span>
      <div class="header-actions" v-if="selectedIds.length">
        <button class="icon-btn" title="置顶" @click="bringToFront">⤒</button>
        <button class="icon-btn" title="上移" @click="moveForward">↑</button>
        <button class="icon-btn" title="下移" @click="moveBackward">↓</button>
        <button class="icon-btn" title="置底" @click="sendToBack">⤓</button>
        <button class="icon-btn danger" title="删除" @click="deleteSelected">×</button>
      </div>
    </div>

    <div class="layer-list" v-if="layers.length">
      <div
        v-for="node in layers"
        :key="node.id"
        class="layer-item"
        :class="{
          selected: isSelected(node.id),
          'drop-target-before': dropTargetId === node.id && dropPosition === 'before',
          'drop-target-after': dropTargetId === node.id && dropPosition === 'after',
          dragging: dragId === node.id,
        }"
        draggable="true"
        @click="selectLayer(node.id, $event)"
        @dragstart="onDragStart($event, node.id)"
        @dragover="onDragOver($event, node.id)"
        @drop="onDrop($event, node.id)"
        @dragend="onDragEnd"
      >
        <span class="drag-handle" title="拖拽排序">⋮⋮</span>
        <span class="layer-icon">{{ getNodeIcon(node) }}</span>
        <span class="layer-label">{{ getNodeLabel(node) }}</span>
        <span class="layer-type">{{ node.type }}</span>
      </div>
    </div>
    <div v-else class="ve-empty">
      暂无图层<br />
      <small>从组件库添加元素</small>
    </div>
  </div>
</template>

<style scoped>
.layer-panel {
  height: 100%;
  display: flex;
  flex-direction: column;
}

.panel-header {
  display: flex;
  align-items: center;
  padding: 8px 12px;
  border-bottom: 1px solid #e4e7ed;
  gap: 6px;
  font-size: 13px;
}

.header-title {
  font-weight: 600;
  color: #1f2329;
}

.header-count {
  font-size: 11px;
  color: #909399;
  background: #f0f2f5;
  padding: 1px 6px;
  border-radius: 8px;
}

.header-actions {
  margin-left: auto;
  display: flex;
  gap: 2px;
}

.icon-btn {
  width: 22px;
  height: 22px;
  border: 1px solid #dcdfe6;
  background: #fff;
  border-radius: 3px;
  cursor: pointer;
  font-size: 12px;
  color: #606266;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  padding: 0;
}

.icon-btn:hover:not(:disabled) {
  color: #409eff;
  border-color: #c6e2ff;
  background: #ecf5ff;
}

.icon-btn.danger:hover {
  color: #f56c6c;
  border-color: #fbc4c4;
  background: #fef0f0;
}

.layer-list {
  flex: 1;
  overflow: auto;
  padding: 4px 0;
}

.layer-item {
  display: flex;
  align-items: center;
  padding: 4px 12px;
  gap: 6px;
  cursor: pointer;
  font-size: 12px;
  color: #606266;
  border-left: 2px solid transparent;
  user-select: none;
  position: relative;
}

.layer-item:hover {
  background: #f5f7fa;
}

.layer-item.selected {
  background: #ecf5ff;
  color: #1976d2;
  border-left-color: #409eff;
}

.layer-item.dragging {
  opacity: 0.4;
}

.layer-item.drop-target-before::before {
  content: '';
  position: absolute;
  top: 0;
  left: 0;
  right: 0;
  height: 2px;
  background: #409eff;
}

.layer-item.drop-target-after::after {
  content: '';
  position: absolute;
  bottom: 0;
  left: 0;
  right: 0;
  height: 2px;
  background: #409eff;
}

.drag-handle {
  color: #c0c4cc;
  cursor: grab;
  font-size: 10px;
  letter-spacing: -2px;
}

.drag-handle:active {
  cursor: grabbing;
}

.layer-icon {
  font-size: 14px;
  width: 18px;
  text-align: center;
}

.layer-label {
  flex: 1;
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.layer-type {
  font-size: 10px;
  color: #c0c4cc;
  font-family: 'Consolas', monospace;
  background: #f0f2f5;
  padding: 1px 4px;
  border-radius: 2px;
}

.ve-empty {
  padding: 32px 12px;
  text-align: center;
  color: #909399;
  font-size: 12px;
}

.ve-empty small {
  color: #c0c4cc;
  font-size: 11px;
}
</style>
