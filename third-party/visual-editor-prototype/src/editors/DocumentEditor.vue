<script setup lang="ts">
/**
 * editors/DocumentEditor.vue
 *
 * Word-like 文档编辑器。
 * 参考 TipTap / ProseMirror / WordPress Gutenberg。
 *
 * 设计：
 * - 从 store 渲染节点树（统一模型）
 * - 文本类节点用 contenteditable 实现所见即所得
 * - 点击选中节点，右侧属性面板编辑
 * - 支持拖拽排序（简化版）
 * - 预览模式只读
 */

import { computed, ref } from 'vue'
import { store } from '../core/store'
import type { VisualNode } from '../core/types'

const doc = computed(() => store.doc)
const root = computed(() => (doc.value ? doc.value.nodes[doc.value.rootId] : null))
const selectedIds = computed(() => store.selectedIds)
const mode = computed(() => store.state.mode)
const isPreview = computed(() => mode.value === 'preview')

const editingId = ref<string | null>(null)

function childrenOf(id: string): VisualNode[] {
  return store.getChildren(id)
}

function selectNode(id: string, event: MouseEvent) {
  if (isPreview.value) return
  event.stopPropagation()
  store.select(id, event.ctrlKey || event.metaKey)
}

function startEdit(id: string, event: MouseEvent) {
  if (isPreview.value) return
  event.stopPropagation()
  editingId.value = id
  store.select(id)
}

function commitEdit(id: string, event: FocusEvent) {
  const el = event.target as HTMLElement
  const text = el.innerText
  const node = store.getNode(id)
  if (node && node.props.text !== text) {
    store.updateNodeProps(id, { text }, '编辑文本')
  }
  editingId.value = null
}

function blurOnEnter(event: KeyboardEvent) {
  if (event.key === 'Enter' && !event.shiftKey) {
    event.preventDefault()
    ;(event.target as HTMLElement).blur()
  }
}

function onDrop(event: DragEvent, targetId: string) {
  if (isPreview.value) return
  const type = event.dataTransfer?.getData('application/x-ve-node-type')
  if (!type || !root.value) return
  event.preventDefault()
  const target = store.getNode(targetId)
  const parentId = target?.parentId || root.value.id
  const siblings = store.getChildren(parentId)
  const idx = siblings.findIndex((n) => n.id === targetId)
  store.createNode(type, parentId, { index: idx + 1 })
}

function onDragOver(event: DragEvent) {
  if (event.dataTransfer?.types.includes('application/x-ve-node-type')) {
    event.preventDefault()
  }
}

function clearSelection() {
  if (!isPreview.value) store.clearSelection()
}

function parseStyle(style: string): Record<string, string> {
  const result: Record<string, string> = {}
  if (!style) return result
  style.split(';').forEach((rule) => {
    const [k, v] = rule.split(':')
    if (k && v) result[k.trim()] = v.trim()
  })
  return result
}
</script>

