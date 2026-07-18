<script setup lang="ts">
import { h } from 'vue'
import { NSpin, NEmpty, NButton, NIcon } from 'naive-ui'

defineProps<{
  loading?: boolean
  error?: string | null
  empty?: boolean
  emptyDescription?: string
  loadingText?: string
}>()

const emit = defineEmits<{
  retry: []
}>()

const IconRefresh = () => h('svg', { viewBox: '0 0 24 24', width: 18, height: 18, fill: 'none', stroke: 'currentColor', 'stroke-width': 2, 'stroke-linecap': 'round', 'stroke-linejoin': 'round' }, [
  h('polyline', { points: '23 4 23 10 17 10' }),
  h('path', { d: 'M20.49 15a9 9 0 1 1-2.13-9.36L23 10' }),
])

const IconError = () => h('svg', { viewBox: '0 0 24 24', width: 48, height: 48, fill: 'none', stroke: 'currentColor', 'stroke-width': 1.5, 'stroke-linecap': 'round', 'stroke-linejoin': 'round' }, [
  h('circle', { cx: '12', cy: '12', r: '10' }),
  h('line', { x1: '15', y1: '9', x2: '9', y2: '15' }),
  h('line', { x1: '9', y1: '9', x2: '15', y2: '15' }),
])
</script>

<template>
  <div class="view-state-container">
    <div v-if="loading" class="view-state loading-state">
      <NSpin :size="40" />
      <p class="loading-text">{{ loadingText || '加载中...' }}</p>
    </div>

    <div v-else-if="error" class="view-state error-state">
      <NIcon color="#ef4444" :size="48"><IconError /></NIcon>
      <p class="error-title">加载失败</p>
      <p class="error-message">{{ error }}</p>
      <NButton size="small" type="primary" @click="emit('retry')">
        <template #icon><NIcon :size="14"><IconRefresh /></NIcon></template>
        重试
      </NButton>
    </div>

    <div v-else-if="empty" class="view-state empty-state">
      <NEmpty :description="emptyDescription || '暂无数据'" />
    </div>
  </div>
</template>

<style scoped>
.view-state-container {
  position: absolute;
  inset: 0;
  display: flex;
  align-items: center;
  justify-content: center;
  background: transparent;
  z-index: 10;
}

.view-state {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 12px;
  padding: 32px;
  border-radius: 8px;
  background: rgba(255, 255, 255, 0.95);
  box-shadow: 0 4px 12px rgba(0, 0, 0, 0.1);
}

.loading-state {
  gap: 16px;
}

.loading-text {
  font-size: 14px;
  color: var(--text-secondary);
  margin: 0;
}

.error-state {
  gap: 8px;
}

.error-title {
  font-size: 16px;
  font-weight: 600;
  color: var(--text-primary);
  margin: 0;
}

.error-message {
  font-size: 13px;
  color: #ef4444;
  margin: 0;
  max-width: 300px;
  text-align: center;
  line-height: 1.5;
}

.empty-state {
  padding: 48px;
}
</style>
