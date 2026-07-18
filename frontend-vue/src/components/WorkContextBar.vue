<script setup lang="ts">
import { computed } from 'vue'
import { useRouter } from 'vue-router'
import { NAlert, NButton, NSpace, NTag } from 'naive-ui'
import { useWorkContextStore } from '@/stores/workContext'
import { FLOW_LINE_MAP, STAGE_MAP } from '@/config/processFlow'

const router = useRouter()
const ctx = useWorkContextStore()

const hint = computed(() => {
  if (!ctx.isScoped || !ctx.current_stage) return ''
  const stage = STAGE_MAP[ctx.current_stage as keyof typeof STAGE_MAP]
  const line = ctx.flow_line_id ? FLOW_LINE_MAP[ctx.flow_line_id as keyof typeof FLOW_LINE_MAP] : null
  return `${line?.name ?? ''} · 当前工序 ${stage?.label ?? ctx.current_stage} · 业务单据已按此范围过滤`
})

function clear() {
  ctx.enterGlobal()
  router.push({ name: 'dashboard' })
}
</script>

<template>
  <NAlert v-if="ctx.isScoped" type="info" :bordered="false" class="work-context-bar">
    <template #header>
      <div class="work-context-header">
        <div class="work-context-left">
          <span class="context-title">{{ ctx.bannerText }}</span>
        </div>
        <NSpace class="work-context-actions" :size="8" wrap>
          <NTag type="warning" size="small">隔离视图</NTag>
          <NButton quaternary size="small" @click="router.push({ name: 'dashboard' })">驾驶舱指标</NButton>
          <NButton quaternary size="small" @click="clear">退出隔离</NButton>
        </NSpace>
      </div>
    </template>
    <span class="hint">{{ hint }}</span>
  </NAlert>
</template>

<style scoped>
.context-title {
  font-weight: 600;
  font-size: var(--font-size-base);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  min-width: 0;
}

.work-context-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  width: 100%;
  flex-wrap: wrap;
}

.work-context-left {
  flex: 1 1 200px;
  min-width: 0;
  display: flex;
  align-items: center;
  gap: 8px;
}

.work-context-actions {
  flex-shrink: 0;
}

.hint {
  font-size: var(--font-size-sm);
  opacity: 0.85;
}
</style>
