<script setup lang="ts">
/**
 * editors/FormEditor.vue
 *
 * 宜搭-like 表单设计器 - 重构版。
 *
 * 修复问题：
 * - 字段拖放排序现在正常工作
 * - 支持从组件库拖放插入字段
 * - 选中效果更明显
 * - 预览/编辑模式切换清晰
 * - 字段属性编辑正常
 * - 暗色主题统一
 */

import { computed, ref } from 'vue'
import { store } from '../core/store'
import type { VisualNode } from '../core/types'

const doc = computed(() => store.doc)
const root = computed(() => (doc.value ? doc.value.nodes[doc.value.rootId] :null))
const selectedIds = computed(() => store.selectedIds)
const mode = computed(() => store.state.mode)
const isPreview = computed(() => mode.value === 'preview')

const formData = ref<Record<string, any>>({})
const dragOverFieldId = ref<string | null>(null)

function childrenOf(id: string): VisualNode[] {
  return store.getChildren(id)
}

function selectNode(id: string, event: MouseEvent) {
  if (isPreview.value) return
  event.stopPropagation()
  store.select(id, event.ctrlKey || event.metaKey)
}

// 从组件库拖放新字段
function onDropNew(event: DragEvent) {
  if (isPreview.value || !root.value) return
  const type = event.dataTransfer?.getData('application/x-ve-node-type')
  if (!type) return
  event.preventDefault()
  const node = store.createNode(type, root.value.id)
  store.select(node.id)
}

function onDragOverNew(event: DragEvent) {
  if (event.dataTransfer?.types.includes('application/x-ve-node-type')) {
    event.preventDefault()
  }
}

// 字段拖放排序
function onFieldDragStart(event: DragEvent, nodeId: string) {
  if (event.dataTransfer) {
    event.dataTransfer.setData('application/x-ve-form-field-id', nodeId)
    event.dataTransfer.effectAllowed = 'move'
  }
}

function onFieldDragOver(event: DragEvent, nodeId: string) {
  event.preventDefault()
  dragOverFieldId.value = nodeId
}

function onFieldDragLeave() {
  dragOverFieldId.value = null
}

function onFieldDrop(event: DragEvent, targetId: string) {
  event.preventDefault()
  event.stopPropagation()
  const draggedId = event.dataTransfer?.getData('application/x-ve-form-field-id')
  dragOverFieldId.value = null
  if (!draggedId || !root.value) return

  const node = store.getNode(draggedId)
  if (!node || !node.parentId) return

  const siblings = store.getChildren(node.parentId)
  const targetIndex = siblings.findIndex((n) => n.id === targetId)
  if (targetIndex === -1) return

  store.moveNode(draggedId, node.parentId, targetIndex + 1)
}

function clearSelection() {
  if (!isPreview.value) store.clearSelection()
}

function deleteNode(id: string, event: MouseEvent) {
  event.stopPropagation()
  store.deleteNode(id)
}

function onSubmit() {
  alert('表单数据：\n' + JSON.stringify(formData.value, null, 2))
}
</script>

<template>
  <div class="form-editor" @click="clearSelection">
    <div class="form-page" v-if="root">
      <h2 class="form-title">{{ root.props.title || '表单'}}</h2>

      <div
class="form-body" :class="{ 'is-preview': isPreview, 'is-edit': !isPreview }"
        @drop="onDropNew"
        @dragover="onDragOverNew"
      >
        <template v-for="node in childrenOf(root.id)" :key="node.id">
          <!-- 分组 -->
          <div
            v-if="node.type === 'formItem'"
