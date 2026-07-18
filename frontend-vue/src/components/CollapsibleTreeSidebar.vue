<script setup lang="ts">
/**
 * 挂耳式可折叠侧栏
 * - 点击挂耳按钮切换收起 / 展开
 * - 收起态悬停挂耳按钮 → 浮层预览（不挤压右侧内容），移开收回
 * - 收起态左侧栏宽度归零，把空间让给右侧表格
 */
import { ref, computed, watch, onMounted } from 'vue'
import { useBreakpoints } from '@/composables/useBreakpoints'

const props = withDefaults(defineProps<{
  /** 展开时侧栏宽度（px） */
  expandedWidth?: number
  /** 持久化收起状态的 localStorage key */
  storageKey?: string
  /** 侧栏标题 */
  title?: string
  /** 侧栏副标题提示 */
  hint?: string
  /** 收起态悬停挂耳是否弹出浮层预览 */
  hoverPeek?: boolean
  /** 窄屏是否自动收起 */
  autoCollapseOnMobile?: boolean
}>(), {
  expandedWidth: 320,
  hoverPeek: true,
  autoCollapseOnMobile: true,
})

const emit = defineEmits<{
  collapse: [collapsed: boolean]
}>()

const { isMobile } = useBreakpoints()

const collapsed = ref(false)
const peeking = ref(false)
let peekTimer: ReturnType<typeof setTimeout> | null = null

onMounted(() => {
  if (props.storageKey) {
    const saved = localStorage.getItem(props.storageKey)
    if (saved === '1') collapsed.value = true
  }
  if (props.autoCollapseOnMobile && isMobile.value) collapsed.value = true
})

watch(collapsed, (v) => {
  if (props.storageKey) localStorage.setItem(props.storageKey, v ? '1' : '0')
  emit('collapse', v)
})

watch(isMobile, (m) => {
  if (props.autoCollapseOnMobile && m) collapsed.value = true
})

const isFloating = computed(() => collapsed.value && peeking.value)
const asideWidth = computed(() => (collapsed.value ? 0 : props.expandedWidth))

function toggle() {
  collapsed.value = !collapsed.value
  if (!collapsed.value) peeking.value = false
}

function onEarEnter() {
  if (!props.hoverPeek || !collapsed.value) return
  if (peekTimer) clearTimeout(peekTimer)
  peekTimer = setTimeout(() => { peeking.value = true }, 120)
}
function onEarLeave() {
  if (peekTimer) { clearTimeout(peekTimer); peekTimer = null }
}
function onPanelLeave() {
  if (peeking.value) peeking.value = false
}
</script>

<template>
  <aside
    class="collapsible-tree-sidebar"
    :class="{ collapsed, peek: isFloating }"
    :style="{ '--aside-w': asideWidth + 'px', '--expanded-w': expandedWidth + 'px' }"
  >
    <!-- 内容面板：absolute 定位，展开态填满 aside；收起态隐藏；peek 态浮层凸出 -->
    <div class="cts-panel" @mouseleave="onPanelLeave">
      <div v-if="title || hint || $slots.header" class="cts-header">
        <slot name="header">
          <h3 v-if="title" class="cts-title">{{ title }}</h3>
          <p v-if="hint" class="cts-hint">{{ hint }}</p>
        </slot>
      </div>
      <div class="cts-body">
        <slot />
      </div>
      <div v-if="collapsed" class="cts-pin-hint">
        <span class="cts-pin-dot" /> 悬停预览 · 点击固定
      </div>
    </div>

    <!-- 挂耳按钮：贴在侧栏右沿，凸出到右侧 -->
    <button
      type="button"
      class="cts-ear"
      :class="{ collapsed }"
      :aria-expanded="!collapsed"
      :aria-label="collapsed ? '展开项目树' : '收起项目树'"
      :title="collapsed ? '点击展开 · 悬停预览' : '收起，让右侧获得更大空间'"
      @click="toggle"
      @mouseenter="onEarEnter"
      @mouseleave="onEarLeave"
    >
      <svg class="cts-ear-icon" viewBox="0 0 16 16" aria-hidden="true">
        <path class="cts-ear-arrow" :d="collapsed ? 'M5 3 L11 8 L5 13' : 'M11 3 L5 8 L11 13'" />
      </svg>
      <span class="cts-ear-text">{{ collapsed ? '展开' : '收起' }}</span>
    </button>
  </aside>
</template>

