<script setup lang="ts">
/**
 * App.vue
 *
 * 可视化编辑器原型 - 主入口。
 *
 * 职责：
 * 1. 初始化 Schema 与 Plugin
 * 2. 编辑器类型选择（首页）
 * 3. 加载文档后显示 EditorShell
 * 4. 全局快捷键
 */

import { onMounted, onUnmounted, computed } from 'vue'
import { store } from './core/store'
import { registerAllSchemas, EDITOR_TYPES } from './core/schemas'
import { registerCorePlugin } from './core/plugins'
import { handleKeydown } from './core/keymap'
import { toJSON, fromJSON } from './core/serialize'
import EditorShell from './shell/EditorShell.vue'
import type { EditorType } from './core/types'

// 初始化
registerAllSchemas()
registerCorePlugin()

const doc = computed(() => store.doc)
const mode = computed(() => store.state.mode)

function createDoc(type: EditorType) {
  store.createDocument(type, EDITOR_TYPES.find((e) => e.type === type)?.title || '未命名')
  // 为画布/流程图/思维导图/架构图预置示例内容
  seedExample(type)
}

function seedExample(type: EditorType) {
  const doc = store.doc
  if (!doc) return
  if (type === 'document') {
    store.createNode('heading', doc.rootId, { props: { text: '欢迎使用可视化编辑器', level: 1 } })
    store.createNode('paragraph', doc.rootId, { props: { text: '这是一个 Word-like 文档编辑器，支持段落、标题、列表、图片、表格等。点击左侧组件库添加内容，右侧面板编辑属性。' } })
    store.createNode('heading', doc.rootId, { props: { text: '功能特性', level: 2 } })
    const list = store.createNode('list', doc.rootId, { props: { ordered: false } })
    store.createNode('listItem', list.id, { props: { text: '所见即所得编辑' } })
    store.createNode('listItem', list.id, { props: { text: '撤销/重做（Ctrl+Z / Ctrl+Y）' } })
    store.createNode('listItem', list.id, { props: { text: 'JSON 导入导出' } })
  } else if (type === 'canvas') {
    store.createNode('rect', doc.rootId, { position: { x: 100, y: 100 }, props: { fill: '#e3f2fd', stroke: '#1976d2', radius: 8 } })
    store.createNode('ellipse', doc.rootId, { position: { x: 300, y: 120 }, props: { fill: '#fff3e0', stroke: '#f57c00' } })
    store.createNode('text', doc.rootId, { position: { x: 150, y: 250 }, props: { text: '点击元素选中，拖拽移动', fontSize: 18, color: '#666' } })
  } else if (type === 'flow') {
    const start = store.createNode('flowNode', doc.rootId, { position: { x: 250, y: 50 }, props: { label: '开始', shape: 'circle', kind: 'start', fill: '#e8f5e9', stroke: '#388e3c' } })
    const p1 = store.createNode('flowNode', doc.rootId, { position: { x: 250, y: 180 }, props: { label: '处理', kind: 'process' } })
    const dec = store.createNode('flowNode', doc.rootId, { position: { x: 250, y: 310 }, props: { label: '判断', shape: 'diamond', kind: 'decision', fill: '#fff3e0', stroke: '#f57c00' } })
    const end = store.createNode('flowNode', doc.rootId, { position: { x: 250, y: 440 }, props: { label: '结束', shape: 'circle', kind: 'end', fill: '#ffebee', stroke: '#c62828' } })
    store.createEdge(start.id, p1.id)
    store.createEdge(p1.id, dec.id)
    store.createEdge(dec.id, end.id)
  } else if (type === 'form') {
    store.createNode('field', doc.rootId, { props: { name: 'username', label: '用户名', inputType: 'text', placeholder: '请输入用户名', required: true } })
    store.createNode('field', doc.rootId, { props: { name: 'age', label: '年龄', inputType: 'number' } })
    store.createNode('field', doc.rootId, { props: { name: 'gender', label: '性别', inputType: 'select', options: '[{"label":"男","value":"M"},{"label":"女","value":"F"}]' } })
    store.createNode('field', doc.rootId, { props: { name: 'remark', label: '备注', inputType: 'textarea' } })
  } else if (type === 'mindmap') {
    const root = store.getNode(doc.rootId)!
    const c1 = store.createNode('topic', root.id, { position: { x: 200, y: 100 }, props: { text: '分支1', color: '#e3f2fd' } })
    const c2 = store.createNode('topic', root.id, { position: { x: 200, y: 300 }, props: { text: '分支2', color: '#fff3e0' } })
    store.createNode('topic', c1.id, { position: { x: 400, y: 60 }, props: { text: '子分支1.1' } })
    store.createNode('topic', c1.id, { position: { x: 400, y: 140 }, props: { text: '子分支1.2' } })
  } else if (type === 'architecture') {
    const boundary = store.createNode('boundary', doc.rootId, { position: { x: 100, y: 100 }, props: { label: '订单系统' } })
    const api = store.createNode('service', boundary.id, { position: { x: 130, y: 150 }, props: { label: '订单 API', tech: 'Go' } })
    const db = store.createNode('database', boundary.id, { position: { x: 130, y: 260 }, props: { label: '订单库', engine: 'mysql' } })
    const queue = store.createNode('queue', doc.rootId, { position: { x: 500, y: 180 }, props: { label: '消息队列' } })
    const user = store.createNode('actor', doc.rootId, { position: { x: 50, y: 50 }, props: { label: '用户' } })
    store.createEdge(user.id, api.id)
    store.createEdge(api.id, db.id)
    store.createEdge(api.id, queue.id)
  }
}

