<script setup lang="ts">
import { useRouter } from 'vue-router'
import { NTag, NEmpty } from 'naive-ui'
import type { RefItem } from '@/api/references'
import { formatEntityType, formatStatus } from '@/config/displayLabels'
import { navigateLinkageHint } from '@/config/traceEvents'

defineProps<{
  title: string
  items?: RefItem[]
}>()

const router = useRouter()

function open(item: RefItem) {
  navigateLinkageHint(router, item.route_hint, item.entity_id, item.entity_type)
}
</script>

<template>
  <div v-if="items?.length" class="glass-card section ref-section">
    <h3>{{ title }}（{{ items.length }}）</h3>
    <div class="ref-list">
      <div v-for="item in items" :key="`${item.entity_type}-${item.entity_id}`" class="ref-item" @click="open(item)">
        <NTag :bordered="false" size="small">{{ formatEntityType(item.entity_type) }}</NTag>
        <span class="ref-doc">{{ item.doc_no }}</span>
        <span v-if="item.label" class="ref-label">{{ item.label }}</span>
        <NTag v-if="item.status" size="small">{{ formatStatus(item.status) }}</NTag>
      </div>
    </div>
  </div>
  <div v-else-if="items" class="glass-card section ref-section ref-section--empty">
    <h3>{{ title }}</h3>
    <NEmpty description="暂无引用记录" size="small" />
  </div>
</template>

<style scoped>
.ref-section h3 {
  margin: 0 0 12px;
  font-size: var(--font-size-base);
}

.ref-list {
  display: flex;
  flex-direction: column;
  gap: 6px;
}

.ref-item {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 8px 10px;
  border-radius: var(--radius-sm);
  cursor: pointer;
  transition: background 0.15s;
}

.ref-item:hover {
  background: rgba(255, 255, 255, 0.06);
}

.ref-doc {
  font-weight: 500;
}

.ref-label {
  flex: 1;
  color: var(--text-secondary);
  font-size: var(--font-size-sm);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.ref-section--empty :deep(.n-empty) {
  padding: 8px 0;
}
</style>
