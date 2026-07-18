<script setup lang="ts">
/**
 * editors/FlowEditor.vue
 *
 * Visio-like 流程图编辑器。
 * 参考 Vue Flow / React Flow / bpmn.js / drawio。
 *
 * 设计：
 * - 使用 @vue-flow/core 渲染节点和边
 * - 与 store 双向同步
 * - 自定义节点渲染（按 Schema 的 shape 属性）
 * - 拖入新节点、连线、删除
 */

import { computed } from 'vue'
import { VueFlow, useVueFlow, Handle, Position } from '@vue-flow/core'
import { Background } from '@vue-flow/background'
import { Controls } from '@vue-flow/controls'
import { MiniMap } from '@vue-flow/minimap'
import { store } from '../core/store'
import type { Node as FlowNode, Edge as FlowEdge } from '@vue-flow/core'

const doc = computed(() => store.doc)
const root = computed(() => (doc.value ? doc.value.nodes[doc.value.rootId] : null))
const mode = computed(() => store.state.mode)
const isPreview = computed(() => mode.value === 'preview')

const { onConnect, onNodeClick, onPaneClick, onNodeDragStop, project } = useVueFlow()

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
      style: n.props.stroke ? { stroke: n.props.stroke } : undefined,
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
      :delete-key-code="isPreview ? '' : 'Delete,Backspace'"
    >
      <Background pattern-color="#aaa" :gap="16" />
      <Controls />
      <MiniMap />

      <template #node-flowNode="props">
        <div
          class="flow-node"
          :class="props.data.shape || 'rect'"
          :style="{
            background: props.data.fill || '#e3f2fd',
            border: `2px solid ${props.data.stroke || '#1976d2'}`,
          }"
        >
          <Handle type="target" :position="Position.Left" />
          <div class="flow-node-label">{{ props.data.label || '节点' }}</div>
          <Handle type="source" :position="Position.Right" />
        </div>
      </template>
    </VueFlow>

    <div v-if="root && !flowNodes.length" class="ve-empty flow-empty">
      空白流程图<br />
      <small>从左侧拖入节点，拖动节点端口连线</small>
    </div>
  </div>
</template>

<style scoped>
.flow-editor {
  height: 100%;
  position: relative;
  background: #f5f6f7;
}

.flow-empty {
  position: absolute;
  top: 50%;
  left: 50%;
  transform: translate(-50%, -50%);
  pointer-events: none;
}

:deep(.vue-flow) {
  height: 100%;
}

:deep(.flow-node) {
  padding: 10px 16px;
  border-radius: 4px;
  font-size: 13px;
  min-width: 80px;
  text-align: center;
  position: relative;
}

:deep(.flow-node.circle) {
  border-radius: 50%;
  width: 80px;
  height: 80px;
  display: flex;
  align-items: center;
  justify-content: center;
}

:deep(.flow-node.diamond) {
  transform: rotate(45deg);
  width: 80px;
  height: 80px;
}

:deep(.flow-node.diamond .flow-node-label) {
  transform: rotate(-45deg);
}
</style>
