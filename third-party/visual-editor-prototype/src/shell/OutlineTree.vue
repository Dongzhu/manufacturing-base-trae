<script setup lang="ts">
/**
 * shell/OutlineTree.vue
 *
 * 大纲树：节点树形展示。
 * 参考 Figma Layers / GrapesJS Layers / Craft.js NodeTree。
 */

import { computed } from 'vue'
import { store } from '../core/store'
import { registry } from '../core/registry'
import type { VisualNode } from '../core/types'

const doc = computed(() => store.doc)
const root = computed(() => (doc.value ? doc.value.nodes[doc.value.rootId] : null))
const selectedIds = computed(() => store.selectedIds)

function getSchemaTitle(type: string): string {
  return registry.getSchema(type)?.title || type
}

function getSchemaIcon(type: string): string {
  return registry.getSchema(type)?.icon || '◻'
}

function selectNode(id: string, event: MouseEvent) {
  store.select(id, event.ctrlKey || event.metaKey)
}

function toggleExpand(node: VisualNode, event: MouseEvent) {
  event.stopPropagation()
  // 简化：用 props._expanded 标记
  const expanded = node.props._expanded !== false
  store.updateNodeProps(node.id, { _expanded: !expanded })
}

function isExpanded(node: VisualNode): boolean {
  return node.props._expanded !== false
}

function deleteNode(id: string, event: MouseEvent) {
  event.stopPropagation()
  store.deleteNode(id)
}

function moveUp(id: string, event: MouseEvent) {
  event.stopPropagation()
  const node = store.getNode(id)
  if (!node?.parentId) return
  const siblings = store.getChildren(node.parentId)
  const idx = siblings.findIndex((n) => n.id === id)
  if (idx > 0) store.moveNode(id, node.parentId, idx - 1)
}

function moveDown(id: string, event: MouseEvent) {
  event.stopPropagation()
  const node = store.getNode(id)
  if (!node?.parentId) return
  const siblings = store.getChildren(node.parentId)
  const idx = siblings.findIndex((n) => n.id === id)
  if (idx < siblings.length - 1) store.moveNode(id, node.parentId, idx + 2)
}
</script>

<template>
  <div class="outline" v-if="root">
    <div class="outline-tree">
      <template v-if="root.children.length">
        <div
          v-for="child in store.getChildren(root.id)"
          :key="child.id"
        >
          <div
            class="outline-row"
            :class="{ selected: selectedIds.includes(child.id) }"
            :style="{ paddingLeft: '12px' }"
            @click="selectNode(child.id, $event)"
          >
            <span
              v-if="child.children.length"
              class="expand-btn"
              @click="toggleExpand(child, $event)"
            >{{ isExpanded(child) ? '▼' : '▶' }}</span>
            <span v-else class="expand-placeholder"></span>
            <span class="node-icon">{{ getSchemaIcon(child.type) }}</span>
            <span class="node-label">{{ child.props.label || child.props.text || getSchemaTitle(child.type) }}</span>
            <span class="node-actions">
              <button class="icon-btn" @click="moveUp(child.id, $event)" title="上移">↑</button>
              <button class="icon-btn" @click="moveDown(child.id, $event)" title="下移">↓</button>
              <button class="icon-btn danger" @click="deleteNode(child.id, $event)" title="删除">×</button>
            </span>
          </div>
          <!-- 递归子节点（简化：只渲染一层） -->
          <template v-if="child.children.length && isExpanded(child)">
            <div
              v-for="grandchild in store.getChildren(child.id)"
              :key="grandchild.id"
              class="outline-row"
              :class="{ selected: selectedIds.includes(grandchild.id) }"
              :style="{ paddingLeft: '32px' }"
              @click="selectNode(grandchild.id, $event)"
            >
              <span class="expand-placeholder"></span>
              <span class="node-icon">{{ getSchemaIcon(grandchild.type) }}</span>
              <span class="node-label">{{ grandchild.props.label || grandchild.props.text || getSchemaTitle(grandchild.type) }}</span>
              <span class="node-actions">
                <button class="icon-btn danger" @click="deleteNode(grandchild.id, $event)" title="删除">×</button>
              </span>
            </div>
          </template>
        </div>
      </template>
      <div v-else class="ve-empty">暂无内容<br />从组件库添加</div>
    </div>
  </div>
</template>

<style scoped>
.outline {
  padding: 4px;
}

.outline-row {
  display: flex;
  align-items: center;
  padding: 4px 8px;
  cursor: pointer;
  border-radius: 3px;
  font-size: 12px;
  gap: 4px;
  position: relative;
}

.outline-row:hover {
  background: #f5f7fa;
}

.outline-row.selected {
  background: #ecf5ff;
  color: #409eff;
}

.expand-btn {
  width: 14px;
  font-size: 10px;
  color: #909399;
  cursor: pointer;
}

.expand-placeholder {
  width: 14px;
}

.node-icon {
  font-size: 14px;
}

.node-label {
  flex: 1;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.node-actions {
  display: none;
  gap: 2px;
}

.outline-row:hover .node-actions {
  display: flex;
}

.icon-btn {
  width: 18px;
  height: 18px;
  border: none;
  background: transparent;
  cursor: pointer;
  font-size: 12px;
  color: #909399;
  border-radius: 2px;
}

.icon-btn:hover {
  background: #fff;
  color: #409eff;
}

.icon-btn.danger:hover {
  color: #f56c6c;
}
</style>
