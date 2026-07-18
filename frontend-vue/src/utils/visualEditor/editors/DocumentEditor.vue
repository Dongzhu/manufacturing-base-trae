<script setup lang="ts">
/**
 * editors/DocumentEditor.vue
 *
 * Word-like 文档编辑器 - 重构版。
 *
 * 修复问题：
 * - 拖拽排序手柄现在可以真正拖放重新排序
 * - 选中效果更明显（蓝色边框+背景）
 * - 双击编辑文本正常工作
 * - 支持从组件库拖放插入
 * - 暗色主题统一
 */

import { computed, ref, type PropType } from 'vue'
import { store } from '../core/store'
import type { VisualNode } from '../core/types'
import { getTheme } from '../core/themes'
import { substituteVariables } from '../core/templates'

const props = defineProps({
  variables: {
    type: Object as PropType<Record<string, any>>,
    default: () => ({}),
  },
  themeId: {
    type: String,
    default: 'classic-blue',
  },
})

const doc = computed(() => store.doc)
const root = computed(() => (doc.value ? doc.value.nodes[doc.value.rootId] :null))
const selectedIds = computed(() => store.selectedIds)
const mode = computed(() => store.state.mode)
const isPreview = computed(() => mode.value === 'preview')
const theme = computed(() => getTheme(props.themeId))

function sub(text?: string): string {
  if (text == null) return ''
  return substituteVariables(String(text), props.variables)
}

function formatVarPreview(node: VisualNode): string {
  const token = `{{${node.props.field}}}`
  return sub(String(node.props.prefix ?? '') + token + String(node.props.suffix ?? ''))
}

const editingId = ref<string | null>(null)
const dragOverIndex = ref<number | null>(null)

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

function clearSelection() {
  if (!isPreview.value) store.clearSelection()
}

// 拖放排序
function onDragStart(event: DragEvent, nodeId: string) {
  if (event.dataTransfer) {
    event.dataTransfer.setData('application/x-ve-doc-node-id', nodeId)
    event.dataTransfer.effectAllowed = 'move'
  }
}

