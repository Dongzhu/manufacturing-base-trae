<script setup lang="ts">
/**
 * shell/EditorShell.vue
 *
 * 统一外壳：三栏布局。
 * 参考 GrapesJS / Craft.js / 宜搭 编辑器布局。
 *
 * ┌─────────────────────────────────────────────────┐
 * │ Toolbar                                          │
 * ├──────────┬────────────────────────┬─────────────┤
 * │ 左侧栏    │  编辑区                  │ 右侧栏       │
 * │ 组件库    │  (各编辑器切换)          │ 属性面板     │
 * │ 大纲树    │                          │             │
 * ├──────────┴────────────────────────┴─────────────┤
 * │ StatusBar                                       │
 * └─────────────────────────────────────────────────┘
 */

import { computed, ref } from 'vue'
import { store } from '../core/store'
import { EDITOR_TYPES } from '../core/schemas'
import Toolbar from './Toolbar.vue'
import ComponentPalette from './ComponentPalette.vue'
import OutlineTree from './OutlineTree.vue'
import LayerPanel from './LayerPanel.vue'
import PropertyPanel from './PropertyPanel.vue'
import StatusBar from './StatusBar.vue'
import DocumentEditor from '../editors/DocumentEditor.vue'
import CanvasEditor from '../editors/CanvasEditor.vue'
import FlowEditor from '../editors/FlowEditor.vue'
import FormEditor from '../editors/FormEditor.vue'
import MindmapEditor from '../editors/MindmapEditor.vue'
import ArchitectureEditor from '../editors/ArchitectureEditor.vue'

const emit = defineEmits<{
  back: []
  export: []
  import: [event: Event]
}>()

const doc = computed(() => store.doc)
const editorType = computed(() => doc.value?.type)
const editorInfo = computed(() => EDITOR_TYPES.find((e) => e.type === editorType.value))

const leftTab = ref<'palette' | 'outline' | 'layers'>('palette')
const leftCollapsed = ref(false)
const rightCollapsed = ref(false)

/** 画布类编辑器才显示图层 tab */
const showLayersTab = computed(() =>
  ['canvas', 'flow', 'mindmap', 'architecture'].includes(editorType.value || ''),
)

function toggleLeft() {
  leftCollapsed.value = !leftCollapsed.value
}
function toggleRight() {
  rightCollapsed.value = !rightCollapsed.value
}
</script>

<template>
  <div class="shell" v-if="doc">
    <!-- 顶部工具栏 -->
    <Toolbar @back="emit('back')" @export="emit('export')" @import="emit('import', $event)" />

    <!-- 主体三栏 -->
    <div class="shell-body">
      <!-- 左侧栏 -->
      <div class="shell-left" :class="{ collapsed: leftCollapsed }">
        <div class="panel-tabs">
          <button
            :class="{ active: leftTab === 'palette' }"
            @click="leftTab = 'palette'"
          >组件库</button>
          <button
            :class="{ active: leftTab === 'outline' }"
            @click="leftTab = 'outline'"
          >大纲</button>
          <button
            v-if="showLayersTab"
            :class="{ active: leftTab === 'layers' }"
            @click="leftTab = 'layers'"
          >图层</button>
        </div>
        <div class="panel-content">
          <ComponentPalette v-show="leftTab === 'palette'" />
          <OutlineTree v-show="leftTab === 'outline'" />
          <LayerPanel v-if="showLayersTab" v-show="leftTab === 'layers'" />
        </div>
        <button class="collapse-btn left" @click="toggleLeft">{{ leftCollapsed ? '▶' : '◀' }}</button>
      </div>

      <!-- 中间编辑区 -->
      <div class="shell-center">
        <div class="editor-header">
          <span class="editor-icon">{{ editorInfo?.icon }}</span>
          <span class="editor-title">{{ editorInfo?.title }}编辑器</span>
          <span class="editor-mode">{{ store.state.mode === 'edit' ? '编辑' : '预览' }}</span>
        </div>
        <div class="editor-area">
          <DocumentEditor v-if="editorType === 'document'" />
          <CanvasEditor v-else-if="editorType === 'canvas'" />
          <FlowEditor v-else-if="editorType === 'flow'" />
          <FormEditor v-else-if="editorType === 'form'" />
          <MindmapEditor v-else-if="editorType === 'mindmap'" />
          <ArchitectureEditor v-else-if="editorType === 'architecture'" />
          <div v-else class="ve-empty">未知编辑器类型</div>
        </div>
      </div>

      <!-- 右侧栏 -->
      <div class="shell-right" :class="{ collapsed: rightCollapsed }">
        <PropertyPanel />
        <button class="collapse-btn right" @click="toggleRight">{{ rightCollapsed ? '◀' : '▶' }}</button>
      </div>
    </div>

    <!-- 底部状态栏 -->
    <StatusBar />
  </div>
</template>

<style scoped>
.shell {
  height: 100vh;
  display: flex;
  flex-direction: column;
}

.shell-body {
  flex: 1;
  display: flex;
  min-height: 0;
}

.shell-left {
  width: 240px;
  border-right: 1px solid #e4e7ed;
  background: #fff;
  display: flex;
  flex-direction: column;
  position: relative;
  transition: width 0.2s;
}

.shell-left.collapsed {
  width: 0;
  overflow: hidden;
}

.shell-right {
  width: 300px;
  border-left: 1px solid #e4e7ed;
  background: #fff;
  display: flex;
  flex-direction: column;
  position: relative;
  transition: width 0.2s;
}

.shell-right.collapsed {
  width: 0;
  overflow: hidden;
}

.panel-tabs {
  display: flex;
  border-bottom: 1px solid #e4e7ed;
}

.panel-tabs button {
  flex: 1;
  padding: 10px;
  border: none;
  background: transparent;
  cursor: pointer;
  font-size: 13px;
  color: #606266;
  border-bottom: 2px solid transparent;
}

.panel-tabs button.active {
  color: #409eff;
  border-bottom-color: #409eff;
}

.panel-content {
  flex: 1;
  overflow: auto;
}

.collapse-btn {
  position: absolute;
  top: 50%;
  transform: translateY(-50%);
  width: 16px;
  height: 40px;
  border: 1px solid #e4e7ed;
  background: #fff;
  cursor: pointer;
  z-index: 10;
  font-size: 10px;
  color: #909399;
}

.collapse-btn.left {
  right: -16px;
  border-radius: 0 4px 4px 0;
}

.collapse-btn.right {
  left: -16px;
  border-radius: 4px 0 0 4px;
}

.shell-center {
  flex: 1;
  display: flex;
  flex-direction: column;
  min-width: 0;
  background: #f5f6f7;
}

.editor-header {
  height: 36px;
  display: flex;
  align-items: center;
  padding: 0 16px;
  background: #fff;
  border-bottom: 1px solid #e4e7ed;
  font-size: 13px;
  gap: 8px;
}

.editor-icon {
  font-size: 16px;
}

.editor-title {
  font-weight: 600;
  color: #1f2329;
}

.editor-mode {
  margin-left: auto;
  padding: 2px 8px;
  background: #e3f2fd;
  color: #1976d2;
  border-radius: 3px;
  font-size: 11px;
}

.editor-area {
  flex: 1;
  overflow: hidden;
  min-height: 0;
}
</style>