<template>
  <div class="doc-editor" @click="clearSelection">
    <div class="doc-page" v-if="root">
      <template v-for="node in childrenOf(root.id)" :key="node.id">
        <!-- 段落 -->
        <p
          v-if="node.type === 'paragraph'"
          class="doc-block paragraph"
          :class="{ selected: selectedIds.includes(node.id), editing: editingId === node.id }"
          :style="{ textAlign: node.props.align, ...(node.props.style ? parseStyle(node.props.style) : {}) }"
          @click="selectNode(node.id, $event)"
          @dblclick="startEdit(node.id, $event)"
          @drop="onDrop($event, node.id)"
          @dragover="onDragOver"
        >
          <span
            v-if="!isPreview"
            class="block-handle"
            draggable="true"
            title="拖动排序"
          >⋮⋮</span>
          <span
            :contenteditable="!isPreview && editingId === node.id"
            @blur="commitEdit(node.id, $event)"
            @keydown.enter.exact.prevent="blurOnEnter($event)"
            :class="{ editable: editingId === node.id }"
          >{{ node.props.text || (editingId === node.id ? '' : '点击编辑...') }}</span>
        </p>

        <!-- 标题 -->
        <component
          v-else-if="node.type === 'heading'"
          :is="'h' + (node.props.level || 2)"
          class="doc-block heading"
          :class="{ selected: selectedIds.includes(node.id), editing: editingId === node.id }"
          :style="{ textAlign: node.props.align }"
          @click="selectNode(node.id, $event)"
          @dblclick="startEdit(node.id, $event)"
          @drop="onDrop($event, node.id)"
          @dragover="onDragOver"
        >
          <span v-if="!isPreview" class="block-handle" draggable="true">⋮⋮</span>
          <span
            :contenteditable="!isPreview && editingId === node.id"
            @blur="commitEdit(node.id, $event)"
            @keydown.enter.exact.prevent="blurOnEnter($event)"
            :class="{ editable: editingId === node.id }"
          >{{ node.props.text || (editingId === node.id ? '' : '点击编辑...') }}</span>
        </component>

        <!-- 列表 -->
        <ul
          v-else-if="node.type === 'list'"
          class="doc-block list"
          :class="{ selected: selectedIds.includes(node.id) }"
          @click="selectNode(node.id, $event)"
          @drop="onDrop($event, node.id)"
          @dragover="onDragOver"
        >
          <li v-for="item in childrenOf(node.id)" :key="item.id">
            <span
              :contenteditable="!isPreview && editingId === item.id"
              @click.stop="selectNode(item.id, $event)"
              @dblclick.stop="startEdit(item.id, $event)"
              @blur="commitEdit(item.id, $event)"
              :class="{ editable: editingId === item.id, selected: selectedIds.includes(item.id) }"
            >{{ item.props.text || '...' }}</span>
          </li>
        </ul>

        <!-- 引用 -->
        <blockquote
          v-else-if="node.type === 'quote'"
          class="doc-block quote"
          :class="{ selected: selectedIds.includes(node.id), editing: editingId === node.id }"
          @click="selectNode(node.id, $event)"
          @dblclick="startEdit(node.id, $event)"
          @drop="onDrop($event, node.id)"
          @dragover="onDragOver"
        >
          <span
            :contenteditable="!isPreview && editingId === node.id"
            @blur="commitEdit(node.id, $event)"
            :class="{ editable: editingId === node.id }"
          >{{ node.props.text || '...' }}</span>
          <cite v-if="node.props.cite">— {{ node.props.cite }}</cite>
        </blockquote>

        <!-- 图片 -->
        <div
          v-else-if="node.type === 'image'"
          class="doc-block image-block"
          :class="{ selected: selectedIds.includes(node.id) }"
          @click="selectNode(node.id, $event)"
          @drop="onDrop($event, node.id)"
          @dragover="onDragOver"
        >
          <img
            v-if="node.props.src"
            :src="node.props.src"
            :alt="node.props.alt"
            :style="{ width: node.props.width }"
          />
          <div v-else class="image-placeholder">🖼 在右侧属性面板设置图片地址</div>
        </div>

        <!-- 表格 -->
        <table
          v-else-if="node.type === 'table'"
          class="doc-block table"
          :class="{ selected: selectedIds.includes(node.id), bordered: node.props.bordered }"
          @click="selectNode(node.id, $event)"
          @drop="onDrop($event, node.id)"
          @dragover="onDragOver"
        >
          <tbody>
            <tr v-for="row in childrenOf(node.id)" :key="row.id">
              <td v-for="cell in childrenOf(row.id)" :key="cell.id">
                <span
                  :contenteditable="!isPreview && editingId === cell.id"
                  @click.stop="selectNode(cell.id, $event)"
                  @dblclick.stop="startEdit(cell.id, $event)"
                  @blur="commitEdit(cell.id, $event)"
                  :class="{ editable: editingId === cell.id }"
                >{{ cell.props.text || '...' }}</span>
              </td>
            </tr>
          </tbody>
        </table>

        <!-- 分隔线 -->
        <hr
          v-else-if="node.type === 'divider'"
          class="doc-block divider"
          :class="{ selected: selectedIds.includes(node.id) }"
          @click="selectNode(node.id, $event)"
        />

        <!-- 空白 -->
        <div
          v-else-if="node.type === 'spacer'"
          class="doc-block spacer"
          :class="{ selected: selectedIds.includes(node.id) }"
          :style="{ height: (node.props.height || 24) + 'px' }"
          @click="selectNode(node.id, $event)"
        ></div>
      </template>

      <div v-if="!childrenOf(root.id).length" class="ve-empty doc-empty">
        空白文档<br />
        <small>从左侧组件库添加内容</small>
      </div>
    </div>
  </div>
</template>

<script lang="ts">
export default { name: 'DocumentEditor' }
</script>

<style scoped>
.doc-editor {
  height: 100%;
  overflow: auto;
  background: #e8e8e8;
  padding: 24px;
}

.doc-page {
  max-width: 794px;
  min-height: 1123px;
  margin: 0 auto;
  background: white;
  padding: 60px 80px;
  box-shadow: 0 2px 12px rgba(0, 0, 0, 0.08);
  min-height: calc(100% - 48px);
}

.doc-block {
  position: relative;
  margin: 8px 0;
  padding: 4px 8px;
  border-radius: 2px;
  transition: outline 0.1s;
  outline: 1px solid transparent;
}

.doc-block:hover {
  outline: 1px dashed #c0c4cc;
}

.doc-block.selected {
  outline: 2px solid #409eff !important;
}

.doc-block.editing {
  outline: 2px solid #67c23a !important;
}

.block-handle {
  position: absolute;
  left: -24px;
  top: 4px;
  cursor: grab;
  color: #c0c4cc;
  font-size: 12px;
  opacity: 0;
  user-select: none;
}

.doc-block:hover .block-handle {
  opacity: 1;
}

.paragraph {
  line-height: 1.7;
  color: #333;
  min-height: 1.7em;
}

.heading {
  margin: 16px 0 8px;
  font-weight: 600;
  color: #1f2329;
}

.list {
  padding-left: 24px;
  line-height: 1.8;
}

.quote {
  border-left: 4px solid #409eff;
  padding: 8px 16px;
  background: #f5f7fa;
  color: #606266;
}

.quote cite {
  display: block;
  font-size: 12px;
  color: #909399;
  margin-top: 4px;
}

.image-block {
  text-align: center;
}

.image-block img {
  max-width: 100%;
  display: inline-block;
}

.image-placeholder {
  padding: 40px;
  background: #f5f7fa;
  border: 1px dashed #dcdfe6;
  color: #909399;
  border-radius: 4px;
}

.table {
  width: 100%;
  border-collapse: collapse;
}

.table.bordered td {
  border: 1px solid #dcdfe6;
  padding: 8px;
}

.divider {
  border: none;
  border-top: 1px solid #dcdfe6;
  margin: 16px 0;
}

.spacer {
  width: 100%;
}

.editable {
  outline: none;
  cursor: text;
  display: inline-block;
  min-width: 1px;
}

.editable:focus {
  background: rgba(103, 194, 58, 0.05);
}

.doc-empty {
  padding: 80px 0;
}
</style>
