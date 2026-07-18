<script setup lang="ts">
/**
 * editors/MindmapEditor.vue
 *
 * 思维导图编辑器。
 * 参考 XMind / MindMeister / drawio mindmap。
 *
 * 设计：
 * - 中心主题在左，分支向右展开（简化版树形布局）
 * - SVG 绘制连接线
 * - 节点可拖拽移动
 * - 双击编辑文本
 */

import { computed, ref, onMounted, onUnmounted } from 'vue'
import { store } from '../core/store'
import type { VisualNode } from '../core/types'

const doc = computed(() => store.doc)
const root = computed(() => (doc.value ? doc.value.nodes[doc.value.rootId] : null))
const selectedIds = computed(() => store.selectedIds)
const mode = computed(() => store.state.mode)
const isPreview = computed(() => mode.value === 'preview')

const editingId = ref<string | null>(null)
const dragState = ref<{ id: string; startX: number; startY: number; origX: number; origY: number } | null>(null)

function childrenOf(id: string): VisualNode[] {
  return store.getChildren(id)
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

function startEdit(id: string, event: MouseEvent) {
  if (isPreview.value) return
  event.stopPropagation()
  editingId.value = id
  store.select(id)
}

function commitEdit(id: string, event: FocusEvent) {
  const text = (event.target as HTMLElement).innerText
  const node = store.getNode(id)
  if (node && node.props.text !== text) {
    store.updateNodeProps(id, { text }, '编辑文本')
  }
  editingId.value = null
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

// 计算连接线路径（贝塞尔曲线）
function linkPath(from: VisualNode, to: VisualNode): string {
  if (!from.position || !to.position) return ''
  const x1 = from.position.x + (from.size?.width || 120)
  const y1 = from.position.y + (from.size?.height || 40) / 2
  const x2 = to.position.x
  const y2 = to.position.y + (to.size?.height || 40) / 2
  const mx = (x1 + x2) / 2
  return `M ${x1} ${y1} C ${mx} ${y1}, ${mx} ${y2}, ${x2} ${y2}`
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
    class="mindmap-editor"
    @click="clearSelection"
    @drop="onDrop"
    @dragover="onDragOver"
  >
    <svg class="mindmap-links" v-if="root">
      <template v-for="branch in childrenOf(root.id)" :key="'l-' + branch.id">
        <path
          v-if="root.position && branch.position"
          :d="linkPath(root, branch)"
          stroke="#909399"
          stroke-width="2"
          fill="none"
        />
        <template v-for="sub in childrenOf(branch.id)" :key="'ls-' + sub.id">
          <path
            v-if="branch.position && sub.position"
            :d="linkPath(branch, sub)"
            stroke="#c0c4cc"
            stroke-width="1.5"
            fill="none"
          />
        </template>
      </template>
    </svg>

    <!-- 中心主题 -->
    <div
      v-if="root && root.position"
      class="mindmap-node root"
      :class="{ selected: selectedIds.includes(root.id) }"
      :style="{
        left: root.position.x + 'px',
        top: root.position.y + 'px',
        width: (root.size?.width || 160) + 'px',
        height: (root.size?.height || 60) + 'px',
      }"
      @click="selectNode(root.id, $event)"
      @dblclick="startEdit(root.id, $event)"
    >
      <span
        v-if="!isPreview"
        :contenteditable="editingId === root.id"
        @blur="commitEdit(root.id, $event)"
      >{{ root.props.text || '中心主题' }}</span>
      <span v-else>{{ root.props.text }}</span>
    </div>

    <!-- 分支节点 -->
    <template v-if="root">
      <template v-for="branch in childrenOf(root.id)" :key="branch.id">
        <div
          v-if="branch.position"
          class="mindmap-node branch"
          :class="{ selected: selectedIds.includes(branch.id) }"
          :style="{
            left: branch.position.x + 'px',
            top: branch.position.y + 'px',
            width: (branch.size?.width || 120) + 'px',
            height: (branch.size?.height || 40) + 'px',
            background: branch.props.color || '#e3f2fd',
          }"
          @mousedown="startDrag(branch, $event)"
          @click="selectNode(branch.id, $event)"
          @dblclick="startEdit(branch.id, $event)"
        >
          <span
            v-if="!isPreview"
            :contenteditable="editingId === branch.id"
            @blur="commitEdit(branch.id, $event)"
          >{{ branch.props.text || '分支' }}</span>
          <span v-else>{{ branch.props.text }}</span>
        </div>

        <!-- 子分支 -->
        <template v-for="sub in childrenOf(branch.id)" :key="sub.id">
          <div
            v-if="sub.position"
            class="mindmap-node sub"
            :class="{ selected: selectedIds.includes(sub.id) }"
            :style="{
              left: sub.position.x + 'px',
              top: sub.position.y + 'px',
              width: (sub.size?.width || 100) + 'px',
              height: (sub.size?.height || 32) + 'px',
              background: sub.props.color || '#f5f7fa',
            }"
            @mousedown="startDrag(sub, $event)"
            @click="selectNode(sub.id, $event)"
            @dblclick="startEdit(sub.id, $event)"
          >
            <span
              v-if="!isPreview"
              :contenteditable="editingId === sub.id"
              @blur="commitEdit(sub.id, $event)"
            >{{ sub.props.text || '子分支' }}</span>
            <span v-else>{{ sub.props.text }}</span>
          </div>
        </template>
      </template>
    </template>

    <div v-if="root && !childrenOf(root.id).length" class="ve-empty mindmap-empty">
      空白思维导图<br />
      <small>从左侧拖入分支节点</small>
    </div>
  </div>
</template>

<style scoped>
.mindmap-editor {
  height: 100%;
  overflow: auto;
  position: relative;
  background: #fafbfc;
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

.mindmap-node {
  position: absolute;
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 6px 12px;
  border-radius: 6px;
  font-size: 13px;
  cursor: move;
  user-select: none;
  z-index: 2;
  border: 2px solid transparent;
}

.mindmap-node.root {
  background: #409eff;
  color: white;
  font-size: 16px;
  font-weight: 600;
  border-radius: 30px;
}

.mindmap-node.branch {
  border-color: #c0c4cc;
  font-weight: 500;
}

.mindmap-node.sub {
  font-size: 12px;
  border: 1px solid #dcdfe6;
}

.mindmap-node.selected {
  outline: 2px solid #409eff;
  outline-offset: 2px;
}

.mindmap-node span {
  outline: none;
  min-width: 1px;
}

.mindmap-node span[contenteditable='true'] {
  cursor: text;
}

.mindmap-empty {
  position: absolute;
  top: 50%;
  left: 50%;
  transform: translate(-50%, -50%);
}
</style>