// 从组件库拖放插入
function onDropNew(event: DragEvent) {
  if (!root.value) return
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

type GalleryImage = { src: string; alt?: string }
type DataColumn = { key: string; label: string; align?: 'left' | 'center' | 'right'; width?: string }
type DataRow = Record<string, unknown>
type DataBlockItem = { label: string; value: string }

function parseJSON<T = any>(text: unknown, fallback: T): T {
  if (Array.isArray(text) || (text && typeof text === 'object')) return text as T
  try { return JSON.parse(String(text ?? '')) as T } catch { return fallback }
}

function galleryImages(text: unknown): GalleryImage[] {
  return parseJSON<GalleryImage[]>(text, [])
}

function dataColumns(text: unknown): DataColumn[] {
  return parseJSON<DataColumn[]>(text, [])
}

function dataRows(text: unknown): DataRow[] {
  return parseJSON<DataRow[]>(text, [])
}

function dataBlockItems(text: unknown): DataBlockItem[] {
  return parseJSON<DataBlockItem[]>(text, [])
}

const reportAccent = computed(() => theme.value.colors.primary)

// Chart
function chartSvg(node: VisualNode): string {
  const p = node.props || {}
  const labels: string[] = parseJSON(p.labels, [])
  const series: { name: string; data: number[]; color?: string }[] = parseJSON(p.series, [])
  const kind = p.kind || 'column'
  const height = Number(p.height || 260)
  const width = 720
const padding = { top: 30, right: 30, bottom: 40, left: 50 }
  const chartW = width - padding.left - padding.right
  const chartH = height - padding.top - padding.bottom
  const allValues = series.flatMap((s) => s.data)
  const maxV = Math.max(...allValues, 1)
  const minV = Math.min(...allValues, 0)
  let body = ''
  const palette = ['#1e40af', '#ea580c', '#16a34a', '#b91c1c', '#7c3aed', '#0891b2', '#f59e0b']
  if (kind === 'pie' || kind === 'donut') {
    const data = series[0]?.data || []
    const total = data.reduce((a, b) => a + b, 0) || 1
    const cx = width / 2, cy = height / 2, r = Math.min(chartW, chartH) / 2 - 10
    const innerR = kind === 'donut' ? r * 0.55 : 0
    let cumAngle = -Math.PI / 2
    data.forEach((v, i) => {
      const angle = (v / total) * Math.PI * 2
      const x1 = cx + r * Math.cos(cumAngle), y1 = cy + r * Math.sin(cumAngle)
      cumAngle += angle
      const x2 = cx + r * Math.cos(cumAngle), y2 = cy + r * Math.sin(cumAngle)
      const largeArc = angle > Math.PI ? 1 : 0
      const color = series[0]?.color || palette[i % palette.length]
      let d = `M ${cx} ${cy} L ${x1} ${y1} A ${r} ${r} 0 ${largeArc} 1 ${x2} ${y2} Z`
      if (innerR > 0) {
        const xi1 = cx + innerR * Math.cos(cumAngle - angle), yi1 = cy + innerR * Math.sin(cumAngle - angle)
        const xi2 = cx + innerR * Math.cos(cumAngle), yi2 = cy + innerR * Math.sin(cumAngle)
        d = `M ${x1} ${y1} A ${r} ${r} 0 ${largeArc} 1 ${x2} ${y2} L ${xi2} ${yi2} A ${innerR} ${innerR} 0 ${largeArc} 0 ${xi1} ${yi1} Z`
      }
      body += `<path d="${d}" fill="${color}" stroke="#fff" stroke-width="2" opacity="0.92"/>`
    })
  } else if (kind === 'line' || kind === 'area') {
    const step = chartW / Math.max(labels.length - 1, 1)
    body += `<line x1="${padding.left}" y1="${padding.top + chartH}" x2="${padding.left + chartW}" y2="${padding.top + chartH}" stroke="#c7d2fe"/>`
    for (let i = 1; i <= 4; i++) {
      const y = padding.top + chartH - (chartH / 4) * i
      body += `<line x1="${padding.left}" y1="${y}" x2="${padding.left + chartW}" y2="${y}" stroke="#e5e7eb" stroke-dasharray="2 3"/>`
    }
    labels.forEach((lb, i) => {
      const x = padding.left + step * i
      body += `<text x="${x}" y="${padding.top + chartH + 16}" text-anchor="middle" font-size="11" fill="#64748b">${lb}</text>`
    })
    series.forEach((s, si) => {
      const color = s.color || palette[si % palette.length]
      const pts = s.data.map((v, i) => {
        const x = padding.left + step * i
        const y = padding.top + chartH - ((v - minV) / (maxV - minV || 1)) * chartH
        return `${x},${y}`
      })
      if (kind === 'area') {
        const areaPath = `M ${padding.left} ${padding.top + chartH} L ` + pts.join(' L ') + ` L ${padding.left + chartW} ${padding.top + chartH} Z`
        body += `<path d="${areaPath}" fill="${color}" opacity="0.18"/>`
      }
      body += `<polyline points="${pts.join('')}" fill="none" stroke="${color}" stroke-width="3"/>`
      s.data.forEach((v, i) => {
        const x = padding.left + step * i
        const y = padding.top + chartH - ((v - minV) / (maxV - minV || 1)) * chartH
        body += `<circle cx="${x}" cy="${y}" r="4" fill="#fff" stroke="${color}" stroke-width="2"/>`
      })
    })
  } else if (kind === 'bar') {
    const hStep = chartH / Math.max(labels.length, 1)
    const barH = hStep * 0.55
    labels.forEach((lb, i) => {
      body += `<text x="${padding.left - 6}" y="${padding.top + hStep * i + hStep / 2 + 4}" text-anchor="end" font-size="11" fill="#475569">${lb}</text>`
    })
    series.forEach((s, si) => {
      const color = s.color || palette[si % palette.length]
      s.data.forEach((v, i) => {
        const barW = (v / maxV) * chartW
        const y = padding.top + hStep * i + (hStep - barH) / 2
        body += `<rect x="${padding.left}" y="${y}" width="${barW}" height="${barH}" fill="${color}" rx="4"/>`
        if (p.showValue) body += `<text x="${padding.left + barW + 6}" y="${y + barH / 2 + 4}" font-size="11" fill="#334155">${v}</text>`
      })
    })
  } else {
    const nGroups = labels.length
    const nSeries = series.length
    const groupW = chartW / nGroups
    const barW = Math.min(32, groupW * 0.8 / Math.max(nSeries, 1))
    body += `<line x1="${padding.left}" y1="${padding.top + chartH}" x2="${padding.left + chartW}" y2="${padding.top + chartH}" stroke="#c7d2fe"/>`
    for (let i = 1; i <= 4; i++) {
      const y = padding.top + chartH - (chartH / 4) * i
      body += `<line x1="${padding.left}" y1="${y}" x2="${padding.left + chartW}" y2="${y}" stroke="#e5e7eb" stroke-dasharray="2 3"/>`
    }
    labels.forEach((lb, i) => {
      const cx = padding.left + groupW * i + groupW / 2
      body += `<text x="${cx}" y="${padding.top + chartH + 16}" text-anchor="middle" font-size="11" fill="#475569">${lb}</text>`
      series.forEach((s, si) => {
        const color = s.color || palette[si % palette.length]
        const v = s.data[i] || 0
        const h = ((v - minV) / (maxV - minV || 1)) * chartH
        const x = cx - (nSeries * barW) / 2 + si * barW
        const y = padding.top + chartH - h
        body += `<rect x="${x}" y="${y}" width="${barW - 2}" height="${h}" fill="${color}" rx="3"/>`
      })
    })
  }
  return `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 ${width} ${height}">${body}</svg>`
}

function renderLoopItem(template: string, item: any, idx: number): string {
  if (!template) return ''
  return template
    .split('\u007B\u007Blabel\u007D\u007D').join(item.label || '')
    .split('\u007B\u007Bvalue\u007D\u007D').join(item.value || '')
    .split('\u007B\u007Bidx\u007D\u007D').join(String(idx + 1))
}
</script>

<template>
  <div class="doc-editor" @click="clearSelection">
    <div class="doc-page" v-if="root" @drop="onDropNew" @dragover="onDragOverNew">
      <!-- 拖放指示线 -->
      <div
        v-if="dragOverIndex !== null && dragOverIndex === 0"
        class="drop-indicator" style="top:0;"
      ></div>

      <template v-for="(node, index) in childrenOf(root.id)" :key="node.id">
        <!-- paragraph -->
        <p
          v-if="node.type === 'paragraph'"
class="doc-block paragraph" :class="{
            selected: selectedIds.includes(node.id),
            editing: editingId === node.id,
            'drag-over': dragOverIndex === index }" :style="{ textAlign: node.props.align }"
          @click="selectNode(node.id, $event)"
          @dblclick="startEdit(node.id, $event)"
        >
          <span
            v-if="!isPreview"
            class="block-handle"
            draggable="true"
            @dragstart="onDragStart($event, node.id)"
            title="拖拽排序"
          >⋮⋮</span>
          <span
            :contenteditable="!isPreview && editingId === node.id"
            @blur="commitEdit(node.id, $event)"
            @keydown.enter.exact.prevent="blurOnEnter($event)"
            :class="{ editable: editingId === node.id }"
          >{{ isPreview ? sub(node.props.text) : (node.props.text || (editingId === node.id ? '': '点击编辑段落...')) }}</span>
        </p>

        <!-- heading -->
        <component v-else-if="node.type === 'heading'" :is="'h' + (node.props.level || 2)"
          class="doc-block heading"
          :class="{
            selected: selectedIds.includes(node.id),
            editing: editingId === node.id,
            'drag-over': dragOverIndex === index }" :style="{ textAlign: node.props.align }"
          @click="selectNode(node.id, $event)"
          @dblclick="startEdit(node.id, $event)"
        >
          <span
            v-if="!isPreview"
            class="block-handle"
            draggable="true"
            @dragstart="onDragStart($event, node.id)"
            title="拖拽排序"
          >⋮⋮</span>
          <span
            :contenteditable="!isPreview && editingId === node.id"
            @blur="commitEdit(node.id, $event)"
            @keydown.enter.exact.prevent="blurOnEnter($event)"
            :class="{ editable: editingId === node.id }"
          >{{ isPreview ? sub(node.props.text) : (node.props.text || '标题...') }}</span>
        </component>

        <!-- list -->
        <ul
          v-else-if="node.type === 'list'"
