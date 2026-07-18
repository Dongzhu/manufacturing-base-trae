<script setup lang="ts">
import { computed, toRef } from 'vue'
import { useRouter } from 'vue-router'
import { NSpin, NButton, NSpace, NTag, NSelect } from 'naive-ui'
import TraceTimeline from '@/components/TraceTimeline.vue'
import { useTraceTimeline } from '@/composables/useTraceTimeline'
import { useTraceTimelineSort } from '@/composables/useTraceTimelineSort'

const props = withDefaults(defineProps<{
  correlationId?: string
  /** 高亮与当前详情页相关的节点 */
  highlightEntityId?: string
  title?: string
  emptyText?: string
  showGraphLink?: boolean
  /** 变更时重新加载时间轴（如单据操作后） */
  reloadToken?: number | string
}>(), {
  title: '追溯时间轴',
  emptyText: '暂无追溯记录',
  showGraphLink: true,
})

const router = useRouter()
const correlationRef = toRef(props, 'correlationId')
const reloadRef = toRef(props, 'reloadToken')
const { items, loading, error, reload } = useTraceTimeline(correlationRef, reloadRef)
const { sortMode, sortOptions } = useTraceTimelineSort()

const hasData = computed(() => items.value.length > 0)
const eventCount = computed(() => items.value.length)

function openGraph() {
  if (!props.correlationId) return
  router.push({ name: 'trace-graph', query: { id: props.correlationId } })
}
</script>

<template>
  <div v-if="correlationId" class="glass-card section trace-panel">
    <div class="trace-panel-header">
      <NSpace align="center" :size="8">
        <h3>{{ title }}</h3>
        <NTag v-if="hasData && !loading" :bordered="false" size="small" type="info">
          {{ eventCount }} 条
        </NTag>
      </NSpace>
      <NSpace :size="8" align="center">
        <NSelect
          v-model:value="sortMode"
          :options="sortOptions"
          size="small"
          :consistent-menu-width="false"
          style="width: 118px"
        />
        <NButton v-if="error" quaternary type="warning" size="small" @click="reload">
          重试
        </NButton>
        <NButton v-if="showGraphLink && hasData" quaternary type="primary" size="small" @click="openGraph">
          全链路图谱
        </NButton>
      </NSpace>
    </div>
    <NSpin :show="loading">
      <p v-if="error" class="trace-error">{{ error }}</p>
      <TraceTimeline
        v-else
        :items="items"
        :sort-mode="sortMode"
        :highlight-entity-id="highlightEntityId"
        :empty-text="emptyText"
      />
    </NSpin>
  </div>
</template>

<style scoped>
.trace-panel-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  margin-bottom: 12px;
}

.trace-panel-header h3 {
  margin: 0;
}

.trace-error {
  margin: 0;
  color: var(--error-color, #d03050);
  font-size: var(--font-size-sm);
}
</style>
