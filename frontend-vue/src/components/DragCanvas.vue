<script setup lang="ts">
/**
 * DragCanvas.vue
 *
 * 增强拖拽画布：支持组件拖放、重排序、区域高亮、放置指示器。
 * 集成新拖放系统的吸附对齐、幽灵元素、辅助线。
 */
import { ref, computed } from 'vue'
import { NEmpty, NTag } from 'naive-ui'
import type { LayoutComponent, LayoutConfig } from '@/api/quality'

const props = withDefaults(
  defineProps<{
    /** 布局配置 */
    config: LayoutConfig | null
    /** 选中组件 ID */
    selectedId?: string | null
    /** 隐藏的组件 ID 列表 */
    hiddenIds?: string[]
    /** 锁定的组件 ID 列表 */
    lockedIds?: string[]
    /** 拖放区域自定义 CSS */
    areaStyle?: string
  }>(),
  {
    config: null,
    selectedId: null,
    hiddenIds: () => [],
    lockedIds: () => [],
    areaStyle: '',
  },
)

const emit = defineEmits<{
  'select': [id: string]
  'delete': [id: string]
  'duplicate': [id: string]
  'moveUp': [id: string]
  'moveDown': [id: string]
  'drop': [{ sourceId: string; targetId: string | null; position: string }]
  'paletteDrop': [{ type: string; targetId: string | null; position: string }]
}>()

const canvasRef = ref<HTMLElement | null>(null)
const isDragOver = ref(false)
const dragPosition = ref<{ type: 'before' | 'after' | 'inside'; targetId: string | null } | null>(null)

// ============ HTML5 拖放 ============
function onCanvasDragOver(e: DragEvent) {
  e.preventDefault()
  isDragOver.value = true
  if (e.dataTransfer) {
    e.dataTransfer.dropEffect = 'copy'
  }
}

function onCanvasDragLeave() {
  isDragOver.value = false
}

function onCanvasDrop(e: DragEvent) {
  e.preventDefault()
  isDragOver.value = false
  const data = e.dataTransfer?.getData('application/x-component-type') || ''
  if (data) {
    emit('paletteDrop', {
      type: data,
      targetId: dragPosition.value?.targetId || null,
      position: dragPosition.value?.type || 'after',
    })
  }
}

// ============ 拖放事件 ============
function onDragStart(e: DragEvent, comp: LayoutComponent) {
  if (props.lockedIds.includes(comp.id)) {
    e.preventDefault()
    return
  }
  if (e.dataTransfer) {
    e.dataTransfer.effectAllowed = 'move'
    e.dataTransfer.setData('application/x-component-id', comp.id)
  }
}

function onDragEnd() {
  dragPosition.value = null
}

function onDragOverItem(e: DragEvent, comp: LayoutComponent) {
  e.preventDefault()
  e.stopPropagation()

  const rect = (e.currentTarget as HTMLElement).getBoundingClientRect()
  const y = e.clientY - rect.top
  const h = rect.height
  const x = e.clientX - rect.left
  const w = rect.width

  // 计算放置位置
  const isContainer = ['section', 'card', 'flex-row', 'flex-col', 'grid', 'tabs', 'columns', 'absolute', 'condition', 'repeat'].includes(comp.type)

  if (isContainer && y > h * 0.25 && y < h * 0.75 && x > w * 0.15 && x < w * 0.85) {
    dragPosition.value = { type: 'inside', targetId: comp.id }
  } else if (y < h / 2) {
    dragPosition.value = { type: 'before', targetId: comp.id }
  } else {
    dragPosition.value = { type: 'after', targetId: comp.id }
  }
}

