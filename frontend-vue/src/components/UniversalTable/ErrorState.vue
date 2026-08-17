<script setup lang="ts">
/**
 * ErrorState — table error display with retry action
 */
defineProps<{
  error: unknown
}>()

const emit = defineEmits<{
  retry: []
}>()

function getMessage(e: unknown): string {
  if (e instanceof Error) return e.message
  if (typeof e === 'string') return e
  return '加载失败，请重试'
}
</script>

<template>
  <div class="ut-error-state">
    <div class="ut-error-state__icon">
      <svg width="48" height="48" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.5">
        <circle cx="12" cy="12" r="10" />
        <line x1="12" y1="8" x2="12" y2="12" />
        <line x1="12" y1="16" x2="12.01" y2="16" />
      </svg>
    </div>
    <p class="ut-error-state__message">{{ getMessage(error) }}</p>
    <el-button type="primary" size="small" @click="emit('retry')">重试</el-button>
  </div>
</template>

<style scoped>
.ut-error-state {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: var(--space-4, 8px);
  padding: var(--space-8, 16px);
  text-align: center;
  color: var(--ut-text-secondary, rgba(0,0,0,0.45));
}

.ut-error-state__icon {
  color: var(--el-color-danger, #f56c6c);
}

.ut-error-state__message {
  font-size: 14px;
  margin: 0;
  max-width: 400px;
}
</style>
