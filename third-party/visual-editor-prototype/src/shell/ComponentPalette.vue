<script setup lang="ts">
/**
 * shell/ComponentPalette.vue
 *
 * 组件库面板：按 Schema 注册表自动生成。
 * 参考 Gutenberg Inserter / GrapesJS Block Manager / bpmn.js Palette。
 *
 * 点击或拖拽创建节点到根容器末尾。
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
  // 找到合适的父容器（通常是根）
  const root = doc.value.nodes[doc.value.rootId]
  if (!root) return

  const options: any = {}
  // 画布类编辑器：给个默认位置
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
        <div
          v-for="s in schemas"
          :key="s.type"
          class="palette-item"
          draggable="true"
          @dragstart="onDragStart($event, s)"
          @click="addNode(s)"
          :title="`添加 ${s.title}`"
        >
          <span class="palette-icon">{{ s.icon || '◻' }}</span>
          <span class="palette-label">{{ s.title }}</span>
        </div>
      </div>
    </div>
    <div v-if="!grouped.length" class="ve-empty">暂无组件</div>
  </div>
</template>

<style scoped>
.palette {
  padding: 8px;
}

.palette-group {
  margin-bottom: 12px;
}

.palette-group-title {
  font-size: 11px;
  color: #909399;
  padding: 4px 8px;
  text-transform: uppercase;
  letter-spacing: 0.5px;
}

.palette-items {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 4px;
}

.palette-item {
  display: flex;
  flex-direction: column;
  align-items: center;
  padding: 10px 4px;
  border: 1px solid #e4e7ed;
  border-radius: 4px;
  cursor: grab;
  background: #fff;
  transition: all 0.15s;
}

.palette-item:hover {
  border-color: #409eff;
  background: #ecf5ff;
}

.palette-item:active {
  cursor: grabbing;
}

.palette-icon {
  font-size: 20px;
  margin-bottom: 4px;
}

.palette-label {
  font-size: 11px;
  color: #606266;
  text-align: center;
}
</style>
