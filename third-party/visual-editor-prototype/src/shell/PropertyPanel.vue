<script setup lang="ts">
/**
 * shell/PropertyPanel.vue
 *
 * 属性面板：按 Schema 自动生成。
 * 参考 GrapesJS StyleManager / Craft.js Sidebar / Formily SettingsPanel。
 *
 * 选中节点后，根据其 Schema 的 props 定义渲染对应输入控件。
 * 支持：
 * - 分组折叠（持久化到 localStorage）
 * - 属性校验（来自 PropSchema.validator）
 * - 联动规则（来自 PropSchema.reactions.visible）
 */

import { computed, ref, watch } from 'vue'
import { store } from '../core/store'
import { registry } from '../core/registry'
import type { PropSchema, VisualNode } from '../core/types'

const selectedNodes = computed<VisualNode[]>(() => {
  if (store.selection.kind !== 'node') return []
  return store.selection.ids.map((id) => store.getNode(id)).filter(Boolean) as VisualNode[]
})

const current = computed<VisualNode | null>(() => selectedNodes.value[0] ?? null)
const schema = computed(() => (current.value ? registry.getSchema(current.value.type) : null))

const groupedProps = computed(() => {
  if (!schema.value) return []
  const map = new Map<string, PropSchema[]>()
  schema.value.props.forEach((p) => {
    const g = p.group || '其他'
    if (!map.has(g)) map.set(g, [])
    map.get(g)!.push(p)
  })
  return Array.from(map.entries())
})

// ============ 分组折叠（持久化） ============
const STORAGE_KEY = 've:collapsed-groups'
const collapsedGroups = ref<Set<string>>(loadCollapsed())

function loadCollapsed(): Set<string> {
  try {
    const raw = localStorage.getItem(STORAGE_KEY)
    return new Set(raw ? JSON.parse(raw) : [])
  } catch {
    return new Set()
  }
}

function persistCollapsed() {
  try {
    localStorage.setItem(STORAGE_KEY, JSON.stringify(Array.from(collapsedGroups.value)))
  } catch {
    /* 忽略存储失败 */
  }
}

function toggleGroup(group: string) {
  if (collapsedGroups.value.has(group)) {
    collapsedGroups.value.delete(group)
  } else {
    collapsedGroups.value.add(group)
  }
  // 触发响应式
  collapsedGroups.value = new Set(collapsedGroups.value)
  persistCollapsed()
}

function isGroupCollapsed(group: string): boolean {
  return collapsedGroups.value.has(group)
}

// ============ 校验 ============
/** 单个属性的校验错误信息 */
function getPropError(prop: PropSchema): string | null {
  if (!current.value || !prop.validator) return null
  try {
    return prop.validator(current.value.props[prop.name], current.value.props)
  } catch (e) {
    return (e as Error).message
  }
}

/** 联动规则：判断属性是否应该显示 */
function isPropVisible(prop: PropSchema): boolean {
  if (!prop.reactions?.visible || !current.value) return true
  // 简化实现：支持 "dep===value" 形式的表达式
  try {
    const deps = prop.reactions.dependencies || []
    const expr = prop.reactions.visible
    const ctx: Record<string, any> = {}
    deps.forEach((d) => {
      ctx[d] = current.value!.props[d]
    })
    // 用 new Function 执行简单表达式（仅限属性面板内部使用）
    // eslint-disable-next-line no-new-func
    const fn = new Function(...deps, `return ${expr}`)
    return fn(...deps.map((d) => ctx[d]))
  } catch {
    return true
  }
}

/** 整体校验状态 */
const errors = computed(() => {
  if (!schema.value || !current.value) return []
  const list: { name: string; message: string }[] = []
  schema.value.props.forEach((p) => {
    const err = getPropError(p)
    if (err) list.push({ name: p.name, message: err })
  })
  return list
})

const hasErrors = computed(() => errors.value.length > 0)

// ============ 选中节点变化时展开其所在分组 ============
watch(
  () => current.value?.id,
  (id) => {
    if (!id) return
    // 切换节点时，自动展开所有分组以便用户看到属性
    if (collapsedGroups.value.size > 0 && schema.value) {
      // 仅在所有分组都折叠时自动展开
      const allCollapsed = groupedProps.value.every(([g]) => collapsedGroups.value.has(g))
      if (allCollapsed) {
        collapsedGroups.value = new Set()
        persistCollapsed()
      }
    }
  },
)

function updateProp(name: string, value: any) {
  if (!current.value) return
  store.updateNodeProps(current.value.id, { [name]: value })
}

function parseOptions(text: string): { label: string; value: any }[] {
  try {
    return JSON.parse(text || '[]')
  } catch {
    return []
  }
}
</script>