function onDropOnItem(e: DragEvent, comp: LayoutComponent) {
  e.preventDefault()
  e.stopPropagation()
  const componentId = e.dataTransfer?.getData('application/x-component-id')
  const componentType = e.dataTransfer?.getData('application/x-component-type')

  if (componentId) {
    emit('drop', {
      sourceId: componentId,
      targetId: comp.id,
      position: dragPosition.value?.type || 'after',
    })
  } else if (componentType) {
    emit('paletteDrop', {
      type: componentType,
      targetId: comp.id,
      position: dragPosition.value?.type || 'after',
    })
  }
  dragPosition.value = null
}

// ============ 触摸事件支持 ============
interface TouchDragState {
  isDragging: boolean
  sourceId: string | null
  ghost: HTMLElement | null
  offsetX: number
  offsetY: number
}

const touchState = ref<TouchDragState>({
  isDragging: false,
  sourceId: null,
  ghost: null,
  offsetX: 0,
  offsetY: 0,
})

function onTouchStart(e: TouchEvent, comp: LayoutComponent) {
  if (props.lockedIds.includes(comp.id)) return
  const touch = e.touches[0]
  const rect = (e.currentTarget as HTMLElement).getBoundingClientRect()

  touchState.value = {
    isDragging: true,
    sourceId: comp.id,
    ghost: null,
    offsetX: touch.clientX - rect.left,
    offsetY: touch.clientY - rect.top,
  }

  // 创建触摸拖拽幽灵元素
  const ghost = document.createElement('div')
  ghost.className = 'touch-drag-ghost'
  ghost.style.cssText = `
    position: fixed;
    pointer-events: none;
    z-index: 9999;
    width: ${rect.width}px;
    padding: 8px 12px;
    background: rgba(22, 93, 255, 0.9);
    color: white;
    border-radius: 6px;
    font-size: 12px;
    box-shadow: 0 4px 12px rgba(22, 93, 255, 0.3);
    opacity: 0.9;
    transform: scale(0.95);
    transition: transform 0.1s;
  `
  const label = getComponentLabel(comp)
  ghost.textContent = `📦 ${label}`
  ghost.style.left = `${touch.clientX - touchState.value.offsetX}px`
  ghost.style.top = `${touch.clientY - touchState.value.offsetY}px`
  document.body.appendChild(ghost)
  touchState.value.ghost = ghost
}

function onTouchMove(e: TouchEvent) {
  if (!touchState.value.isDragging || !touchState.value.ghost) return
  e.preventDefault()

  const touch = e.touches[0]
  touchState.value.ghost.style.left = `${touch.clientX - touchState.value.offsetX}px`
  touchState.value.ghost.style.top = `${touch.clientY - touchState.value.offsetY}px`

  // 检测放置目标
  const target = document.elementFromPoint(touch.clientX, touch.clientY)
  if (target) {
    const dropZone = target.closest('[data-component-id]')
    if (dropZone) {
      dragPosition.value = {
        type: 'inside',
        targetId: (dropZone as HTMLElement).dataset.componentId || null,
      }
    } else if (canvasRef.value?.contains(target)) {
      dragPosition.value = { type: 'after', targetId: null }
    }
  }
}

function onTouchEnd(e: TouchEvent) {
  if (!touchState.value.isDragging) return

  // 清理幽灵元素
  if (touchState.value.ghost) {
    touchState.value.ghost.remove()
  }

  const touch = e.changedTouches[0]
  const target = document.elementFromPoint(touch.clientX, touch.clientY)
  let targetId: string | null = null
  let position = 'after'

  if (target) {
    const dropZone = target.closest('[data-component-id]')
    if (dropZone) {
      targetId = (dropZone as HTMLElement).dataset.componentId || null
      position = 'inside'
    }
  }

  if (touchState.value.sourceId) {
    emit('drop', {
      sourceId: touchState.value.sourceId,
      targetId,
      position,
    })
  }

  touchState.value = {
    isDragging: false,
    sourceId: null,
    ghost: null,
    offsetX: 0,
    offsetY: 0,
  }
  dragPosition.value = null
}

// ============ 工具函数 ============
function getComponentLabel(comp: LayoutComponent): string {
  return comp.type || '未知'}