class="doc-block list" :class="{
            ordered: node.props.ordered,
            selected: selectedIds.includes(node.id),
            'drag-over': dragOverIndex === index }" :style="{ listStyleType: node.props.ordered ? 'decimal' : 'disc' }"
          @click="selectNode(node.id, $event)"
        >
          <span
            v-if="!isPreview"
            class="block-handle"
            draggable="true"
            @dragstart="onDragStart($event, node.id)"
            title="拖拽排序"
          >⋮⋮</span>
          <li v-for="item in childrenOf(node.id)" :key="item.id">
            <span
              :contenteditable="!isPreview && editingId === item.id"
              @click.stop="selectNode(item.id, $event)"
              @dblclick.stop="startEdit(item.id, $event)"
              @blur="commitEdit(item.id, $event)"
              :class="{ editable: editingId === item.id, selected: selectedIds.includes(item.id) }"
            >{{ item.props.text || '...'}}</span>
          </li>
        </ul>

        <!-- quote -->
        <blockquote
          v-else-if="node.type === 'quote'"
class="doc-block quote" :class="{
            selected: selectedIds.includes(node.id),
            editing: editingId === node.id,
            'drag-over': dragOverIndex === index
          }"
          @click="selectNode(node.id, $event)"
          @dblclick="startEdit(node.id, $event)"
        >
          <span
            v-if="!isPreview"
            class="block-handle"
            draggable="true"
            @dragstart="onDragStart($event, node.id)"
            title="拖拽排序"
          >⋮⋮</span>
          <span
            :contenteditable="!isPreview && editingId === node.id" @blur="commitEdit(node.id, $event)" :class="{ editable: editingId === node.id }"
          >{{ isPreview ? sub(node.props.text) : (node.props.text || '引用...') }}</span>
          <cite v-if="node.props.cite">— {{ sub(node.props.cite) }}</cite>
        </blockquote>

        <!-- image -->
        <div
          v-else-if="node.type === 'image'"
class="doc-block image-block" :class="{
            selected: selectedIds.includes(node.id),
            'drag-over': dragOverIndex === index
          }"
          @click="selectNode(node.id, $event)"
        >
          <span
            v-if="!isPreview"
            class="block-handle"
            draggable="true"
            @dragstart="onDragStart($event, node.id)"
            title="拖拽排序"
          >⋮⋮</span>
          <img v-if="node.props.src" :src="node.props.src" :alt="node.props.alt" :style="{ width: node.props.width }" />
          <div v-else class="image-placeholder">
            <div class="placeholder-icon">🖼</div>
            <div>在右侧属性面板设置图片地址</div>
          </div>
        </div>

        <!-- table -->
        <table
          v-else-if="node.type === 'table'"
class="doc-block simple-table" :class="{
            selected: selectedIds.includes(node.id),
            bordered: node.props.bordered,
            'drag-over': dragOverIndex === index
          }"
          @click="selectNode(node.id, $event)"
        >
          <span
            v-if="!isPreview"
            class="block-handle"
            draggable="true"
            @dragstart="onDragStart($event, node.id)"
            title="拖拽排序"
          >⋮⋮</span>
          <tbody>
            <tr v-for="row in childrenOf(node.id)" :key="row.id">
              <td v-for="cell in childrenOf(row.id)" :key="cell.id">
                <span
                  :contenteditable="!isPreview && editingId === cell.id"
                  @click.stop="selectNode(cell.id, $event)"
                  @dblclick.stop="startEdit(cell.id, $event)"
                  @blur="commitEdit(cell.id, $event)"
                  :class="{ editable: editingId === cell.id }"
                >{{ cell.props.text || '...'}}</span>
              </td>
            </tr>
          </tbody>
        </table>

        <!-- divider -->
        <hr v-else-if="node.type === 'divider'" class="doc-block divider" />

        <!-- spacer -->
        <div v-else-if="node.type === 'spacer'" class="doc-block" :style="{ height: (node.props.height || 24) + 'px' }"></div>

        <!-- template variable -->
        <span
          v-else-if="node.type === 'templateVar'"