class="form-group" :class="{
              selected: selectedIds.includes(node.id),
              'drag-over': dragOverFieldId === node.id
            }"
            @click="selectNode(node.id, $event)"
          >
            <div class="form-group-title">
              <span class="drag-handle" draggable="true" @dragstart="onFieldDragStart($event, node.id)">⋮⋮</span>
              {{ node.props.title || '分组'}}
            </div>
            <div v-for="field in childrenOf(node.id)" :key="field.id">
              <FormField
                :node="field"
                :selected="selectedIds.includes(field.id)"
                :preview="isPreview"
                :value="formData[field.props.name]"
                :drag-over="dragOverFieldId === field.id"
                @select="selectNode(field.id, $event)"
                @delete="deleteNode(field.id, $event)"
                @update="(v) => (formData[field.props.name] = v)"
                @dragstart="onFieldDragStart($event, field.id)"
                @dragover="onFieldDragOver($event, field.id)"
                @dragleave="onFieldDragLeave"
                @drop="onFieldDrop($event, field.id)"
              />
            </div>
          </div>

          <!-- 字段 -->
          <FormField v-else :node="node"
            :selected="selectedIds.includes(node.id)"
            :preview="isPreview"
            :value="formData[node.props.name]"
            :drag-over="dragOverFieldId === node.id"
            @select="selectNode(node.id, $event)"
            @delete="deleteNode(node.id, $event)"
            @update="(v) => (formData[node.props.name] = v)"
            @dragstart="onFieldDragStart($event, node.id)"
            @dragover="onFieldDragOver($event, node.id)"
            @dragleave="onFieldDragLeave"
            @drop="onFieldDrop($event, node.id)"
          />
        </template>

        <div v-if="!childrenOf(root.id).length && !isPreview" class="form-empty ve-empty">
          <div class="empty-icon">📝</div>
          <div class="empty-title">空白表单</div>
          <div class="empty-hint">从左侧拖入字段</div>
        </div>

        <button v-if="isPreview && childrenOf(root.id).length" class="form-submit" @click="onSubmit">
          提交
        </button>
      </div>
    </div>
  </div>
</template>

<script lang="ts">
import { defineComponent, h } from 'vue'
import type { VisualNode as FormVisualNode } from '../core/types'

const FormField = defineComponent({
  name: 'FormField',
  props: {
    node: { type: Object as () => FormVisualNode, required: true },
    selected: Boolean,
    preview: Boolean,
    value: { default: null as any },
    dragOver: Boolean,
  },
  emits: ['select', 'delete', 'update', 'dragstart', 'dragover', 'dragleave', 'drop'],
  setup(props, { emit }) {
    const parseOptions = (text: string) => {
      try {
        return JSON.parse(text || '[]')
      } catch {
        return []
      }
    }

    return () => {
      const n = props.node
      const p = n.props
const label = h('label', { class: 'field-label' }, [
        p.required ? h('span', { class: 'required' }, '*') :null,
        p.label || p.name,
      ])
      let control: any = null
      const commonAttrs = {
        placeholder: p.placeholder,
        disabled: !props.preview,
        value: props.value ?? p.defaultValue ?? '',
        onInput: (e: any) => emit('update', e.target?.value ?? e),
        onChange: (e: any) => emit('update', e.target?.value ?? e),
      }
      switch (p.inputType) {
        case 'textarea':
          control = h('textarea', { ...commonAttrs, rows: 3, class: 'field-input' })
          break
    case 'select': control = h(
            'select',
            { ...commonAttrs, class: 'field-input' },
            [
              h('option', { value: ''}, '请选择'),
              ...parseOptions(p.options).map((o: any) => h('option', { value: o.value }, o.label)),
            ],
          )
          break
    case 'switch': control = h('div', { class: 'switch-wrapper' }, [
            h('input', {
              type: 'checkbox',
              class: 'switch-input',
              checked: !!props.value,
              disabled: !props.preview,
              onChange: (e: any) => emit('update', e.target?.checked),
            }),
            h('span', { class: 'switch-label' }, props.value ? '开启': '关闭'),
          ])
          break
    case 'radio': control = h(
            'div',
            { class: 'field-radio-group' },
            parseOptions(p.options).map((o: any) =>
              h('label', { class: 'field-radio' }, [
                h('input', {
                  type: 'radio',
                  name: p.name,
                  value: o.value,
                  checked: props.value === o.value,
                  disabled: !props.preview,
                  onChange: () => emit('update', o.value),
                }),
                h('span', o.label),
              ]),
            ),
          )
          break
    case 'checkbox': control = h(
            'div',
            { class: 'field-checkbox-group' },
            parseOptions(p.options).map((o: any) =>
              h('label', { class: 'field-checkbox' }, [
                h('input', {
                  type: 'checkbox',
                  value: o.value,
                  checked: (props.value || []).includes(o.value),
                  disabled: !props.preview,
                  onChange: (e: any) => {
                    const arr = props.value || []
                    emit('update', e.target?.checked ? [...arr, o.value] :arr.filter((v: any) => v !== o.value))
                  },
                }),
                h('span', o.label),
              ]),
            ),
          )
          break
    case 'date': control = h('input', { type: 'date', ...commonAttrs, class: 'field-input' })
          break
    case 'number': control = h('input', { type: 'number', ...commonAttrs, class: 'field-input' })
          break
    case 'password': control = h('input', { type: 'password', ...commonAttrs, class: 'field-input' })
          break
    default: control = h('input', { type: p.inputType || 'text', ...commonAttrs, class: 'field-input' })
      }

      const actions = !props.preview
        ? h('div', { class: 'field-actions' }, [
            h('span', {
              class: 'drag-handle-field',
              draggable: true,
              onDragstart: (e: DragEvent) => emit('dragstart', e),
              title: '拖拽排序',
            }, '⋮⋮'),
            h('button', {
              class: 'field-delete',
              onClick: (e: MouseEvent) => emit('delete', e),
              title: '删除字段',
            }, '×'),
          ])
        :null

      return h(
        'div',
        {
          class: [
            'form-field',
            {
              selected: props.selected,
              preview: props.preview,
              'drag-over': props.dragOver,
            },
          ],
          onClick: (e: MouseEvent) => emit('select', e),
          onDragover: (e: DragEvent) => emit('dragover', e),
          onDragleave: () => emit('dragleave'),
          onDrop: (e: DragEvent) => emit('drop', e),
        },
        [label, h('div', { class: 'field-control' }, [control]), actions],
      )
    }
  },
})

