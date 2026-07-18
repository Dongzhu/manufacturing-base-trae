<script setup lang="ts">
/**
 * editors/FormEditor.vue
 *
 * 宜搭-like 表单设计器。
 * 参考 Formily Designer / form.io Form Builder。
 *
 * 设计：
 * - Schema 驱动渲染表单预览
 * - 拖拽排序字段
 * - 选中字段在右侧编辑属性
 * - 预览模式可填写表单
 */

import { computed, ref } from 'vue'
import { store } from '../core/store'

const doc = computed(() => store.doc)
const root = computed(() => (doc.value ? doc.value.nodes[doc.value.rootId] : null))
const selectedIds = computed(() => store.selectedIds)
const mode = computed(() => store.state.mode)
const isPreview = computed(() => mode.value === 'preview')

const formData = ref<Record<string, any>>({})

function childrenOf(id: string): VisualNode[] {
  return store.getChildren(id)
}

function selectNode(id: string, event: MouseEvent) {
  if (isPreview.value) return
  event.stopPropagation()
  store.select(id, event.ctrlKey || event.metaKey)
}

function onDrop(event: DragEvent, targetId?: string) {
  if (isPreview.value || !root.value) return
  const type = event.dataTransfer?.getData('application/x-ve-node-type')
  if (!type) return
  event.preventDefault()
  const parentId = targetId || root.value.id
  const siblings = store.getChildren(parentId)
  const idx = siblings.length
  const node = store.createNode(type, parentId, { index: idx })
  store.select(node.id)
}

function onDragOver(event: DragEvent) {
  if (event.dataTransfer?.types.includes('application/x-ve-node-type')) {
    event.preventDefault()
  }
}

function parseOptions(text: string): { label: string; value: any }[] {
  try {
    return JSON.parse(text || '[]')
  } catch {
    return []
  }
}

function clearSelection() {
  if (!isPreview.value) store.clearSelection()
}

function deleteNode(id: string, event: MouseEvent) {
  event.stopPropagation()
  store.deleteNode(id)
}
</script>

<template>
  <div class="form-editor" @click="clearSelection">
    <div class="form-page" v-if="root">
      <h2 class="form-title">{{ root.props.title || '表单' }}</h2>

      <div
        class="form-body"
        @drop="onDrop($event)"
        @dragover="onDragOver"
      >
        <template v-for="node in childrenOf(root.id)" :key="node.id">
          <!-- 分组 -->
          <div
            v-if="node.type === 'formItem'"
            class="form-group"
            :class="{ selected: selectedIds.includes(node.id) }"
            @click="selectNode(node.id, $event)"
            @drop.stop="onDrop($event, node.id)"
            @dragover="onDragOver"
          >
            <div class="form-group-title">{{ node.props.title || '分组' }}</div>
            <div v-for="field in childrenOf(node.id)" :key="field.id">
              <FormField
                :node="field"
                :selected="selectedIds.includes(field.id)"
                :preview="isPreview"
                :value="formData[field.props.name]"
                @select="selectNode(field.id, $event)"
                @delete="deleteNode(field.id, $event)"
                @update="(v) => (formData[field.props.name] = v)"
              />
            </div>
          </div>

          <!-- 字段 -->
          <FormField
            v-else
            :node="node"
            :selected="selectedIds.includes(node.id)"
            :preview="isPreview"
            :value="formData[node.props.name]"
            @select="selectNode(node.id, $event)"
            @delete="deleteNode(node.id, $event)"
            @update="(v) => (formData[node.props.name] = v)"
          />
        </template>

        <div v-if="!childrenOf(root.id).length && !isPreview" class="form-empty ve-empty">
          空白表单<br />
          <small>从左侧拖入字段</small>
        </div>

        <button v-if="isPreview && childrenOf(root.id).length" class="form-submit">
          提交
        </button>
      </div>
    </div>
  </div>
</template>

<script lang="ts">
import { defineComponent, h } from 'vue'
import type { VisualNode } from '../core/types'

