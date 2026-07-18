<script setup lang="ts">
/**
 * shell/PropertyPanel.vue
 *
 * 属性面板 - 优化版
 * 暗色主题、更好的输入控件、分组折叠、校验提示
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
const schema = computed(() => (current.value ? registry.getSchema(current.value.type) :null))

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

// 分组折叠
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
  } catch { /* ignore */ }
}

function toggleGroup(group: string) {
  if (collapsedGroups.value.has(group)) {
    collapsedGroups.value.delete(group)
  } else {
    collapsedGroups.value.add(group)
  }
  collapsedGroups.value = new Set(collapsedGroups.value)
  persistCollapsed()
}

function isGroupCollapsed(group: string): boolean {
  return collapsedGroups.value.has(group)
}

function getPropError(prop: PropSchema): string | null {
  if (!current.value || !prop.validator) return null
  try {
    return prop.validator(current.value.props[prop.name], current.value.props)
  } catch (e) {
    return (e as Error).message
  }
}

function isPropVisible(prop: PropSchema): boolean {
  if (!prop.reactions?.visible || !current.value) return true
  try {
    const deps = prop.reactions.dependencies || []
    const expr = prop.reactions.visible
const ctx : Record<string, any> = {}
    deps.forEach((d) => { ctx[d] = current.value!.props[d] })
    const fn = new Function(...deps, `return ${expr}`)
    return fn(...deps.map((d) => ctx[d]))
  } catch {
    return true
  }
}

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

watch(() => current.value?.id, (id) => {
  if (!id) return
  if (collapsedGroups.value.size > 0 && schema.value) {
    const allCollapsed = groupedProps.value.every(([g]) => collapsedGroups.value.has(g))
    if (allCollapsed) {
      collapsedGroups.value = new Set()
      persistCollapsed()
    }
  }
})

function updateProp(name: string, value: any) {
  if (!current.value) return
  store.updateNodeProps(current.value.id, { [name]: value })
}
</script>

<template>
  <div class="property-panel">
    <div v-if="!current" class="panel-empty">
      <svg width="40" height="40" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.5" opacity="0.3">
        <rect x="3" y="3" width="18" height="18" rx="2"/><path d="M3 9h18"/><path d="M9 21V9"/>
      </svg>
      <div class="empty-title">未选中节点</div>
      <div class="empty-desc">点击画布或大纲中的节点</div>
    </div>

    <template v-else>
      <div class="panel-header">
        <span class="header-icon">{{ schema?.icon || '◻'}}</span>
        <span class="header-title">{{ schema?.title || current.type }}</span>
        <span class="header-id">{{ current.id.slice(-6) }}</span>
      </div>

      <div v-if="hasErrors" class="error-banner">
        <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><circle cx="12" cy="12" r="10"/><path d="M12 8v4"/><path d="M12 16h.01"/></svg>
        <span>{{ errors.length }} 项校验未通过</span>
      </div>

      <div class="panel-body">
        <div v-for="[group, props] in groupedProps" :key="group" class="prop-group">
          <div
class="prop-group-title" :class="{ collapsed: isGroupCollapsed(group) }"
            @click="toggleGroup(group)"
          >
            <svg class="group-arrow" width="10" height="10" viewBox="0 0 10 10" fill="none" stroke="currentColor" stroke-width="1.5">
              <path v-if="isGroupCollapsed(group)" d="M3 2 L7 5 L3 8" stroke-linecap="round" stroke-linejoin="round"/>
              <path v-else d="M2 3 L5 7 L8 3" stroke-linecap="round" stroke-linejoin="round"/>
            </svg>
            <span class="group-name">{{ group }}</span>
            <span class="group-count">{{ props.length }}</span>
          </div>
          <div v-show="!isGroupCollapsed(group)" class="prop-group-body">
            <template v-for="p in props" :key="p.name">
              <div v-if="isPropVisible(p)" class="prop-row" :class="{ 'has-error': getPropError(p) }">
                <label class="prop-label" :title="p.title">{{ p.title }}</label>
                <div class="prop-control">
                  <!-- string -->
                  <input
                    v-if="p.type === 'string'"
type="text" :value="current.props[p.name] ?? ''"
                    @input="updateProp(p.name, ($event.target as HTMLInputElement).value)"
                    class="ve-input"
                    :placeholder="p.title"
                  />
                  <!-- number -->
                  <input
                    v-else-if="p.type === 'number'"
type="number" :value="current.props[p.name] ?? 0"
                    @input="updateProp(p.name, Number(($event.target as HTMLInputElement).value))"
                    class="ve-input"
                  />
                  <!-- boolean -->
                  <label v-else-if="p.type === 'boolean'" class="ve-switch">
                    <input
type="checkbox" :checked="!!current.props[p.name]"
                      @change="updateProp(p.name, ($event.target as HTMLInputElement).checked)"
                    />
                    <span class="switch-slider"></span>
                    <span class="switch-label">{{ current.props[p.name] ? '是': '否'}}</span>
                  </label>
                  <!-- color -->
                  <div v-else-if="p.type === 'color'" class="color-input">
                    <input