<template>
  <div class="property-panel">
    <div v-if="!current" class="ve-empty">
      未选中节点<br />
      <small>点击画布或大纲中的节点</small>
    </div>

    <template v-else>
      <div class="panel-header">
        <span class="header-icon">{{ schema?.icon || '◻' }}</span>
        <span class="header-title">{{ schema?.title || current.type }}</span>
        <span class="header-id">{{ current.id.slice(-6) }}</span>
      </div>

      <!-- 校验错误提示 -->
      <div v-if="hasErrors" class="error-banner" :title="errors.map((e) => e.message).join('\n')">
        <span class="error-icon">⚠</span>
        <span class="error-text">{{ errors.length }} 项校验未通过</span>
      </div>

      <div class="panel-body">
        <div v-for="[group, props] in groupedProps" :key="group" class="prop-group">
          <div
            class="prop-group-title"
            :class="{ collapsed: isGroupCollapsed(group) }"
            @click="toggleGroup(group)"
          >
            <span class="group-toggle">{{ isGroupCollapsed(group) ? '▶' : '▼' }}</span>
            <span class="group-name">{{ group }}</span>
            <span class="group-count">{{ props.length }}</span>
          </div>
          <div v-show="!isGroupCollapsed(group)" class="prop-group-body">
            <template v-for="p in props" :key="p.name">
              <div
                v-if="isPropVisible(p)"
                class="prop-row"
                :class="{ 'has-error': getPropError(p) }"
              >
                <label class="prop-label" :title="p.title">{{ p.title }}</label>
                <div class="prop-control">
                  <!-- string -->
                  <input
                    v-if="p.type === 'string'"
                    type="text"
                    :value="current.props[p.name] ?? ''"
                    @input="updateProp(p.name, ($event.target as HTMLInputElement).value)"
                    class="input"
                  />
                  <!-- number -->
                  <input
                    v-else-if="p.type === 'number'"
                    type="number"
                    :value="current.props[p.name] ?? 0"
                    @input="updateProp(p.name, Number(($event.target as HTMLInputElement).value))"
                    class="input"
                  />
                  <!-- boolean -->
                  <label v-else-if="p.type === 'boolean'" class="switch">
                    <input
                      type="checkbox"
                      :checked="!!current.props[p.name]"
                      @change="updateProp(p.name, ($event.target as HTMLInputElement).checked)"
                    />
                    <span>{{ current.props[p.name] ? '是' : '否' }}</span>
                  </label>
                  <!-- color -->
                  <div v-else-if="p.type === 'color'" class="color-input">
                    <input
                      type="color"
                      :value="current.props[p.name] || '#000000'"
                      @input="updateProp(p.name, ($event.target as HTMLInputElement).value)"
                    />
                    <input
                      type="text"
                      :value="current.props[p.name] || ''"
                      @input="updateProp(p.name, ($event.target as HTMLInputElement).value)"
                      class="input"
                    />
                  </div>
                  <!-- select -->
                  <select
                    v-else-if="p.type === 'select'"
                    :value="current.props[p.name]"
                    @change="updateProp(p.name, ($event.target as HTMLSelectElement).value)"
                    class="input"
                  >
                    <option v-for="opt in p.options" :key="opt.value" :value="opt.value">
                      {{ opt.label }}
                    </option>
                  </select>
                  <!-- multiselect -->
                  <div v-else-if="p.type === 'multiselect'" class="checkbox-group">
                    <label v-for="opt in p.options" :key="opt.value" class="checkbox">
                      <input
                        type="checkbox"
                        :checked="(current!.props[p.name] || []).includes(opt.value)"
                        @change="
                          (e) => {
                            const arr = current!.props[p.name] || []
                            const checked = (e.target as HTMLInputElement).checked
                            updateProp(p.name, checked ? [...arr, opt.value] : arr.filter((v: any) => v !== opt.value))
                          }
                        "
                      />
                      <span>{{ opt.label }}</span>
                    </label>
                  </div>
                  <!-- textarea -->
                  <textarea
                    v-else-if="p.type === 'textarea'"
                    :value="current.props[p.name] ?? ''"
                    @input="updateProp(p.name, ($event.target as HTMLTextAreaElement).value)"
                    class="input textarea"
                    rows="3"
                  ></textarea>
                  <!-- code -->
                  <textarea
                    v-else-if="p.type === 'code'"
                    :value="current.props[p.name] ?? ''"
                    @input="updateProp(p.name, ($event.target as HTMLTextAreaElement).value)"
                    class="input code"
                    rows="4"
                  ></textarea>
                  <!-- object/array (简化为 JSON 文本) -->
                  <textarea
                    v-else
                    :value="JSON.stringify(current!.props[p.name] ?? null, null, 2)"
                    @input="
                      (e) => {
                        try {
                          updateProp(p.name, JSON.parse((e.target as HTMLTextAreaElement).value))
                        } catch {}
                      }
                    "
                    class="input code"
                    rows="4"
                  ></textarea>
                  <!-- 校验错误信息 -->
                  <div v-if="getPropError(p)" class="prop-error">{{ getPropError(p) }}</div>
                </div>
              </div>
            </template>
          </div>
        </div>

        <!-- 位置与尺寸（画布类） -->
        <div v-if="current.position" class="prop-group">
          <div
            class="prop-group-title"
            :class="{ collapsed: isGroupCollapsed('位置与尺寸') }"
            @click="toggleGroup('位置与尺寸')"
          >
            <span class="group-toggle">{{ isGroupCollapsed('位置与尺寸') ? '▶' : '▼' }}</span>
            <span class="group-name">位置与尺寸</span>
          </div>
          <div v-show="!isGroupCollapsed('位置与尺寸')" class="prop-group-body">
            <div class="prop-row">
              <label class="prop-label">X</label>
              <input
                type="number"
                :value="current.position.x"
                @input="store.updateNodePosition(current.id, Number(($event.target as HTMLInputElement).value), current.position!.y)"
                class="input"
              />
            </div>
            <div class="prop-row">
              <label class="prop-label">Y</label>
              <input
                type="number"
                :value="current.position.y"
                @input="store.updateNodePosition(current.id, current.position!.x, Number(($event.target as HTMLInputElement).value))"
                class="input"
              />
            </div>
            <div v-if="current.size" class="prop-row">
              <label class="prop-label">宽</label>
              <input
                type="number"
                :value="current.size.width"
                @input="store.updateNodeSize(current.id, Number(($event.target as HTMLInputElement).value), current.size!.height)"
                class="input"
              />
            </div>
            <div v-if="current.size" class="prop-row">
              <label class="prop-label">高</label>
              <input
                type="number"
                :value="current.size.height"
                @input="store.updateNodeSize(current.id, current.size!.width, Number(($event.target as HTMLInputElement).value))"
                class="input"
              />
            </div>
          </div>
        </div>
      </div>
    </template>
  </div>