export default defineComponent({
  name: 'FormEditor',
  components: { FormField },
})
</script>

<style scoped>
.form-editor {
  height: 100%;
  overflow: auto;
  background: #0d1117;
  padding: 24px;
}

.form-page {
  max-width: 640px;
  margin: 0 auto;
  background: #161b22;
  padding: 32px;
  border-radius: 8px;
  box-shadow: 0 2px 12px rgba(0, 0, 0, 0.3);
  min-height: calc(100% - 48px);
  border: 1px solid #30363d;
}

.form-title {
  margin: 0 0 24px;
  font-size: 20px;
  color: #e5eaf3;
  text-align: center;
}

.form-body {
  min-height: 200px;
}

.form-body.is-edit {
  border: 2px dashed transparent;
  border-radius: 6px;
  padding: 8px;
  transition: border-color 0.2s;
}

.form-body.is-edit:hover {
  border-color: #30363d;
}

.form-group {
  margin: 16px 0;
  padding: 16px;
  border: 1px solid #30363d;
  border-radius: 6px;
  background: #1f2630;
  outline: 2px solid transparent;
  transition: all 0.15s;
}

.form-group.selected {
  outline: 2px solid #165DFF;
  outline-offset: 2px;
}

.form-group.drag-over {
  background: rgba(22, 93, 255, 0.08);
  border-color: #165DFF;
}

.form-group-title {
  font-size: 14px;
  font-weight: 600;
  color: #e5eaf3;
  margin-bottom: 12px;
  padding-bottom: 8px;
  border-bottom: 1px solid #30363d;
  display: flex;
  align-items: center;
  gap: 8px;
}

.form-empty {
  padding: 60px 0;
  text-align: center;
}