type="color" :value="current.props[p.name] || '#165DFF'"
                      @input="updateProp(p.name, ($event.target as HTMLInputElement).value)"
                    />
                    <input
type="text" :value="current.props[p.name] || ''"
                      @input="updateProp(p.name, ($event.target as HTMLInputElement).value)"
                      class="ve-input"
                      placeholder="#165DFF"
                    />
                  </div>
                  <!-- select -->
                  <select v-else-if="p.type === 'select'" :value="current.props[p.name]"
                    @change="updateProp(p.name, ($event.target as HTMLSelectElement).value)"
                    class="ve-input ve-select"
                  >
                    <option v-for="opt in p.options" :key="opt.value" :value="opt.value">
                      {{ opt.label }}
                    </option>
                  </select>
                  <!-- multiselect -->
                  <div v-else-if="p.type === 'multiselect'" class="checkbox-group">
                    <label v-for="opt in p.options" :key="opt.value" class="ve-checkbox">
                      <input
type="checkbox" :checked="(current!.props[p.name] || []).includes(opt.value)"
                        @change="(e) => {
                          const arr = current!.props[p.name] || []
                          const checked = (e.target as HTMLInputElement).checked
                          updateProp(p.name, checked ? [...arr, opt.value] : arr.filter((v: any) => v !== opt.value))
                        }"
                      />
                      <span>{{ opt.label }}</span>
                    </label>
                  </div>
                  <!-- textarea -->
                  <textarea v-else-if="p.type === 'textarea'" :value="current.props[p.name] ?? ''"
                    @input="updateProp(p.name, ($event.target as HTMLTextAreaElement).value)"
                    class="ve-input ve-textarea" rows="3" :placeholder="p.title"
                  ></textarea>
                  <!-- code -->
                  <textarea v-else-if="p.type === 'code'" :value="current.props[p.name] ?? ''"
                    @input="updateProp(p.name, ($event.target as HTMLTextAreaElement).value)"
                    class="ve-input ve-code"
                    rows="4"
                  ></textarea>
                  <!-- object/array -->
                  <textarea v-else :value="JSON.stringify(current!.props[p.name] ?? null, null, 2)"
                    @input="(e) => { try { updateProp(p.name, JSON.parse((e.target as HTMLTextAreaElement).value)) } catch {} }"
                    class="ve-input ve-code"
                    rows="4"
                  ></textarea>
                  <div v-if="getPropError(p)" class="prop-error">{{ getPropError(p) }}</div>
                </div>
              </div>
            </template>
          </div>
        </div>

        <!-- 位置与尺寸 -->
        <div v-if="current.position" class="prop-group">
          <div class="prop-group-title" :class="{ collapsed: isGroupCollapsed('位置与尺寸') }" @click="toggleGroup('位置与尺寸')">
            <svg class="group-arrow" width="10" height="10" viewBox="0 0 10 10" fill="none" stroke="currentColor" stroke-width="1.5">
              <path v-if="isGroupCollapsed('位置与尺寸')" d="M3 2 L7 5 L3 8" stroke-linecap="round" stroke-linejoin="round"/>
              <path v-else d="M2 3 L5 7 L8 3" stroke-linecap="round" stroke-linejoin="round"/>
            </svg>
            <span class="group-name">位置与尺寸</span>
          </div>
          <div v-show="!isGroupCollapsed('位置与尺寸')" class="prop-group-body">
            <div class="prop-row">
              <label class="prop-label">X</label>
              <input type="number" :value="Math.round(current.position.x)" @input="store.updateNodePosition(current.id, Number(($event.target as HTMLInputElement).value), current.position!.y)" class="ve-input" />
            </div>
            <div class="prop-row">
              <label class="prop-label">Y</label>
              <input type="number" :value="Math.round(current.position.y)" @input="store.updateNodePosition(current.id, current.position!.x, Number(($event.target as HTMLInputElement).value))" class="ve-input" />
            </div>
            <div v-if="current.size" class="prop-row">
              <label class="prop-label">宽</label>
              <input type="number" :value="Math.round(current.size.width)" @input="store.updateNodeSize(current.id, Number(($event.target as HTMLInputElement).value), current.size!.height)" class="ve-input" />
            </div>
            <div v-if="current.size" class="prop-row">
              <label class="prop-label">高</label>
              <input type="number" :value="Math.round(current.size.height)" @input="store.updateNodeSize(current.id, current.size!.width, Number(($event.target as HTMLInputElement).value))" class="ve-input" />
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
  background: #0d1117;
  color: #c9d1d9;
}

.panel-empty {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  padding: 60px 20px;
  color: #6e7681;
  text-align: center;
  gap: 8px;
}

.empty-title {
  font-size: 14px;
  font-weight: 600;
  color: #8b949e;
}

.empty-desc {
  font-size: 12px;
}

.panel-header {
  padding: 12px 14px;
  border-bottom: 1px solid #21262d;
  display: flex;
  align-items: center;
  gap: 8px;
  font-size: 13px;
  background: #161b22;
}

