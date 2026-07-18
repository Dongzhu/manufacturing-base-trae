<script setup lang="ts">
/**
 * shell/StatusBar.vue
 *
 * 底部状态栏：显示选中信息、节点数、缩放、快捷键提示。
 */

import { computed } from 'vue'
import { store } from '../core/store'

const doc = computed(() => store.doc)
const selectedCount = computed(() => store.selectedIds.length)
const nodeCount = computed(() => (doc.value ? Object.keys(doc.value.nodes).length : 0))
const mode = computed(() => store.state.mode)
</script>

<template>
  <div class="status-bar">
    <div class="status-left">
      <span class="status-item">节点: {{ nodeCount }}</span>
      <span class="status-item">选中: {{ selectedCount }}</span>
      <span class="status-item">模式: {{ mode === 'edit' ? '编辑' : '预览' }}</span>
    </div>
    <div class="status-right">
      <span class="status-item">Ctrl+Z 撤销 · Ctrl+Y 重做 · Delete 删除 · Ctrl+D 复制</span>
    </div>
  </div>
</template>

<style scoped>
.status-bar {
  height: 24px;
  display: flex;
  align-items: center;
  padding: 0 12px;
  background: #fff;
  border-top: 1px solid #e4e7ed;
  font-size: 11px;
  color: #909399;
}

.status-left,
.status-right {
  display: flex;
  gap: 16px;
}

.status-right {
  margin-left: auto;
}

.status-item {
  white-space: nowrap;
}
</style>