.empty-icon { font-size: 48px; margin-bottom: 12px; opacity: 0.5; }
.empty-title { font-size: 16px; font-weight: 600; color: #a8b3c5; margin-bottom: 4px; }
.empty-hint { font-size: 12px; color: #6b7785; }

.form-submit {
  width: 100%;
  padding: 12px;
  background: #165DFF;
  color: white;
  border: none;
  border-radius: 6px;
  font-size: 14px;
  cursor: pointer;
  margin-top: 16px;
  font-weight: 500;
  transition: background 0.15s;
}

.form-submit:hover {
  background: #4080FF;
}

:deep(.form-field) {
  margin-bottom: 16px;
  padding: 12px;
  border-radius: 6px;
  outline: 2px solid transparent;
  position: relative;
  transition: all 0.15s;
  background: transparent;
}

:deep(.form-field.selected) {
  outline: 2px solid #165DFF;
  outline-offset: 2px;
  background: rgba(22, 93, 255, 0.06);
}

:deep(.form-field.drag-over) {
  background: rgba(22, 93, 255, 0.08);
  border-color: #165DFF;
}

:deep(.form-field.preview) {
  cursor: default;
  padding: 8px 0;
}

:deep(.form-field.preview:hover) {
  outline-color: transparent;
}

:deep(.field-label) {
  display: block;
  margin-bottom: 8px;
  font-size: 13px;
  color: #a8b3c5;
  font-weight: 500;
}

:deep(.required) {
  color: #F53F3F;
  margin-right: 4px;
}

:deep(.field-input) {
  width: 100%;
  padding: 8px 12px;
  border: 1px solid #30363d;
  border-radius: 6px;
  font-size: 13px;
  font-family: inherit;
  background: #0d1117;
  color: #e5eaf3;
  transition: border-color 0.15s, box-shadow 0.15s;
}

:deep(.field-input:focus) {
  outline: none;
  border-color: #165DFF;
  box-shadow: 0 0 0 3px rgba(22, 93, 255, 0.15);
}

:deep(.field-input:disabled) {
  background: #1f2630;
  color: #6b7785;
  cursor: not-allowed;
}

:deep(.field-radio-group),
:deep(.field-checkbox-group) {
  display: flex;
  gap: 16px;
  flex-wrap: wrap;
}

:deep(.field-radio),
:deep(.field-checkbox) {
  display: flex;
  align-items: center;
  gap: 6px;
  font-size: 13px;
  color: #e5eaf3;
  cursor: pointer;
}

:deep(.field-radio input[type="radio"]),
:deep(.field-checkbox input[type="checkbox"]) {
  width: 16px;
  height: 16px;
  accent-color: #165DFF;
}

:deep(.switch-wrapper) {
  display: flex;
  align-items: center;
  gap: 10px;
}

:deep(.switch-input) {
  width: 44px;
  height: 24px;
  accent-color: #165DFF;
}

:deep(.switch-label) {
  font-size: 13px;
  color: #a8b3c5;
}

:deep(.field-actions) {
  position: absolute;
  top: 4px;
  right: 4px;
  display: flex;
  gap: 4px;
  opacity: 0;
  transition: opacity 0.15s;
}

:deep(.form-field:hover .field-actions) {
  opacity: 1;
}

:deep(.drag-handle-field) {
  cursor: grab;
  color: #6b7785;
  font-size: 12px;
  padding: 2px 4px;
  border-radius: 3px;
}

:deep(.drag-handle-field:hover) {
  background: #1f2630;
  color: #a8b3c5;
}

:deep(.drag-handle-field:active) {
  cursor: grabbing;
}

:deep(.field-delete) {
  width: 24px;
  height: 24px;
  border: none;
  background: #F53F3F;
  color: white;
  border-radius: 4px;
  cursor: pointer;
  font-size: 14px;
  line-height: 1;
  display: flex;
  align-items: center;
  justify-content: center;
  transition: background 0.15s;
}

:deep(.field-delete:hover) {
  background: #ff6b6b;
}

:deep(.drag-handle) {
  cursor: grab;
  color: #6b7785;
  font-size: 12px;
}

:deep(.drag-handle:active) {
  cursor: grabbing;
}
</style>
