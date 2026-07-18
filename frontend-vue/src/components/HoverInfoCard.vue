<script setup lang="ts">
import { computed, type CSSProperties } from 'vue'

interface Props {
  visible: boolean
  style?: Record<string, string | number>
  width?: number | string
  maxWidth?: number | string
}

defineOptions({
  inheritAttrs: false,
})

const props = withDefaults(defineProps<Props>(), {
  width: 420,
  maxWidth: 'calc(100vw - 24px)',
})

const cardStyle = computed((): CSSProperties => {
  const width = typeof props.width === 'number' ? `${props.width}px` : props.width
  const maxWidth = typeof props.maxWidth === 'number' ? `${props.maxWidth}px` : props.maxWidth
  return {
    minWidth: width,
    maxWidth,
    maxHeight: '80vh',
    overflowY: 'auto',
    ...props.style,
  }
})

defineEmits<{
  mouseenter: []
  mouseleave: [e: MouseEvent]
}>()
</script>

<template>
  <Teleport to="body">
    <Transition name="hover-info">
      <div
        v-if="visible"
        v-bind="$attrs"
        class="hover-info-card"
        :style="cardStyle"
        @mouseenter="$emit('mouseenter')"
        @mouseleave="$emit('mouseleave', $event)"
      >
        <div v-if="$slots.header" class="hover-info-card__header">
          <slot name="header" />
        </div>
        <div class="hover-info-card__body">
          <slot />
        </div>
        <div v-if="$slots.footer" class="hover-info-card__footer">
          <slot name="footer" />
        </div>
      </div>
    </Transition>
  </Teleport>
</template>

<style>
.hover-info-card {
  padding: 14px 16px 12px;
  border-radius: 12px;
  background: var(--n-popover-color, #ffffff);
  box-shadow: 0 12px 36px rgba(0, 0, 0, 0.25), 0 2px 8px rgba(0, 0, 0, 0.12);
  border: 1px solid var(--n-border-color, rgba(15, 23, 42, 0.08));
  pointer-events: auto;
  font-size: 13px;
  line-height: 1.5;
  color: var(--n-text-color-1, rgba(0, 0, 0, 0.88));
  backdrop-filter: blur(12px);
  -webkit-backdrop-filter: blur(12px);
}

.hover-info-card__header {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 8px;
  margin-bottom: 8px;
  padding-bottom: 8px;
  border-bottom: 1px dashed var(--n-divider-color, rgba(0, 0, 0, 0.08));
}

.hover-info-card__header .hover-info-card__code {
  flex: 1 1 auto;
  min-width: 0;
  word-break: break-all;
}

.hover-info-card__body {
  word-break: break-word;
}

.hover-info-card__title {
  font-size: 15px;
  font-weight: 600;
  line-height: 1.4;
  color: var(--n-text-color-1, rgba(0, 0, 0, 0.88));
  margin-bottom: 8px;
  word-break: break-word;
  white-space: normal;
}

.hover-info-card__code {
  font-family: ui-monospace, SFMono-Regular, Menlo, monospace;
  font-size: 12px;
  color: var(--n-text-color-3, rgba(0, 0, 0, 0.55));
  letter-spacing: 0.3px;
}

.hover-info-card__grid {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 8px 16px;
  margin: 8px 0;
  padding: 8px 0;
  border-top: 1px dashed var(--n-divider-color, rgba(0, 0, 0, 0.08));
  border-bottom: 1px dashed var(--n-divider-color, rgba(0, 0, 0, 0.08));
}

.hover-info-card__grid > div {
  display: flex;
  flex-direction: column;
  gap: 2px;
  min-width: 0;
}

.hover-info-card__grid dt {
  font-size: 11px;
  color: var(--n-text-color-3, rgba(0, 0, 0, 0.5));
  letter-spacing: 0.2px;
  margin: 0;
  white-space: nowrap;
  flex-shrink: 0;
}

.hover-info-card__grid dd {
  margin: 0;
  font-size: 13px;
  color: var(--n-text-color-1, rgba(0, 0, 0, 0.88));
  line-height: 1.5;
  word-break: break-word;
  white-space: normal;
}

.hover-info-card__full {
  grid-column: 1 / -1;
}

.hover-info-card__full dd {
  white-space: normal;
  word-break: break-word;
}

.hover-info-card__remark {
  font-size: 12px;
  color: var(--n-text-color-2, rgba(0, 0, 0, 0.65));
  line-height: 1.6;
  margin: 8px 0;
  word-break: break-word;
  white-space: normal;
}

.hover-info-card__footer {
  display: flex;
  gap: 6px;
  justify-content: flex-end;
  margin-top: 10px;
  padding-top: 8px;
  border-top: 1px dashed var(--n-divider-color, rgba(0, 0, 0, 0.08));
}

.hover-info-enter-active,
.hover-info-leave-active {
  transition: opacity 0.14s ease, transform 0.14s ease;
}

.hover-info-enter-from,
.hover-info-leave-to {
  opacity: 0;
  transform: translateY(4px) scale(0.98);
}
</style>