class="doc-block template-var" :class="{
            selected: selectedIds.includes(node.id),
            'drag-over': dragOverIndex === index
          }"
          @click="selectNode(node.id, $event)"
        >
          <span v-if="!isPreview" class="block-handle" draggable="true" @dragstart="onDragStart($event, node.id)">⋮⋮</span>
          <span v-if="!isPreview" class="var-prefix">{{ node.props.prefix }}</span>
          <code v-if="!isPreview" class="var-token" v-text="'{{' + node.props.field + '}}'"></code>
          <span v-if="!isPreview" class="var-suffix">{{ node.props.suffix }}</span>
          <span v-else>{{ formatVarPreview(node) }}</span>
        </span>

        <!-- code block -->
        <pre
          v-else-if="node.type === 'codeBlock'"
class="doc-block code-block" :class="{
            selected: selectedIds.includes(node.id),
            'drag-over': dragOverIndex === index
          }"
          @click="selectNode(node.id, $event)"
        >
          <span
            v-if="!isPreview"
            class="block-handle"
            draggable="true"
            @dragstart="onDragStart($event, node.id)"
            title="拖拽排序"
          >⋮⋮</span>
          <code>{{ node.props.code || '代码内容...'}}</code>
        </pre>

        <!-- callout -->
        <div
          v-else-if="node.type === 'callout'"
class="doc-block callout" :class="[
            'callout-' + (node.props.variant || 'info'),
            {
              selected: selectedIds.includes(node.id),
              editing: editingId === node.id,
              'drag-over': dragOverIndex === index
            }
          ]"
          @click="selectNode(node.id, $event)"
          @dblclick="startEdit(node.id, $event)"
        >
          <span
            v-if="!isPreview"
            class="block-handle"
            draggable="true"
            @dragstart="onDragStart($event, node.id)"
            title="拖拽排序"
          >⋮⋮</span>
          <span class="callout-icon">{{ node.props.icon || '💡'}}</span>
          <span
            :contenteditable="!isPreview && editingId === node.id" @blur="commitEdit(node.id, $event)" :class="{ editable: editingId === node.id }"
          >{{ isPreview ? sub(node.props.text) : (node.props.text || '提示内容...') }}</span>
        </div>

        <!-- badge -->
        <span
          v-else-if="node.type === 'badge'"
class="doc-block badge" :class="[
            'badge-' + (node.props.variant || 'default'),
            {
              selected: selectedIds.includes(node.id),
              editing: editingId === node.id,
              'drag-over': dragOverIndex === index
            }
          ]"
          @click="selectNode(node.id, $event)"
          @dblclick="startEdit(node.id, $event)"
        >
          <span
            :contenteditable="!isPreview && editingId === node.id" @blur="commitEdit(node.id, $event)" :class="{ editable: editingId === node.id }"
          >{{ node.props.text || '徽章'}}</span>
        </span>

        <!-- page break -->
        <div
          v-else-if="node.type === 'pageBreak'"
class="doc-block page-break" :class="{ selected: selectedIds.includes(node.id), 'drag-over': dragOverIndex === index }"
          @click="selectNode(node.id, $event)"
        >
          <div class="page-break-line">📄 分页符</div>
        </div>

        <!-- link -->
        <a
          v-else-if="node.type === 'link'"
class="doc-block doc-link" :class="{ selected: selectedIds.includes(node.id), 'drag-over': dragOverIndex === index }"
          :href="node.props.href"
          @click.prevent="selectNode(node.id, $event)"
          @dblclick="startEdit(node.id, $event)"
        >
          <span
            :contenteditable="!isPreview && editingId === node.id" @blur="commitEdit(node.id, $event)" :class="{ editable: editingId === node.id }"
          >{{ node.props.text || '链接'}}</span>
        </a>

        <!-- image gallery -->
        <div
          v-else-if="node.type === 'imageGallery'"
class="doc-block image-gallery" :class="{ selected: selectedIds.includes(node.id), 'drag-over': dragOverIndex === index }"
          :style="{ gridTemplateColumns: `repeat(${node.props.columns || 3}, 1fr)` }"
          @click="selectNode(node.id, $event)"
        >
          <template v-for="(img, i) in galleryImages(node.props.images)" :key="i">
            <img v-if="img.src" :src="img.src" :alt="img.alt || ''" />
          </template>
          <div v-if="!galleryImages(node.props.images).length" class="image-placeholder">
            <div class="placeholder-icon">🖼</div>
            <div>请在右侧属性面板配置 images（JSON 数组）</div>
          </div>
        </div>

        <!-- report header -->
        <div
          v-else-if="node.type === 'reportHeader'"
class="doc-block report-header" :class="{ selected: selectedIds.includes(node.id), 'drag-over': dragOverIndex === index }"
          :style="{ background: node.props.bgColor || theme.colors.primary + '12' }"
          @click="selectNode(node.id, $event)"
        >
          <div class="rh-main">
            <div class="rh-title">{{ sub(node.props.title || '报告标题') }}</div>
            <div class="rh-subtitle">{{ sub(node.props.subtitle) }}</div>
            <div class="rh-company">{{ sub(node.props.company) }}</div>
          </div>
          <div class="rh-right">
            <img v-if="node.props.logoUrl" :src="node.props.logoUrl" class="rh-logo" />
            <div class="rh-date">{{ sub(node.props.date) }}</div>
          </div>
        </div>

        <!-- report footer -->
        <div
          v-else-if="node.type === 'reportFooter'"
class="doc-block report-footer" :class="{ selected: selectedIds.includes(node.id), 'drag-over': dragOverIndex === index }"
          @click="selectNode(node.id, $event)"
        >
          <span>{{ sub(node.props.text) }}</span>
          <span v-if="node.props.showPageNumber" class="report-footer-page">第 X 页 / 共 Y 页</span>
        </div>

        <!-- data table -->
        <div
          v-else-if="node.type === 'dataTable'"