function backToHome() {
  store.state.document = null
  store.clearSelection()
}

function exportJSON() {
  if (!store.doc) return
  const json = toJSON(store.doc)
  const blob = new Blob([json], { type: 'application/json' })
  const url = URL.createObjectURL(blob)
  const a = document.createElement('a')
  a.href = url
  a.download = `${store.doc.meta.title || 'document'}.json`
  a.click()
  URL.revokeObjectURL(url)
}

function importJSON(event: Event) {
  const input = event.target as HTMLInputElement
  const file = input.files?.[0]
  if (!file) return
  const reader = new FileReader()
  reader.onload = () => {
    try {
      const doc = fromJSON(reader.result as string)
      store.loadDocument(doc)
    } catch (e) {
      alert('导入失败：' + (e as Error).message)
    }
  }
  reader.readAsText(file)
  input.value = ''
}

function onKeydown(e: KeyboardEvent) {
  if (!store.doc) return
  // 输入框中不拦截
  const target = e.target as HTMLElement
  if (target.tagName === 'INPUT' || target.tagName === 'TEXTAREA' || target.isContentEditable) {
    // 但 Ctrl+Z/Y 仍拦截
    if (!(e.ctrlKey || e.metaKey) || !['z', 'y'].includes(e.key.toLowerCase())) return
  }
  handleKeydown(e, store.getContext())
}

onMounted(() => window.addEventListener('keydown', onKeydown))
onUnmounted(() => window.removeEventListener('keydown', onKeydown))
</script>

<template>
  <div class="app">
    <!-- 首页：编辑器类型选择 -->
    <div v-if="!doc" class="home">
      <div class="home-header">
        <h1>可视化编辑器原型</h1>
        <p>WYSIWYG · 所见即所得 · 参考 WordPress/GrapesJS/TipTap/Vue Flow/Formily/tldraw</p>
      </div>
      <div class="home-actions">
        <label class="import-btn">
          导入 JSON
          <input type="file" accept=".json" @change="importJSON" hidden />
        </label>
      </div>
      <div class="editor-grid">
        <div
          v-for="et in EDITOR_TYPES"
          :key="et.type"
          class="editor-card"
          @click="createDoc(et.type)"
        >
          <div class="editor-icon">{{ et.icon }}</div>
          <div class="editor-title">{{ et.title }}</div>
          <div class="editor-desc">{{ et.description }}</div>
        </div>
      </div>
      <div class="home-footer">
        <a href="../../research/07-unified-abstractions.md" target="_blank">查看设计文档</a>
      </div>
    </div>

    <!-- 编辑器外壳 -->
    <EditorShell v-else @back="backToHome" @export="exportJSON" @import="importJSON" />
  </div>
</template>

<style scoped>
.app {
  height: 100vh;
  width: 100vw;
}

.home {
  height: 100%;
  overflow: auto;
  padding: 48px 32px;
  background: linear-gradient(135deg, #f5f7fa 0%, #e8ecf1 100%);
}

.home-header h1 {
  margin: 0 0 8px;
  font-size: 28px;
  color: #1f2329;
}

.home-header p {
  margin: 0;
  color: #606266;
  font-size: 13px;
}

.home-actions {
  margin: 24px 0;
}

.import-btn {
  display: inline-block;
  padding: 8px 16px;
  background: #409eff;
  color: white;
  border-radius: 4px;
  cursor: pointer;
  font-size: 13px;
}

.import-btn:hover {
  background: #66b1ff;
}

.editor-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(220px, 1fr));
  gap: 16px;
  max-width: 1000px;
}

.editor-card {
  background: white;
  border: 1px solid #e4e7ed;
  border-radius: 8px;
  padding: 24px;
  cursor: pointer;
  transition: all 0.2s;
  text-align: center;
}

.editor-card:hover {
  border-color: #409eff;
  box-shadow: 0 4px 12px rgba(64, 158, 255, 0.15);
  transform: translateY(-2px);
}

.editor-icon {
  font-size: 40px;
  margin-bottom: 12px;
}

.editor-title {
  font-size: 16px;
  font-weight: 600;
  color: #1f2329;
  margin-bottom: 4px;
}

.editor-desc {
  font-size: 12px;
  color: #909399;
}

.home-footer {
  margin-top: 48px;
  text-align: center;
}

.home-footer a {
  color: #409eff;
  text-decoration: none;
  font-size: 13px;
}
</style>