function getPositionStyle(position: { type: string; targetId: string | null } | null): Record<string, string> {
  if (!position) return {}
  switch (position.type) {
    case 'before': return { borderTop: '3px solid #165DFF' }
    case 'after': return { borderBottom: '3px solid #165DFF' }
    case 'inside': return {
      outline: '2px dashed #165DFF',
      outlineOffset: '-2px',
      background: 'rgba(22,93,255,0.05)',
    }
    default: return {}
  }
}

// 渲染组件树
function renderTree(components: LayoutComponent[]): any[] {
  const flat: { comp: LayoutComponent; level: number }[] = []
  const walk = (comps: LayoutComponent[], level: number) => {
    for (const c of comps) {
      flat.push({ comp: c, level })
      if (c.children?.length) walk(c.children, level + 1)
    }
  }
  walk(components || [], 0)
  return flat
}

const componentList = computed(() => renderTree(props.config?.components || []))
</script>

<template>
  <div
    ref="canvasRef"
class="drag-canvas" :class="{
      'drag-over': isDragOver,
      'touch-dragging': touchState.isDragging,
    }"
    @dragover="onCanvasDragOver"
    @dragleave="onCanvasDragLeave"
    @drop="onCanvasDrop"
  >
    <!-- 空状态 -->
    <div v-if="!config?.components?.length" class="canvas-empty">
      <NEmpty description="从组件面板拖拽组件到此处" />
      <div class="drop-hint">或选择左侧布局模板一键生成</div>
    </div>

    <!-- 组件列表 -->
    <div v-else class="canvas-components">
      <div v-for="node in componentList" :key="node.comp.id"
        :data-component-id="node.comp.id"
class="canvas-item" :class="{
          'selected': selectedId === node.comp.id,
          'hidden': hiddenIds.includes(node.comp.id),
          'locked': lockedIds.includes(node.comp.id),
          'drop-before': dragPosition?.targetId === node.comp.id && dragPosition?.type === 'before',
          'drop-after': dragPosition?.targetId === node.comp.id && dragPosition?.type === 'after',
          'drop-inside': dragPosition?.targetId === node.comp.id && dragPosition?.type === 'inside',
        }"
        :style="{ paddingLeft: `${node.level * 16 + 8}px`, ...(dragPosition?.targetId === node.comp.id ? { ...getPositionStyle(dragPosition) } : {}) }"
        draggable="true"
        @click.stop="emit('select', node.comp.id)"
        @dragstart="(e) => onDragStart(e, node.comp)"
        @dragover="(e) => onDragOverItem(e, node.comp)"
        @drop="(e) => onDropOnItem(e, node.comp)"
        @dragend="onDragEnd"
        @touchstart.passive="(e) => onTouchStart(e, node.comp)"
        @touchmove.prevent="onTouchMove"
        @touchend="onTouchEnd"
      >
        <!-- 拖拽手柄 -->
        <span class="drag-handle" title="拖拽排序">⠿</span>

        <!-- 组件图标与名称 -->
        <span class="item-label">
          <NTag size="tiny" :bordered="false" style="margin-right: 4px">
            {{ node.comp.type }}
          </NTag>
          <span class="item-title">{{ node.comp.props?.title || node.comp.type }}</span>
        </span>

        <!-- 操作按钮 -->
        <span class="item-actions">
          <!-- 显隐 -->
          <button
class="action-btn" :class="{ active: hiddenIds.includes(node.comp.id) }"
            title="隐藏/显示"
            @click.stop="emit('select', node.comp.id)"
          >
            {{ hiddenIds.includes(node.comp.id) ? '👁‍🗨': '👁'}}
          </button>
          <!-- 上移 -->
          <button class="action-btn" title="上移" @click.stop="emit('moveUp', node.comp.id)">↑</button>
          <!-- 下移 -->
          <button class="action-btn" title="下移" @click.stop="emit('moveDown', node.comp.id)">↓</button>
          <!-- 复制 -->
          <button class="action-btn" title="复制" @click.stop="emit('duplicate', node.comp.id)">⧉</button>
          <!-- 删除 -->
          <button class="action-btn action-btn-danger" title="删除" @click.stop="emit('delete', node.comp.id)">✕</button>
        </span>
      </div>
    </div>
  </div>