class="doc-block data-table" :class="{
            selected: selectedIds.includes(node.id),
            bordered: node.props.bordered !== false,
            compact: node.props.compact,
            striped: node.props.striped !== false,
            'drag-over': dragOverIndex === index
          }"
          @click="selectNode(node.id, $event)"
        >
          <div class="dt-caption">{{ sub(node.props.caption) }}</div>
          <table>
            <thead>
              <tr>
                <th v-for="col in dataColumns(node.props.columns)" :key="col.key"
                  :style="{ textAlign: col.align === 'right' ? 'right' :col.align === 'center' ? 'center' : 'left', width: col.width }"
                  :class="{ hl: node.props.highlightColumn === col.key }"
                >{{ col.label }}</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="(row, i) in dataRows(node.props.rows)" :key="i">
                <td v-for="col in dataColumns(node.props.columns)" :key="col.key"
                  :style="{ textAlign: col.align === 'right' ? 'right' :col.align === 'center' ? 'center' : 'left' }"
                  :class="{ hl: node.props.highlightColumn === col.key }"
                >{{ row[col.key] }}</td>
              </tr>
            </tbody>
          </table>
        </div>

        <!-- metrics card -->
        <div
          v-else-if="node.type === 'metricsCard'"
class="doc-block metrics-card" :class="{
            selected: selectedIds.includes(node.id),
            hero: node.props.layout === 'hero',
            compact: node.props.layout === 'compact',
            'drag-over': dragOverIndex === index }" :style="{ ['--accent' as any]: node.props.accent || reportAccent }"
          @click="selectNode(node.id, $event)"
        >
          <div class="mc-icon">{{ node.props.icon || '📊'}}</div>
          <div class="mc-body">
            <div class="mc-label">{{ sub(node.props.label) }}</div>
            <div class="mc-value">{{ sub(node.props.value) }}</div>
            <div class="mc-delta">{{ sub(node.props.delta) }} {{ sub(node.props.unit) }}</div>
          </div>
        </div>

        <!-- chart -->
        <div
          v-else-if="node.type === 'chart'"
class="doc-block chart-block" :class="{ selected: selectedIds.includes(node.id), 'drag-over': dragOverIndex === index }"
          @click="selectNode(node.id, $event)"
        >
          <div class="chart-title">{{ sub(node.props.title) }}</div>
          <div class="chart-svg" v-html="chartSvg(node)"></div>
          <div class="chart-hint">提示：在右侧属性面板修改 labels / series（JSON 数组）以自定义数据</div>
        </div>

        <!-- toc -->
        <div
          v-else-if="node.type === 'toc'"
class="doc-block toc" :class="{ selected: selectedIds.includes(node.id), 'drag-over': dragOverIndex === index }"
          @click="selectNode(node.id, $event)"
        >
          <div class="toc-title">{{ sub(node.props.title || '目录') }}</div>
          <div class="toc-hint">（目录将在导出 Word / PDF 时由标题自动生成）</div>
        </div>

        <!-- watermark -->
        <div
          v-else-if="node.type === 'watermark'"
class="doc-block watermark-tag" :class="{ selected: selectedIds.includes(node.id), 'drag-over': dragOverIndex === index }"
          @click="selectNode(node.id, $event)"
        >
          <div class="wm-info">🫧 水印：<span class="wm-text">{{ sub(node.props.text || '机密') }}</span>（透明度 {{ node.props.opacity }} / 旋转 {{ node.props.rotate }}°）</div>
          <div class="wm-preview" :style="{ color: node.props.color, opacity: Math.min(1, (node.props.opacity || 0.1) * 5), transform: `rotate(${node.props.rotate || -30}deg)` }">{{ sub(node.props.text) }}</div>
        </div>

        <!-- page number -->
        <div
          v-else-if="node.type === 'pageNumber'"
class="doc-block page-number" :class="{ selected: selectedIds.includes(node.id), 'drag-over': dragOverIndex === index }"
          :style="{ textAlign: node.props.align || 'center' }"
          @click="selectNode(node.id, $event)"
        >
          {{ node.props.format === 'chinese' ? '第 X 页 / 共 Y 页':node.props.format === 'english' ? 'Page X / Y' : 'X / Y' }}
        </div>

        <!-- data block -->
        <div
          v-else-if="node.type === 'dataBlock'"
class="doc-block data-block" :class="{ selected: selectedIds.includes(node.id), 'drag-over': dragOverIndex === index }"
          :style="{ ['--accent' as any]: node.props.accent || reportAccent }"
          @click="selectNode(node.id, $event)"
        >
          <div v-if="node.props.title" class="db-title">
            <span class="db-icon">{{ node.props.icon }}</span>
            <span>{{ sub(node.props.title) }}</span>
          </div>
          <div class="db-grid" :class="'db-' + (node.props.layout || 'row')">
            <div v-for="(it, i) in dataBlockItems(node.props.items)" :key="i" class="db-item">
              <div class="db-item-label">{{ sub(it.label) }}</div>
              <div class="db-item-value">{{ sub(it.value) }}</div>
            </div>
          </div>
        </div>

        <!-- signature -->
        <div
          v-else-if="node.type === 'signature'"
class="doc-block signature" :class="{ selected: selectedIds.includes(node.id), 'drag-over': dragOverIndex === index }"
          @click="selectNode(node.id, $event)"
        >
          <div class="sig-role">{{ sub(node.props.role) }}</div>
          <div class="sig-line" v-if="node.props.showLine !== false">{{ sub(node.props.name) }}</div>
          <div class="sig-date">{{ sub(node.props.date) }}</div>
        </div>

        <!-- section header -->
        <div
          v-else-if="node.type === 'sectionHeader'"