<style scoped>
.collapsible-tree-sidebar {
  position: relative;
  flex-shrink: 0;
  width: var(--aside-w);
  transition: width 0.32s cubic-bezier(0.4, 0, 0.2, 1);
  align-self: stretch;
}

/* 内容面板：绝对定位，宽度固定为展开宽度，避免折叠时内容被挤压 */
.cts-panel {
  position: absolute;
  top: 0;
  left: 0;
  bottom: 0;
  width: var(--expanded-w);
  display: flex;
  flex-direction: column;
  gap: 12px;
  padding: 16px;
  background: var(--card-color, rgba(255, 255, 255, 0.04));
  border: 1px solid var(--border-color, rgba(255, 255, 255, 0.09));
  border-radius: 12px;
  overflow: hidden;
  box-sizing: border-box;
  transition: opacity 0.22s ease, transform 0.22s ease, box-shadow 0.22s ease;
  opacity: 1;
  transform: translateX(0);
  pointer-events: auto;
}

/* 收起态：面板隐藏 */
.collapsible-tree-sidebar.collapsed .cts-panel {
  opacity: 0;
  transform: translateX(-10px);
  pointer-events: none;
}

/* 收起 + 悬停：浮层弹出 */
.collapsible-tree-sidebar.collapsed.peek .cts-panel {
  opacity: 1;
  transform: translateX(0);
  pointer-events: auto;
  box-shadow: 0 16px 48px rgba(0, 0, 0, 0.28), 0 0 0 1px var(--border-color, rgba(255, 255, 255, 0.12));
  z-index: 60;
}

.cts-header {
  padding-bottom: 10px;
  border-bottom: 1px solid var(--border-color, rgba(255, 255, 255, 0.08));
}

.cts-title {
  margin: 0;
  font-size: 15px;
  font-weight: 600;
  color: var(--text-color, #fff);
}

.cts-hint {
  margin: 4px 0 0;
  font-size: 12px;
  line-height: 1.5;
  color: var(--text-color-3, rgba(255, 255, 255, 0.5));
}

.cts-body {
  flex: 1 1 auto;
  min-height: 0;
  overflow: auto;
}

.cts-pin-hint {
  margin-top: 4px;
  padding-top: 10px;
  border-top: 1px dashed var(--border-color, rgba(255, 255, 255, 0.1));
  font-size: 11px;
  color: var(--text-color-3, rgba(255, 255, 255, 0.45));
  display: flex;
  align-items: center;
  gap: 6px;
}

.cts-pin-dot {
  width: 6px;
  height: 6px;
  border-radius: 50%;
  background: var(--color-primary, #165dff);
  box-shadow: 0 0 0 3px rgba(22, 93, 255, 0.18);
}

/* 挂耳按钮 */
.cts-ear {
  position: absolute;
  top: 50%;
  right: 0;
  transform: translate(100%, -50%);
  z-index: 70;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 4px;
  width: 22px;
  height: 72px;
  padding: 0;
  border: 1px solid var(--border-color, rgba(255, 255, 255, 0.14));
  border-left: none;
  border-radius: 0 10px 10px 0;
  background: var(--card-color, rgba(255, 255, 255, 0.06));
  color: var(--text-color-2, rgba(255, 255, 255, 0.65));
  cursor: pointer;
  transition: background 0.18s ease, color 0.18s ease, transform 0.18s ease, box-shadow 0.18s ease;
  backdrop-filter: blur(8px);
}

.cts-ear:hover {
  background: var(--color-primary, #165dff);
  color: #fff;
  transform: translate(100%, -50%) scale(1.06);
  box-shadow: 0 6px 18px rgba(22, 93, 255, 0.35);
}

.cts-ear.collapsed {
  border-left: 1px solid var(--border-color, rgba(255, 255, 255, 0.14));
  border-right: none;
  border-radius: 10px 0 0 10px;
}

.cts-ear-icon {
  width: 14px;
  height: 14px;
  fill: none;
  stroke: currentColor;
  stroke-width: 2;
  stroke-linecap: round;
  stroke-linejoin: round;
}

.cts-ear-arrow {
  transition: transform 0.22s ease;
}

.cts-ear-text {
  writing-mode: vertical-rl;
  text-orientation: upright;
  font-size: 10px;
  letter-spacing: 1px;
  line-height: 1;
}

/* 窄屏：直接隐藏挂耳按钮区，由浮层承担 */
@media (max-width: 1023px) {
  .cts-ear {
    width: 18px;
    height: 56px;
  }
  .cts-ear-text {
    display: none;
  }
}
</style>
