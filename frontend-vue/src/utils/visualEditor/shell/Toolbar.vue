<script setup lang="ts">
/**
 * shell/Toolbar.vue
 *
 * 工具栏（升级版）：
 * - 返回 / 撤销重做 / 预览切换 / 导入导出（PDF/Word/XLSX/HTML）
 * - 模板库按钮 / 主题切换 / 变量面板
 *
 * 用法：
 *   <Toolbar @back="..." @export="..." @import="..." @apply-template="..." @theme="..." @toggle-vars="..." />
 */
import { computed, ref } from 'vue'
import { store } from '../core/store'
import { exportToHTML, exportToWord, exportToPDF, exportToXLSX, exportToCSV } from '../core/reportExport'
import { themes } from '../core/themes'

const props = defineProps<{
  variables?: Record<string, any>
  themeId?: string
}>()

const emit = defineEmits<{
  back: []
  export: []
  import: [event: Event]
  'open-template-browser': []
  themeChanged: [id: string]
  'toggle-vars': []
}>()

const canUndo = computed(() => store.canUndo())
const canRedo = computed(() => store.canRedo())
const mode = computed(() => store.state.mode)
const title = computed(() => store.doc?.meta.title || '未命名')

function undo() { store.undo() }
function redo() { store.redo() }
function toggleMode() {
  store.state.mode = mode.value === 'edit' ? 'preview' : 'edit'
}

// 导出菜单
const exportOpen = ref(false)
function closeExport() { exportOpen.value = false }

function doExportHTML() {
  if (!store.doc) return
exportToHTML(store.doc, { variables: props.variables, themeId: props.themeId })
  closeExport()
}
function doExportWord() {
  if (!store.doc) return
exportToWord(store.doc, { variables: props.variables, themeId: props.themeId })
  closeExport()
}
function doExportPDF() {
  if (!store.doc) return
exportToPDF(store.doc, { variables: props.variables, themeId: props.themeId })
  closeExport()
}
function doExportXLSX() {
  if (!store.doc) return
exportToXLSX(store.doc, { variables: props.variables })
  closeExport()
}
function doExportCSV() {
  if (!store.doc) return
exportToCSV(store.doc, { variables: props.variables })
  closeExport()
}

// 主题选择
const themeOpen = ref(false)
function chooseTheme(id: string) {
  emit('themeChanged', id)
  themeOpen.value = false
}
</script>

<template>
  <div class="toolbar">
    <div class="toolbar-left">
      <button class="btn back-btn" @click="emit('back')" title="返回首页">← 返回</button>
      <span class="title">{{ title }}</span>
    </div>

    <div class="toolbar-center">
      <button class="btn" :disabled="!canUndo" @click="undo" title="撤销 (Ctrl+Z)">↶ 撤销</button>
      <button class="btn" :disabled="!canRedo" @click="redo" title="重做 (Ctrl+Y)">↷ 重做</button>

      <span class="divider"></span>

      <button class="btn" :class="{ active: mode === 'edit' }" @click="mode !== 'edit' && toggleMode()">✍ 编辑</button>
      <button class="btn" :class="{ active: mode === 'preview' }" @click="mode !== 'preview' && toggleMode()">👁 预览</button>
    </div>

    <div class="toolbar-right">
      <!-- 模板库 -->
      <button class="btn primary-btn" @click="emit('open-template-browser')">📚 模板库</button>

      <!-- 主题 -->
      <div class="menu">
        <button class="btn" @click="themeOpen = !themeOpen">
          🎨 主题
        </button>
        <div v-if="themeOpen" class="menu-dropdown" @click.stop>
          <div class="menu-title">选择文档主题</div>
          <button v-for="t in themes" :key="t.id"