class="doc-block section-header" :class="[
            'sh-' + (node.props.layout || 'standard'),
            {
              selected: selectedIds.includes(node.id),
              'drag-over': dragOverIndex === index
            }
          ]"
          :style="{ ['--accent' as any]: node.props.accent || reportAccent }"
          @click="selectNode(node.id, $event)"
        >
          <div class="sh-number" v-if="node.props.number">{{ sub(node.props.number) }}</div>
          <div class="sh-main">
            <div class="sh-title">{{ sub(node.props.title) }}</div>
            <div class="sh-subtitle">{{ sub(node.props.subtitle) }}</div>
          </div>
        </div>

        <!-- quote block -->
        <div
          v-else-if="node.type === 'quoteBlock'"
class="doc-block quote-block" :class="[
            'qb-' + (node.props.size || 'large'),
            {
              selected: selectedIds.includes(node.id),
              editing: editingId === node.id,
              'drag-over': dragOverIndex === index
            }
          ]"
          :style="{ ['--accent' as any]: node.props.accent || reportAccent }"
          @click="selectNode(node.id, $event)"
          @dblclick="startEdit(node.id, $event)"
        >
          <span
            :contenteditable="!isPreview && editingId === node.id" @blur="commitEdit(node.id, $event)" :class="{ editable: editingId === node.id }"
          >{{ isPreview ? sub(node.props.text) : (node.props.text || '核心结论...') }}</span>
          <div v-if="node.props.author" class="qb-author">— {{ sub(node.props.author) }}</div>
        </div>

        <!-- variable loop -->
        <div
          v-else-if="node.type === 'variableLoop'"
class="doc-block variable-loop" :class="{ selected: selectedIds.includes(node.id), 'drag-over': dragOverIndex === index }"
          @click="selectNode(node.id, $event)"
        >
          <div class="vl-title">{{ node.props.title }} <span class="vl-var">{{'{' + node.props.variable + '}'}}</span></div>
          <ul>
            <li v-for="(it, i) in parseJSON(node.props.sampleItems, [])" :key="i"
              v-html="renderLoopItem(node.props.itemTemplate || '', it, i)"
            ></li>
          </ul>
        </div>

        <!-- 拖放指示线 -->
        <div
          v-if="dragOverIndex !== null && dragOverIndex === index + 1"
          class="drop-indicator"
        ></div>
      </template>

      <div v-if="!childrenOf(root.id).length" class="ve-empty doc-empty">
        <div class="empty-icon">📄</div>
        <div class="empty-title">空白文档</div>
        <div class="empty-hint">从左侧组件库添加内容或从"模板库"选择模板</div>
      </div>
    </div>
  </div>
</template>

<style scoped>
.doc-editor {
  height: 100%;
  overflow: auto;
  background: #0d1117;
  padding: 24px 12px;
}

.doc-page {
  max-width: 820px;
  min-height: 1100px;
  margin: 0 auto;
  background: #161b22;
  padding: 60px 72px;
  box-shadow: 0 2px 18px rgba(0, 0, 0, 0.4);
  border-radius: 6px;
  font-family: 'PingFang SC', 'Microsoft YaHei', 'Noto Sans SC', system-ui, sans-serif;
  color: #e5eaf3;
  line-height: 1.7;
  position: relative;
  border: 1px solid #30363d;
}

.doc-block {
  position: relative;
  margin: 10px 0;
  border-radius: 4px;
  outline: 2px solid transparent;
  transition: all 0.15s;
  padding: 4px 0;
}

.doc-block:hover {
  outline-color: #2a323d;
}

.doc-block.selected {
  outline: 2px solid #165DFF !important;
  outline-offset: 2px;
  background: rgba(22, 93, 255, 0.08);
}

.doc-block.drag-over {
  background: rgba(22, 93, 255, 0.04);
}

.block-handle {
  position: absolute;
  left: -28px;
  top: 50%;
  transform: translateY(-50%);
  cursor: grab;
  color: #6b7785;
  font-size: 12px;
  user-select: none;
  opacity: 0;
  padding: 4px;
  border-radius: 3px;
  transition: opacity 0.15s;
}

.doc-block:hover .block-handle {
  opacity: 0.6;
}

.doc-block:hover .block-handle:hover {
  opacity: 1;
  background: #1f2630;
}

.block-handle:active {
  cursor: grabbing;
}

.drop-indicator {
  height: 3px;
  background: #165DFF;
  border-radius: 2px;
  margin: 2px 0;
  position: relative;
}

.editable {
  outline: none;
  display: inline-block;
  min-width: 4px;
  cursor: text;
}

.editable:focus {
  background: rgba(22, 93, 255, 0.12);
}

