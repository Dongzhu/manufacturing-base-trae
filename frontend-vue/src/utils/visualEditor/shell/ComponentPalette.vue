<script setup lang="ts">
/**
 * shell/ComponentPalette.vue
 *
 * 组件库面板 - 优化版
 * 暗色主题、更大图标、悬停效果、拖拽反馈
 */

import { computed } from 'vue'
import { store } from '../core/store'
import { registry } from '../core/registry'
import type { NodeSchema } from '../core/types'

const doc = computed(() => store.doc)

const paletteSchemas = computed<NodeSchema[]>(() => {
  if (!doc.value) return []
  return registry.getPaletteSchemas(doc.value.type).filter((s) => s.group !== 'root' && s.group !== 'edge')
})

const grouped = computed(() => {
  const map = new Map<string, NodeSchema[]>()
  paletteSchemas.value.forEach((s) => {
    const cat = s.category || '其他'
    if (!map.has(cat)) map.set(cat, [])
    map.get(cat)!.push(s)
  })
  return Array.from(map.entries())
})

function addNode(schema: NodeSchema) {
  if (!doc.value) return
  const root = doc.value.nodes[doc.value.rootId]
  if (!root) return
const options :any = {}
  if (['canvas', 'flow', 'mindmap', 'architecture'].includes(doc.value.type)) {
    const existing = store.getChildren(root.id)
    options.position = {
      x: 100 + (existing.length % 5) * 40,
      y: 100 + Math.floor(existing.length / 5) * 80,
    }
  }
  const node = store.createNode(schema.type, root.id, options)
  store.select(node.id)
}

function onDragStart(event: DragEvent, schema: NodeSchema) {
  if (event.dataTransfer) {
    event.dataTransfer.setData('application/x-ve-node-type', schema.type)
    event.dataTransfer.effectAllowed = 'copy'
  }
}
</script>

<template>
  <div class="palette">
    <div v-for="[category, schemas] in grouped" :key="category" class="palette-group">
      <div class="palette-group-title">{{ category }}</div>
      <div class="palette-items">
        <div v-for="s in schemas" :key="s.type"
          class="palette-item"
          draggable="true"
          @dragstart="onDragStart($event, s)"
          @click="addNode(s)"
          :title="`添加 ${s.title}`"
        >
          <span class="palette-icon">{{ s.icon || '◻'}}</span>
          <span class="palette-label">{{ s.title }}</span>
        </div>
      </div>
    </div>
    <div v-if="!grouped.length" class="palette-empty">
      <div class="empty-icon">📦</div>
      <div class="empty-text">暂无组件</div>
    </div>
  </div>
</template>

<style scoped>
.palette {
  padding: 12px;
  height: 100%;
  overflow: auto;
  background: #0d1117;
}

.palette-group {
  margin-bottom: 16px;
}

.palette-group-title {
  font-size: 11px;
  font-weight: 600;
  color: #8b949e;
  padding: 6px 8px;
  text-transform: uppercase;
  letter-spacing: 0.8px;
  margin-bottom: 8px;
  border-bottom: 1px solid #21262d;
}

.palette-items {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 8px;
}

.palette-item {
  display: flex;
  flex-direction: column;
  align-items: center;
  padding: 14px 6px;
  border: 1.5px solid #21262d;
  border-radius: 8px;
  cursor: grab;
  background: #161b22;
  transition: all 0.2s ease;
  user-select: none;
}

.palette-item:hover {
  border-color: #165DFF;
  background: #1c2128;
  box-shadow: 0 0 0 1px rgba(22, 93, 255, 0.2), 0 4px 12px rgba(0,0,0,0.3);
  transform: translateY(-1px);
}

.palette-item:active {
  cursor: grabbing;
  transform: translateY(0);
}

.palette-icon {
  font-size: 24px;
  margin-bottom: 6px;
  line-height: 1;
}

.palette-label {
  font-size: 11px;
  color: #c9d1d9;
  text-align: center;
  font-weight: 500;
  line-height: 1.3;
}

.palette-empty {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  padding: 40px 20px;
  color: #6e7681;
  text-align: center;
}

.empty-icon {
  font-size: 32px;
  margin-bottom: 8px;
  opacity: 0.5;
}

.empty-text {
  font-size: 13px;
}
</style>