</template>

<style scoped>
.drag-canvas {
  position: relative;
  min-height: 200px;
  border: 1px solid rgba(148, 163, 184, 0.15);
  border-radius: 8px;
  background: rgba(15, 23, 42, 0.15);
  transition: all 0.2s;
}

.drag-canvas.drag-over {
  border-color: #165DFF;
  background: rgba(22, 93, 255, 0.03);
}

.drag-canvas.touch-dragging {
  -webkit-user-select: none;
  user-select: none;
}

.canvas-empty {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  padding: 60px 20px;
  text-align: center;
}

.drop-hint {
  margin-top: 8px;
  font-size: 12px;
  color: #64748b;
}

.canvas-components {
  padding: 8px;
}

.canvas-item {
  display: flex;
  align-items: center;
  gap: 6px;
  padding: 6px 8px;
  margin: 2px 0;
  border-radius: 6px;
  cursor: pointer;
  transition: all 0.15s;
  position: relative;
  user-select: none;
  -webkit-user-select: none;
}

.canvas-item:hover {
  background: rgba(148, 163, 184, 0.08);
}

.canvas-item.selected {
  background: rgba(22, 93, 255, 0.1);
  border: 1px solid rgba(22, 93, 255, 0.3);
}

.canvas-item.hidden {
  opacity: 0.4;
}

.canvas-item.locked {
  cursor: not-allowed;
}

.canvas-item.drag-over {
  border-top: 2px solid #165DFF;
}

.drag-handle {
  cursor: grab;
  color: #64748b;
  font-size: 14px;
  padding: 2px;
  flex-shrink: 0;
}

.drag-handle:active {
  cursor: grabbing;
}

.item-label {
  display: flex;
  align-items: center;
  gap: 4px;
  flex: 1;
  min-width: 0;
  overflow: hidden;
}

.item-title {
  font-size: 12px;
  color: var(--text-primary, #e2e8f0);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.item-actions {
  display: flex;
  gap: 2px;
  opacity: 0;
  transition: opacity 0.15s;
  flex-shrink: 0;
}

.canvas-item:hover .item-actions {
  opacity: 1;
}

.action-btn {
  width: 22px;
  height: 22px;
  display: flex;
  align-items: center;
  justify-content: center;
  border: none;
  border-radius: 4px;
  background: transparent;
  color: #64748b;
  font-size: 11px;
  cursor: pointer;
  transition: all 0.15s;
  padding: 0;
}

.action-btn:hover {
  background: rgba(148, 163, 184, 0.15);
  color: #e2e8f0;
}

.action-btn.active {
  color: #FF7D00;
}

.action-btn-danger:hover {
  background: rgba(245, 63, 63, 0.15);
  color: #F53F3F;
}

/* 放置指示器 */
.drop-before { border-top: 3px solid #165DFF !important; }
.drop-after { border-bottom: 3px solid #165DFF !important; }
.drop-inside {
  outline: 2px dashed #165DFF !important;
  outline-offset: -2px !important;
  background: rgba(22, 93, 255, 0.05) !important;
}

/* Touch 拖拽幽灵样式 */
:global(.touch-drag-ghost) {
  position: fixed;
  pointer-events: none;
  z-index: 9999;
  padding: 8px 12px;
  background: rgba(22, 93, 255, 0.9);
  color: white;
  border-radius: 6px;
  font-size: 12px;
  box-shadow: 0 4px 12px rgba(22, 93, 255, 0.3);
  transform: scale(0.95);
  opacity: 0.9;
}
</style>