.header-icon {
  font-size: 18px;
}

.header-title {
  font-weight: 600;
  color: #e5eaf3;
}

.header-id {
  margin-left: auto;
  font-size: 11px;
  color: #484f58;
  font-family: 'SF Mono', 'Consolas', monospace;
  background: #0d1117;
  padding: 2px 6px;
  border-radius: 4px;
}

.error-banner {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 8px 14px;
  background: rgba(245, 63, 63, 0.1);
  color: #f53f3f;
  font-size: 12px;
  border-bottom: 1px solid rgba(245, 63, 63, 0.15);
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
  gap: 8px;
  font-size: 11px;
  font-weight: 600;
  color: #8b949e;
  padding: 8px 14px;
  text-transform: uppercase;
  letter-spacing: 0.5px;
  cursor: pointer;
  user-select: none;
  background: #161b22;
  border-bottom: 1px solid #21262d;
  transition: background 0.15s;
}

.prop-group-title:hover {
  background: #1c2128;
  color: #c9d1d9;
}

.group-arrow {
  color: #6e7681;
  flex-shrink: 0;
}

.group-name {
  flex: 1;
}

.group-count {
  font-size: 10px;
  color: #8b949e;
  background: #0d1117;
  padding: 1px 6px;
  border-radius: 10px;
  border: 1px solid #21262d;
}

.prop-group-body {
  padding: 6px 0;
}

.prop-row {
  display: flex;
  align-items: flex-start;
  padding: 5px 14px;
  gap: 10px;
}

.prop-row.has-error .ve-input {
  border-color: #f53f3f;
  background: rgba(245, 63, 63, 0.05);
}

.prop-label {
  width: 56px;
  font-size: 12px;
  color: #8b949e;
  flex-shrink: 0;
  padding-top: 5px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.prop-control {
  flex: 1;
  min-width: 0;
}

/* 输入控件 */
.ve-input {
  width: 100%;
  padding: 5px 10px;
  border: 1px solid #30363d;
  border-radius: 6px;
  font-size: 12px;
  font-family: inherit;
  background: #161b22;
  color: #c9d1d9;
  transition: border-color 0.15s, box-shadow 0.15s;
}

.ve-input:focus {
  outline: none;
  border-color: #165DFF;
  box-shadow: 0 0 0 2px rgba(22, 93, 255, 0.15);
}

.ve-input::placeholder {
  color: #484f58;
}

.ve-textarea {
  resize: vertical;
  min-height: 60px;
}

.ve-code {
  font-family: 'SF Mono', 'Consolas', 'Monaco', monospace;
  font-size: 11px;
}

.ve-select {
  cursor: pointer;
  appearance: none;
  background-image: url("data:image/svg+xml,%3Csvg width='10' height='6' viewBox='0 0 10 6' fill='none' xmlns='http://www.w3.org/2000/svg'%3E%3Cpath d='M1 1L5 5L9 1' stroke='%238b949e' stroke-width='1.5' stroke-linecap='round' stroke-linejoin='round'/%3E%3C/svg%3E");
  background-repeat: no-repeat;
  background-position: right 10px center;
  padding-right: 28px;
}

/* Switch */
.ve-switch {
  display: flex;
  align-items: center;
  gap: 10px;
  cursor: pointer;
  padding-top: 2px;
}

.ve-switch input {
  display: none;
}

.switch-slider {
  width: 36px;
  height: 20px;
  background: #30363d;
  border-radius: 10px;
  position: relative;
  transition: background 0.2s;
  flex-shrink: 0;
}

.switch-slider::after {
  content: ';
  position: absolute;
  top: 2px;
  left: 2px;
  width: 16px;
  height: 16px;
  background: #8b949e;
  border-radius: 50%;
  transition: transform 0.2s, background 0.2s;
}

.ve-switch input:checked + .switch-slider {
  background: rgba(22, 93, 255, 0.3);
}

.ve-switch input:checked + .switch-slider::after {
  transform: translateX(16px);
  background: #165DFF;
}

.switch-label {
  font-size: 12px;
  color: #c9d1d9;
}

/* Color input */
.color-input {
  display: flex;
  gap: 6px;
}

.color-input input[type='color'] {
  width: 32px;
  height: 28px;
  padding: 0;
  border: 1px solid #30363d;
  border-radius: 6px;
  cursor: pointer;
  background: transparent;
  flex-shrink: 0;
}

/* Checkbox group */
.checkbox-group {
  display: flex;
  flex-direction: column;
  gap: 6px;
}

.ve-checkbox {
  display: flex;
  align-items: center;
  gap: 8px;
  font-size: 12px;
  cursor: pointer;
  color: #c9d1d9;
}

.ve-checkbox input[type='checkbox'] {
  width: 14px;
  height: 14px;
  accent-color: #165DFF;
  cursor: pointer;
}

/* Error */
.prop-error {
  margin-top: 4px;
  font-size: 11px;
  color: #f53f3f;
  line-height: 1.4;
}
</style>
