<script setup lang="ts">
import { computed } from 'vue'
import { NTag } from 'naive-ui'
import type { RiskLevel } from '@/types/bom-guard'

const props = defineProps<{
  level: RiskLevel
  requiredLevels?: number
  small?: boolean
}>()

const config = computed(() => {
  switch (props.level) {
    case 'low':
      return { label: '低风险', type: 'success' as const, color: '#10b981' }
    case 'mid':
      return { label: '中风险', type: 'warning' as const, color: '#f59e0b' }
    case 'high':
      return { label: '高风险', type: 'error' as const, color: '#ef4444' }
    default:
      return { label: '未知', type: 'default' as const, color: '#909399' }
  }
})
</script>

<template>
  <NTag
    :type="config.type"
    :size="small ? 'small' : 'medium'"
    :bordered="false"
    class="bom-risk-badge"
  >
    <span class="risk-dot" :style="{ background: config.color }" />
    {{ config.label }}
    <span v-if="requiredLevels && requiredLevels > 1" class="required-levels">
      · {{ requiredLevels }} 级审批
    </span>
  </NTag>
</template>

<style scoped>
.bom-risk-badge {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  font-weight: 500;
}
.risk-dot {
  width: 6px;
  height: 6px;
  border-radius: 50%;
  display: inline-block;
  margin-right: 2px;
}
.required-levels {
  margin-left: 4px;
  opacity: 0.85;
  font-size: 11px;
}
</style>
