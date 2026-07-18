<script setup lang="ts">
/**
 * shell/ContextMenu.vue
 *
 * 通用右键菜单组件。
 * 参考 VSCode / Figma / drawio 的右键菜单交互。
 */

import { ref, onMounted, onUnmounted, nextTick } from 'vue'
import type { ContextMenuItem } from '../core/types'

const props = defineProps<{
  x: number
  y: number
  items: ContextMenuItem[]
}>()

const emit = defineEmits<{ close: [] }>()

const menuRef = ref<HTMLElement | null>(null)
const adjustedX = ref(props.x)
const adjustedY = ref(props.y)

onMounted(async () => {
  await nextTick()
  if (menuRef.value) {
    const rect = menuRef.value.getBoundingClientRect()
    if (props.x + rect.width > window.innerWidth) {
      adjustedX.value = window.innerWidth - rect.width - 8
    }
    if (props.y + rect.height > window.innerHeight) {
      adjustedY.value = window.innerHeight - rect.height - 8
    }
  }
  document.addEventListener('click', onDocClick, true)
  document.addEventListener('contextmenu', onDocContext, true)
})

onUnmounted(() => {
  document.removeEventListener('click', onDocClick, true)
  document.removeEventListener('contextmenu', onDocContext, true)
})

function onDocClick() {
  emit('close')
}
function onDocContext(e: MouseEvent) {
  e.preventDefault()
  emit('close')
}

function onItemClick(item: ContextMenuItem) {
  if (item.disabled || item.children?.length) return
  item.onClick?.()
  emit('close')
}
</script>

<template>
  <div
    ref="menuRef"
    class="ve-context-menu"
    :style="{ left: adjustedX + 'px', top: adjustedY + 'px' }"
    @click.stop
    @contextmenu.prevent
  >
    <template v-for="(item, i) in items" :key="i">
      <div v-if="item.divider" class="ve-context-divider"></div>
      <div
        v-else
        class="ve-context-item"
        :class="{ disabled: item.disabled, hasChildren: item.children?.length }"
        @click="onItemClick(item)"
      >
        <span class="ve-context-icon">{{ item.icon || '' }}</span>
        <span class="ve-context-label">{{ item.label }}</span>
        <span v-if="item.shortcut" class="ve-context-shortcut">{{ item.shortcut }}</span>
        <span v-if="item.children?.length" class="ve-context-arrow">▶</span>
      </div>
    </template>
  </div>
</template>

<style>
.ve-context-menu {
  position: fixed;
  z-index: 10000;
  min-width: 180px;
  background: #fff;
  border: 1px solid #e4e7ed;
  border-radius: 6px;
  box-shadow: 0 6px 24px rgba(0, 0, 0, 0.12);
  padding: 4px;
  font-size: 13px;
  user-select: none;
}

.ve-context-divider {
  height: 1px;
  background: #ebeef5;
  margin: 4px 8px;
}

.ve-context-item {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 6px 12px;
  border-radius: 4px;
  cursor: pointer;
  color: #1f2329;
}

.ve-context-item:hover:not(.disabled) {
  background: #ecf5ff;
  color: #409eff;
}

.ve-context-item.disabled {
  color: #c0c4cc;
  cursor: not-allowed;
}

.ve-context-icon {
  width: 16px;
  text-align: center;
}

.ve-context-label {
  flex: 1;
}

.ve-context-shortcut {
  color: #909399;
  font-size: 11px;
}

.ve-context-arrow {
  color: #909399;
  font-size: 10px;
}
</style>
