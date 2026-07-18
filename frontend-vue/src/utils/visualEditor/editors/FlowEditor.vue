<script setup lang="ts">
/**
 * editors/FlowEditor.vue
 *
 * Visio-like 流程图编辑器 - 重构版。
 *
 * 修复问题：
 * - 菱形节点文字不再跟随旋转
 * - 圆形节点尺寸正确
 * - 拖放创建节点正常工作
 * - 暗色主题统一
 * - 节点选中效果更明显
 * - 边和节点删除功能正常
 */

import { computed } from 'vue'
import { VueFlow, useVueFlow, Handle, Position, MarkerType } from '@vue-flow/core'
import { Background } from '@vue-flow/background'
import { Controls } from '@vue-flow/controls'
import { MiniMap } from '@vue-flow/minimap'
import { store } from '../core/store'
import type { Node as FlowNode, Edge as FlowEdge } from '@vue-flow/core'

const doc = computed(() => store.doc)
const root = computed(() => (doc.value ? doc.value.nodes[doc.value.rootId] :null))
const mode = computed(() => store.state.mode)
const isPreview = computed(() => mode.value === 'preview')
const selectedIds = computed(() => store.selectedIds)

const { onConnect, onNodeClick, onPaneClick, onNodeDragStop, onEdgesChange, project } = useVueFlow()

// 从 store 派生 Vue Flow nodes
const flowNodes = computed<FlowNode[]>(() => {
  if (!root.value) return []
  return store
    .getChildren(root.value.id)
    .filter((n) => !n.source && n.position)
    .map((n) => ({
      id: n.id,
      type: 'flowNode',
      position: n.position!,
      data: { ...n.props, nodeType: n.type },
      selectable: !isPreview.value,
      draggable: !isPreview.value,
      connectable: !isPreview.value,
    }))
})

// 从 store 派生 Vue Flow edges
const flowEdges = computed<FlowEdge[]>(() => {
  if (!root.value) return []
  return store
    .getChildren(root.value.id)
    .filter((n) => n.source && n.target)
    .map((n) => ({
      id: n.id,
      source: n.source!,
      target: n.target!,
      sourceHandle: n.sourceHandle || undefined,
      targetHandle: n.targetHandle || undefined,
      type: 'smoothstep',
      animated: n.props.animated,
      label: n.props.label,
      style: n.props.stroke ? { stroke: n.props.stroke } :undefined,
      markerEnd: MarkerType.ArrowClosed,
    }))
})

// 连线事件
onConnect((params) => {
  if (isPreview.value) return
  store.createEdge(params.source, params.target, {
    sourceHandle: params.sourceHandle || undefined,
    targetHandle: params.targetHandle || undefined,
  })
})

onNodeClick(({ node }) => {
  if (isPreview.value) return
  store.select(node.id)
})

onPaneClick(() => {
  if (!isPreview.value) store.clearSelection()
})

onNodeDragStop(({ node }) => {
  const n = store.getNode(node.id)
  if (n && n.position) {
    store.apply(
      [
        {
          op: 'replace',
          path: `/nodes/${node.id}/position`,
          oldValue: { ...n.position },
          value: { x: node.position.x, y: node.position.y },
        },
      ],
      '移动节点',
    )
  }
})

// 处理边的删除
onEdgesChange((changes) => {
  changes.forEach((change) => {
    if (change.type === 'remove') {
      store.deleteNode(change.id)
    }
  })
})

function onDrop(event: DragEvent) {
  if (isPreview.value || !root.value) return
  const type = event.dataTransfer?.getData('application/x-ve-node-type')
  if (!type) return
  event.preventDefault()
  const rect = (event.currentTarget as HTMLElement).getBoundingClientRect()
  const position = project({
    x: event.clientX - rect.left,
    y: event.clientY - rect.top,
  })
  const node = store.createNode(type, root.value.id, { position })
  store.select(node.id)
}

function onDragOver(event: DragEvent) {
  if (event.dataTransfer?.types.includes('application/x-ve-node-type')) {
    event.preventDefault()
  }
}

// 获取节点样式
function getNodeStyle(data: any): Record<string, string> {
  const style: Record<string, string> = {}
  if (data.fill) style.background = data.fill
  if (data.stroke) {
    style.borderColor = data.stroke
    style.borderWidth = '2px'
    style.borderStyle = 'solid'
  }
  return style
}

// 获取形状类名
function getShapeClass(shape: string): string {
  return shape || 'rect'
}
</script>

<template>
  <div class="flow-editor" @drop="onDrop" @dragover="onDragOver">
    <VueFlow
      :nodes="flowNodes"
      :edges="flowEdges"
      :fit-view-on-init="true"
      :nodes-draggable="!isPreview"
      :nodes-connectable="!isPreview"
      :elements-selectable="!isPreview"
      :delete-key-code="isPreview ? '': 'Delete'"
      class="vue-flow-container"
    >
      <Background pattern-color="#30363d" :gap="16" />
      <Controls />
      <MiniMap />

      <template #node-flowNode="props">
        <div