// 字段渲染子组件（内联定义）
const FormField = defineComponent({
  name: 'FormField',
  props: {
    node: { type: Object as () => VisualNode, required: true },
    selected: Boolean,
    preview: Boolean,
    value: { default: null as any },
  },
  emits: ['select', 'delete', 'update'],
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
        p.required ? h('span', { class: 'required' }, '*') : null,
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
        case 'select':
          control = h(
            'select',
            { ...commonAttrs, class: 'field-input' },
            parseOptions(p.options).map((o: any) => h('option', { value: o.value }, o.label)),
          )
          break
        case 'switch':
          control = h('input', {
            type: 'checkbox',
            checked: !!props.value,
            disabled: !props.preview,
            onChange: (e: any) => emit('update', e.target?.checked),
          })
          break
        case 'radio':
          control = h(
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
                  onChange: (e: any) => emit('update', o.value),
                }),
                h('span', o.label),
              ]),
            ),
          )
          break
        case 'checkbox':
          control = h(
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
                    emit('update', e.target?.checked ? [...arr, o.value] : arr.filter((v: any) => v !== o.value))
                  },
                }),
                h('span', o.label),
              ]),
            ),
          )
          break
        default:
          control = h('input', { type: p.inputType || 'text', ...commonAttrs, class: 'field-input' })
      }
      const actions = !props.preview
        ? h('div', { class: 'field-actions' }, [
            h('button', { class: 'field-delete', onClick: (e: MouseEvent) => emit('delete', e) }, '×'),
          ])
        : null
      return h(
        'div',
        {
          class: ['form-field', { selected: props.selected, preview: props.preview }],
          onClick: (e: MouseEvent) => emit('select', e),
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
  background: #e8e8e8;
  padding: 24px;
}

.form-page {
  max-width: 640px;
  margin: 0 auto;
  background: white;
  padding: 32px;
  border-radius: 8px;
  box-shadow: 0 2px 12px rgba(0, 0, 0, 0.08);
  min-height: calc(100% - 48px);
}

.form-title {
  margin: 0 0 24px;
  font-size: 20px;
  color: #1f2329;
  text-align: center;
}

.form-body {
  min-height: 200px;
}

.form-group {
  margin: 16px 0;
  padding: 16px;
  border: 1px solid #e4e7ed;
  border-radius: 6px;
  background: #fafbfc;
  outline: 2px solid transparent;
}

.form-group.selected {
  outline: 2px solid #409eff;
}

.form-group-title {
  font-size: 14px;
  font-weight: 600;
  color: #1f2329;
  margin-bottom: 12px;
  padding-bottom: 8px;
  border-bottom: 1px solid #ebeef5;
}

.form-empty {
  padding: 60px 0;
}

.form-submit {
  width: 100%;
  padding: 10px;
  background: #409eff;
  color: white;
  border: none;
  border-radius: 4px;
  font-size: 14px;
  cursor: pointer;
  margin-top: 16px;
}

:deep(.form-field) {
  margin-bottom: 16px;
  padding: 8px;
  border-radius: 4px;
  outline: 2px solid transparent;
  position: relative;
}

:deep(.form-field.selected) {
  outline: 2px solid #409eff;
}

:deep(.form-field.preview) {
  cursor: default;
}

:deep(.field-label) {
  display: block;
  margin-bottom: 6px;
  font-size: 13px;
  color: #606266;
}

:deep(.required) {
  color: #f56c6c;
  margin-right: 2px;
}

:deep(.field-input) {
  width: 100%;
  padding: 6px 10px;
  border: 1px solid #dcdfe6;
  border-radius: 4px;
  font-size: 13px;
  font-family: inherit;
}

:deep(.field-input:focus) {
  outline: none;
  border-color: #409eff;
}

:deep(.field-radio-group),
:deep(.field-checkbox-group) {
  display: flex;
  gap: 12px;
  flex-wrap: wrap;
}

:deep(.field-radio),
:deep(.field-checkbox) {
  display: flex;
  align-items: center;
  gap: 4px;
  font-size: 13px;
}

:deep(.field-actions) {
  position: absolute;
  top: 4px;
  right: 4px;
  display: none;
}

:deep(.form-field:hover .field-actions) {
  display: block;
}

:deep(.field-delete) {
  width: 20px;
  height: 20px;
  border: none;
  background: #f56c6c;
  color: white;
  border-radius: 50%;
  cursor: pointer;
  font-size: 12px;
  line-height: 1;
}
</style>