</template>

<style scoped>
.property-panel {
  height: 100%;
  display: flex;
  flex-direction: column;
}

.panel-header {
  padding: 10px 12px;
  border-bottom: 1px solid #e4e7ed;
  display: flex;
  align-items: center;
  gap: 6px;
  font-size: 13px;
}

.header-icon {
  font-size: 16px;
}

.header-title {
  font-weight: 600;
  color: #1f2329;
}

.header-id {
  margin-left: auto;
  font-size: 11px;
  color: #c0c4cc;
  font-family: monospace;
}

.error-banner {
  display: flex;
  align-items: center;
  gap: 6px;
  padding: 6px 12px;
  background: #fef0f0;
  color: #f56c6c;
  font-size: 12px;
  border-bottom: 1px solid #fbc4c4;
}

.error-icon {
  font-size: 14px;
}

.error-text {
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.panel-body {
  flex: 1;
  overflow: auto;
  padding: 8px 0;
}

.prop-group {
  margin-bottom: 4px;
}

.prop-group-title {
  display: flex;
  align-items: center;
  gap: 6px;
  font-size: 11px;
  color: #909399;
  padding: 6px 12px;
  text-transform: uppercase;
  letter-spacing: 0.5px;
  cursor: pointer;
  user-select: none;
  background: #fafafa;
  border-bottom: 1px solid #f0f2f5;
}

.prop-group-title:hover {
  background: #f0f2f5;
  color: #606266;
}

.group-toggle {
  display: inline-block;
  width: 10px;
  font-size: 9px;
  color: #c0c4cc;
}

.group-name {
  flex: 1;
}

.group-count {
  font-size: 10px;
  color: #c0c4cc;
  background: #fff;
  padding: 0 5px;
  border-radius: 8px;
  border: 1px solid #e4e7ed;
}

.prop-group-body {
  padding: 4px 0;
}

.prop-row {
  display: flex;
  align-items: flex-start;
  padding: 4px 12px;
  gap: 8px;
}

.prop-row.has-error .input {
  border-color: #f56c6c;
  background: #fef0f0;
}

.prop-label {
  width: 60px;
  font-size: 12px;
  color: #606266;
  flex-shrink: 0;
  padding-top: 4px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.prop-control {
  flex: 1;
  min-width: 0;
}

.input {
  width: 100%;
  padding: 4px 8px;
  border: 1px solid #dcdfe6;
  border-radius: 3px;
  font-size: 12px;
  font-family: inherit;
}

.input:focus {
  outline: none;
  border-color: #409eff;
}

.textarea {
  resize: vertical;
  font-family: inherit;
}

.code {
  font-family: 'Consolas', 'Monaco', monospace;
  font-size: 11px;
}

.switch {
  display: flex;
  align-items: center;
  gap: 6px;
  font-size: 12px;
  cursor: pointer;
  padding-top: 4px;
}

.color-input {
  display: flex;
  gap: 4px;
}

.color-input input[type='color'] {
  width: 32px;
  height: 28px;
  padding: 0;
  border: 1px solid #dcdfe6;
  border-radius: 3px;
  cursor: pointer;
}

.checkbox-group {
  display: flex;
  flex-direction: column;
  gap: 4px;
}

.checkbox {
  display: flex;
  align-items: center;
  gap: 6px;
  font-size: 12px;
  cursor: pointer;
}

.prop-error {
  margin-top: 2px;
  font-size: 11px;
  color: #f56c6c;
  line-height: 1.4;
}
</style>