class="flow-node-wrapper" :class="[
            getShapeClass(props.data.shape),
            { selected: selectedIds.includes(props.id) }
          ]"
          :style="getNodeStyle(props.data)"
        >
          <!-- 菱形形状用 clip-path 实现，文字不旋转 -->
          <template v-if="props.data.shape === 'diamond'">
            <div class="shape-diamond-bg" :style="getNodeStyle(props.data)"></div>
            <div class="flow-node-content diamond-content">
              <Handle type="target" :position="Position.Top" class="flow-handle" />
              <div class="flow-node-label">{{ props.data.label || '节点'}}</div>
              <Handle type="source" :position="Position.Bottom" class="flow-handle" />
            </div>
          </template>

          <!-- 圆形 -->
          <template v-else-if="props.data.shape === 'circle'">
            <div class="shape-circle-bg" :style="getNodeStyle(props.data)"></div>
            <div class="flow-node-content circle-content">
              <Handle type="target" :position="Position.Top" class="flow-handle" />
              <div class="flow-node-label">{{ props.data.label || '节点'}}</div>
              <Handle type="source" :position="Position.Bottom" class="flow-handle" />
            </div>
          </template>

          <!-- 平行四边形 -->
          <template v-else-if="props.data.shape === 'parallelogram'">
            <div class="shape-parallelogram-bg" :style="getNodeStyle(props.data)"></div>
            <div class="flow-node-content parallelogram-content">
              <Handle type="target" :position="Position.Left" class="flow-handle" />
              <div class="flow-node-label">{{ props.data.label || '节点'}}</div>
              <Handle type="source" :position="Position.Right" class="flow-handle" />
            </div>
          </template>

          <!-- 圆角矩形 -->
          <template v-else-if="props.data.shape === 'round'">
            <div class="flow-node-content round-content" :style="getNodeStyle(props.data)">
              <Handle type="target" :position="Position.Left" class="flow-handle" />
              <div class="flow-node-label">{{ props.data.label || '节点'}}</div>
              <Handle type="source" :position="Position.Right" class="flow-handle" />
            </div>
          </template>

          <!-- 默认矩形 -->
          <template v-else>
            <div class="flow-node-content rect-content" :style="getNodeStyle(props.data)">
              <Handle type="target" :position="Position.Left" class="flow-handle" />
              <div class="flow-node-label">{{ props.data.label || '节点'}}</div>
              <Handle type="source" :position="Position.Right" class="flow-handle" />
            </div>
          </template>
        </div>
      </template>
    </VueFlow>

    <div v-if="root && !flowNodes.length" class="ve-empty flow-empty">
      <div class="empty-icon">🔀</div>
      <div class="empty-title">空白流程图</div>
      <div class="empty-hint">从左侧拖入节点，拖动节点端口连线</div>
    </div>
  </div>
</template>

<style scoped>
.flow-editor {
  height: 100%;
  position: relative;
  background: #0d1117;
}

.vue-flow-container {
  height: 100%;
}

.flow-empty {
  position: absolute;
  top: 50%;
  left: 50%;
  transform: translate(-50%, -50%);
  pointer-events: none;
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

/* Vue Flow 暗色覆盖 */
:deep(.vue-flow__background) {
  background: #0d1117;
}

:deep(.vue-flow__node) {
  color: #e5eaf3;
}

:deep(.vue-flow__controls) {
  background: #181d24;
  border-color: #2a323d;
}

:deep(.vue-flow__controls-button) {
  background: #181d24;
  border-bottom-color: #2a323d;
  color: #e5eaf3;
  fill: #e5eaf3;
}

:deep(.vue-flow__controls-button:hover) {
  background: #1f2630;
}

:deep(.vue-flow__minimap) {
  background: #181d24;
}

:deep(.vue-flow__edge-path) {
  stroke: #6b7785;
}

:deep(.vue-flow__edge.selected .vue-flow__edge-path) {
  stroke: #165DFF;
}

:deep(.vue-flow__handle) {
  width: 10px;
  height: 10px;
  background: #165DFF;
  border: 2px solid #fff;
}

:deep(.vue-flow__handle:hover) {
  background: #4080FF;
  transform: scale(1.3);
}

/* 节点样式 */
.flow-node-wrapper {
  position: relative;
  display: flex;
  align-items: center;
  justify-content: center;
  min-width: 100px;
  min-height: 44px;
}

.flow-node-wrapper.selected .flow-node-content,
.flow-node-wrapper.selected .shape-diamond-bg,
.flow-node-wrapper.selected .shape-circle-bg,
.flow-node-wrapper.selected .shape-parallelogram-bg {
  box-shadow: 0 0 0 2px #165DFF, 0 0 0 4px rgba(22, 93, 255, 0.2);
}

.flow-node-content {
  position: relative;
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 10px 16px;
  font-size: 13px;
  min-width: 100px;
  min-height: 44px;
  text-align: center;
  z-index: 2;
}

.rect-content {
  border-radius: 4px;
}

.round-content {
  border-radius: 20px;
}

.flow-node-label {
  font-weight: 500;
  white-space: nowrap;
  color: inherit;
}

/* 菱形 - 使用 clip-path，文字不旋转 */
.shape-diamond-bg {
  position: absolute;
  width: 70px;
  height: 70px;
  transform: rotate(45deg);
  border-radius: 4px;
  z-index: 1;
}

.diamond-content {
  z-index: 2;
  min-width: 80px;
  min-height: 60px;
}

/* 圆形 */
.shape-circle-bg {
  position: absolute;
  width: 80px;
  height: 80px;
  border-radius: 50%;
  z-index: 1;
}

.circle-content {
  z-index: 2;
  width: 80px;
  height: 80px;
  border-radius: 50%;
  padding: 0;
}

/* 平行四边形 */
.shape-parallelogram-bg {
  position: absolute;
  width: 120px;
  height: 50px;
  transform: skewX(-20deg);
  border-radius: 4px;
  z-index: 1;
}

.parallelogram-content {
  z-index: 2;
  min-width: 120px;
}

.flow-handle {
  opacity: 0.6;
  transition: opacity 0.15s, transform 0.15s;
}

.flow-handle:hover {
  opacity: 1;
  transform: scale(1.3);
}
</style>
