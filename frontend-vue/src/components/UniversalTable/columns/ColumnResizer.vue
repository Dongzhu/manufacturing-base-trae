<script setup lang="ts">
/**
 * ColumnResizer — visual resize handles for Element Plus columns
 *
 * Placed in the table header. On mouse-drag, emits the new column width
 * so UniversalTable.vue can persist it to localStorage.
 *
 * For Naive UI this component is a no-op — Naive UI handles resizing natively.
 */
import { ref } from 'vue'

const props = defineProps<{
  columnKey: string
  /** Initial width in px */
  initialWidth?: number
}>()

const emit = defineEmits<{
  resize: [{ key: string; width: number }]
}>()

const isDragging = ref(false)
let startX = 0
let startWidth = 0

function onMouseDown(e: MouseEvent) {
  isDragging.value = true
  startX = e.clientX
  startWidth = props.initialWidth ?? 120
  document.addEventListener('mousemove', onMouseMove)
  document.addEventListener('mouseup', onMouseUp)
  document.body.style.cursor = 'col-resize'
  document.body.style.userSelect = 'none'
}

function onMouseMove(e: MouseEvent) {
  if (!isDragging.value) return
  const delta = e.clientX - startX
  const newWidth = Math.max(60, startWidth + delta)
  emit('resize', { key: props.columnKey, width: newWidth })
}

function onMouseUp() {
  isDragging.value = false
  document.removeEventListener('mousemove', onMouseMove)
  document.removeEventListener('mouseup', onMouseUp)
  document.body.style.cursor = ''
  document.body.style.userSelect = ''
}
</script>

<template>
  <!-- Native el-table resizable is handled by the table itself;
       this component is kept for Naive UI fallback scenarios. -->
  <div
    v-if="false"
    class="ut-col-resizer"
    :class="{ 'ut-col-resizer--active': isDragging }"
    @mousedown="onMouseDown"
  />
</template>

<style scoped>
.ut-col-resizer {
  position: absolute;
  right: 0;
  top: 0;
  bottom: 0;
  width: 5px;
  cursor: col-resize;
  background: transparent;
  transition: background 0.15s;
  z-index: 1;
}

.ut-col-resizer:hover,
.ut-col-resizer--active {
  background: var(--ut-primary, #409eff);
}
</style>
