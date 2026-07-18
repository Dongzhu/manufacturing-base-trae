<script setup lang="ts">
/**
 * shell/Toolbar.vue
 *
 * 顶部工具栏：返回 / 撤销重做 / 预览切换 / 导入导出 / 打印。
 */

import { computed } from 'vue'
import { store } from '../core/store'
import { downloadHTML, printDocument } from '../core/serialize'

const emit = defineEmits<{
  back: []
  export: []
  import: [event: Event]
}>()

const canUndo = computed(() => store.canUndo())
const canRedo = computed(() => store.canRedo())
const mode = computed(() => store.state.mode)
const title = computed(() => store.doc?.meta.title || '未命名')

function undo() { store.undo() }
function redo() { store.redo() }
function toggleMode() {
  store.state.mode = mode.value === 'edit' ? 'preview' : 'edit'
  if (store.state.mode === 'preview') store.clearSelection()
}

function exportHTML() {
  if (store.doc) downloadHTML(store.doc)
}

function print() {
  if (store.doc) printDocument(store.doc)
}
</script>

<template>
  <div class="toolbar">
    <div class="toolbar-left">
      <button class="btn" @click="emit('back')" title="返回首页">← 返回</button>
      <span class="title">{{ title }}</span>
    </div>

    <div class="toolbar-center">
      <button class="btn" :disabled="!canUndo" @click="undo" title="撤销 (Ctrl+Z)">↶ 撤销</button>
      <button class="btn" :disabled="!canRedo" @click="redo" title="重做 (Ctrl+Y)">↷ 重做</button>
      <span class="divider"></span>
      <button
        class="btn"
        :class="{ active: mode === 'edit' }"
        @click="mode !== 'edit' && toggleMode()"
      >编辑</button>
      <button
        class="btn"
        :class="{ active: mode === 'preview' }"
        @click="mode !== 'preview' && toggleMode()"
      >预览</button>
    </div>

    <div class="toolbar-right">
      <label class="btn">
        导入
        <input type="file" accept=".json" hidden @change="emit('import', $event)" />
      </label>
      <button class="btn" @click="emit('export')" title="导出 JSON">导出 JSON</button>
      <button class="btn" @click="exportHTML" title="导出 HTML">导出 HTML</button>
      <button class="btn" @click="print" title="打印">🖨 打印</button>
    </div>
  </div>
</template>

<style scoped>
.toolbar {
  height: 44px;
  display: flex;
  align-items: center;
  padding: 0 12px;
  background: #fff;
  border-bottom: 1px solid #e4e7ed;
  gap: 12px;
}

.toolbar-left,
.toolbar-center,
.toolbar-right {
  display: flex;
  align-items: center;
  gap: 4px;
}

.toolbar-center {
  flex: 1;
  justify-content: center;
}

.title {
  font-size: 14px;
  font-weight: 600;
  color: #1f2329;
  margin-left: 8px;
}

.btn {
  padding: 6px 12px;
  border: 1px solid #dcdfe6;
  background: #fff;
  border-radius: 4px;
  cursor: pointer;
  font-size: 13px;
  color: #606266;
  display: inline-flex;
  align-items: center;
  gap: 4px;
}

.btn:hover:not(:disabled) {
  color: #409eff;
  border-color: #c6e2ff;
  background: #ecf5ff;
}

.btn:disabled {
  opacity: 0.5;
  cursor: not-allowed;
}

.btn.active {
  color: #fff;
  background: #409eff;
  border-color: #409eff;
}

.divider {
  width: 1px;
  height: 16px;
  background: #dcdfe6;
  margin: 0 4px;
}
</style>
