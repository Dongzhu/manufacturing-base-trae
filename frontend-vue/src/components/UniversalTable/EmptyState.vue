<script setup lang="ts">
/**
 * EmptyState — no-data state for the table
 */
defineProps<{
  message?: string
  /** If provided, shows an optional CTA button */
  action?: { label: string; handler: () => void }
}>()
</script>

<template>
  <div class="ut-empty-state">
    <div class="ut-empty-state__icon">
      <svg width="56" height="56" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1">
        <path d="M13 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V9z" />
        <polyline points="13 2 13 9 20 9" />
        <line x1="9" y1="13" x2="15" y2="13" />
        <line x1="9" y1="17" x2="15" y2="17" />
      </svg>
    </div>
    <p class="ut-empty-state__text">{{ message ?? '暂无数据' }}</p>
    <el-button v-if="action" type="primary" size="small" @click="action.handler">
      {{ action.label }}
    </el-button>
  </div>
</template>

<style scoped>
.ut-empty-state {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: var(--space-4, 8px);
  padding: var(--space-12, 24px);
  text-align: center;
  color: var(--ut-text-secondary, rgba(0,0,0,0.35));
}

.ut-empty-state__icon {
  opacity: 0.4;
}

.ut-empty-state__text {
  font-size: 14px;
  margin: 0;
}
</style>