class="menu-item" :class="{ active: t.id === (props.themeId || 'classic-blue') }"
            @click="chooseTheme(t.id)"
          >
            <span class="swatch" :style="{ background: t.colors.primary }"></span>
            <span class="label">{{ t.name }}</span>
            <span class="desc">{{ t.description }}</span>
          </button>
        </div>
      </div>

      <!-- 变量 -->
      <button class="btn" @click="emit('toggle-vars')">🧪 变量</button>

      <span class="divider"></span>

      <!-- 导入导出 -->
      <label class="btn import-btn">
        📥 导入
        <input type="file" accept=".json,application/json" hidden @change="emit('import', $event as any)" />
      </label>

      <button class="btn" @click="emit('export')">📤 JSON</button>

      <div class="menu">
        <button class="btn export-btn" @click="exportOpen = !exportOpen">📑 导出 ▾</button>
        <div v-if="exportOpen" class="menu-dropdown" @click.stop>
          <div class="menu-title">导出为以下格式</div>
          <button class="menu-item" @click="doExportPDF">📄 PDF 报告</button>
          <button class="menu-item" @click="doExportWord">📝 Word 文档</button>
          <button class="menu-item" @click="doExportXLSX">📊 Excel 电子表格</button>
          <button class="menu-item" @click="doExportCSV">🔢 CSV 数据</button>
          <button class="menu-item" @click="doExportHTML">🌐 HTML 网页</button>
        </div>
      </div>
    </div>
  </div>

  <!-- 点击空白处关闭下拉 -->
  <div
    v-if="exportOpen || themeOpen"
    class="menu-mask"
    @click="exportOpen = false; themeOpen = false"
  />
</template>

<style scoped>
.toolbar {
  height: 48px;
  display: flex;
  align-items: center;
  padding: 0 14px;
  background: #ffffff;
  border-bottom: 1px solid #e2e8f0;
  gap: 10px;
  box-shadow: 0 1px 2px rgba(15, 23, 42, 0.03);
  position: relative;
  z-index: 50;
}

.toolbar-left,
.toolbar-center,
.toolbar-right {
  display: flex;
  align-items: center;
  gap: 6px;
}
.toolbar-center {
  flex: 1;
  justify-content: center;
}

.title {
  font-size: 14px;
  font-weight: 600;
  color: #0f172a;
  margin-left: 6px;
}

.btn {
  padding: 6px 10px;
  border: 1px solid #cbd5e1;
  background: #fff;
  border-radius: 5px;
  cursor: pointer;
  font-size: 12.5px;
  color: #334155;
  display: inline-flex;
  align-items: center;
  gap: 4px;
  transition: all 0.12s;
  white-space: nowrap;
}
.btn:hover:not(:disabled) { color: #1e40af; border-color: #bfdbfe; background: #eff6ff; }
.btn:disabled { opacity: 0.4; cursor: not-allowed; }
.btn.active { background: #1e40af; color: #fff; border-color: #1e40af; }
.btn.primary-btn {
  background: #fff;
  color: #1e40af;
  font-weight: 600;
  border-color: #bfdbfe;
}
.btn.primary-btn:hover { background: #eff6ff; }
.btn.export-btn { font-weight: 600; }
.btn.back-btn { color: #64748b; border-color: #e2e8f0; }

.import-btn { cursor: pointer; }

.divider { width: 1px; height: 16px; background: #e2e8f0; margin: 0 4px; }

.menu { position: relative; }
.menu-mask {
  position: fixed;
  inset: 0;
  z-index: 40;
}
.menu-dropdown {
  position: absolute;
  right: 0;
  top: calc(100% + 4px);
  width: 260px;
  background: #fff;
  border: 1px solid #e2e8f0;
  border-radius: 8px;
  box-shadow: 0 12px 32px rgba(15, 23, 42, 0.1);
  padding: 6px;
  z-index: 60;
}

.menu-title {
  padding: 6px 10px;
  font-size: 11px;
  color: #64748b;
  letter-spacing: 0.5px;
  text-transform: uppercase;
  border-bottom: 1px solid #f1f5f9;
  margin-bottom: 4px;
}

.menu-item {
  display: grid;
  grid-template-columns: 20px 1fr;
  gap: 8px;
  padding: 8px 10px;
  border-radius: 5px;
  text-align: left;
  font-size: 13px;
  background: transparent;
  border: none;
  cursor: pointer;
  color: #334155;
  width: 100%;
  align-items: center;
  transition: background 0.1s;
}
.menu-item .label { font-weight: 600; }
.menu-item .desc { grid-column: 2; font-size: 11px; color: #64748b; }
.menu-item .swatch {
  width: 16px; height: 16px; border-radius: 4px;
  border: 1px solid rgba(0,0,0,0.08);
}
.menu-item:hover { background: #eff6ff; color: #1e40af; }
.menu-item.active { background: #1e40af; color: #fff; }
.menu-item.active .desc { color: rgba(255,255,255,0.8); }
</style>
