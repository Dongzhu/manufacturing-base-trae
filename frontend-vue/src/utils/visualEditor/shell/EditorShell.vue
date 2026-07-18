<script setup lang="ts">
/**
 * shell/EditorShell.vue
 *
 * 统一编辑器外壳：三栏布局（升级版）。
 *
 * 新增：
 * - 📚 模板库（TemplateBrowser）
 * - 🧪 变量面板（VariableDataPanel）
 * - 🎨 主题切换
 * - 📑 多格式导出（PDF/Word/XLSX/HTML/CSV）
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

import TemplateBrowser from './TemplateBrowser.vue'
import VariableDataPanel from './VariableDataPanel.vue'

import type { Template } from '../core/templates'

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

function toggleLeft() { leftCollapsed.value = !leftCollapsed.value }
function toggleRight() { rightCollapsed.value = !rightCollapsed.value }

// ——— 模板 / 主题 / 变量 ———
const showTemplateBrowser = ref(false)
const showVarPanel = ref(false)
const themeId = ref('classic-blue')
const templateVariables = ref<Record<string, any>>({})
const suggestedVars = ref<{ key: string; label: string; placeholder?: string }[]>([])

function applyTemplate(tpl: Template) {
  // 1) 装载模板文档（深拷贝）
  const docJson = JSON.parse(JSON.stringify(tpl.document))
  store.loadDocument(docJson)
  // 2) 同步变量 —— 从模板的 initialValues
  templateVariables.value = JSON.parse(JSON.stringify(tpl.initialValues || {}))
  suggestedVars.value = (tpl.meta.variables || []).map((v) => ({
    key: v.key,
    label: v.label || v.key,
    placeholder: v.default != null ? String(v.default) :undefined,
  }))
  // 3) 主题
  if (tpl.meta.themeId) themeId.value = tpl.meta.themeId
  showTemplateBrowser.value = false
}

function applyVars(vars: Record<string, any>) {
  templateVariables.value = JSON.parse(JSON.stringify(vars))
  showVarPanel.value = false
}

function onThemeChanged(id: string) {
  themeId.value = id
}

function onBack() { emit('back') }
function onExport() { emit('export') }
function onImport(ev: Event) { emit('import', ev) }
</script>

<template>
  <div class="shell" v-if="doc">
    <!-- 顶部工具栏 -->
    <Toolbar
      :variables="templateVariables"
      :theme-id="themeId"
      @back="onBack"
      @export="onExport"
      @import="onImport"
      @open-template-browser="showTemplateBrowser = true"
      @toggle-vars="showVarPanel = true"
      @theme-changed="onThemeChanged"
    />

    <!-- 主体三栏 -->
    <div class="shell-body">
      <!-- 左侧栏 -->
      <div class="shell-left" :class="{ collapsed: leftCollapsed }">
        <div class="panel-tabs">
          <button :class="{ active: leftTab === 'palette' }" @click="leftTab = 'palette'">组件库</button>
          <button :class="{ active: leftTab === 'outline' }" @click="leftTab = 'outline'">大纲</button>
          <button v-if="showLayersTab" :class="{ active: leftTab === 'layers' }" @click="leftTab = 'layers'">图层</button>
        </div>
        <div class="panel-content">
          <ComponentPalette v-show="leftTab === 'palette'" />
          <OutlineTree v-show="leftTab === 'outline'" />
          <LayerPanel v-if="showLayersTab" v-show="leftTab === 'layers'" />
        </div>
        <button class="collapse-btn left" @click="toggleLeft">{{ leftCollapsed ? '▶': '◀'}}</button>
      </div>

      <!-- 中间编辑区 -->
      <div class="shell-center">
        <div class="editor-header">
          <span class="editor-icon">{{ editorInfo?.icon }}</span>
          <span class="editor-title">{{ editorInfo?.title }}编辑器</span>
          <span class="editor-mode">{{ store.state.mode === 'edit' ? '编辑': '预览'}}</span>
        </div>
        <div class="editor-area">
          <DocumentEditor v-if="editorType === 'document'" :variables="templateVariables" :theme-id="themeId" />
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
        <button class="collapse-btn right" @click="toggleRight">{{ rightCollapsed ? '◀': '▶'}}</button>
      </div>
    </div>

    <!-- 底部状态栏 -->
    <StatusBar />

    <!-- 模板库弹窗 -->
    <TemplateBrowser v-model:open="showTemplateBrowser"
      @apply="applyTemplate"
    />

    <!-- 变量面板弹窗 -->
    <VariableDataPanel v-model:open="showVarPanel" v-model:data="templateVariables"
      :suggested="suggestedVars"
      @apply="applyVars"
    />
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
  border-right: 1px solid #21262d;
  background: #0d1117;
  display: flex;
  flex-direction: column;
  position: relative;
  transition: width 0.2s;
}
.shell-left.collapsed { width: 0; overflow: hidden; }

.shell-right {
  width: 300px;
  border-left: 1px solid #21262d;
  background: #0d1117;
  display: flex;
  flex-direction: column;
  position: relative;
  transition: width 0.2s;
}
.shell-right.collapsed { width: 0; overflow: hidden; }

.panel-tabs {
  display: flex;
  border-bottom: 1px solid #21262d;
  background: #161b22;
}
.panel-tabs button {
  flex: 1;
  padding: 10px;
  border: none;
  background: transparent;
  cursor: pointer;
  font-size: 13px;
  color: #8b949e;
  border-bottom: 2px solid transparent;
  transition: all 0.15s;
}
.panel-tabs button:hover { color: #c9d1d9; background: #1c2128; }
.panel-tabs button.active { color: #165DFF; border-bottom-color: #165DFF; background: #0d1117; }

.panel-content { flex: 1; overflow: auto; background: #0d1117; }

.collapse-btn {
  position: absolute;
  top: 50%;
  transform: translateY(-50%);
  width: 16px;
  height: 40px;
  border: 1px solid #21262d;
  background: #161b22;
  cursor: pointer;
  z-index: 10;
  font-size: 10px;
  color: #8b949e;
  transition: all 0.15s;
}
.collapse-btn:hover { background: #1c2128; color: #c9d1d9; }
.collapse-btn.left { right: -16px; border-radius: 0 4px 4px 0; }
.collapse-btn.right { left: -16px; border-radius: 4px 0 0 4px; }

.shell-center {
  flex: 1;
  display: flex;
  flex-direction: column;
  min-width: 0;
  background: #0d1117;
}

.editor-header {
  height: 36px;
  display: flex;
  align-items: center;
  padding: 0 16px;
  background: #161b22;
  border-bottom: 1px solid #21262d;
  font-size: 13px;
  gap: 8px;
  color: #c9d1d9;
}
.editor-icon { font-size: 16px; }
.editor-title { font-weight: 600; color: #e5eaf3; }
.editor-mode {
  margin-left: auto;
  padding: 2px 10px;
  background: rgba(22, 93, 255, 0.15);
  color: #36A3FF;
  border-radius: 4px;
  font-size: 11px;
  font-weight: 500;
}

.editor-area {
  flex: 1;
  overflow: hidden;
  min-height: 0;
}
</style>
