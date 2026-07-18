<script setup lang="ts">
import { computed } from 'vue'
import { RouterLink } from 'vue-router'

const props = defineProps<{
  projectId?: string
  batchId?: string
  projectLabel?: string
  batchLabel?: string
}>()

const hasLink = computed(() => !!(props.projectId || props.batchId))
</script>

<template>
  <span v-if="!hasLink">—</span>
  <span v-else class="scope-links">
    <RouterLink v-if="projectId" :to="{ name: 'project-detail', params: { id: projectId } }" class="scope-link">
      {{ projectLabel ?? '查看项目' }}
    </RouterLink>
    <span v-if="projectId && batchId" class="scope-sep">·</span>
    <RouterLink v-if="batchId" :to="{ name: 'batch-detail', params: { id: batchId } }" class="scope-link">
      {{ batchLabel ?? '查看批次' }}
    </RouterLink>
  </span>
</template>

<style scoped>
.scope-links {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  flex-wrap: wrap;
}

.scope-link {
  color: var(--primary-color, #63e2b7);
  text-decoration: none;
}

.scope-link:hover {
  text-decoration: underline;
}

.scope-sep {
  color: var(--text-secondary);
}
</style>