/* paragraph / heading */
.paragraph { font-size: 14px; color: #e5eaf3; min-height: 1.7em; }
.heading { font-weight: 700; color: #e5eaf3; margin: 18px 0 6px; line-height: 1.3; }
h1 { font-size: 26px; }
h2 { font-size: 22px; }
h3 { font-size: 18px; }
h4 { font-size: 16px; }

.list { padding-left: 24px; line-height: 1.9; color: #e5eaf3; }
.list li { color: #e5eaf3; }

.quote {
  border-left: 4px solid #6b7785;
  padding: 8px 16px;
  background: #1f2630;
  color: #a8b3c5;
  font-style: italic;
  border-radius: 4px;
}
.quote cite { display: block; font-size: 12px; color: #6b7785; margin-top: 6px; }

.image-block { text-align: center; background: #1f2630; padding: 8px; border-radius: 6px; }
.image-block img { max-width: 100%; display: inline-block; }
.image-placeholder {
  padding: 36px;
  border: 1px dashed #30363d;
  border-radius: 4px;
  color: #6b7785;
  font-size: 12px;
  text-align: center;
}
.placeholder-icon { font-size: 32px; margin-bottom: 8px; }

.simple-table { width: 100%; border-collapse: collapse; }
.simple-table.bordered td { border: 1px solid #30363d; padding: 8px 12px; font-size: 13px; color: #e5eaf3; }
.simple-table td { padding: 6px 8px; font-size: 13px; color: #e5eaf3; }

.divider { border: none; border-top: 1px solid #30363d; margin: 16px 0; }

.code-block {
  background: #0d1117;
  color: #e2e8f0;
  padding: 12px 14px;
  border-radius: 6px;
  font-family: 'JetBrains Mono', Consolas, monospace;
  font-size: 12.5px;
  white-space: pre-wrap;
  border: 1px solid #30363d;
}
.code-block code { font-family: inherit; }

.callout {
  display: flex;
  gap: 10px;
  padding: 12px 16px;
  border-left: 4px solid #165DFF;
  background: rgba(22, 93, 255, 0.08);
  border-radius: 6px;
}
.callout-info { border-color: #0ea5e9; background: rgba(14, 165, 233, 0.08); color: #7dd3fc; }
.callout-success { border-color: #16a34a; background: rgba(22, 163, 74, 0.08); color: #86efac; }
.callout-warning { border-color: #f59e0b; background: rgba(245, 158, 11, 0.08); color: #fcd34d; }
.callout-error { border-color: #dc2626; background: rgba(220, 38, 38, 0.08); color: #fca5a5; }
.callout-icon { font-size: 18px; flex-shrink: 0; }

.badge {
  display: inline-block;
  padding: 3px 12px;
  border-radius: 999px;
  font-size: 12px;
  font-weight: 500;
}
.badge-default { background: #1f2630; color: #a8b3c5; }
.badge-primary { background: #165DFF; color: #fff; }
.badge-success { background: #00B42A; color: #fff; }
.badge-warning { background: #FF9A2E; color: #fff; }
.badge-error ? { background: #F53F3F; color: #fff; }

.page-break {
  padding: 12px 0;
  border-top: 2px dashed #30363d;
  border-bottom: 2px dashed #30363d;
  color: #6b7785;
  text-align: center;
  font-size: 12px;
  margin: 18px 0;
}

.doc-link { color: #4080FF; text-decoration: underline; cursor: pointer; }

.image-gallery {
  display: grid;
  gap: 8px;
  background: #1f2630;
  padding: 8px;
  border-radius: 6px;
}
.image-gallery img { width: 100%; border-radius: 4px; }

.template-var {
  display: inline-flex;
  align-items: center;
  gap: 2px;
  padding: 3px 8px;
  background: rgba(0, 180, 42, 0.1);
  border: 1px dashed #00B42A;
  border-radius: 4px;
  font-size: 12px;
  color: #86efac;
}
.var-token { background: rgba(0, 180, 42, 0.2); padding: 1px 6px; border-radius: 3px; font-family: 'JetBrains Mono', monospace; font-weight: 600; }

/* report header */
.report-header {
  display: flex;
  justify-content: space-between;
  align-items: flex-start;
  padding: 20px 0 16px;
  border-bottom: 3px solid var(--accent, #165DFF);
  margin-bottom: 20px;
}
.rh-title { font-size: 26px; font-weight: 700; color: #e5eaf3; }
.rh-subtitle { font-size: 14px; color: #a8b3c5; margin-top: 4px; }
.rh-company { font-size: 13px; color: #6b7785; margin-top: 12px; }
.rh-right { text-align: right; }
.rh-logo { max-width: 140px; max-height: 60px; }
.rh-date { color: #a8b3c5; font-size: 12px; margin-top: 10px; }

/* report footer */
.report-footer {
  margin-top: 24px;
  padding-top: 12px;
  border-top: 1px solid #30363d;
  color: #6b7785;
  font-size: 12px;
  text-align: center;
  display: flex;
  justify-content: center;
  gap: 16px;
}

/* data table */
.data-table { border: 1px solid #30363d; border-radius: 6px; overflow: hidden; background: #161b22; }
.data-table .dt-caption { padding: 8px 12px; font-weight: 600; background: #1f2630; border-bottom: 1px solid #30363d; font-size: 13px; color: #e5eaf3; }
.data-table table { width: 100%; border-collapse: collapse; font-size: 13px; }
.data-table th {
  background: #1f2630;
  color: #e5eaf3;
  text-align: left;
  padding: 8px 12px;
  font-weight: 600;
  border-bottom: 1px solid #30363d;
}
.data-table td { padding: 6px 12px; border-bottom: 1px solid #21262d; color: #a8b3c5; }
.data-table.striped tbody tr:nth-child(even) { background: #1f2630; }
.data-table td.hl, .data-table th.hl { color: var(--accent, #165DFF); font-weight: 600; background: rgba(22, 93, 255, 0.05); }
.data-table.compact td, .data-table.compact th { padding: 4px 8px; font-size: 12px; }

/* metrics card */
.metrics-card {
  display: flex;
  align-items: center;
  gap: 14px;
  padding: 14px 18px;
  background: #161b22;
  border: 1px solid #30363d;
  border-left: 4px solid var(--accent, #165DFF);
  border-radius: 8px;
}
.metrics-card.hero {
  flex-direction: column;
  text-align: center;
  padding: 24px;
  border: 1px solid #30363d;
  border-top: 6px solid var(--accent, #165DFF);
}
.metrics-card.compact { padding: 10px 14px; }
.mc-icon {
  width: 40px;
  height: 40px;
  border-radius: 8px;
  background: rgba(22, 93, 255, 0.15);
  color: var(--accent, #165DFF);
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 22px;
}
.mc-body { flex: 1; }
.metrics-card.hero .mc-body { width: 100%; }
.mc-label { font-size: 12px; color: #6b7785; }
.mc-value { font-size: 24px; font-weight: 700; color: var(--accent, #165DFF); line-height: 1.2; }
.metrics-card.hero .mc-value { font-size: 34px; margin-top: 6px; }
.mc-delta { font-size: 12px; color: #a8b3c5; margin-top: 2px; }

/* chart */
.chart-block {
  padding: 12px;
  background: #161b22;
  border: 1px solid #30363d;
  border-radius: 8px;
}
.chart-title { font-weight: 600; color: #e5eaf3; margin-bottom: 6px; font-size: 14px; }
.chart-svg svg { width: 100%; height: auto; display: block; }
.chart-hint { font-size: 11px; color: #6b7785; margin-top: 6px; text-align: center; }

/* toc */
.toc {
  padding: 16px 20px;
  background: #1f2630;
  border: 1px dashed #30363d;
  border-radius: 6px;
  margin: 16px 0;
}
.toc-title { font-weight: 700; color: #e5eaf3; font-size: 16px; }
.toc-hint { font-size: 12px; color: #6b7785; margin-top: 4px; }

/* watermark */
.watermark-tag {
  padding: 12px 16px;
  border: 1px dashed #30363d;
  border-radius: 6px;
  background: #1f2630;
  display: flex;
  justify-content: space-between;
  align-items: center;
}
.wm-info { font-size: 12px; color: #a8b3c5; }
.wm-text { font-weight: 700; color: #e5eaf3; }
.wm-preview { font-size: 32px; font-weight: 700; letter-spacing: 4px; }

/* page number */
.page-number { color: #6b7785; font-size: 12px; padding: 6px; }

/* data block */
.data-block {
  padding: 14px;
  background: #161b22;
  border: 1px solid #30363d;
  border-radius: 8px;
}
.db-title {
  display: flex;
  align-items: center;
  gap: 6px;
  margin-bottom: 10px;
  font-weight: 600;
  color: #e5eaf3;
}
.db-icon { font-size: 16px; color: var(--accent, #165DFF); }
.db-grid.db-row { display: flex; flex-wrap: wrap; gap: 8px; }
.db-grid.db-row .db-item { flex: 1 1 180px; }
.db-grid.db-column { display: flex; flex-direction: column; gap: 6px; }
.db-grid.db-grid { display: grid; grid-template-columns: repeat(2, 1fr); gap: 8px; }
.db-item {
  padding: 10px 14px;
  background: #1f2630;
  border-radius: 6px;
  border-left: 3px solid var(--accent, #165DFF);
}
.db-item-label { font-size: 11px; color: #6b7785; }
.db-item-value { font-size: 18px; font-weight: 600; color: var(--accent, #165DFF); margin-top: 2px; }

/* signature */
.signature {
  display: inline-block;
  margin: 16px 48px 16px 0;
  min-width: 200px;
  vertical-align: top;
}
.sig-role { color: #a8b3c5; font-size: 12px; }
.sig-line {
  margin-top: 36px;
  border-bottom: 1px solid #6b7785;
  padding-bottom: 4px;
  color: #e5eaf3;
  font-size: 13px;
  min-height: 24px;
}
.sig-date { color: #6b7785; font-size: 11px; margin-top: 4px; }

/* section header */
.section-header {
  display: flex;
  align-items: flex-start;
  gap: 14px;
  margin: 22px 0 10px;
  padding-bottom: 8px;
}
.section-header.sh-sidebar {
  border: none;
  border-left: 6px solid var(--accent, #165DFF);
  padding-left: 16px;
  padding-bottom: 0;
}
.section-header.sh-underline {
  border-bottom: 3px solid var(--accent, #165DFF);
}
.sh-number {
  min-width: 48px;
  height: 48px;
  background: var(--accent, #165DFF);
  color: #fff;
  display: flex;
  align-items: center;
  justify-content: center;
  border-radius: 10px;
  font-size: 18px;
  font-weight: 700;
}
.sh-main { flex: 1; }
.sh-title { font-size: 22px; font-weight: 700; color: var(--accent, #165DFF); }
.sh-subtitle { color: #6b7785; font-size: 12px; margin-top: 4px; }

/* quote block */
.quote-block {
  padding: 16px 22px;
  border-left: 6px solid var(--accent, #165DFF);
  background: rgba(22, 93, 255, 0.06);
  border-radius: 6px;
  color: #a8b3c5;
}
.quote-block.qb-normal { font-size: 14px; }
.quote-block.qb-large { font-size: 18px; font-weight: 600; }
.quote-block.qb-xlarge { font-size: 22px; font-weight: 700; }
.qb-author { margin-top: 8px; color: #6b7785; font-size: 12px; font-weight: 400; }

/* variable loop */
.variable-loop {
  padding: 10px 14px;
  background: rgba(245, 158, 11, 0.08);
  border: 1px dashed #FF9A2E;
  border-radius: 6px;
}
.vl-title { font-size: 13px; color: #fcd34d; font-weight: 600; }
.vl-var { font-family: monospace; background: rgba(245, 158, 11, 0.2); padding: 1px 4px; border-radius: 3px; font-size: 11px; }
.variable-loop ul { margin: 6px 0 0; padding-left: 20px; line-height: 1.9; color: #fcd34d; font-size: 13px; }

.doc-empty {
  text-align: center;
  padding: 60px 0;
}

.empty-icon { font-size: 48px; margin-bottom: 12px; opacity: 0.5; }
.empty-title { font-size: 16px; font-weight: 600; color: #a8b3c5; margin-bottom: 4px; }
.empty-hint { font-size: 12px; color: #6b7785; }
</style>
